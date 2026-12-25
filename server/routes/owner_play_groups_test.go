package routes

import (
	http "net/http"
	strings "strings"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "rook/server/models"
	tables "rook/server/tables"
)

// The owner links two instances; their players meet, and only at the cards.
func TestTheOwnerLetsTwoInstancesPlayTogether( t *testing.T ) {
	fixture := newAuthFixture( t )
	fixture.cfg.MaxTables = 10
	claire , _ := controlOwner( t , fixture )
	other , other_store , canary := secondInstance( t , fixture )
	alice := fixture.signIn( t , fixture.alice.ID )
	path := "/api/owner/instances/" + fixture.store.Scope() + "/plays-with"

	if status , _ := send( t , fixture.signIn( t , fixture.owner.ID ) , path , fiber.Map{ "iids": []string{ other.IID } } ); status != fiber.StatusNotFound { t.Fatalf( "from inside an instance: %d" , status ) }

	their_hub , err := fixture.handlers.Hubs.For( other.IID )
	if err != nil { t.Fatal( err ) }
	users , _ := models.ListUsers( other_store )
	stranger := users[ len( users )-1 ]
	id , err := their_hub.Create( stranger , "Their table" , createTableOptions{}.game() )
	if err != nil { t.Fatal( err ) }
	their_view , _ := their_hub.View( id , tables.Viewer{ User: stranger } , tables.ViewOptions{} )
	sit := "/api/tables/" + id + "/sit"
	if status , reply := send( t , alice , sit , fiber.Map{ "seat": 1 } ); status == fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ := send( t , alice , "/api/table-join/" + their_view.JoinCode , fiber.Map{} ); status == fiber.StatusOK { t.Fatal( "joined a stranger's table by link" ) }

	status , reply := send( t , claire , path , fiber.Map{ "iids": []string{ other.IID } } )
	if status != fiber.StatusOK || len( reply[ "plays_with" ].( []any ) ) != 1 { t.Fatalf( "%d %v" , status , reply ) }
	status , reply = send( t , alice , sit , fiber.Map{ "seat": 1 } )
	if status != fiber.StatusOK || reply[ "you" ] != float64( 1 ) { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply = send( t , alice , "/api/table-join/" + their_view.JoinCode , fiber.Map{} ); status != fiber.StatusOK || reply[ "table_id" ] != id { t.Fatalf( "%d %v" , status , reply ) }
	if _ , team := alice.do( t , http.MethodGet , "/api/team" , nil ); strings.Contains( mustJSON( t , team ) , canary ) == false { t.Fatal( "cannot be given a seat" ) }

	// An admin still runs only their own instance, and nothing names the other.
	seat := fixture.signIn( t , fixture.owner.ID )
	if _ , listed := seat.do( t , http.MethodGet , "/api/admin/users" , nil ); strings.Contains( mustJSON( t , listed ) , canary ) { t.Fatal( "accounts are shared" ) }
	_ , table := alice.do( t , http.MethodGet , "/api/tables/" + id , nil )
	if strings.Contains( mustJSON( t , table ) , `"Other"` ) { t.Fatalf( "%v" , table ) }

	if status , reply = send( t , claire , path , fiber.Map{ "iids": []string{} } ); status != fiber.StatusOK { t.Fatalf( "%d %v" , status , reply ) }
	if their_hub.IsSeated( id , their_hub.Person( stranger.ID ).ID ) == false { t.Fatal( "the host lost their own seat" ) }
	if status , _ = alice.do( t , http.MethodGet , "/api/tables/" + id , nil ); status == fiber.StatusOK { t.Fatal( "still at the table" ) }
	if status , _ = send( t , claire , path , fiber.Map{ "iids": []string{ "AAAAAAAAAAAA" } } ); status != fiber.StatusNotFound { t.Fatalf( "an unknown instance: %d" , status ) }
}
