package routes

import (
	fiber "github.com/gofiber/fiber/v3"

	game "rook/server/game"
	security "rook/server/security"
	tables "rook/server/tables"
)

// The four things a player does with cards. Each answers with the player's
// new view, or a refusal code such as must_follow_suit.

type bidRequest struct {
	// Amount 0 is a pass. A separate pass endpoint would be one more route
	// for the same decision.
	Amount    int    `json:"amount,omitempty"`
	waitRequest
	CSRFToken string `json:"csrf_token,omitempty"`
}

type buryRequest struct {
	Cards     []string `json:"cards,omitempty"`
	Trump     string   `json:"trump,omitempty"`
	waitRequest
	CSRFToken string   `json:"csrf_token,omitempty"`
}

type playRequest struct {
	Card      string `json:"card,omitempty"`
	waitRequest
	CSRFToken string `json:"csrf_token,omitempty"`
}

type continueRequest struct {
	waitRequest
	CSRFToken string `json:"csrf_token,omitempty"`
}

// @route("POST /api/tables/{table_id}/bid", summary="Play: bid or pass", tag="Tables",
//     description="Bid on your turn in the auction: amount is a multiple of 5 from game.min_bid to game.max_bid, or 0 to "
//         "pass. With wait, the answer is your next turn, as wait_for_turn gives it.",
//     mcp="bid", call=throughRoute,
// )
func ( handlers *Handlers ) Bid( c fiber.Ctx , in *bidIn ) ( err error ) {
	body := in.bidRequest
	id , user := c.Params( "table_id" ) , security.UserFrom( c )
	cursor := handlers.turnCursor( c , id , body.Wait )
	var action_err error
	if body.Amount == 0 {
		action_err = handlers.hub( c ).Pass( id , user )
	} else {
		action_err = handlers.hub( c ).Bid( id , user , body.Amount )
	}
	err = handlers.moveResult( c , id , body.waitRequest , cursor , action_err )
	return
}

// @route("POST /api/tables/{table_id}/bury", summary="Play: put back five cards and name trump", tag="Tables",
//     description="After winning the auction: put exactly five of your cards back and name trump (red, black, yellow "
//         "or green). Cards are G14, green 14 or the Rook. With wait, the answer is your next turn, as wait_for_turn "
//         "gives it.",
//     mcp="bury", call=throughRoute,
// )
func ( handlers *Handlers ) Bury( c fiber.Ctx , in *buryIn ) ( err error ) {
	body := in.buryRequest
	id := c.Params( "table_id" )
	cursor := handlers.turnCursor( c , id , body.Wait )
	cards , action_err := spokenCards( body.Cards )
	if color , ok := game.ReadColor( body.Trump ); ok { body.Trump = color.String() }
	if action_err == nil { action_err = handlers.hub( c ).Bury( id , security.UserFrom( c ) , cards , body.Trump ) }
	err = handlers.moveResult( c , id , body.waitRequest , cursor , action_err )
	return
}

// @route("POST /api/tables/{table_id}/play", summary="Play: play a card", tag="Tables",
//     description="Play one card on your turn, from can_play in wait_for_turn (game.legal in get_table): G14, green 14 or "
//         "the Rook. With wait, the answer is your next turn, as wait_for_turn gives it.",
//     mcp="play_card", call=throughRoute,
// )
func ( handlers *Handlers ) PlayCard( c fiber.Ctx , in *playCardIn ) ( err error ) {
	body := in.playRequest
	id := c.Params( "table_id" )
	cursor := handlers.turnCursor( c , id , body.Wait )
	card , action_err := game.ReadCard( body.Card )
	if action_err == nil { action_err = handlers.hub( c ).Play( id , security.UserFrom( c ) , card.ID() ) }
	err = handlers.moveResult( c , id , body.waitRequest , cursor , action_err )
	return
}

// @route("POST /api/tables/{table_id}/continue", summary="Play: go on to the next hand", tag="Tables",
//     description="Say you are ready for the next hand once one is over. With wait, the answer is your next turn, as "
//         "wait_for_turn gives it.",
//     mcp="continue_hand", call=throughRoute,
// )
func ( handlers *Handlers ) ContinueHand( c fiber.Ctx , in *continueHandIn ) ( err error ) {
	id := c.Params( "table_id" )
	cursor := handlers.turnCursor( c , id , in.Wait )
	err = handlers.moveResult( c , id , in.waitRequest , cursor , handlers.hub( c ).Continue( id , security.UserFrom( c ) ) )
	return
}

// Reshuffle deals the hand again, for an admin, or a player given
// can_reshuffle at a table whose owner allows reshuffles, before they have
// bid or passed in it.
//
// @route("POST /api/tables/{table_id}/reshuffle", summary="Reshuffle", tag="Tables",
//     description="Deal the hand again, before you have bid or passed in it. For an admin, or a player allowed to at "
//         "a table that allows it.",
//     mcp="reshuffle", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) Reshuffle( c fiber.Ctx , in *reshuffleIn ) ( err error ) {
	actor := security.ActorFrom( c )
	if actor == nil || ( actor.IsAdmin() == false && actor.User.CanReshuffle == false ) {
		err = forbidden( c , "forbidden" )
		return
	}
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).Reshuffle( id , actor.User , actor.IsAdmin() ) )
	return
}

type autoPlayRequest struct {
	On        bool   `json:"on,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// SetAutoPlay switches auto play on or off for the caller's seat for the rest
// of this hand. Open to every player, unlike hints: it only plays cards once
// the hand's real decisions are made.
//
// @route("POST /api/tables/{table_id}/auto-play", summary="Set auto play", tag="Tables",
//     description="Have your cards played for you for the rest of this hand (on true), or stop (false).",
//     mcp="set_auto_play", call=throughRoute,
// )
func ( handlers *Handlers ) SetAutoPlay( c fiber.Ctx , in *setAutoPlayIn ) ( err error ) {
	body := in.autoPlayRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).SetAutoPlay( id , security.UserFrom( c ) , body.On ) )
	return
}

// GetHint is the hint button: the move a bot would make in your seat, for
// players an admin has given hints to, at a table whose owner allows hints
// (an admin's own hints work at any table). It suggests; the player decides --
// the page shows it, then highlights it, then plays it only if asked.
//
// @route("GET /api/tables/{table_id}/hint", summary="Get hint", tag="Tables",
//     description="The move a computer player would make in your seat. Nothing is played. For players given hints, at "
//         "a table that allows them.",
//     mcp="get_hint", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetHint( c fiber.Ctx , in *getHintIn ) ( err error ) {
	user := security.UserFrom( c )
	if user.CanHint == false {
		err = forbidden( c , "hints_off" )
		return
	}
	actor := security.ActorFrom( c )
	action , hint_err := handlers.hub( c ).Hint( c.Params( "table_id" ) , user , actor != nil && actor.IsAdmin() )
	if hint_err != nil {
		err = handlers.tableError( c , hint_err )
		return
	}
	err = c.JSON( hintView( action ) )
	return
}

func hintView( action tables.Action ) ( result fiber.Map ) {
	result = fiber.Map{ "kind": action.Kind }
	switch action.Kind {
	case tables.ActionBid:
		result[ "amount" ] = action.Amount
	case tables.ActionBury:
		result[ "cards" ] = action.Cards
		result[ "trump" ] = action.Trump
	case tables.ActionPlay:
		result[ "card" ] = action.Card
	}
	return
}
