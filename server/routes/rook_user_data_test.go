package routes

import (
	bytes "bytes"
	image "image"
	png "image/png"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	db "rook/server/db"
	encryption "rook/server/encryption"
	models "rook/server/models"
)

// testPicture is a small PNG, which Backgrounds.Add turns into a JPEG.
func testPicture( t *testing.T ) ( raw []byte ) {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode( &out , image.NewRGBA( image.Rect( 0 , 0 , 8 , 6 ) ) ); err != nil { t.Fatal( err ) }
	raw = out.Bytes()
	return
}

func picturesFor( t *testing.T , store *db.Store , user_id uint64 ) ( result []models.Background ) {
	t.Helper()
	backgrounds := models.NewBackgrounds( store , store.StorageDir() , store.Root() )
	all , err := backgrounds.Usable( user_id )
	if err != nil { t.Fatal( err ) }
	for _ , each := range all {
		if each.Shared == false { result = append( result , each ) }
	}
	return
}

// Rook's own parts: a player's table pictures are copied with their bytes
// and the copied themes point at the copies; play preferences fill only what
// the target never changed; everything shared at a table is not copied.
func TestCopyingCarriesRooksOwnParts( t *testing.T ) {
	fixture := newAuthFixture( t )
	store := fixture.store
	backgrounds := models.NewBackgrounds( store , store.StorageDir() , store.Root() )
	picture , err := backgrounds.Add( fixture.alice.ID , false , testPicture( t ) )
	if err != nil { t.Fatal( err ) }
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( fixture.alice.ID ) , func() any { return &models.User{} } , func( item any ) error {
		user := item.( *models.User )
		user.Themes = []models.Theme{ { ID: "felt" , Name: "Felt" , Mode: "dark" , Accent: "#336699" , Second: "#993366" ,
			Table: &models.ThemeTable{ Look: models.TableLookImage , Image: picture.ID } } }
		user.ThemeID = "felt"
		user.BotLevel = "easy"
		user.Icon = "anchor"
		return nil
	} )
	if err != nil { t.Fatal( err ) }
	bob , _ := models.CreateUser( store , "Bob" , models.RoleUser )
	owner := fixture.signIn( t , fixture.owner.ID )

	status , reply := send( t , owner , copyPath( bob.ID ) , fiber.Map{ "from_user_id": fixture.alice.ID } )
	if status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if got := part( t , reply , "pictures" ); got[ "copied" ] != float64( 1 ) { t.Fatalf( "%v" , got ) }
	if got := part( t , reply , "preferences" ); got[ "copied" ].( float64 ) < 2 { t.Fatalf( "%v" , got ) }
	not_copied := map[ string ]bool{}
	for _ , each := range reply[ "not_copied" ].( []any ) { not_copied[ each.( map[ string ]any )[ "name" ].( string ) ] = true }
	for _ , name := range []string{ "tables" , "games" , "direct_messages" , "lobby_chat" } {
		if not_copied[ name ] == false { t.Fatalf( "%s should be listed as not copied: %v" , name , reply[ "not_copied" ] ) }
	}

	copies := picturesFor( t , store , bob.ID )
	if len( copies ) != 1 || copies[ 0 ].ID == picture.ID { t.Fatalf( "%v" , copies ) }
	if raw , read_err := backgrounds.Bytes( copies[ 0 ] ); read_err != nil || len( raw ) == 0 { t.Fatalf( "copied bytes: %v" , read_err ) }
	stored , _ := models.GetUser( store , bob.ID )
	if len( stored.Themes ) != 1 || stored.Themes[ 0 ].Table == nil || stored.Themes[ 0 ].Table.Image != copies[ 0 ].ID {
		t.Fatalf( "the copied theme should name the copied picture: %+v" , stored.Themes )
	}
	if stored.BotLevel != "easy" || stored.Icon != "anchor" { t.Fatalf( "preferences: %q %q" , stored.BotLevel , stored.Icon ) }
	// Alice keeps hers.
	if len( picturesFor( t , store , fixture.alice.ID ) ) != 1 { t.Fatal( "the source lost its picture" ) }

	// A preference Bob changed himself is his: a second copy skips it.
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( bob.ID ) , func() any { return &models.User{} } , func( item any ) error {
		item.( *models.User ).HintLevel = "hard"
		return nil
	} )
	if err != nil { t.Fatal( err ) }
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( fixture.alice.ID ) , func() any { return &models.User{} } , func( item any ) error {
		item.( *models.User ).HintLevel = "easy"
		return nil
	} )
	if err != nil { t.Fatal( err ) }
	send( t , owner , copyPath( bob.ID ) , fiber.Map{ "from_user_id": fixture.alice.ID } )
	if stored , _ = models.GetUser( store , bob.ID ); stored.HintLevel != "hard" { t.Fatalf( "a changed preference was overwritten: %q" , stored.HintLevel ) }
}

// A mirror keeps a player's pictures in step: new ones are copied, deleted
// ones go; preferences are settings and stay out.
func TestAMirrorKeepsPicturesInStep( t *testing.T ) {
	fixture := newAuthFixture( t )
	store := fixture.store
	backgrounds := models.NewBackgrounds( store , store.StorageDir() , store.Root() )
	bob , _ := models.CreateUser( store , "Bob" , models.RoleUser )
	owner := fixture.signIn( t , fixture.owner.ID )
	first , err := backgrounds.Add( fixture.alice.ID , false , testPicture( t ) )
	if err != nil { t.Fatal( err ) }

	mirror := makeMirror( t , owner , fiber.Map{ "from_user_id": fixture.alice.ID , "to_user_id": bob.ID } )
	if got := mirrorPart( t , mirror , "pictures" ); got[ "copied" ] != float64( 1 ) { t.Fatalf( "%v" , mirror ) }
	not_mirrored := map[ string ]bool{}
	for _ , each := range mirror[ "not_mirrored" ].( []any ) { not_mirrored[ each.( map[ string ]any )[ "name" ].( string ) ] = true }
	if not_mirrored[ "preferences" ] == false || not_mirrored[ "pictures" ] { t.Fatalf( "not mirrored: %v" , not_mirrored ) }

	if got := syncPictures( t , owner , mirror ); got[ "copied" ] != float64( 0 ) { t.Fatalf( "nothing new: %v" , got ) }
	if _ , err = backgrounds.Add( fixture.alice.ID , false , testPicture( t ) ); err != nil { t.Fatal( err ) }
	if got := syncPictures( t , owner , mirror ); got[ "copied" ] != float64( 1 ) { t.Fatalf( "%v" , got ) }
	if got := picturesFor( t , store , bob.ID ); len( got ) != 2 { t.Fatalf( "%v" , got ) }

	if err = backgrounds.Delete( first , fixture.alice.ID ); err != nil { t.Fatal( err ) }
	if got := syncPictures( t , owner , mirror ); got[ "deleted" ] != float64( 1 ) { t.Fatalf( "%v" , got ) }
	if got := picturesFor( t , store , bob.ID ); len( got ) != 1 { t.Fatalf( "%v" , got ) }
}

// syncPictures syncs a mirror now and answers what the pictures part did.
func syncPictures( t *testing.T , client *browser , mirror map[ string ]any ) ( report map[ string ]any ) {
	t.Helper()
	status , reply := send( t , client , "/api/admin/mirrors/" + idText( uint64( mirror[ "id" ].( float64 ) ) ) + "/sync" , fiber.Map{} )
	if status != fiber.StatusOK { t.Fatalf( "sync: %d %v" , status , reply ) }
	report = mirrorPart( t , reply[ "mirror" ].( map[ string ]any ) , "pictures" )
	return
}
