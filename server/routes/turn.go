package routes

import (
	slices "slices"
	strconv "strconv"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	game "rook/server/game"
	tables "rook/server/tables"
)

// A turn is the table told to someone who cannot see it: what happened since
// they last moved, and what they are asked to do now, in sentences to read
// out (spoken.* in language.yaml) with the same facts beside them. It is what
// an agent playing for a person by voice works from. Everything in it comes
// from the caller's own TableView, so it can never say more than their screen
// would show.

// maxTurnWait is under the server's 30-second WriteTimeout and the time MCP
// clients give a tool call.
const maxTurnWait = 20

// waitRequest is embedded by the moves: wait makes the answer a turn.
type waitRequest struct {
	Wait int `json:"wait,omitempty" jsonschema:"minimum=0,maximum=20" jsonschema_description:"Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds." error:"wait must be 0-20"`
	Teach bool `json:"teach,omitempty" jsonschema_description:"With wait: add a lesson to the answer, as wait_for_turn does."`
}

type getTurnIn struct {
	pathTableID
	Wait  *int `json:"wait,omitempty" query:"wait" jsonschema:"minimum=0,maximum=20" jsonschema_description:"The most seconds to wait for news or a decision. Default 20; 0 answers at once." error:"wait must be 0-20"`
	Since int  `json:"since,omitempty" query:"since" jsonschema:"minimum=0" jsonschema_description:"The cursor of an answer, to hear again what came after it. Left out, a tool tells what this key has not heard yet, and a plain HTTP call what came after your own last move." error:"since must be 0 or more"`
	Teach bool `json:"teach,omitempty" query:"teach" jsonschema_description:"Add lesson, to teach this player: what a careful player would have counted by now, and the strategy that fits this turn."`
}

// What a turn asks for (Turn.Todo).
const (
	todoBid      = "bid"
	todoBury     = "bury"
	todoPlay     = "play"
	todoContinue = "continue"
	todoStart    = "start"      // you host, every seat is full: deal, or deal a rematch
	todoSeats    = "fill_seats" // you host, and seats are empty
	todoWait     = "wait"
	todoHeld     = "held"
	todoOver     = "over"
	todoWatch    = "watching" // you have no seat, or may only look
)

type turnCard struct {
	Seat   int    `json:"seat"`
	Player string `json:"player"`
	Card   string `json:"card"`
}

// turnPlayer is one seat, in seat order. Is says who that is to the caller:
// you, left (plays after you), partner or right.
type turnPlayer struct {
	Seat     int    `json:"seat"`
	Team     int    `json:"team"`
	Name     string `json:"name"`
	Is       string `json:"is"`
	Computer bool   `json:"computer"`
	Dealer   bool   `json:"dealer"`
	Cards    int    `json:"cards"`
}

var turnPlaces = [4]string{ "you" , "left" , "partner" , "right" }

type turnBid struct {
	Amount int    `json:"amount"`
	Seat   *int   `json:"seat,omitempty"`
	Player string `json:"player,omitempty"`
	Min    int    `json:"min,omitempty"`
	Max    int    `json:"max,omitempty"`
}

type turnPoints struct {
	Us   int `json:"us"`
	Them int `json:"them"`
}

// Turn is the reply. Cards are named as people say them; the moves take them
// back the same way.
type Turn struct {
	TableID  string       `json:"table_id"`
	Table    string       `json:"table"`
	Say      string       `json:"say"`
	Todo     string       `json:"todo"`
	YourTurn bool         `json:"your_turn"`
	Happened []string     `json:"happened"`
	Showing  []turnShowing `json:"showing,omitempty" jsonschema_description:"To an agent: what has happened that the player's screen has not shown yet, the first to appear first. Never say it early. It is not told again."`
	Cursor   int          `json:"cursor"`
	Players  []turnPlayer `json:"players,omitempty"`
	Hand     []string     `json:"hand,omitempty"`
	PickedUp []string     `json:"picked_up,omitempty"`
	CanPlay  []string     `json:"can_play,omitempty"`
	Trick    []turnCard   `json:"trick,omitempty"`
	Trump    string       `json:"trump,omitempty"`
	Bid      *turnBid     `json:"bid,omitempty"`
	Taken    *turnPoints  `json:"points_this_hand,omitempty"`
	Score    *turnPoints  `json:"score,omitempty"`
	PlayTo   int          `json:"play_to"`
	Rules    *tableRules  `json:"rules,omitempty" jsonschema_description:"Left out of an answer to an agent that has nothing to decide."`
	Lesson   *lesson      `json:"lesson,omitempty"`
}

// @route("GET /api/tables/{table_id}/turn", summary="Play: wait for your turn", tag="Tables",
//     description="Waits for something to tell this player, then answers with say, sentences to read out: what "
//         "happened and what they can do now. As a tool it answers each time something happens and tells each thing "
//         "once; over plain HTTP it answers when they have something to decide. todo names the decision: bid, bury, "
//         "play, continue (next hand), start (deal), fill_seats, held, over or watching. On wait there is nothing to "
//         "decide yet: tell the news and call it again. showing is news their screen shows only in in_ms "
//         "milliseconds, such as the score while the last trick still lies there: never say it before then. The next "
//         "decision comes once the screen has shown it all. hand and can_play name the cards as people say them, such "
//         "as green 14 or the Rook, and the moves take them that way. players has each seat's number and team, and who it is to you. "
//         "rules has the order cards rank in, the points on each, and how the game is played at this table. To "
//         "teach while playing, send teach.",
//     mcp="wait_for_turn", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetTurn( c fiber.Ctx , in *getTurnIn ) ( err error ) {
	seconds := maxTurnWait
	if in.Wait != nil { seconds = *in.Wait }
	if agent , ok := agentAt( c , in.TableID ); ok {
		err = handlers.answerAgent( c , in.TableID , agent , seconds , 0 , in.Since , in.Teach )
		return
	}
	err = handlers.answerTurn( c , in.TableID , seconds , in.Since , in.Teach )
	return
}

// moveResult answers a move: the table, as the pages want it, or with wait
// the caller's next turn. cursor is turnCursor's, read before the move.
func ( handlers *Handlers ) moveResult( c fiber.Ctx , id string , asked waitRequest , cursor int , action_err error ) ( err error ) {
	if action_err != nil || asked.Wait <= 0 {
		err = handlers.tableResult( c , id , action_err )
		return
	}
	if agent , ok := agentAt( c , id ); ok {
		err = handlers.answerAgent( c , id , agent , asked.Wait , cursor , 0 , asked.Teach )
		return
	}
	err = handlers.answerTurn( c , id , asked.Wait , cursor , asked.Teach )
	return
}

// turnCursor is where the game's log stands before a move that will wait.
func ( handlers *Handlers ) turnCursor( c fiber.Ctx , id string , wait int ) ( cursor int ) {
	if wait <= 0 { return }
	view , err := handlers.hub( c ).View( id , viewerFrom( c ) , tables.ViewOptions{ Perspective: -1 } )
	if err == nil { cursor = lastEvent( view.Game ) }
	return
}

func lastEvent( view *game.View ) ( seq int ) {
	if view != nil && len( view.Events ) > 0 { seq = view.Events[ len( view.Events )-1 ].Seq }
	return
}

// answerTurn waits on the table's doorbell, as a page's stream does, until
// the caller has a decision to make or the time is up. An agent's tools are
// answered by answerAgent instead (turn_agent.go). Waiting counts as
// being at the table: the others see the seat as online.
func ( handlers *Handlers ) answerTurn( c fiber.Ctx , id string , seconds int , since int , teach bool ) ( err error ) {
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
	deadline := time.NewTimer( time.Duration( seconds ) * time.Second )
	defer deadline.Stop()
	for last := seconds <= 0; ; {
		view , view_err := hub.View( id , viewer , tables.ViewOptions{ Perspective: -1 } )
		if view_err != nil {
			err = handlers.tableError( c , view_err )
			return
		}
		if last || turnTodo( &view ) != todoWait {
			turn := handlers.turnOf( &view , since )
			if teach { turn.Lesson = handlers.lessonFor( c , &view ) }
			err = c.JSON( turn )
			return
		}
		select {
		case <-notify:
		case <-deadline.C:
			last = true
		case <-hub.Done():
			last = true
		}
	}
}

func turnTodo( view *tables.TableView ) ( todo string ) {
	todo = todoWait
	if view.You < 0 || view.ReadOnly {
		todo = todoWatch
		return
	}
	empty := false
	for _ , seat := range view.Seats { empty = empty || seat.Kind == tables.KindEmpty }
	switch view.Status {
	case tables.StatusHeld:
		todo = todoHeld
		return
	case tables.StatusWaiting , tables.StatusPaused:
		if view.IsHost && empty { todo = todoSeats } else if view.IsHost { todo = todoStart }
		return
	}
	if view.Game == nil { return }
	mine := view.Game.Turn == view.You
	switch view.Game.Phase {
	case game.PhaseBidding:
		if mine { todo = todoBid }
	case game.PhaseKitty:
		if mine { todo = todoBury }
	case game.PhasePlaying:
		// On auto play the server makes this move.
		if mine && view.AutoPlay == false { todo = todoPlay }
	case game.PhaseHandOver:
		if view.Game.Ready[ view.You ] == false { todo = todoContinue }
	case game.PhaseGameOver:
		todo = todoOver
	}
	return
}

// teller words one view for the person whose view it is.
type teller struct {
	handlers *Handlers
	view     *tables.TableView
}

func ( tell *teller ) line( key string , pairs ...string ) ( text string ) {
	swaps := make( []string , 0 , len( pairs ) )
	for index := 0; index+1 < len( pairs ); index += 2 {
		swaps = append( swaps , "{"+pairs[ index ]+"}" , pairs[ index+1 ] )
	}
	text = strings.NewReplacer( swaps... ).Replace( tell.handlers.Language.Get( "spoken." + key ) )
	return
}

func ( tell *teller ) name( seat int ) ( name string ) {
	if seat < 0 || seat > 3 { return }
	if seat == tell.view.You {
		name = tell.line( "you" )
		return
	}
	name = tell.view.Seats[ seat ].Name
	if name == "" { name = tell.line( "empty_seat" ) }
	if tell.view.You >= 0 && seat == ( tell.view.You+2 )%4 { name = tell.line( "partner" ) }
	return
}

func ( tell *teller ) color( name string ) ( text string ) {
	text = strings.ToLower( tell.handlers.Language.Get( "colors." + name ) )
	return
}

func ( tell *teller ) card( id string ) ( text string ) {
	card , err := game.ParseCard( id )
	switch {
	case err != nil:
		text = id
	case card.IsRook():
		text = tell.handlers.Language.Get( "cards.rook" )
	default:
		text = tell.line( "card" , "color" , tell.color( card.Color.String() ) , "number" , strconv.Itoa( card.Number ) )
	}
	return
}

func ( tell *teller ) cards( ids []string ) ( texts []string ) {
	for _ , id := range ids { texts = append( texts , tell.card( id ) ) }
	return
}

// grouped says a hand the short way: "red 5, 9 and 14; green 1; the Rook".
func ( tell *teller ) grouped( ids []string ) ( text string ) {
	groups , order := map[ string ][]string{} , []string{}
	for _ , id := range ids {
		card , err := game.ParseCard( id )
		if err != nil { continue }
		color := card.Color.String()
		if groups[ color ] == nil { order = append( order , color ) }
		groups[ color ] = append( groups[ color ] , strconv.Itoa( card.Number ) )
	}
	parts := []string{}
	for _ , color := range order {
		if color == game.RookBird.String() {
			parts = append( parts , tell.card( game.RookID ) )
			continue
		}
		parts = append( parts , tell.line( "card" , "color" , tell.color( color ) , "number" , tell.list( groups[ color ] ) ) )
	}
	text = strings.Join( parts , "; " )
	return
}

func ( tell *teller ) list( words []string ) ( text string ) {
	if len( words ) < 2 {
		text = strings.Join( words , "" )
		return
	}
	last := len( words ) - 1
	text = tell.line( "list" , "first" , strings.Join( words[ :last ] , ", " ) , "last" , words[ last ] )
	return
}

// sides puts a pair of team numbers the caller's way round.
func ( tell *teller ) sides( teams [2]int ) ( points turnPoints ) {
	us := game.TeamOf( tell.view.You )
	points = turnPoints{ Us: teams[ us ] , Them: teams[ 1-us ] }
	return
}

// event is one line of the log as a sentence, "" for a kind with none.
func ( tell *teller ) event( event game.Event ) ( text string ) {
	defer func() {
		if text != "" { text = strings.ToUpper( text[ :1 ] ) + text[ 1: ] }
	}()
	amount := strconv.Itoa( event.Amount )
	switch event.Kind {
	case "deal":
		text = tell.line( "deal" , "hand" , amount , "dealer" , tell.name( ( event.Seat+3 )%4 ) )
	case "reshuffle" , "bid" , "pass" , "won_bid":
		text = tell.line( event.Kind , "name" , tell.name( event.Seat ) , "amount" , amount )
	case "trump":
		text = tell.line( "trump" , "name" , tell.name( event.Seat ) , "color" , tell.color( event.Color ) )
	case "play":
		text = tell.line( "play" , "name" , tell.name( event.Seat ) , "card" , tell.card( event.Card ) )
	case "trick":
		key := "trick"
		if event.Amount == 0 { key = "trick_empty" }
		text = tell.line( key , "name" , tell.name( event.Seat ) , "points" , amount )
	case "hand_over":
		history := tell.view.Game.History
		if len( history ) == 0 { return }
		// Only the newest hand can have ended inside one view's events.
		result := history[ len( history )-1 ]
		key := "set"
		if result.Made { key = "made" }
		taken , totals := tell.sides( result.Taken ) , tell.sides( result.Totals )
		text = tell.line( key , "name" , tell.name( result.Bidder ) , "bid" , strconv.Itoa( result.Bid ) ) + " " +
			tell.line( "hand_result" , "us" , strconv.Itoa( taken.Us ) , "them" , strconv.Itoa( taken.Them ) ,
				"score_us" , strconv.Itoa( totals.Us ) , "score_them" , strconv.Itoa( totals.Them ) )
	case "game_over":
		key := "game_lost"
		if event.Team == game.TeamOf( tell.view.You ) { key = "game_won" }
		text = tell.line( key )
	}
	return
}

// happened is the log after since, or after the caller's own last move when
// since is left out or is from a game before this one.
func ( tell *teller ) happened( since int ) ( lines []string ) {
	lines = []string{}
	since = tell.startOf( since )
	for _ , event := range tell.view.Game.Events {
		if event.Seq <= since { continue }
		if line := tell.event( event ); line != "" { lines = append( lines , line ) }
	}
	return
}

func ( tell *teller ) ask( todo string ) ( text string ) {
	view := tell.view
	switch todo {
	case todoBid:
		text = tell.line( "hand" , "cards" , tell.grouped( view.Game.Hand ) ) + " "
		if view.Game.HighBidder >= 0 {
			text += tell.line( "ask_bid" , "amount" , strconv.Itoa( view.Game.Bid ) , "name" , tell.name( view.Game.HighBidder ) , "min" , strconv.Itoa( view.Game.MinBid ) )
		} else {
			text += tell.line( "ask_open" , "min" , strconv.Itoa( view.Game.MinBid ) )
		}
	case todoBury:
		text = tell.line( "ask_bury" , "kitty" , tell.list( tell.cards( view.Game.PickedUp ) ) , "cards" , tell.grouped( view.Game.Hand ) )
	case todoPlay:
		key := "ask_play"
		if len( view.Game.Trick.Plays ) == 0 { key = "ask_lead" }
		text = tell.line( key , "cards" , tell.grouped( tell.legal() ) )
	case todoWait:
		text = tell.line( "wait" , "names" , tell.list( tell.waitingFor() ) )
		if view.Status == tables.StatusWaiting || view.Status == tables.StatusPaused { text = tell.line( "wait_seats" ) }
	default:
		text = tell.line( "ask_" + todo )
	}
	return
}

// legal is the cards that may be played, in the order the hand is held.
func ( tell *teller ) legal() ( ids []string ) {
	for _ , id := range tell.view.Game.Hand {
		if slices.Contains( tell.view.Game.Legal , id ) { ids = append( ids , id ) }
	}
	return
}

func ( tell *teller ) waitingFor() ( names []string ) {
	view := tell.view.Game
	if view == nil { return }
	for seat := range tell.view.Seats {
		if view.Phase == game.PhaseHandOver && view.Ready[ seat ] == false || view.Phase != game.PhaseHandOver && view.Turn == seat {
			names = append( names , tell.name( seat ) )
		}
	}
	return
}

func ( handlers *Handlers ) turnOf( view *tables.TableView , since int ) ( turn Turn ) {
	var happened []string
	if view.You >= 0 && view.Game != nil {
		tell := &teller{ handlers: handlers , view: view }
		happened = tell.happened( since )
	}
	turn = handlers.turnWith( view , turnTodo( view ) , happened )
	return
}

// turnWith is the turn that asks for todo and tells what happened.
func ( handlers *Handlers ) turnWith( view *tables.TableView , todo string , happened []string ) ( turn Turn ) {
	tell , rules := &teller{ handlers: handlers , view: view } , handlers.rulesOf( view.Options )
	turn = Turn{ TableID: view.ID , Table: view.Name , Todo: todo , Happened: append( []string{} , happened... ) , PlayTo: view.Options.PlayTo , Rules: &rules }
	turn.YourTurn = todo == todoBid || todo == todoBury || todo == todoPlay || todo == todoContinue
	// A watcher's perspective is a seat that is not theirs: get_table shows
	// them what they may see.
	if view.You >= 0 {
		for index , seat := range view.Seats {
			player := turnPlayer{ Seat: seat.Seat , Team: seat.Team , Name: seat.Name , Is: turnPlaces[ ( index-view.You+4 )%4 ] , Computer: seat.Kind == tables.KindBot }
			if view.Game != nil { player.Dealer , player.Cards = view.Game.Dealer == index , view.Game.Seats[ index ].Cards }
			turn.Players = append( turn.Players , player )
		}
	}
	if view.You >= 0 && view.Game != nil {
		state := view.Game
		turn.Cursor = lastEvent( state )
		turn.Hand , turn.PickedUp , turn.CanPlay = tell.cards( state.Hand ) , tell.cards( state.PickedUp ) , tell.cards( tell.legal() )
		for _ , play := range state.Trick.Plays {
			turn.Trick = append( turn.Trick , turnCard{ Seat: play.Seat , Player: tell.name( play.Seat ) , Card: tell.card( play.Card ) } )
		}
		if state.Trump != "" { turn.Trump = tell.color( state.Trump ) }
		turn.Bid = &turnBid{ Amount: state.Bid , Player: tell.name( state.HighBidder ) }
		if state.HighBidder >= 0 { turn.Bid.Seat = &state.HighBidder }
		if state.Phase == game.PhaseBidding { turn.Bid.Min , turn.Bid.Max = state.MinBid , state.MaxBid }
		taken , score := tell.sides( state.Taken ) , tell.sides( state.Scores )
		turn.Taken , turn.Score = &taken , &score
	}
	turn.Say = strings.TrimSpace( strings.Join( append( append( []string{} , turn.Happened... ) , tell.ask( todo ) ) , " " ) )
	return
}

// spokenCards reads cards as people say them into the ids the game uses.
func spokenCards( texts []string ) ( ids []string , err error ) {
	for _ , text := range texts {
		card , card_err := game.ReadCard( text )
		if card_err != nil {
			err = card_err
			return
		}
		ids = append( ids , card.ID() )
	}
	return
}

// playToolsFirst is the order an agent is shown its tools in: playing, then
// getting to a table, then the rest as they were.
var playToolsFirst = []string{
	"wait_for_turn" , "create_table" , "get_guide" , "bid" , "bury" , "play_card" , "continue_hand" , "start_table" , "get_hint" , "set_auto_play" ,
	"list_tables" , "get_table" , "get_table_record" , "chat_at_table" ,
}

func playToolRank( name string ) ( rank int ) {
	rank = len( playToolsFirst )
	for index , first := range playToolsFirst {
		if first == name { rank = index }
	}
	return
}
