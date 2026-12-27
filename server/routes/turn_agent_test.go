package routes

import (
	json "encoding/json"
	strings "strings"
	testing "testing"
	time "time"

	tables "rook/server/tables"
)

// playHand plays whatever is asked, with the first card, until until says so.
func ( fixture *mcpFixture ) playHand( t *testing.T , key string , turn Turn , each func( turn Turn , took time.Duration ) ( stop bool ) ) {
	t.Helper()
	table := `{"table_id":"` + turn.TableID + `","wait":20`
	for calls := 0; calls < 400; calls++ {
		name , args := "wait_for_turn" , `}`
		switch turn.Todo {
		case todoBid: name , args = "bid" , `,"amount":0}`
		case todoBury:
			cards , _ := json.Marshal( turn.Hand[ :5 ] )
			name , args = "bury" , `,"cards":`+string( cards )+`,"trump":"Green"}`
		case todoPlay: name , args = "play_card" , `,"card":"`+turn.CanPlay[ 0 ]+`"}`
		case todoContinue: name = "continue_hand"
		}
		began := time.Now()
		turn = fixture.turn( t , key , name , table+args )
		if each( turn , time.Since( began ) ) { return }
	}
	t.Fatal( "never got there" )
}

// shortPause has the table's tricks swept away after half a second.
func ( fixture *mcpFixture ) shortPause( t *testing.T , table_id string ) ( hub *tables.Hub ) {
	t.Helper()
	scope , _ := fixture.handlers.Instances.Only()
	hub , err := fixture.handlers.Hubs.For( scope )
	if err != nil { t.Fatal( err ) }
	if err = hub.SetTrickPause( table_id , fixture.member , 500 ); err != nil { t.Fatal( err ) }
	return
}

// The others' moves come one by one while they play, each told once.
func TestAnAgentHearsEachMoveOnceAsItHappens( t *testing.T ) {
	fixture := newMCPFixture( t )
	fixture.cfg.BotDelay = 150 * time.Millisecond
	key := playerKey( t , fixture )
	turn := fixture.turn( t , key , "create_table" , `{"name":"Once","bots":"easy","wait":20}` )
	fixture.shortPause( t , turn.TableID )
	heard := append( []string{} , turn.Happened... )
	waits := 0
	fixture.playHand( t , key , turn , func( turn Turn , took time.Duration ) ( stop bool ) {
		if took > 1500 * time.Millisecond { t.Errorf( "silent for %v" , took ) }
		if len( turn.Showing ) > 0 { t.Errorf( "no page is open, yet something waits for one: %+v" , turn.Showing ) }
		if turn.Todo == todoWait {
			waits++
			if len( turn.Happened ) == 0 { t.Errorf( "answered with nothing new: %+v" , turn ) }
			if turn.YourTurn || turn.Rules != nil || turn.CanPlay != nil { t.Errorf( "news alone: %+v" , turn ) }
		}
		heard = append( heard , turn.Happened... )
		stop = turn.Todo == todoContinue
		return
	} )
	if waits < 20 { t.Errorf( "only %d answers with news alone" , waits ) }
	plays := map[ string ]int{}
	for _ , line := range heard { if strings.Contains( line , " played " ) { plays[ line ]++ } }
	if len( plays ) != 52 { t.Errorf( "heard %d of 52 cards" , len( plays ) ) }
	for line , times := range plays { if times != 1 { t.Errorf( "%q told %d times" , line , times ) } }
}

// With the table open on the player's page, the score comes with the time
// until it is seen, and the next question only then.
func TestAnAgentDoesNotRunAheadOfTheScreen( t *testing.T ) {
	fixture := newMCPFixture( t )
	key := playerKey( t , fixture )
	turn := fixture.turn( t , key , "create_table" , `{"name":"Screen","bots":"easy","options":{"play_to":0},"wait":20}` )
	hub := fixture.shortPause( t , turn.TableID )
	page , err := hub.SubscribeTable( turn.TableID , fixture.member.ID , false )
	if err != nil { t.Fatal( err ) }
	defer hub.UnsubscribeTable( turn.TableID , page )
	var result time.Time
	fixture.playHand( t , key , turn , func( turn Turn , took time.Duration ) ( stop bool ) {
		if len( turn.Showing ) > 0 && ( turn.Todo != todoWait || turn.Score != nil || turn.Taken != nil || turn.Trick != nil ) { t.Errorf( "gives away what is not shown: %+v" , turn ) }
		for _ , showing := range turn.Showing {
			if strings.Contains( turn.Say , showing.Text ) { t.Errorf( "said early: %q" , turn.Say ) }
			if strings.Contains( showing.Text , "The game is over" ) { result = time.Now().Add( time.Duration( showing.InMS ) * time.Millisecond ) }
		}
		if turn.Todo != todoOver { return }
		stop = true
		if result.IsZero() { t.Error( "the result came with no time" ) }
		if early := time.Until( result ); early > 100 * time.Millisecond { t.Errorf( "asked for a rematch %v before the result shows" , early ) }
		if strings.Contains( turn.Say , "The game is over" ) { t.Errorf( "the result told twice: %q" , turn.Say ) }
		return
	} )
}

// A wait with nothing new holds until its time is up, and a wait the client
// gave up on does not use up the news of the next one.
func TestAnAgentIsNotAnsweredWithOldNews( t *testing.T ) {
	fixture := newMCPFixture( t )
	fixture.cfg.BotDelay = 1500 * time.Millisecond
	key := playerKey( t , fixture )
	turn := fixture.turn( t , key , "create_table" , `{"name":"Old","bots":"easy","wait":20}` )
	table := `{"table_id":"` + turn.TableID + `"`
	began := time.Now()
	turn = fixture.turn( t , key , "wait_for_turn" , table+`,"wait":1}` )
	if turn.Todo != todoWait || len( turn.Happened ) > 0 || time.Since( began ) < 900 * time.Millisecond { t.Errorf( "after %v: %+v" , time.Since( began ) , turn ) }
	done := make( chan string , 1 )
	go func() {
		_ , text := fixture.toolText( t , key , "wait_for_turn" , table+`}` )
		done <- text
	}()
	time.Sleep( 100 * time.Millisecond )
	turn = fixture.turn( t , key , "wait_for_turn" , table+`}` )
	if len( turn.Happened ) == 0 { t.Errorf( "the newer wait heard nothing: %+v" , turn ) }
	if len( turn.Happened ) > 0 && strings.Contains( <-done , turn.Happened[ 0 ] ) { t.Error( "both waits were told" ) }
	again := fixture.turn( t , key , "wait_for_turn" , table+`,"wait":0,"since":1}` )
	if len( again.Happened ) == 0 { t.Error( "since does not tell it again" ) }
}

// A script with a key over plain HTTP still waits for its decision.
func TestAPlainCallStillWaitsForTheDecision( t *testing.T ) {
	fixture := newMCPFixture( t )
	fixture.cfg.BotDelay = 50 * time.Millisecond
	key := playerKey( t , fixture )
	turn := fixture.turn( t , key , "create_table" , `{"name":"Plain","bots":"easy","wait":20}` )
	for _ , path := range []string{ "/turn" , "/turn?wait=20" } {
		status , answer := fixture.keyCall( t , key , "GET" , "/api/tables/" + turn.TableID + path , nil )
		if status != 200 || answer[ "todo" ] == todoWait || answer[ "rules" ] == nil { t.Errorf( "%s: %d %v" , path , status , answer ) }
	}
}
