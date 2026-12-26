package routes

import (
	strconv "strconv"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	botnames "rook/server/botnames"
	game "rook/server/game"
	models "rook/server/models"
	security "rook/server/security"
	tables "rook/server/tables"
)

// Table routes stay thin: decode, check CSRF, call one Hub method, report.
// Every rule and every refusal reason lives in server/tables or server/game.

type createTableRequest struct {
	Name      string             `json:"name,omitempty"`
	Options   createTableOptions `json:"options,omitempty"`
	// TrickPauseMS is the new table's pause after a finished trick, one of
	// models.TrickPauses; 0 or left out follows the app-wide default.
	TrickPauseMS int              `json:"trick_pause_ms,omitempty"`
	// Bots, a level, fills the other three seats with computer players of
	// that level and deals.
	Bots      string             `json:"bots,omitempty" jsonschema_description:"Start a game right away: fill the other three seats with computer players of this level (easy, normal, skilled, hard, expert or master) and deal."`
	waitRequest
	CSRFToken string             `json:"csrf_token,omitempty"`
}

// createTableOptions is what a new table's creator may send: every field is
// optional, so the lobby can send play_to alone. The bird's rules are taken
// but ignored -- Hub.Create sets them from the app's settings -- and are here
// only so a client that still sends them is not refused. PlayTo is a pointer
// because 0 is a real choice (one hand) and leaving it out means the default.
type createTableOptions struct {
	PlayTo         *int          `json:"play_to,omitempty"`
	RookRank       game.RookRank `json:"rook_rank,omitempty"`
	RookAnytime    bool          `json:"rook_anytime,omitempty"`
	RookFirstTrick bool          `json:"rook_first_trick,omitempty"`
}

// game turns the request's options into a table's, the defaults filling in
// whatever was left out.
func ( sent createTableOptions ) game() ( options game.Options ) {
	options = game.DefaultOptions()
	if sent.PlayTo != nil { options.PlayTo = *sent.PlayTo }
	return
}

type seatRequest struct {
	Seat      int    `json:"seat,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type answerRequest struct {
	UserID    uint64 `json:"user_id,omitempty"`
	Accept    bool   `json:"accept,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type inviteRequest struct {
	Seat        int    `json:"seat,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	CSRFToken   string `json:"csrf_token,omitempty"`
}

type assignRequest struct {
	Seat      int    `json:"seat,omitempty"`
	UserID    uint64 `json:"user_id,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// addBotRequest picks the seat and, optionally, how well the bot plays:
// easy, normal, hard or expert. Leaving it out means normal.
type addBotRequest struct {
	Seat      int    `json:"seat,omitempty"`
	Level     string `json:"level,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type renameSeatRequest struct {
	Seat      int    `json:"seat,omitempty"`
	Name      string `json:"name,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type chatRequest struct {
	Text      string `json:"text,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// viewerFrom is who is asking, by their effective role (an admin's
// user-scoped key does not see like an admin). Anonymous on watch links.
func viewerFrom( c fiber.Ctx ) ( viewer tables.Viewer ) {
	if actor := security.ActorFrom( c ); actor != nil {
		viewer = tables.Viewer{ User: actor.User , Admin: actor.IsAdmin() , ReadOnly: actor.Role == models.RoleViewer }
	}
	return
}

// viewOptions reads ?seat=N&all=1: whose seat a watcher looks from, and
// whether they want every hand (granted only if they may).
func viewOptions( c fiber.Ctx ) ( options tables.ViewOptions ) {
	seat , parse_err := strconv.Atoi( c.Query( "seat" ) )
	if parse_err != nil { seat = -1 }
	options = tables.ViewOptions{ Perspective: seat , AllHands: c.Query( "all" ) == "1" }
	return
}

// tableResult answers a table action: the caller's fresh view on success, so
// the screen updates without waiting for the stream, or the refusal code.
func ( handlers *Handlers ) tableResult( c fiber.Ctx , id string , action_err error ) ( err error ) {
	if action_err != nil {
		err = handlers.tableError( c , action_err )
		return
	}
	view , view_err := handlers.hub( c ).View( id , viewerFrom( c ) , viewOptions( c ) )
	if view_err != nil {
		err = handlers.tableError( c , view_err )
		return
	}
	err = c.JSON( tableReply{ TableView: view , Rules: handlers.rulesOf( view.Options ) } )
	return
}

// tableError reports a refusal as {"error": "<code>"} -- a code, not a
// sentence, which the frontend looks up under errors.<code> in
// language.yaml -- plus the portal contract's own "code" for its status
// (apidoc.ErrorBody). Anything that is not a refusal is a real failure.
func ( handlers *Handlers ) tableError( c fiber.Ctx , action_err error ) ( err error ) {
	code , ok := tables.IsUserError( action_err )
	if ok == false {
		err = serverError( c , nil )
		return
	}
	status := fiber.StatusBadRequest
	switch code {
	case string( tables.ErrNoSuchTable ) , string( tables.ErrNoSuchLink ) , string( tables.ErrNoSuchGame ):
		status = fiber.StatusNotFound
	case string( tables.ErrNotHost ) , string( tables.ErrCannotInvite ):
		status = fiber.StatusForbidden
	case string( tables.ErrTooManyTables ):
		status = fiber.StatusServiceUnavailable
	}
	err = apidoc.Refuse( c , status , code , "" )
	return
}

// decode binds the body and checks its CSRF token in one step, since every
// state-changing table route needs both.
func ( handlers *Handlers ) decode( c fiber.Ctx , body any , csrf func() string ) ( ok bool , err error ) {
	if c.Bind().JSON( body ) != nil {
		err = badRequest( c , "malformed request body" )
		return
	}
	if handlers.Guard.CheckCSRF( c , csrf() ) == false {
		err = forbidden( c , "invalid csrf token" )
		return
	}
	ok = true
	return
}

// @route("GET /api/tables", summary="List tables", tag="Tables",
//     description="Every open table: its status, seats, options and scores, your own first, then those with a free "
//         "seat.",
//     mcp="list_tables", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) ListTables( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	err = c.JSON( handlers.hub( c ).List( security.UserFrom( c ) ) )
	return
}

// @route("POST /api/tables", summary="Play: start a game or open a table", tag="Tables",
//     description="Open a table called name, with you in seat 0 as its host. options.play_to is the winning total (default 500; 0 "
//         "is a single hand). bots fills the other seats with computer players of that level and deals, which is the "
//         "quickest way to a game; without it, fill the seats and call start_table. Answers with your view of the "
//         "table, or with wait your first turn, as wait_for_turn gives it.",
//     mcp="create_table", call=throughRoute,
// )
func ( handlers *Handlers ) CreateTable( c fiber.Ctx , in *createTableIn ) ( err error ) {
	body := createTableRequest{}
	if ok , decode_err := handlers.decode( c , &body , func() string { return body.CSRFToken } ); ok == false {
		err = decode_err
		return
	}
	if models.ValidTrickPause( body.TrickPauseMS ) == false {
		err = handlers.tableError( c , tables.ErrBadTrickPause )
		return
	}
	if _ , ok := game.ParseLevel( body.Bots ); ok == false {
		err = handlers.tableError( c , game.ErrBadLevel )
		return
	}
	user := security.UserFrom( c )
	id , create_err := handlers.hub( c ).Create( user , body.Name , body.Options.game() )
	if create_err != nil {
		err = handlers.tableError( c , create_err )
		return
	}
	if body.TrickPauseMS != 0 {
		if pause_err := handlers.hub( c ).SetTrickPause( id , user , body.TrickPauseMS ); pause_err != nil {
			err = handlers.tableError( c , pause_err )
			return
		}
	}
	if body.Bots != "" {
		if deal_err := handlers.dealWithBots( c , id , user , body.Bots ); deal_err != nil {
			err = handlers.tableError( c , deal_err )
			return
		}
	}
	c.Status( fiber.StatusCreated )
	err = handlers.moveResult( c , id , body.waitRequest , 0 , nil )
	return
}

// dealWithBots fills a new table's other seats and deals.
func ( handlers *Handlers ) dealWithBots( c fiber.Ctx , id string , user *models.User , level string ) ( err error ) {
	look := tables.BotLook{ Names: handlers.randomBotNames( c ) , Icons: models.BotIcons }
	for seat := 1; seat < 4; seat++ {
		if err = handlers.hub( c ).AddBotLooking( id , user , seat , level , look ); err != nil { return }
	}
	err = handlers.hub( c ).Start( id , user , tables.DealerHost )
	return
}

// @route("GET /api/tables/{table_id}", summary="Get table", tag="Tables",
//     description="Your view of a table: seats, chat and, in game, the phase, whose turn it is, your hand and the "
//         "cards you may play (game.legal). Each of seats has its seat number, 0 to 3 clockwise, and its team: 0 "
//         "and 2 are team 0, 1 and 3 team 1, and scores and other pairs are in team order. rules has the order "
//         "cards rank in, the points on each, and how the game is played at this table. "
//         "Cards are written R1 to R14 (red), B (black), Y (yellow), G (green) and ROOK.",
//     mcp="get_table", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetTable( c fiber.Ctx , in *getTableIn ) ( err error ) {
	err = handlers.tableResult( c , c.Params( "table_id" ) , nil )
	return
}

// @route("POST /api/tables/{table_id}/sit", summary="Sit at table", tag="Tables",
//     description="Take an empty seat, 0 to 3.",
//     mcp="sit_at_table", call=throughRoute,
// )
func ( handlers *Handlers ) SitAtTable( c fiber.Ctx , in *sitAtTableIn ) ( err error ) {
	body := in.seatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).Sit( id , security.UserFrom( c ) , body.Seat ) )
	return
}

// @route("POST /api/tables/{table_id}/leave", summary="Leave table", tag="Tables",
//     description="Give up your seat. In the middle of a game the table waits until someone takes the seat; when the "
//         "last person leaves, the table may go.",
//     mcp="leave_table", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) LeaveTable( c fiber.Ctx , in *leaveTableIn ) ( err error ) {
	id := c.Params( "table_id" )
	if leave_err := handlers.hub( c ).Leave( id , security.UserFrom( c ) ); leave_err != nil {
		err = handlers.tableError( c , leave_err )
		return
	}
	// The table may be gone now (the last person left), so there is no view
	// to send back.
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// @route("POST /api/tables/{table_id}/bot", summary="Add bot", tag="Tables",
//     description="Put a computer player in an empty seat. level is easy, normal, skilled, hard, expert or master.",
//     mcp="add_bot", call=throughRoute,
// )
func ( handlers *Handlers ) AddBot( c fiber.Ctx , in *addBotIn ) ( err error ) {
	body := in.addBotRequest
	id , user := c.Params( "table_id" ) , security.UserFrom( c )
	// Every bot gets a random name, emoji and color. Where the names come
	// from is the owner's choice in Game settings (see randomBotNames).
	look := tables.BotLook{ Names: handlers.randomBotNames( c ) , Icons: models.BotIcons }
	err = handlers.tableResult( c , id , handlers.hub( c ).AddBotLooking( id , user , body.Seat , body.Level , look ) )
	return
}

// usingFileBotNames says the owner chose the names file in Game settings and
// it loaded.
func ( handlers *Handlers ) usingFileBotNames( c fiber.Ctx ) ( ok bool ) {
	ok = handlers.hub( c ).Settings().BotNames == models.BotNamesFile && len( handlers.FileBotNames ) > 0
	return
}

// randomBotNames is the list a random-looking bot's name comes from: the
// most popular names in the names file when the owner chose it in Game
// settings (and it loaded), else bots.random_names in language.yaml,
// separated by commas.
func ( handlers *Handlers ) randomBotNames( c fiber.Ctx ) ( names []string ) {
	if handlers.usingFileBotNames( c ) {
		names = botnames.Top( handlers.FileBotNames , handlers.hub( c ).Settings().BotNamesTop )
		return
	}
	for _ , name := range strings.Split( handlers.Language.Get( "bots.random_names" ) , "," ) {
		if name = strings.TrimSpace( name ); name != "" { names = append( names , name ) }
	}
	return
}

// SetSeatBotLevel changes how well a computer player plays: the host's or an
// admin's call.
//
// @route("POST /api/tables/{table_id}/bot/level", summary="Set seat bot level", tag="Tables",
//     description="Change how well the computer player in a seat plays: easy, normal, skilled, hard, expert or "
//         "master. The host's or an admin's call.",
//     mcp="set_bot_level", call=throughRoute,
// )
func ( handlers *Handlers ) SetSeatBotLevel( c fiber.Ctx , in *setSeatBotLevelIn ) ( err error ) {
	body := in.addBotRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).SetBotLevel( id , security.UserFrom( c ) , viewerFrom( c ).Admin , body.Seat , body.Level ) )
	return
}

// @route("POST /api/tables/{table_id}/bot/remove", summary="Remove bot", tag="Tables",
//     description="Take the computer player out of a seat.",
//     mcp="remove_bot", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) RemoveBot( c fiber.Ctx , in *removeBotIn ) ( err error ) {
	body := in.seatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).RemoveBot( id , security.UserFrom( c ) , body.Seat ) )
	return
}

// RemovePlayer takes someone else out of their seat: the host's or an
// admin's call.
//
// @route("POST /api/tables/{table_id}/seat/remove", summary="Remove player", tag="Tables",
//     description="Take someone else out of their seat: the host's or an admin's call.",
//     mcp="remove_player", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) RemovePlayer( c fiber.Ctx , in *removePlayerIn ) ( err error ) {
	body := in.seatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).RemovePlayer( id , security.UserFrom( c ) , viewerFrom( c ).Admin , body.Seat ) )
	return
}

// RenameSeat renames a seat's player at this table only: the host's or an
// admin's call.
//
// @route("POST /api/tables/{table_id}/seat/rename", summary="Rename seat", tag="Tables",
//     description="Give the player in a seat another name at this table only; an empty name gives them their own "
//         "back. The host's or an admin's call.",
//     mcp="rename_seat", call=throughRoute,
// )
func ( handlers *Handlers ) RenameSeat( c fiber.Ctx , in *renameSeatIn ) ( err error ) {
	body := in.renameSeatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).RenameSeat( id , security.UserFrom( c ) , viewerFrom( c ).Admin , body.Seat , body.Name ) )
	return
}

// ShuffleSeatBot gives a bot a new random name, emoji and color.
//
// @route("POST /api/tables/{table_id}/seat/shuffle", summary="Shuffle seat bot", tag="Tables",
//     description="Give the computer player in a seat a new random name, emoji and color.",
//     mcp="shuffle_bot_look", call=throughRoute,
// )
func ( handlers *Handlers ) ShuffleSeatBot( c fiber.Ctx , in *shuffleSeatBotIn ) ( err error ) {
	body := in.seatRequest
	id := c.Params( "table_id" )
	look := tables.BotLook{ Names: handlers.randomBotNames( c ) , Icons: models.BotIcons }
	err = handlers.tableResult( c , id , handlers.hub( c ).ShuffleBot( id , security.UserFrom( c ) , viewerFrom( c ).Admin , body.Seat , look ) )
	return
}

// UnshuffleSeatBot puts back the look a bot had before its last shuffle.
//
// @route("POST /api/tables/{table_id}/seat/unshuffle", summary="Unshuffle seat bot", tag="Tables",
//     description="Put back the name, emoji and color a computer player had before its last shuffle.",
//     mcp="unshuffle_bot_look", call=throughRoute,
// )
func ( handlers *Handlers ) UnshuffleSeatBot( c fiber.Ctx , in *unshuffleSeatBotIn ) ( err error ) {
	body := in.seatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).UnshuffleBot( id , security.UserFrom( c ) , viewerFrom( c ).Admin , body.Seat ) )
	return
}

type botLookRequest struct {
	Seat      int    `json:"seat,omitempty"`
	Icon      string `json:"icon,omitempty"`
	Color     string `json:"color,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// SetSeatBotLook picks a bot's emoji and color by hand.
//
// @route("POST /api/tables/{table_id}/seat/look", summary="Set seat bot look", tag="Tables",
//     description="Pick a computer player's emoji and color, from the ones get_profile_options lists. Empty is the "
//         "plain robot.",
//     mcp="set_bot_look", call=throughRoute,
// )
func ( handlers *Handlers ) SetSeatBotLook( c fiber.Ctx , in *setSeatBotLookIn ) ( err error ) {
	body := in.botLookRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).SetBotLook( id , security.UserFrom( c ) , viewerFrom( c ).Admin , body.Seat , body.Icon , body.Color ) )
	return
}

// RequestTakeover asks the host to let a watcher replace a bot.
//
// @route("POST /api/tables/{table_id}/takeover", summary="Request takeover", tag="Tables",
//     description="Ask the host to let you take over a computer player's seat.",
//     mcp="request_takeover", call=throughRoute,
// )
func ( handlers *Handlers ) RequestTakeover( c fiber.Ctx , in *requestTakeoverIn ) ( err error ) {
	body := in.seatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).RequestSeat( id , security.UserFrom( c ) , body.Seat ) )
	return
}

// @route("POST /api/tables/{table_id}/takeover/cancel", summary="Cancel takeover", tag="Tables",
//     description="Withdraw your request to take over a seat.",
//     mcp="cancel_takeover", call=throughRoute,
// )
func ( handlers *Handlers ) CancelTakeover( c fiber.Ctx , in *cancelTakeoverIn ) ( err error ) {
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).CancelRequest( id , security.UserFrom( c ) ) )
	return
}

// AnswerTakeover is the host's (or an admin's) yes or no.
//
// @route("POST /api/tables/{table_id}/takeover/answer", summary="Answer takeover", tag="Tables",
//     description="Say yes (accept true) or no to user_id, who asked to take over a computer player's seat: the "
//         "host's or an admin's call.",
//     mcp="answer_takeover", call=throughRoute,
// )
func ( handlers *Handlers ) AnswerTakeover( c fiber.Ctx , in *answerTakeoverIn ) ( err error ) {
	body := in.answerRequest
	id := c.Params( "table_id" )
	admin := viewerFrom( c ).Admin
	err = handlers.tableResult( c , id , handlers.hub( c ).AnswerRequest( id , security.UserFrom( c ) , admin , body.UserID , body.Accept ) )
	return
}

// RestartTable starts the game over at the same table: the call of the
// table's creator, its host, or an admin.
//
// @route("POST /api/tables/{table_id}/restart", summary="Restart table", tag="Tables",
//     description="Start the game over with the same players, scores back to zero. The call of the table's creator, "
//         "its host or an admin.",
//     mcp="restart_table", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) RestartTable( c fiber.Ctx , in *restartTableIn ) ( err error ) {
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).Restart( id , security.UserFrom( c ) , viewerFrom( c ).Admin ) )
	return
}

// DeleteTable removes the table for everyone: the call of the table's
// creator, its host, or an admin.
//
// @route("POST /api/tables/{table_id}/delete", summary="Delete table", tag="Tables",
//     description="Remove a table and its game for everyone. The call of the table's creator, its host or an admin.",
//     mcp="delete_table", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) DeleteTable( c fiber.Ctx , in *deleteTableIn ) ( err error ) {
	if delete_err := handlers.hub( c ).Delete( c.Params( "table_id" ) , security.UserFrom( c ) , viewerFrom( c ).Admin ); delete_err != nil {
		err = handlers.tableError( c , delete_err )
		return
	}
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// GetRecord is the game so far, hand by hand and trick by trick, with
// nothing hidden in it: what the game log tab draws.
//
// @route("GET /api/tables/{table_id}/record", summary="Get record", tag="Tables",
//     description="The game so far, hand by hand and trick by trick.",
//     mcp="get_table_record", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetRecord( c fiber.Ctx , in *getRecordIn ) ( err error ) {
	record , record_err := handlers.hub( c ).Record( c.Params( "table_id" ) )
	if record_err != nil {
		err = handlers.tableError( c , record_err )
		return
	}
	err = c.JSON( record )
	return
}

// startRequest names the first dealer: a seat, or random_dealer. With
// neither, whoever pressed Deal deals.
type startRequest struct {
	Dealer       *int   `json:"dealer,omitempty"`
	RandomDealer bool   `json:"random_dealer,omitempty"`
	waitRequest
	CSRFToken    string `json:"csrf_token,omitempty"`
}

// @route("POST /api/tables/{table_id}/start", summary="Play: deal", tag="Tables",
//     description="Deal, once all four seats are filled: the host's call. dealer is the seat that deals first, "
//         "random_dealer draws one, and with neither it is the host. After a finished game this starts a "
//         "rematch. With wait, the answer is your first turn, as wait_for_turn gives it.",
//     mcp="start_table", call=throughRoute,
// )
func ( handlers *Handlers ) StartTable( c fiber.Ctx , in *startTableIn ) ( err error ) {
	body := in.startRequest
	dealer := tables.DealerHost
	if body.RandomDealer {
		dealer = tables.DealerRandom
	} else if body.Dealer != nil {
		dealer = *body.Dealer
		// A seat number only; the two named choices go by their own fields.
		if dealer < 0 { dealer = 4 }
	}
	id := c.Params( "table_id" )
	err = handlers.moveResult( c , id , body.waitRequest , 0 , handlers.hub( c ).Start( id , security.UserFrom( c ) , dealer ) )
	return
}

// @route("POST /api/tables/{table_id}/chat", summary="Chat at table", tag="Tables",
//     description="Say something in a table's chat.",
//     mcp="chat_at_table", call=throughRoute,
// )
func ( handlers *Handlers ) ChatAtTable( c fiber.Ctx , in *chatAtTableIn ) ( err error ) {
	body := in.chatRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).Chat( id , security.UserFrom( c ) , body.Text ) )
	return
}

// EditChatAtTable and DeleteChatAtTable change one of the caller's own
// lines in a table's chat -- or anyone's, for the owner.
//
// @route("POST /api/tables/{table_id}/chat/{seq}/edit", summary="Edit chat at table", tag="Tables",
//     description="Change the text of a line you wrote in a table's chat.",
//     mcp="edit_table_chat", call=throughRoute,
// )
func ( handlers *Handlers ) EditChatAtTable( c fiber.Ctx , in *editChatAtTableIn ) ( err error ) {
	body := in.chatRequest
	seq , ok := chatSeq( c )
	if ok == false {
		err = badRequest( c , "no_such_message" )
		return
	}
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).EditChat( id , security.UserFrom( c ) , handlers.isOwner( c ) , seq , body.Text ) )
	return
}

// @route("POST /api/tables/{table_id}/chat/{seq}/delete", summary="Delete chat at table", tag="Tables",
//     description="Delete a line you wrote in a table's chat.",
//     mcp="delete_table_chat", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) DeleteChatAtTable( c fiber.Ctx , in *deleteChatAtTableIn ) ( err error ) {
	seq , ok := chatSeq( c )
	if ok == false {
		err = badRequest( c , "no_such_message" )
		return
	}
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).DeleteChat( id , security.UserFrom( c ) , handlers.isOwner( c ) , seq ) )
	return
}

// InviteToSeat is the admin "create user" flow aimed at one empty chair:
// create the account, mint its one-time login link, and hold the seat for
// it. Admins can always do it; anyone else only if an admin switched on
// can_invite for them.
//
// The new account is always a plain user. Inviting is bringing a friend to
// the table, not handing out the keys to the server.
//
// @route("POST /api/tables/{table_id}/invite", summary="Invite to seat", tag="Tables", access=SESSION_ONLY,
// )
func ( handlers *Handlers ) InviteToSeat( c fiber.Ctx , in *inviteToSeatIn ) ( err error ) {
	body := in.inviteRequest
	inviter := security.UserFrom( c )
	if inviter.MayInvite() == false {
		err = handlers.tableError( c , tables.ErrCannotInvite )
		return
	}
	if models.ValidDisplayName( body.DisplayName ) == false {
		err = badRequest( c , "display name must be 1-80 characters" )
		return
	}
	id := c.Params( "table_id" )
	if reserve_err := handlers.hub( c ).CanReserve( id , body.Seat ); reserve_err != nil {
		err = handlers.tableError( c , reserve_err )
		return
	}

	invitee , create_err := models.CreateUser( handlers.store( c ) , body.DisplayName , models.RoleUser )
	if create_err != nil {
		err = serverError( c , nil )
		return
	}
	credential , _ , token_err := models.IssueLoginLink( handlers.store( c ) , invitee.ID , models.LoginLinkOptions{ MaxUses: 1 , TTL: handlers.cfg().LoginTokenTTL } )
	if token_err != nil {
		err = serverError( c , token_err )
		return
	}
	if reserve_err := handlers.hub( c ).Reserve( id , body.Seat , invitee ); reserve_err != nil {
		// Someone took the seat in the instant between the check and now.
		// The account and link still work; they just arrive without a seat.
		err = handlers.tableError( c , reserve_err )
		return
	}

	err = c.Status( fiber.StatusCreated ).JSON( fiber.Map{
		"user_id":            invitee.ID,
		"login_path":         "/login/" + credential,
		"expires_in_seconds": int( handlers.cfg().LoginTokenTTL.Seconds() ),
	} )
	return
}

// AssignSeat holds an empty chair for someone who already has an account,
// the way an invite does for a new one. No account is created, so the
// table's host may do it as well as anyone allowed to invite.
//
// @route("POST /api/tables/{table_id}/assign", summary="Assign seat", tag="Tables",
//     description="Hold an empty seat for someone who already has an account (list_team has the ids). For the host, "
//         "and anyone allowed to invite.",
//     mcp="assign_seat", call=throughRoute,
// )
func ( handlers *Handlers ) AssignSeat( c fiber.Ctx , in *assignSeatIn ) ( err error ) {
	body := in.assignRequest
	id := c.Params( "table_id" )
	caller := security.UserFrom( c )
	if caller.MayInvite() == false && handlers.hub( c ).AdminAt( id , caller , viewerFrom( c ).Admin ) == false && handlers.hub( c ).IsHost( id , caller.ID ) == false {
		err = handlers.tableError( c , tables.ErrCannotInvite )
		return
	}
	invitee := handlers.hub( c ).Person( body.UserID )
	if invitee == nil || invitee.Disabled() {
		err = badRequest( c , "no_such_user" )
		return
	}
	err = handlers.tableResult( c , id , handlers.hub( c ).Reserve( id , body.Seat , invitee ) )
	return
}
