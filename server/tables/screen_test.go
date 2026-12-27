package tables

import (
	testing "testing"
	time "time"

	game "rook/server/game"
)

func logOf( kinds ...string ) ( state *game.State ) {
	state = &game.State{}
	for index , kind := range kinds { state.Events = append( state.Events , game.Event{ Seq: index + 1 , Kind: kind } ) }
	state.EventSeq = len( kinds )
	return
}

// The page flies a card in, holds the finished trick, sweeps it and only then
// opens the summary: trick.js and summary.js.
func TestTheScreenClockFollowsThePagesQueue( t *testing.T ) {
	clock , now := &screenClock{} , time.Now()
	clock.begin( logOf( "play" , "play" , "play" ) )
	clock.note( logOf( "play" , "play" , "play" , "play" , "trick" , "hand_over" ) , 2 * time.Second , now )
	for seq , want := range map[ int ]time.Duration{ 4: 550 * time.Millisecond , 5: 550 * time.Millisecond , 6: 2930 * time.Millisecond } {
		if got := clock.shown[ seq ].Sub( now ); got != want { t.Errorf( "event %d after %v, not %v" , seq , got , want ) }
	}
	if _ , old := clock.shown[ 3 ]; old { t.Error( "an event from before is shown again" ) }
	if left := clock.busy.Sub( now ); left != 2930 * time.Millisecond { t.Errorf( "busy for %v" , left ) }

	// A bid is seen at once, and a card played meanwhile waits for the trick.
	clock , now = &screenClock{} , time.Now()
	clock.note( logOf( "bid" , "play" , "trick" ) , time.Second , now )
	if _ , waits := clock.shown[ 1 ]; waits { t.Error( "a bid waits" ) }
	later := now.Add( 900 * time.Millisecond )
	clock.note( logOf( "bid" , "play" , "trick" , "play" ) , time.Second , later )
	if got , want := clock.shown[ 4 ].Sub( now ) , reachTime + 2 * flyTime + time.Second + sweepTime; got != want { t.Errorf( "the next card after %v, not %v" , got , want ) }
}

// What was heard stays heard through an undo, and a new game is all news.
func TestWhatWasHeardAfterTheLogIsCut( t *testing.T ) {
	clock , now := &screenClock{} , time.Now()
	clock.note( logOf( "deal" , "bid" , "bid" , "pass" , "play" ) , 0 , now )
	clock.note( logOf( "deal" , "bid" , "bid" ) , 0 , now )
	screen := Screen{ cuts: clock.cuts }
	if screen.Edition() != 1 || screen.Heard( 0 , 5 ) != 3 || screen.Heard( 0 , 2 ) != 2 || screen.Heard( 1 , 3 ) != 3 { t.Errorf( "after an undo: %+v" , screen ) }
	if clock.busy.After( now ) { t.Error( "an undo is not animated" ) }
	clock.note( logOf( "deal" , "bid" , "bid" , "bid" ) , 0 , now )
	if len( clock.cuts ) != 1 { t.Error( "a longer log is not a cut" ) }
	clock.note( logOf( "deal" ) , 0 , now )
	screen = Screen{ cuts: clock.cuts }
	if screen.Heard( 0 , 5 ) != 0 || screen.Heard( 1 , 4 ) != 0 { t.Errorf( "after a new deal: %+v" , screen ) }
}

func TestAnAgentIsNotAPage( t *testing.T ) {
	hub , store , _ := testHub( t )
	host := testUser( t , store , "Ana" )
	id , err := hub.Create( host , "Voice" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }
	is_open := func() ( result bool ) {
		view , _ := hub.View( id , Viewer{ User: host } , ViewOptions{} )
		result = view.Screen.Open
		return
	}
	agent , _ := hub.SubscribeAgent( id , host.ID , false )
	if is_open() { t.Error( "an agent counts as a page" ) }
	hub.UnsubscribeTable( id , agent )
	if is_open() { t.Error( "an agent that left counts as a page" ) }
	page , _ := hub.SubscribeTable( id , host.ID , false )
	if is_open() == false { t.Error( "a page does not count" ) }
	hub.UnsubscribeTable( id , page )
	if is_open() == false { t.Error( "a page between two streams does not count" ) }
}
