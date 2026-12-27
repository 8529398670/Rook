package routes

import (
	json "encoding/json"
	strconv "strconv"
	strings "strings"
	testing "testing"
	time "time"

	models "rook/server/models"
)

func ( fixture *mcpFixture ) turn( t *testing.T , key string , name string , args string ) ( turn Turn ) {
	t.Helper()
	failed , text := fixture.toolText( t , key , name , args )
	if failed || json.Unmarshal( []byte( text ) , &turn ) != nil { t.Fatalf( "%s(%s): %s" , name , args , text ) }
	return
}

// decision is a call's answer, or the first one after it that asks for
// something.
func ( fixture *mcpFixture ) decision( t *testing.T , key string , name string , args string ) ( turn Turn ) {
	t.Helper()
	teach := strconv.FormatBool( strings.Contains( args , `"teach":true` ) )
	for turn = fixture.turn( t , key , name , args ); turn.Todo == todoWait; {
		turn = fixture.turn( t , key , "wait_for_turn" , `{"table_id":"`+turn.TableID+`","teach":`+teach+`}` )
	}
	return
}

func playerKey( t *testing.T , fixture *mcpFixture ) ( key string ) {
	t.Helper()
	fixture.cfg.MaxTables = 10
	key , _ , err := models.IssueAPIKey( fixture.store , fixture.member.ID , "agent" , models.RoleUser , time.Hour )
	if err != nil { t.Fatal( err ) }
	return
}

// A whole game by voice: every move is made from the last answer alone, with
// the cards named as it named them, until the game is over.
func TestAGameIsPlayedFromWhatTheAgentHears( t *testing.T ) {
	fixture := newMCPFixture( t )
	key := playerKey( t , fixture )
	turn := fixture.decision( t , key , "create_table" , `{"name":"By voice","options":{"play_to":200},"bots":"easy","wait":20}` )
	for index , is := range turnPlaces {
		if player := turn.Players[ index ]; player.Seat != index || player.Team != index%2 || player.Is != is { t.Errorf( "seat %d: %+v" , index , player ) }
	}
	if turn.Rules.Points[ "Rook" ] != 20 || len( turn.Rules.TrumpOrder ) != 15 || len( turn.Rules.How ) < 8 { t.Errorf( "the rules: %+v" , turn.Rules ) }
	if how := strings.Join( turn.Rules.How , " " ); strings.Contains( how , "200" ) == false || strings.Contains( how , "  " ) || strings.ContainsAny( how , "{}" ) { t.Errorf( "badly worded: %q" , how ) }
	table := `{"table_id":"` + turn.TableID + `","wait":20`
	asked , said := map[ string ]int{} , ""
	for moves := 0; turn.Todo != todoOver; moves++ {
		if moves > 1500 { t.Fatalf( "the game never ended: %+v" , turn ) }
		asked[ turn.Todo ]++
		said += turn.Say + "\n"
		if strings.ContainsAny( turn.Say , "{}" ) || strings.Contains( turn.Say , "  " ) { t.Fatalf( "badly worded: %q" , turn.Say ) }
		switch turn.Todo {
		case todoBid:
			// Bids once a hand, then passes: both sides win some auctions.
			amount := 0
			if turn.Bid.Min <= 100 { amount = turn.Bid.Min }
			turn = fixture.turn( t , key , "bid" , table+`,"amount":`+strconv.Itoa( amount )+`}` )
		case todoBury:
			if len( turn.Hand ) != 18 || len( turn.PickedUp ) != 5 { t.Fatalf( "picking up the kitty: %+v" , turn ) }
			cards , _ := json.Marshal( turn.Hand[ :5 ] )
			turn = fixture.turn( t , key , "bury" , table+`,"cards":`+string( cards )+`,"trump":"Green"}` )
		case todoPlay:
			if len( turn.CanPlay ) == 0 { t.Fatalf( "asked to play nothing: %+v" , turn ) }
			turn = fixture.turn( t , key , "play_card" , table+`,"card":"`+turn.CanPlay[ 0 ]+`"}` )
		case todoContinue:
			turn = fixture.turn( t , key , "continue_hand" , table+`}` )
		case todoWait:
			turn = fixture.turn( t , key , "wait_for_turn" , table+`}` )
		default:
			t.Fatalf( "unexpected todo: %+v" , turn )
		}
	}
	for _ , todo := range []string{ todoBid , todoBury , todoPlay , todoContinue } {
		if asked[ todo ] == 0 { t.Errorf( "never asked to %s: %v" , todo , asked ) }
	}
	if strings.Contains( turn.Say , "The game is over" ) == false { t.Errorf( "the last answer: %q" , turn.Say ) }
	for _ , phrase := range []string{ "You played " , "You won the bid" , "Your partner " , "named green as trump" , "Ready for the next hand?" } {
		if strings.Contains( said , phrase ) == false { t.Errorf( "never said %q" , phrase ) }
	}
	lines := strings.Split( said , "\n" )
	t.Log( strings.Join( lines[ :min( 12 , len( lines ) ) ] , "\n" ) , "\n...\n" , turn.Say )
}

// A turn is worded from the caller's own view: nobody else's cards are in it.
func TestATurnTellsNobodyAnothersHand( t *testing.T ) {
	fixture := newMCPFixture( t )
	key := playerKey( t , fixture )
	turn := fixture.turn( t , key , "create_table" , `{"name":"Private","bots":"easy","wait":20}` )
	other := fixture.turn( t , fixture.user_key , "wait_for_turn" , `{"table_id":"`+turn.TableID+`","wait":0}` )
	if other.Todo != todoWatch || len( other.Hand )+len( other.CanPlay )+len( other.Happened ) > 0 || len( other.Players ) > 0 {
		t.Fatalf( "a watcher was told %+v" , other )
	}
	viewer , _ := models.CreateUser( fixture.store , "Viewer" , models.RoleViewer )
	viewer_key , _ , err := models.IssueAPIKey( fixture.store , viewer.ID , "agent" , models.RoleViewer , time.Hour )
	if err != nil { t.Fatal( err ) }
	other = fixture.turn( t , viewer_key , "wait_for_turn" , `{"table_id":"`+turn.TableID+`"}` )
	if other.Todo != todoWatch || len( other.Hand ) > 0 { t.Fatalf( "a viewer was told %+v" , other ) }
}

// Without wait a move answers with the table, as the pages expect, and a
// refused move is refused either way.
func TestWaitChangesOnlyTheAnswer( t *testing.T ) {
	fixture := newMCPFixture( t )
	key := playerKey( t , fixture )
	turn := fixture.turn( t , key , "create_table" , `{"name":"Plain","bots":"easy","wait":20}` )
	table := `{"table_id":"` + turn.TableID + `"`
	for turn.Todo == todoWait { turn = fixture.turn( t , key , "wait_for_turn" , table+`}` ) }
	if failed , text := fixture.toolText( t , key , "bid" , table+`,"amount":7,"wait":20}` ); failed == false || strings.Contains( text , "bid_not_multiple_of_five" ) == false {
		t.Errorf( "a bid of 7: %s" , text )
	}
	if failed , text := fixture.toolText( t , key , "play_card" , table+`,"card":"blue 4"}` ); failed == false || strings.Contains( text , "bad_card" ) == false {
		t.Errorf( "a blue card: %s" , text )
	}
	if failed , text := fixture.toolText( t , key , "bid" , table+`,"amount":0}` ); failed || strings.Contains( text , `"join_code"` ) == false || strings.Contains( text , `"trump_order_high_to_low"` ) == false || strings.Contains( text , `"seat":3,"team":1` ) == false {
		t.Errorf( "a pass without wait: %s" , text )
	}
	if failed , text := fixture.toolText( t , key , "create_table" , `{"name":"Bad","bots":"genius"}` ); failed == false {
		t.Errorf( "a level that is none: %s" , text )
	}
	if failed , text := fixture.toolText( t , key , "list_tables" , `{}` ); failed || strings.Contains( text , `"Bad"` ) || strings.Contains( text , `"your_turn"` ) == false {
		t.Errorf( "the tables: %s" , text )
	}
}

// The tools that play come first in the list.
func TestThePlayToolsAreListedFirst( t *testing.T ) {
	fixture := newMCPFixture( t )
	_ , reply := fixture.post( t , fixture.admin_key , rpc( "tools/list" , `{}` ) )
	names := toolNames( reply )
	for index , name := range playToolsFirst {
		if names[ index ] != name { t.Fatalf( "tool %d is %s, not %s" , index , names[ index ] , name ) }
	}
}

// A lesson goes with the turn only when it is asked for, and its theory with
// the first turn of each stage.
func TestATurnCanTeach( t *testing.T ) {
	fixture := newMCPFixture( t )
	key := playerKey( t , fixture )
	turn := fixture.decision( t , key , "create_table" , `{"name":"School","options":{"play_to":0},"bots":"easy","wait":20,"teach":true}` )
	table := `{"table_id":"` + turn.TableID + `"`
	if plain := fixture.turn( t , key , "wait_for_turn" , table+`}` ); plain.Lesson != nil { t.Errorf( "a lesson nobody asked for: %+v" , plain.Lesson ) }
	for turn.Todo == todoBid {
		if turn.Lesson == nil || turn.Lesson.Role != "bidding" || turn.Lesson.Read[ 0 ] != "hand" { t.Fatalf( "bidding: %+v" , turn.Lesson ) }
		turn = fixture.decision( t , key , "bid" , table+`,"amount":0,"wait":20,"teach":true}` )
	}
	if turn.Todo == todoBury {
		cards , _ := json.Marshal( turn.Hand[ :5 ] )
		turn = fixture.decision( t , key , "bury" , table+`,"cards":`+string( cards )+`,"trump":"red","wait":20,"teach":true}` )
	}
	if turn.Todo != todoPlay || turn.Lesson == nil || len( turn.Lesson.Theory ) == 0 || len( turn.Lesson.Theory ) != len( turn.Lesson.Read ) || len( turn.Lesson.Colors ) != 4 {
		t.Fatalf( "the first trick: %+v" , turn )
	}
	turn = fixture.decision( t , key , "play_card" , table+`,"card":"`+turn.CanPlay[ 0 ]+`","wait":20,"teach":true}` )
	if turn.Lesson == nil || len( turn.Lesson.Theory ) != 0 || len( turn.Lesson.Read ) == 0 { t.Errorf( "the second trick: %+v" , turn.Lesson ) }
}

func TestTheGuideCanBeRead( t *testing.T ) {
	fixture := newMCPFixture( t )
	key := playerKey( t , fixture )
	for args , want := range map[ string ]string{
		`{}`: `"id":"defending"` , `{"topic":"rules"}`: "Going set" ,
		`{"topic":"strategy","section":"bidding"}`: "90 is half the deck" ,
	} {
		if failed , text := fixture.toolText( t , key , "get_guide" , args ); failed || strings.Contains( text , want ) == false { t.Errorf( "%s: %.300s" , args , text ) }
	}
	if failed , text := fixture.toolText( t , key , "get_guide" , `{"topic":"strategy","section":"nope"}` ); failed == false || strings.Contains( text , "no such section" ) == false { t.Errorf( "a section that is none: %s" , text ) }
	// Every section a lesson points at is there to be read.
	lang := testLanguage( t )
	ids := map[ any ]bool{}
	for _ , section := range lang.List( "guide.strategy" ) { ids[ section[ "id" ] ] = true }
	for _ , id := range []string{ "hand" , "bidding" , "score" , "kitty" , "rook" , "bidder" , "partner" , "defending" , "points_not_tricks" } {
		if ids[ id ] == false { t.Errorf( "guide.strategy has no section %q" , id ) }
	}
}
