package routes

import (
	json "encoding/json"
	strconv "strconv"
	strings "strings"
	testing "testing"
	time "time"

	models "rook/server/models"
)

// toolText calls a tool and answers its reply's text, and whether it failed.
func ( fixture *mcpFixture ) toolText( t *testing.T , key string , name string , args string ) ( failed bool , text string ) {
	t.Helper()
	_ , reply := fixture.post( t , key , callTool( name , args ) )
	if reply[ "error" ] != nil { t.Fatalf( "%s(%s): %v" , name , args , reply[ "error" ] ) }
	failed , text = toolFailed( t , reply )
	return
}

// A whole opening through /mcp: a table, three computer players, the deal,
// and the caller's own hand.
func TestAnAgentPlaysThroughMCP( t *testing.T ) {
	fixture := newMCPFixture( t )
	fixture.cfg.MaxTables = 10
	member_key , _ , err := models.IssueAPIKey( fixture.store , fixture.member.ID , "agent" , models.RoleUser , time.Hour )
	if err != nil { t.Fatal( err ) }

	var view struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		You    int    `json:"you"`
		Game   *struct {
			Hand []string `json:"hand"`
		} `json:"game"`
	}
	failed , text := fixture.toolText( t , member_key , "create_table" , `{"name":"Agent & co","options":{"play_to":0}}` )
	if failed || json.Unmarshal( []byte( text ) , &view ) != nil || view.ID == "" { t.Fatalf( "create_table: %s" , text ) }
	for _ , seat := range []string{ "1" , "2" , "3" } {
		if failed , text = fixture.toolText( t , member_key , "add_bot" , `{"table_id":"`+view.ID+`","seat":`+seat+`,"level":"easy"}` ); failed {
			t.Fatalf( "add_bot: %s" , text )
		}
	}
	if failed , text = fixture.toolText( t , member_key , "start_table" , `{"table_id":"`+view.ID+`"}` ); failed { t.Fatalf( "start_table: %s" , text ) }
	failed , text = fixture.toolText( t , member_key , "get_table" , `{"table_id":"`+view.ID+`"}` )
	if failed || json.Unmarshal( []byte( text ) , &view ) != nil { t.Fatalf( "get_table: %s" , text ) }
	if view.You != 0 || view.Game == nil || len( view.Game.Hand ) != 13 { t.Fatalf( "not dealt in: %s" , text ) }

	// A refusal arrives as the route's own code, not an internal error.
	failed , text = fixture.toolText( t , member_key , "get_table" , `{"table_id":"nosuchtable"}` )
	if failed == false || strings.Contains( text , "no_such_table" ) == false { t.Fatalf( "a missing table: %s" , text ) }
}

// The guards in a route's use= hold for its tool: the reason throughRoute
// goes back through the app rather than calling the handler.
func TestAToolKeepsItsRoutesOwnGuards( t *testing.T ) {
	fixture := newMCPFixture( t )
	fixture.cfg.MaxTables = 10
	member_key , _ , err := models.IssueAPIKey( fixture.store , fixture.member.ID , "agent" , models.RoleUser , time.Hour )
	if err != nil { t.Fatal( err ) }
	other , _ := models.CreateUser( fixture.store , "Other admin" , models.RoleAdmin )
	other_key , _ , err := models.IssueAPIKey( fixture.store , other.ID , "agent" , models.RoleAdmin , time.Hour )
	if err != nil { t.Fatal( err ) }

	_ , text := fixture.toolText( t , member_key , "create_table" , `{"name":"Guarded"}` )
	var view struct { ID string `json:"id"` }
	if json.Unmarshal( []byte( text ) , &view ) != nil || view.ID == "" { t.Fatalf( "create_table: %s" , text ) }
	// RequireRewind: a player without can_undo.
	models.SetUserCanUndo( fixture.store , fixture.member.ID , false )
	if failed , text := fixture.toolText( t , member_key , "undo_move" , `{"table_id":"`+view.ID+`"}` ); failed == false || strings.Contains( text , "forbidden" ) == false {
		t.Errorf( "undo without the power: %s" , text )
	}
	// RequireAccountAdmin: nobody acts on the owner's account but the owner.
	if failed , text := fixture.toolText( t , other_key , "admin_set_user_can_undo" , `{"user_id":"`+strconv.FormatUint( fixture.owner.ID , 10 )+`","can_undo":false}` ); failed == false {
		t.Errorf( "another admin changed the owner: %s" , text )
	}
	if failed , text := fixture.toolText( t , other_key , "admin_set_user_can_undo" , `{"user_id":"`+strconv.FormatUint( fixture.member.ID , 10 )+`","can_undo":true}` ); failed {
		t.Errorf( "an admin and a player: %s" , text )
	}
}

// An id that would name another path is refused before any request is made.
func TestAToolsIDCannotNameAnotherPath( t *testing.T ) {
	fixture := newMCPFixture( t )
	for _ , id := range []string{ `../admin/settings` , `..` , `x?all=1` , `a%2Fb` , `` , `a b` } {
		if failed , text := fixture.toolText( t , fixture.admin_key , "get_table" , `{"table_id":"`+id+`"}` ); failed == false || strings.Contains( text , "table_id" ) == false {
			t.Errorf( "%q: %s" , id , text )
		}
	}
}
