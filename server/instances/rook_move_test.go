package instances

import (
	errors "errors"
	testing "testing"
	time "time"

	config "rook/server/config"
	db "rook/server/db"
	models "rook/server/models"
)

// rookServer is Rook's database from before instances, as the live one is:
// the protected account under meta "superadmin_id" with no owner marker,
// a second admin, a player, an API key, and a multi-use sign-up link in the
// "signup_links" bucket, all two-part credentials.
func rookServer( t *testing.T , cfg *config.Config ) ( super *models.User , admin *models.User , player *models.User , key string , link string ) {
	t.Helper()
	store , err := db.Open( cfg )
	if err != nil { t.Fatal( err ) }
	defer store.Close()
	super , _ = models.CreateUser( store , "Admin" , models.RoleAdmin )
	admin , _ = models.CreateUser( store , "636597" , models.RoleAdmin )
	player , _ = models.CreateUser( store , "Diane" , models.RoleUser )
	if key , _ , err = models.IssueAPIKey( store , player.ID , "Test" , models.RoleUser , 0 ); err != nil { t.Fatal( err ) }
	link , issued , err := models.IssueInviteLink( store , "Family" , 20 , 30 * 24 * time.Hour , super.ID , "" )
	if err != nil { t.Fatal( err ) }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		// No template owner marker: Rook kept superadmin_id instead.
		if tx_err = tx.Delete( db.BucketMeta , []byte( "owner_user_id" ) ); tx_err != nil { return }
		if tx_err = tx.Put( db.BucketMeta , []byte( "superadmin_id" ) , super.ID ); tx_err != nil { return }
		// The link in Rook's own bucket, without the template's role.
		stored := &models.InviteLink{}
		if tx_err = tx.Get( db.BucketInviteLinks , []byte( issued.ID ) , stored ); tx_err != nil { return }
		stored.Role = ""
		if tx_err = tx.EnsureBucket( "signup_links" ); tx_err != nil { return }
		if tx_err = tx.Put( "signup_links" , []byte( issued.ID ) , stored ); tx_err != nil { return }
		tx_err = tx.Delete( db.BucketInviteLinks , []byte( issued.ID ) )
		return
	} )
	if err != nil { t.Fatal( err ) }
	return
}

func TestMovingRooksOldDatabaseKeepsItsOwnerAndSignUpLink( t *testing.T ) {
	cfg := testConfig( t )
	super , admin , player , key , link := rookServer( t , cfg )
	if err := MoveLegacy( cfg , true ); err != nil { t.Fatalf( "dry run: %v" , err ) }

	manager := openManager( t , cfg )
	active := manager.Active()
	if len( active ) != 1 { t.Fatalf( "%+v" , active ) }
	store := acquire( t , manager , active[ 0 ].IID )

	// superadmin_id named the owner: that account is in control.db now,
	// and its id in the instance is the owner's seat.
	control_owner_id , _ := models.OwnerID( manager.Control() )
	control_owner , err := models.GetUser( manager.Control() , control_owner_id )
	if err != nil || control_owner.DisplayName != "Admin" { t.Fatalf( "control owner: %+v %v" , control_owner , err ) }
	seat , err := models.GetUser( store , super.ID )
	if err != nil || seat.IsSeat() == false { t.Fatalf( "seat: %+v %v" , seat , err ) }
	var left uint64
	if err = store.Get( db.BucketMeta , []byte( "superadmin_id" ) , &left ); errors.Is( err , db.ErrNotFound ) == false {
		t.Fatalf( "superadmin_id is still there: %d %v" , left , err )
	}

	// Everyone else keeps their role, and the old key still works.
	if kept , _ := models.GetUser( store , admin.ID ); kept == nil || kept.Role != models.RoleAdmin { t.Fatalf( "%+v" , kept ) }
	if found , user := models.LoadAPIKey( store , key ); found == nil || user == nil || user.ID != player.ID { t.Fatal( "the old key stopped working" ) }

	// The sign-up link is an invite link now, and its old two-part
	// credential still opens it.
	loaded , err := models.LoadInviteLink( store , link )
	if err != nil || loaded.Label != "Family" || loaded.Role != models.RoleUser { t.Fatalf( "link: %+v %v" , loaded , err ) }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if tx.HasBucket( "signup_links" ) { tx_err = errors.New( "signup_links is still there" ) }
		return
	} )
	if err != nil { t.Fatal( err ) }
}
