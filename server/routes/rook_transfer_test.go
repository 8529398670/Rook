package routes

import (
	json "encoding/json"
	fmt "fmt"
	os "os"
	filepath "path/filepath"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	db "rook/server/db"
	encryption "rook/server/encryption"
	models "rook/server/models"
)

// Rook's own parts in a move to another instance: pictures arrive with their
// bytes (sealed again under the other instance's key) and the imported theme
// names the new picture; preferences arrive as a copy applies them; the
// moved delete removes the pictures and their files at the source, and a
// shared picture, the instance's, stays.
func TestRooksPicturesAndPreferencesMove( t *testing.T ) {
	fixture := newAuthFixture( t )
	_ , other_store , _ := secondInstance( t , fixture )
	store := fixture.store
	backgrounds := models.NewBackgrounds( store , store.StorageDir() , store.Root() )
	picture , err := backgrounds.Add( fixture.alice.ID , false , testPicture( t ) )
	if err != nil { t.Fatal( err ) }
	shared , err := backgrounds.Add( fixture.owner.ID , true , testPicture( t ) )
	if err != nil { t.Fatal( err ) }
	err = store.UpdateValue( db.BucketUsers , encryption.Uint64ToBytes( fixture.alice.ID ) , func() any { return &models.User{} } , func( item any ) error {
		user := item.( *models.User )
		user.Themes = []models.Theme{
			{ ID: "felt" , Name: "Felt" , Mode: "dark" , Accent: "#336699" , Second: "#993366" , Table: &models.ThemeTable{ Look: models.TableLookImage , Image: picture.ID } },
			{ ID: "club" , Name: "Club" , Mode: "dark" , Accent: "#336699" , Second: "#993366" , Table: &models.ThemeTable{ Look: models.TableLookImage , Image: shared.ID } },
		}
		user.ThemeID = "felt"
		user.BotLevel , user.Icon , user.Color = "easy" , "🦉" , "teal"
		return nil
	} )
	if err != nil { t.Fatal( err ) }
	other_owner_id , err := models.OwnerID( other_store )
	if err != nil { t.Fatal( err ) }
	arrival , _ := models.CreateUser( other_store , "Alice" , models.RoleUser )

	owner := fixture.signIn( t , fixture.owner.ID )
	status , bundle , reply := exportBundle( t , fixture.app , owner , "" , fixture.alice.ID )
	if status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	names , _ := unpackBundle( t , bundle )
	if len( names ) != 4 || names[ 1 ] != "parts/themes.jsonl" || names[ 2 ] != "parts/pictures.jsonl" || names[ 3 ] != "parts/preferences.jsonl" { t.Fatalf( "entries %v" , names ) }

	// A dry run writes nothing.
	other_seat := signInTo( t , fixture , other_store , other_owner_id )
	status , reply = importBundle( t , fixture.app , other_seat , "" , arrival.ID , "dry_run=true" , bundle )
	if status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if got := part( t , reply , "pictures" ); got[ "imported" ] != float64( 1 ) { t.Fatalf( "%v" , reply ) }
	if len( picturesFor( t , other_store , arrival.ID ) ) != 0 { t.Fatal( "a dry run kept a picture" ) }
	if entries , _ := os.ReadDir( filepath.Join( other_store.StorageDir() , "backgrounds" ) ); len( entries ) != 0 { t.Fatalf( "a dry run wrote %d files" , len( entries ) ) }

	status , reply = importBundle( t , fixture.app , other_seat , "" , arrival.ID , "" , bundle )
	if status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if got := part( t , reply , "pictures" ); got[ "imported" ] != float64( 1 ) || got[ "skipped" ] != float64( 0 ) { t.Fatalf( "%v" , reply ) }
	if got := part( t , reply , "preferences" ); got[ "imported" ].( float64 ) < 3 { t.Fatalf( "%v" , reply ) }
	moved := picturesFor( t , other_store , arrival.ID )
	if len( moved ) != 1 || moved[ 0 ].ID == picture.ID { t.Fatalf( "%v" , moved ) }
	there := models.NewBackgrounds( other_store , other_store.StorageDir() , other_store.Root() )
	if raw , read_err := there.Bytes( moved[ 0 ] ); read_err != nil || len( raw ) == 0 { t.Fatalf( "moved bytes: %v" , read_err ) }
	stored , _ := models.GetUser( other_store , arrival.ID )
	if len( stored.Themes ) != 2 || stored.Themes[ 0 ].Table == nil || stored.Themes[ 0 ].Table.Image != moved[ 0 ].ID { t.Fatalf( "themes %+v" , stored.Themes ) }
	if stored.Themes[ 1 ].Table != nil { t.Fatalf( "a theme naming a shared picture of the source should fall back: %+v" , stored.Themes[ 1 ] ) }
	if stored.BotLevel != "easy" || stored.Icon != "🦉" || stored.Color != "teal" { t.Fatalf( "preferences %q %q %q" , stored.BotLevel , stored.Icon , stored.Color ) }
	// Nothing changed at the source.
	if len( picturesFor( t , store , fixture.alice.ID ) ) != 1 { t.Fatal( "the source lost its picture" ) }

	// The moved delete removes the pictures and their files here, and leaves
	// the shared one.
	path := filepath.Join( store.StorageDir() , "backgrounds" , picture.ID )
	if _ , stat_err := os.Stat( path ); stat_err != nil { t.Fatal( stat_err ) }
	if status , reply = send( t , owner , "/api/admin/users/" + idText( fixture.alice.ID ) + "/delete" , fiber.Map{ "moved": true } ); status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if len( picturesFor( t , store , fixture.alice.ID ) ) != 0 { t.Fatal( "a moved delete left a picture" ) }
	if _ , stat_err := os.Stat( path ); stat_err == nil { t.Fatal( "a moved delete left the picture's file" ) }
	if _ , get_err := backgrounds.Get( shared.ID ); get_err != nil { t.Fatalf( "the shared picture went: %v" , get_err ) }
}

// Bytes that are not a picture, or a preference that is not one, make the
// whole bundle bad; nothing is kept.
func TestRooksBadPicturesAndPreferencesRefuseTheBundle( t *testing.T ) {
	fixture := newAuthFixture( t )
	_ , other_store , _ := secondInstance( t , fixture )
	other_owner_id , err := models.OwnerID( other_store )
	if err != nil { t.Fatal( err ) }
	arrival , _ := models.CreateUser( other_store , "Alice" , models.RoleUser )
	other_seat := signInTo( t , fixture , other_store , other_owner_id )
	manifest := `{"format":1,"app":"{{app}}","account":{"display_name":"Alice","role":"user"},"parts":[{"name":"%s","records":1}],"not_transferred":[]}`
	cases := map[ string ]string{
		"pictures":    `{"id":"a","data":"bm90IGEgcGljdHVyZQ=="}`,
		"preferences": `{"bot_level":"nonsense"}`,
	}
	for name , line := range cases {
		text := fmt.Sprintf( manifest , name )
		bundle := packBundle( t , []bundleEntry{ { Path: "manifest.json" , Text: &text } , { Path: "parts/" + name + ".jsonl" , JSONL: []json.RawMessage{ json.RawMessage( line ) } } } )
		status , reply := importBundle( t , fixture.app , other_seat , "" , arrival.ID , "" , bundle )
		if status != fiber.StatusBadRequest || reply[ "code" ] != "bad_bundle" { t.Fatalf( "%s: %d %v" , name , status , reply ) }
	}
	if len( picturesFor( t , other_store , arrival.ID ) ) != 0 { t.Fatal( "a refused bundle kept a picture" ) }
}
