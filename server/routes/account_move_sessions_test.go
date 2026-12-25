package routes

import (
	http "net/http"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "rook/server/db"
	encryption "rook/server/encryption"
	instances "rook/server/instances"
	models "rook/server/models"
)

// A browser signed in to an account stays signed in when the account moves to
// another instance (models/session_move.go, security/moved_session.go).

// whoIs is the account a browser is signed in to: 0 for nobody.
func whoIs( t *testing.T , client *browser ) ( user_id uint64 , name string ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , "/api/me" , nil )
	if status != fiber.StatusOK { return }
	user , nested := reply[ "user" ].( map[ string ]any )
	if nested == false { user = reply }
	id , _ := user[ "id" ].( float64 )
	if id == 0 { id , _ = user[ "user_id" ].( float64 ) }
	name , _ = user[ "display_name" ].( string )
	user_id = uint64( id )
	return
}

// credentialIn is the session credential a browser's cookie holds.
func credentialIn( t *testing.T , client *browser ) ( credential string ) {
	t.Helper()
	_ , raw , _ := strings.Cut( client.cookie , "=" )
	credential , err := client.fixture.handlers.Guard.DecryptCookie( raw )
	if err != nil { t.Fatal( err ) }
	return
}

func storedSession( t *testing.T , store *db.Store , id string ) ( row *models.Session ) {
	t.Helper()
	row = &models.Session{}
	if store.Get( db.BucketSessions , []byte( id ) , row ) != nil { row = nil }
	return
}

func movedID( t *testing.T , status int , reply map[ string ]any ) ( user_id uint64 ) {
	t.Helper()
	if status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	user_id = uint64( reply[ "user_id" ].( float64 ) )
	return
}

func TestAMovedAccountStaysSignedIn( t *testing.T ) {
	fixture := newAuthFixture( t )
	setup := newMoveSetup( t , fixture )
	phone := fixture.signIn( t , fixture.alice.ID )
	csrf := phone.csrf( t )
	old_cookie , old_credential := phone.cookie , credentialIn( t , phone )
	// A longer sign-in, as the live ones are, so following shortens the forward.
	session_id := strings.Split( old_credential , "." )[ 1 ]
	long := time.Now().UTC().Add( 60 * 24 * time.Hour )
	err := fixture.store.UpdateValue( db.BucketSessions , []byte( session_id ) , func() any { return &models.Session{} } , func( item any ) error {
		item.( *models.Session ).ExpiresAt = long
		return nil
	} )
	if err != nil { t.Fatal( err ) }

	status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
	moved_id := movedID( t , status , reply )

	forward := storedSession( t , fixture.store , session_id )
	if forward == nil || forward.MovedTo != setup.to.IID || forward.UserID != 0 || forward.CSRFToken != "" { t.Fatalf( "forward %+v" , forward ) }
	if session , user := models.LoadSession( fixture.store , old_credential ); session != nil || user != nil { t.Fatal( "a forward signed somebody in at the source" ) }
	if carried := storedSession( t , setup.store , session_id ); carried == nil || carried.UserID != moved_id || carried.ExpiresAt.Equal( long ) == false { t.Fatalf( "carried %+v" , carried ) }

	// A page open during the move: its first request is a change, with the
	// token it already had, and several go out at once with the old cookie.
	if status , reply = phone.post( t , "/api/account/rename" , fiber.Map{ "display_name": "Alice B" , "csrf_token": csrf } ); status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	group := sync.WaitGroup{}
	for range 6 {
		group.Add( 1 )
		go func() {
			defer group.Done()
			tab := &browser{ fixture: fixture , cookie: old_cookie }
			if id , _ := whoIs( t , tab ); id != moved_id { t.Errorf( "a request sent alongside was %d" , id ) }
		}()
	}
	group.Wait()

	// It has the target's cookie now, and needs the forward no more.
	if scope , _ , _ := strings.Cut( credentialIn( t , phone ) , "." ); scope != setup.to.IID { t.Fatalf( "the cookie still names %s" , scope ) }
	forward = storedSession( t , fixture.store , session_id )
	if forward == nil || forward.ExpiresAt.After( time.Now().Add( 25 * time.Hour ) ) { t.Fatalf( "a followed forward was not shortened: %+v" , forward ) }
	if err = fixture.store.Delete( db.BucketSessions , []byte( session_id ) ); err != nil { t.Fatal( err ) }
	if id , name := whoIs( t , phone ); id != moved_id || name != "Alice B" { t.Fatalf( "%d %q" , id , name ) }
	// Without it, the old cookie is nobody.
	if ( &browser{ fixture: fixture , cookie: old_cookie } ).signedIn( t ) { t.Fatal( "the old cookie works without its forward" ) }
}

func TestAForwardIsCleanedUpAndNeverOutlivesTheSession( t *testing.T ) {
	fixture := newAuthFixture( t )
	setup := newMoveSetup( t , fixture )
	phone := fixture.signIn( t , fixture.alice.ID )
	session_id := strings.Split( credentialIn( t , phone ) , "." )[ 1 ]
	status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
	movedID( t , status , reply )
	// The wrong secret follows nothing.
	if moved := models.FollowMovedSession( fixture.store , setup.from + "." + session_id + ".wrong" ); moved != "" { t.Fatal( "a wrong secret was followed" ) }
	fixture.store.UpdateValue( db.BucketSessions , []byte( session_id ) , func() any { return &models.Session{} } , func( item any ) error {
		item.( *models.Session ).ExpiresAt = time.Now().UTC().Add( -time.Minute )
		return nil
	} )
	if phone.signedIn( t ) { t.Fatal( "an expired forward was followed" ) }
	if _ , err := models.PurgeExpiredSessions( fixture.store ); err != nil { t.Fatal( err ) }
	if storedSession( t , fixture.store , session_id ) != nil { t.Fatal( "the purge left an expired forward" ) }
}

// What ends a sign-in after the move ends it for the old cookie too.
func TestSigningOutAfterAMoveEndsTheOldCookieToo( t *testing.T ) {
	fixture := newAuthFixture( t )
	setup := newMoveSetup( t , fixture )
	phone , laptop := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , fixture.alice.ID )
	old_phone , old_laptop := phone.cookie , laptop.cookie
	status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
	moved_id := movedID( t , status , reply )
	if status , reply = send( t , phone , "/api/logout" , fiber.Map{} ); status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if ( &browser{ fixture: fixture , cookie: old_phone } ).signedIn( t ) { t.Fatal( "the old cookie outlived signing out" ) }
	if err := models.SetUserDisabled( setup.store , moved_id , true ); err != nil { t.Fatal( err ) }
	if ( &browser{ fixture: fixture , cookie: old_laptop } ).signedIn( t ) { t.Fatal( "the old cookie opens a disabled account" ) }
}

func TestSignInsAMoveDoesNotCarry( t *testing.T ) {
	t.Run( "merged into another account" , func( t *testing.T ) {
		fixture := newAuthFixture( t )
		setup := newMoveSetup( t , fixture )
		phone := fixture.signIn( t , fixture.alice.ID )
		into , _ := models.CreateUser( setup.store , "Ali" , models.RoleUser )
		status , reply := setup.move( t , fixture.alice.ID , fiber.Map{ "into_user_id": into.ID } )
		movedID( t , status , reply )
		if phone.signedIn( t ) { t.Fatal( "signed in to an account it never signed in to" ) }
	} )
	t.Run( "kept at the source, or a dry run" , func( t *testing.T ) {
		fixture := newAuthFixture( t )
		setup := newMoveSetup( t , fixture )
		phone := fixture.signIn( t , fixture.alice.ID )
		for _ , body := range []fiber.Map{ { "dry_run": true } , { "keep_source": true } } {
			if status , reply := setup.move( t , fixture.alice.ID , body ); status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
			if id , _ := whoIs( t , phone ); id != fixture.alice.ID { t.Fatalf( "the source's browser is %d" , id ) }
			if scope , _ , _ := strings.Cut( credentialIn( t , phone ) , "." ); scope != setup.from { t.Fatal( "the browser left the source" ) }
		}
	} )
	t.Run( "opened by a person's key" , func( t *testing.T ) {
		fixture := newAuthFixture( t )
		setup := newMoveSetup( t , fixture )
		_ , key , err := models.IssueAPIKey( fixture.store , fixture.owner.ID , "Script" , models.RoleAdmin , 0 )
		if err != nil { t.Fatal( err ) }
		phone := fixture.signIn( t , fixture.alice.ID )
		bornOf( t , fixture , phone , key.ID )
		status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
		movedID( t , status , reply )
		if phone.signedIn( t ) { t.Fatal( "a key's sign-in was carried where the key cannot end it" ) }
	} )
}

// bornOf marks a browser's session as opened by a key's login link.
func bornOf( t *testing.T , fixture *authFixture , client *browser , key_id string ) {
	t.Helper()
	id := strings.Split( credentialIn( t , client ) , "." )[ 1 ]
	err := fixture.store.UpdateValue( db.BucketSessions , []byte( id ) , func() any { return &models.Session{} } , func( item any ) error {
		item.( *models.Session ).MintedByKey = key_id
		return nil
	} )
	if err != nil { t.Fatal( err ) }
}

// A sign-in through ProjectPortal's link moves to ProjectPortal's key in the
// target, and still ends with it.
func TestAPortalSignInFollowsToTheTargetsPortalKey( t *testing.T ) {
	fixture := newAuthFixture( t )
	setup := newMoveSetup( t , fixture )
	source_seat , _ := models.OwnerID( fixture.store )
	target_seat , _ := models.OwnerID( setup.store )
	source_key , target_key := portalKey( t , fixture.store , source_seat ) , portalKey( t , setup.store , target_seat )
	phone := fixture.signIn( t , fixture.alice.ID )
	bornOf( t , fixture , phone , source_key )
	status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
	moved_id := movedID( t , status , reply )
	if id , _ := whoIs( t , phone ); id != moved_id { t.Fatalf( "signed in to %d" , id ) }
	err := setup.store.Write( func( tx *db.Tx ) ( tx_err error ) {
		_ , tx_err = models.VoidLinksMintedByKeyTx( tx , target_key )
		return
	} )
	if err != nil { t.Fatal( err ) }
	if phone.signedIn( t ) { t.Fatal( "the sign-in outlived the target's portal key" ) }
}

func portalKey( t *testing.T , store *db.Store , seat uint64 ) ( key_id string ) {
	t.Helper()
	credential , _ , _ , err := models.ConnectPortal( store , seat , models.DefaultPortalName , time.Hour )
	if err != nil { t.Fatal( err ) }
	key , _ := models.LoadAPIKey( store , credential )
	if key == nil { t.Fatal( "no portal key" ) }
	key_id = key.ID
	return
}

// Moved again before the browser came back, and then home: it is followed all
// the way, and never round in circles.
func TestABrowserFollowsSeveralMoves( t *testing.T ) {
	fixture := newAuthFixture( t )
	owner , _ := controlOwner( t , fixture )
	second , _ , _ := secondInstance( t , fixture )
	third , err := fixture.handlers.Instances.Create( "Third" )
	if err != nil { t.Fatal( err ) }
	home := fixture.store.Scope()
	// away is never opened until every move is done; each step also checks a
	// browser that comes back after every one.
	away := fixture.signIn( t , fixture.alice.ID )
	old_cookie := away.cookie
	user_id , from := fixture.alice.ID , home
	for _ , to := range []string{ second.IID , third.IID } {
		status , reply := send( t , owner , movePath( from , user_id ) , fiber.Map{ "to_iid": to } )
		user_id , from = movedID( t , status , reply ) , to
	}
	if id , _ := whoIs( t , away ); id != user_id { t.Fatalf( "after two moves: %d, want %d" , id , user_id ) }
	for _ , to := range []string{ home , second.IID } {
		status , reply := send( t , owner , movePath( from , user_id ) , fiber.Map{ "to_iid": to } )
		user_id , from = movedID( t , status , reply ) , to
		tab := &browser{ fixture: fixture , cookie: old_cookie }
		if id , _ := whoIs( t , tab ); id != user_id { t.Fatalf( "after moving to %s: %d, want %d" , to , id , user_id ) }
	}
}

// A two-part credential from before instances is followed as well.
func TestATwoPartCredentialIsFollowed( t *testing.T ) {
	fixture := newAuthFixture( t )
	setup := newMoveSetup( t , fixture )
	phone := fixture.signIn( t , fixture.alice.ID )
	two_part := strings.TrimPrefix( credentialIn( t , phone ) , setup.from + "." )
	if fixture.store.AcceptsLegacy() == false { t.Skip( "this fixture's instance takes no two-part credentials" ) }
	sealed , err := encryption.ChaChaEncryptString( encryption.SubKey( fixture.cfg.SecretKey , encryption.PurposeCookie ) , two_part )
	if err != nil { t.Fatal( err ) }
	phone.cookie = fixture.cfg.SessionCookieName() + "=" + sealed
	status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
	moved_id := movedID( t , status , reply )
	if id , _ := whoIs( t , phone ); id != moved_id { t.Fatalf( "signed in to %d" , id ) }
}

// A live stream opened before the move ends, so the page connects again in
// the new instance; an archived target signs nobody in.
func TestAStreamEndsAndAnArchivedTargetIsNobody( t *testing.T ) {
	fixture := newAuthFixture( t )
	setup := newMoveSetup( t , fixture )
	phone := fixture.signIn( t , fixture.alice.ID )
	old_cookie := phone.cookie
	_ , raw , _ := strings.Cut( old_cookie , "=" )
	if fixture.handlers.Guard.StillSignedIn( raw ) == false { t.Fatal( "not signed in to begin with" ) }
	status , reply := setup.move( t , fixture.alice.ID , fiber.Map{} )
	movedID( t , status , reply )
	if fixture.handlers.Guard.StillSignedIn( raw ) { t.Fatal( "a stream on the old instance goes on" ) }
	if phone.signedIn( t ) == false { t.Fatal( "signed out" ) }
	_ , raw , _ = strings.Cut( phone.cookie , "=" )
	if fixture.handlers.Guard.StillSignedIn( raw ) == false { t.Fatal( "the new cookie holds no stream" ) }
	if err := fixture.handlers.Instances.Archive( setup.to.IID ); err != nil { t.Fatal( err ) }
	if ( &browser{ fixture: fixture , cookie: old_cookie } ).signedIn( t ) { t.Fatal( "signed in to an archived instance" ) }
	if got , _ := fixture.handlers.Instances.Get( setup.to.IID ); got.Status != instances.StatusArchived { t.Fatalf( "%+v" , got ) }
}
