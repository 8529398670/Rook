package models

import (
	errors "errors"
	slices "slices"
	time "time"

	db "rook/server/db"
	encryption "rook/server/encryption"
)

// Keeping a browser signed in when its account moves to another instance
// (move.go). A session's cookie names its instance, and the move deletes the
// source account, so on its own a move would sign everyone out. Instead:
//
//   - CarrySessions writes the account's live sessions into the target, under
//     the same id and secret, for the account the move made;
//   - DeleteMovedUserTo leaves each one's row in the source as a forward:
//     no account, only where the session went (Session.MovedTo);
//   - the next request with the old cookie follows the forward and is given
//     the target's cookie (security/moved_session.go).
//
// A forward needs no cleaning up of its own. It is a row in the sessions
// bucket with the session's own expiry, so PurgeExpiredSessions drops it, and
// once followed it lasts only movedSessionGrace. It is never extended.

// movedSessionGrace is how long a forward lasts once followed. A page sends
// several requests at once with the old cookie, and a reply carrying the new
// one can be lost, so the first use cannot be the last.
const movedSessionGrace = 24 * time.Hour

// CarrySessions copies user_id's live sessions in from to the account
// new_user_id in to, and returns their ids. Left behind, so they end with the
// source account:
//
//   - a view link's session, since the link does not move;
//   - one opened by an API key's login link (MintedByKey), unless the key is
//     a service account's (ProjectPortal's) and the target has a live one of
//     its own: the session then ends with that key instead.
func CarrySessions( from *db.Store , user_id uint64 , to *db.Store , new_user_id uint64 ) ( carried []string , err error ) {
	user , err := GetUser( from , user_id )
	if err != nil || user.Disabled() { return }
	sessions , err := ListSessionsForUser( from , user_id )
	if err != nil { return }
	target_key , err := liveServiceKey( to )
	if err != nil { return }
	moving := []*Session{}
	for _ , session := range sessions {
		if session.ViewLinkID != "" || keyBornSessionDead( from , session ) { continue }
		if session.MintedByKey != "" {
			if target_key == "" || isServiceKey( from , session.MintedByKey ) == false { continue }
			session.MintedByKey = target_key
		}
		session.UserID = new_user_id
		// An account of the source, whose ids mean nothing in the target.
		session.IssuedBy = 0
		moving = append( moving , session )
	}
	err = to.Write( func( tx *db.Tx ) ( tx_err error ) {
		for _ , session := range moving {
			if tx_err = tx.Put( db.BucketSessions , []byte( session.ID ) , session ); tx_err != nil { return }
		}
		return
	} )
	if err != nil { return }
	for _ , session := range moving { carried = append( carried , session.ID ) }
	return
}

// isServiceKey is whether key_id is a service account's key.
func isServiceKey( store *db.Store , key_id string ) ( result bool ) {
	key := &APIKey{}
	if store.Get( db.BucketAPIKeys , []byte( key_id ) , key ) != nil { return }
	user , err := GetUser( store , key.UserID )
	result = err == nil && user.IsService()
	return
}

// liveServiceKey is the id of a live key of store's service account, the one
// that lasts longest, or "".
func liveServiceKey( store *db.Store ) ( key_id string , err error ) {
	users , err := ListUsers( store )
	if err != nil { return }
	service := map[ uint64 ]bool{}
	for _ , user := range users {
		if user.IsService() && user.Disabled() == false { service[ user.ID ] = true }
	}
	var best *APIKey
	err = store.ForEach( db.BucketAPIKeys , func() any { return &APIKey{} } , func( key []byte , item any ) bool {
		found := item.( *APIKey )
		if service[ found.UserID ] == false || found.Live() == false { return true }
		if best == nil || ( best.ExpiresAt != nil && ( found.ExpiresAt == nil || found.ExpiresAt.After( *best.ExpiresAt ) ) ) {
			best , key_id = found , string( key )
		}
		return true
	} )
	return
}

// DeleteMovedUserTo is DeleteMovedUser for an account whose sessions
// CarrySessions took to the instance to_scope: each one still there leaves a
// forward, in the same transaction.
func DeleteMovedUserTo( store *db.Store , user_id uint64 , actor_id uint64 , to_scope string , carried []string ) ( removed Revoked , err error ) {
	removed , err = deleteUser( store , user_id , actor_id , true , func( tx *db.Tx , sessions []*Session ) ( tx_err error ) {
		for _ , session := range sessions {
			if slices.Contains( carried , session.ID ) == false { continue }
			forward := &Session{ SecretHash: session.SecretHash , CreatedAt: session.CreatedAt , ExpiresAt: session.ExpiresAt , MovedTo: to_scope }
			if tx_err = tx.Put( db.BucketSessions , []byte( session.ID ) , forward ); tx_err != nil { return }
		}
		return
	} )
	return
}

// FollowMovedSession is the credential of the session credential's went to,
// when its account moved to another instance; "" otherwise. The secret is
// checked here as LoadSession checks it, and again by the target.
func FollowMovedSession( store *db.Store , credential string ) ( moved string ) {
	session_id , secret , ok := splitCredential( store , credential )
	if ok == false { return }
	forward := &Session{}
	if store.Get( db.BucketSessions , []byte( session_id ) , forward ) != nil || forward.MovedTo == "" { return }
	if encryption.ConstantTimeEqual( forward.SecretHash , encryption.Sha256Hex( secret ) ) == false { return }
	now := time.Now().UTC()
	if now.After( forward.ExpiresAt ) { return }
	moved = forward.MovedTo + "." + session_id + "." + secret
	if forward.ExpiresAt.After( now.Add( movedSessionGrace ) ) == false { return }
	// Failing here is ignored: the forward then lasts until its own expiry.
	store.UpdateValue( db.BucketSessions , []byte( session_id ) , func() any { return &Session{} } , func( item any ) ( mutate_err error ) {
		stored := item.( *Session )
		if stored.MovedTo == "" {
			mutate_err = errors.New( "not a forward any more" )
			return
		}
		if limit := now.Add( movedSessionGrace ); stored.ExpiresAt.After( limit ) { stored.ExpiresAt = limit }
		return
	} )
	return
}
