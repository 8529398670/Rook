package models

import (
	errors "errors"

	db "rook/server/db"
)

// Rook before instances kept two things under names the template does not
// use: its multi-use sign-up links in the "signup_links" bucket (the
// template's invite links, field for field), and the protected account's id
// under meta "superadmin_id" (the template's owner marker). AdoptRookLegacy
// moves both to the template's names. It runs once, on the instance's copy
// of the old database during the move into instances
// (instances.moveLegacy), before the owner moves to control.db; the old
// app.db is never written. Running it again finds nothing to do.

const (
	legacySignupLinksBucket = "signup_links"
	legacySuperadminKey     = "superadmin_id"
)

func AdoptRookLegacy( store *db.Store ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		// The protected account becomes the owner, unless an owner is
		// already recorded.
		var super_id uint64
		get_err := tx.Get( db.BucketMeta , []byte( legacySuperadminKey ) , &super_id )
		switch {
		case errors.Is( get_err , db.ErrNotFound ):
		case get_err != nil:
			return get_err
		default:
			owner_id , owner_err := ownerIDTx( tx )
			if owner_err != nil { return owner_err }
			if owner_id == 0 && super_id != 0 {
				if tx_err = setOwnerTx( tx , super_id ); tx_err != nil { return }
			}
			if tx_err = tx.Delete( db.BucketMeta , []byte( legacySuperadminKey ) ); tx_err != nil { return }
		}

		// Sign-up links become invite links, same id and fields. Records
		// are sealed to their bucket, so each is read and written again.
		if tx.HasBucket( legacySignupLinksBucket ) == false { return }
		links := []*InviteLink{}
		tx_err = tx.ForEach( legacySignupLinksBucket , func() any { return &InviteLink{} } , func( _ []byte , item any ) bool {
			links = append( links , item.( *InviteLink ) )
			return true
		} )
		if tx_err != nil { return }
		for _ , link := range links {
			if link.Role == "" { link.Role = RoleUser }
			if tx_err = tx.Put( db.BucketInviteLinks , []byte( link.ID ) , link ); tx_err != nil { return }
		}
		tx_err = tx.DropBucket( legacySignupLinksBucket )
		return
	} )
	return
}

// LegacyOwnerID is the owner a database from before the move names, read
// only: the template's marker if set, else Rook's superadmin_id. For
// `manage migrate-instances --dry-run`, which must change nothing.
func LegacyOwnerID( store *db.Store ) ( owner_id uint64 , err error ) {
	if owner_id , err = OwnerID( store ); err != nil || owner_id != 0 { return }
	err = store.Get( db.BucketMeta , []byte( legacySuperadminKey ) , &owner_id )
	if errors.Is( err , db.ErrNotFound ) { owner_id , err = 0 , nil }
	return
}
