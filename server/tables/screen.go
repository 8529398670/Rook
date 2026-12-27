package tables

import (
	time "time"

	game "rook/server/game"
)

// When a player's page shows what has happened. The page plays cards and
// tricks through a queue (static/js/trick.js), so a finished trick, and the
// score of a hand it ended, are seen some time after the server knows them.
// This follows that queue with the page's own numbers, so that an agent that
// talks to the player can be told when each thing can be seen. It is an
// estimate: no page reports back.

const (
	// flyTime is how long a card flies in from its seat, sweepTime how long a
	// finished trick takes to leave: fly() and collect() in trick.js.
	flyTime   = 320 * time.Millisecond
	sweepTime = 380 * time.Millisecond
	// reachTime is about how long news takes to reach a page and be
	// drawn.
	reachTime = 230 * time.Millisecond
)

// screenClock is what a table's pages are showing, kept in memory only and
// changed with the table locked.
type screenClock struct {
	last game.Event
	busy time.Time
	// shown has the events still to be seen, by seq.
	shown map[ int ]time.Time
	// cuts grows by one each time the log is not simply longer than before
	// (an undo, a rematch): the seq up to which it is the same log.
	cuts []int
}

// begin takes a log as seen already.
func ( clock *screenClock ) begin( state *game.State ) {
	if state != nil && len( state.Events ) > 0 { clock.last = state.Events[ len( state.Events )-1 ] }
}

// note puts the events since the last call on the page's queue.
func ( clock *screenClock ) note( state *game.State , pause time.Duration , now time.Time ) {
	if state == nil || len( state.Events ) == 0 { return }
	for seq , at := range clock.shown {
		if at.After( now ) == false { delete( clock.shown , seq ) }
	}
	newest := state.Events[ len( state.Events )-1 ]
	if clock.last.Seq > 0 && clock.follows( state ) == false {
		// The page draws the table as it now stands, with no animation.
		same := newest.Seq
		if same == 1 { same = 0 }
		clock.cuts = append( clock.cuts , same )
		clock.last , clock.busy , clock.shown = newest , time.Time{} , nil
		return
	}
	if clock.shown == nil { clock.shown = map[ int ]time.Time{} }
	for _ , event := range state.Events {
		if event.Seq <= clock.last.Seq { continue }
		at := now.Add( reachTime )
		if clock.busy.After( at ) { at = clock.busy }
		switch event.Kind {
		case "play":
			at = at.Add( flyTime )
			clock.busy = at
		case "trick":
			clock.busy = at.Add( pause + sweepTime )
		case "hand_over" , "game_over":
			// The summary opens when the queue is done.
		default:
			at = now
		}
		if at.After( now ) { clock.shown[ event.Seq ] = at }
	}
	clock.last = newest
}

// follows is whether state's log is the one last seen, or that and more.
func ( clock *screenClock ) follows( state *game.State ) ( result bool ) {
	if state.EventSeq < clock.last.Seq { return }
	first := state.Events[ 0 ].Seq
	index := clock.last.Seq - first
	// Too far back to compare: taken as the same.
	result = index < 0 || state.Events[ index ] == clock.last
	return
}

// Screen is what one viewer's own page is showing, for an agent that talks to
// them.
type Screen struct {
	// Open is whether they have the table open on a page.
	Open bool
	// Busy is when the page has shown everything, Shown when it shows each
	// event it has not shown yet.
	Busy  time.Time
	Shown map[ int ]time.Time
	cuts  []int
}

// Edition counts the times the log was cut back or begun again.
func ( screen *Screen ) Edition() ( edition int ) {
	edition = len( screen.cuts )
	return
}

// Heard is how far into the log as it is now someone has heard who had heard
// it to seq in an earlier edition.
func ( screen *Screen ) Heard( edition int , seq int ) ( heard int ) {
	heard = seq
	for _ , cut := range screen.cuts[ min( edition , len( screen.cuts ) ): ] { heard = min( heard , cut ) }
	return
}

// screenFor is called with the table locked.
func ( table *Table ) screenFor( user_id uint64 ) ( screen Screen ) {
	screen = Screen{ Open: table.pageOpen( user_id ) , cuts: append( []int( nil ) , table.screen.cuts... ) }
	if screen.Open == false { return }
	screen.Busy , screen.Shown = table.screen.busy , make( map[ int ]time.Time , len( table.screen.shown ) )
	for seq , at := range table.screen.shown { screen.Shown[ seq ] = at }
	return
}

// pageOpen is whether user_id has this table on a page, or had until a moment
// ago: a page's stream ends and starts again every EventStreamLifetime.
func ( table *Table ) pageOpen( user_id uint64 ) ( result bool ) {
	if user_id == 0 { return }
	for subscriber := range table.subscribers {
		if subscriber.UserID == user_id && subscriber.Agent == false {
			result = true
			return
		}
	}
	left , ok := table.page_left[ user_id ]
	result = ok && time.Since( left ) < onlineGrace
	return
}
