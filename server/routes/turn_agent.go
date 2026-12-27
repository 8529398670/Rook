package routes

import (
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	security "rook/server/security"
	tables "rook/server/tables"
)

// The turn as an agent is told it (turn.go has the rest): every event as it
// happens and once, so that a voice on a call can talk along while others
// play, and never ahead of the player's screen.

// soon is how near something must be to count as on the screen: it is shown
// before an agent could have said it.
const soon = 600 * time.Millisecond

// turnShowing is news the player's page shows only later.
type turnShowing struct {
	InMS int    `json:"in_ms" jsonschema_description:"About how long from this answer until the player can see it, in milliseconds."`
	Text string `json:"text"`
}

// waitAt puts the caller at the table while a request of theirs waits.
func ( handlers *Handlers ) waitAt( c fiber.Ctx , id string ) ( subscriber *tables.Subscriber , err error ) {
	viewer := viewerFrom( c )
	user_id , invisible := viewer.User.ID , viewer.Admin
	if actor := security.ActorFrom( c ); actor != nil && actor.Viewing() { user_id , invisible = 0 , true }
	subscriber , err = handlers.hub( c ).SubscribeAgent( id , user_id , invisible )
	return
}

// answerAgent answers as soon as there is something the agent has not been
// told. What the player's page shows only later comes with the time until
// then, and the next decision waits until the page has shown everything. from
// is where the news starts for an agent that was told nothing yet, 0 for the
// player's own last move; since is where the caller asked to hear it from
// again, or 0.
func ( handlers *Handlers ) answerAgent( c fiber.Ctx , id string , agent listener , seconds int , from int , since int , teach bool ) ( err error ) {
	hub , viewer := handlers.hub( c ) , viewerFrom( c )
	var notify chan struct{}
	if seconds > 0 {
		subscriber , subscribe_err := handlers.waitAt( c , id )
		if subscribe_err != nil {
			err = handlers.tableError( c , subscribe_err )
			return
		}
		defer hub.UnsubscribeTable( id , subscriber )
		notify = subscriber.Notify
	}
	call := handlers.heard.wait( agent )
	deadline := time.NewTimer( time.Duration( seconds ) * time.Second )
	defer deadline.Stop()
	for last := seconds <= 0; ; {
		view , view_err := hub.View( id , viewer , tables.ViewOptions{ Perspective: -1 } )
		if view_err != nil {
			err = handlers.tableError( c , view_err )
			return
		}
		tell , now := &teller{ handlers: handlers , view: &view } , time.Now()
		is_playing := view.You >= 0 && view.Game != nil
		var happened []string
		var showing []turnShowing
		if is_playing {
			start , is_told := handlers.heard.upTo( agent , &view.Screen )
			if is_told == false { start = tell.startOf( from ) }
			happened , showing = tell.news( start , now )
		}
		todo , left := turnTodo( &view ) , view.Screen.Busy.Sub( now )
		// News on the screen soon may bring the question along.
		early := time.Duration( 0 )
		if len( happened ) > 0 { early = soon }
		held := left > early && waitsForScreen( todo )
		if last || len( happened )+len( showing ) > 0 || ( todo != todoWait && held == false ) {
			if handlers.heard.tell( agent , call , view.Screen.Edition() , lastEvent( view.Game ) ) == false {
				happened , showing = nil , nil
			} else if since > 0 && is_playing {
				happened , showing = tell.news( tell.startOf( since ) , now )
			}
			if held { todo = todoWait }
			turn := handlers.turnWith( &view , todo , happened )
			turn.Showing = showing
			// There is nobody to wait for but the screen.
			if held { turn.Say = strings.Join( turn.Happened , " " ) }
			if len( showing ) > 0 { turn.Trick , turn.Taken , turn.Score = nil , nil , nil }
			if todo == todoWait {
				turn.Rules , turn.CanPlay = nil , nil
			} else if teach {
				turn.Lesson = handlers.lessonFor( c , &view )
			}
			err = c.JSON( turn )
			return
		}
		var shown <-chan time.Time
		if held { shown = time.After( left ) }
		select {
		case <-notify:
		case <-shown:
		case <-deadline.C:
			last = true
		case <-hub.Done():
			last = true
		}
	}
}

// waitsForScreen is whether todo is asked only once the page has shown what
// came before it.
func waitsForScreen( todo string ) ( result bool ) {
	switch todo {
	case todoBid , todoBury , todoPlay , todoContinue , todoOver , todoStart:
		result = true
	}
	return
}

// startOf is since, or the caller's own last move when since is not in this
// log.
func ( tell *teller ) startOf( since int ) ( start int ) {
	if since > 0 && since <= lastEvent( tell.view.Game ) {
		start = since
		return
	}
	for _ , event := range tell.view.Game.Events {
		own := event.Kind == "bid" || event.Kind == "pass" || event.Kind == "trump" || event.Kind == "play"
		if own && event.Seat == tell.view.You { start = event.Seq }
	}
	return
}

// news is the log after start: what the player can see by now, and what their
// page shows later.
func ( tell *teller ) news( start int , now time.Time ) ( happened []string , showing []turnShowing ) {
	for _ , event := range tell.view.Game.Events {
		if event.Seq <= start { continue }
		line := tell.event( event )
		if line == "" { continue }
		if left := tell.view.Screen.Shown[ event.Seq ].Sub( now ); left > soon {
			showing = append( showing , turnShowing{ InMS: int( left.Milliseconds() ) , Text: line } )
		} else {
			happened = append( happened , line )
		}
	}
	return
}
