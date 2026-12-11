package models

import (
	errors "errors"
	time "time"

	db "rook/server/db"
	encryption "rook/server/encryption"
)

// MayInvite is the single answer to "may this account bring someone new in":
// an admin (instance admins and the owner's seat included), or a player an
// admin gave CanInvite.
func ( user *User ) MayInvite() ( result bool ) {
	result = user.IsAdmin() || user.CanInvite
	return
}

// applyNewUserDefaultsTx copies the admin's new-player settings (Game
// settings) onto an account being created, inside its transaction. A service
// account starts plain: it never plays.
func applyNewUserDefaultsTx( tx *db.Tx , user *User ) ( err error ) {
	var settings AppSettings
	err = tx.Get( db.BucketMeta , settingsKey , &settings )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	if err != nil { return }
	settings.ApplyNewUserDefaults( user )
	return
}

// CreateUserSignedIn makes a plain account and a session for it in one
// transaction: a player signing up through a table's join link (Rook's
// "sign up through join links" setting).
func CreateUserSignedIn( store *db.Store , display_name string , role string , session_ttl time.Duration ) ( session_credential string , user *User , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if user , tx_err = createUserTx( tx , display_name , role ); tx_err != nil { return }
		session_id , credential , session := newSession( store , user.ID , session_ttl )
		if tx_err = tx.Put( db.BucketSessions , []byte( session_id ) , session ); tx_err != nil { return }
		session_credential = credential
		return
	} )
	if err != nil { session_credential , user = "" , nil }
	return
}

// SetUserCanInvite hands one person the ability to bring new players in.
func SetUserCanInvite( store *db.Store , user_id uint64 , can_invite bool ) ( err error ) {
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( user_id ) ,
		func() any { return &User{} } ,
		func( item any ) ( mutate_err error ) {
			item.( *User ).CanInvite = can_invite
			return
		} )
	return
}

// CountActiveAdmins counts the enabled admins, instance admins and the
// owner's seat included.
func CountActiveAdmins( store *db.Store ) ( count int , err error ) {
	err = store.ForEach( db.BucketUsers ,
		func() any { return &User{} } ,
		func( key []byte , item any ) bool {
			user := item.( *User )
			if user.IsAdmin() && user.Disabled() == false && user.IsService() == false { count++ }
			return true
		} )
	return
}
