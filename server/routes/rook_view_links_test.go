package routes

import (
	http "net/http"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	models "rook/server/models"
)

// A view link in Rook only looks: the lobby, a table as the account sees it
// and the game history read fine; bidding, playing, sitting, joining,
// chatting, making tables and adding bots are all refused, and the table's
// view carries no right to act and none of its share links.
func TestAViewLinkOnlyLooksAtTheCardRoom( t *testing.T ) {
	fixture := newAuthFixture( t )
	fixture.cfg.MaxTables = 10
	bob , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	host := fixture.signIn( t , bob.ID )
	status , made := send( t , host , "/api/tables" , fiber.Map{ "name": "Friday" } )
	if status != fiber.StatusOK && status != fiber.StatusCreated { t.Fatalf( "create: %d %v" , status , made ) }
	table_id , _ := made[ "id" ].( string )
	join_code , _ := made[ "join_code" ].( string )
	watch_code , _ := made[ "watch_code" ].( string )
	if table_id == "" || join_code == "" || watch_code == "" { t.Fatalf( "%v" , made ) }

	status , link := send( t , host , "/api/account/view-links" , fiber.Map{ "label": "coach" } )
	if status != fiber.StatusOK { t.Fatalf( "%d %v" , status , link ) }
	viewer , status := fixture.openView( t , link[ "view_path" ].( string ) )
	if status != fiber.StatusOK { t.Fatalf( "open view: %d" , status ) }

	// Reads.
	for _ , path := range []string{ "/api/me" , "/api/tables" , "/api/tables/" + table_id , "/api/games" , "/api/global" , "/api/account/backgrounds" } {
		if status , reply := viewer.do( t , http.MethodGet , path , nil ); status != fiber.StatusOK { t.Errorf( "read %s: %d %v" , path , status , reply ) }
	}
	_ , view := viewer.do( t , http.MethodGet , "/api/tables/" + table_id , nil )
	if view[ "read_only" ] != true || view[ "can_manage" ] == true || view[ "join_code" ] != nil && view[ "join_code" ] != "" || view[ "watch_code" ] != nil && view[ "watch_code" ] != "" {
		t.Fatalf( "a view's table should carry no rights and no links: %v" , view )
	}
	_ , me := viewer.do( t , http.MethodGet , "/api/me" , nil )
	if me[ "role" ] != models.RoleViewer || me[ "game_admin" ] == true { t.Fatalf( "%v" , me ) }
	// The sign-up links this account made are how people get in: hidden.
	if status , reply := viewer.do( t , http.MethodGet , "/api/signup-links" , nil ); status != fiber.StatusForbidden || reply[ "code" ] != apidoc.CodeViewOnly {
		t.Errorf( "signup links: %d %v" , status , reply )
	}

	// Writes, each refused before it reaches the card room.
	writes := map[ string ]fiber.Map{
		"/api/tables":                                  { "name": "Mine" },
		"/api/tables/" + table_id + "/bid":             { "amount": 100 },
		"/api/tables/" + table_id + "/play":            { "card": "R" },
		"/api/tables/" + table_id + "/sit":             { "seat": 1 },
		"/api/tables/" + table_id + "/bot":             { "seat": 1 },
		"/api/tables/" + table_id + "/chat":            { "text": "hi" },
		"/api/tables/" + table_id + "/start":           {},
		"/api/tables/" + table_id + "/leave":           {},
		"/api/tables/" + table_id + "/auto-play":       { "on": true },
		"/api/table-join/" + join_code:                 {},
		"/api/table-join/" + join_code + "/signup":     { "display_name": "Sneaky" },
		"/api/watch/" + watch_code + "/chat":           { "text": "hello" , "name": "Watcher" },
		"/api/global/chat":                             { "text": "hi all" },
		"/api/dm/" + idText( fixture.alice.ID ):        { "text": "psst" },
		"/api/invite":                                  { "user_id": fixture.alice.ID , "table_id": table_id },
		"/api/activity":                                {},
		"/api/account/avatar":                          { "icon": "anchor" },
		"/api/signup-links":                            { "label": "more" },
	}
	for path , body := range writes {
		status , reply := send( t , viewer , path , body )
		if status != fiber.StatusForbidden || reply[ "code" ] != apidoc.CodeViewOnly { t.Errorf( "write %s: %d %v" , path , status , reply ) }
	}
}
