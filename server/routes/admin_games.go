package routes

import (
	strconv "strconv"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"

	botnames "rook/server/botnames"
	models "rook/server/models"
	security "rook/server/security"
	tables "rook/server/tables"
)

// Admin powers over games: step back and forth through a table's moves, put
// it on hold, decide who may see every hand, and the app-wide game settings.
// All of these but the trick pause (open to anyone seated) are registered under RequireAdmin. Sign-up links, which
// anyone allowed to invite may make, are in signup_links.go.

type resetRequest struct {
	To        int    `json:"to,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type observersRequest struct {
	SeeAll    bool   `json:"see_all,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type settingsRequest struct {
	models.AppSettings
	CSRFToken string `json:"csrf_token,omitempty"`
}

type trickPauseRequest struct {
	MS        int    `json:"ms,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type tablePowersRequest struct {
	tables.TablePowers
	CSRFToken string `json:"csrf_token,omitempty"`
}

type setCanUndoRequest struct {
	CanUndo   bool   `json:"can_undo,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type setCanReshuffleRequest struct {
	CanReshuffle bool   `json:"can_reshuffle,omitempty"`
	CSRFToken    string `json:"csrf_token,omitempty"`
}

type setCanHintRequest struct {
	CanHint   bool   `json:"can_hint,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// @route("GET /api/tables/{table_id}/history", summary="Get history", tag="Tables", use=[handlers.RequireRewind],
//     description="The moves of a table's game, to step through with undo_move, redo_move and reset_table_to. For an "
//         "admin, or a player allowed to undo at a table that allows it.",
//     mcp="get_table_history", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetHistory( c fiber.Ctx , in *getHistoryIn ) ( err error ) {
	history , history_err := handlers.hub( c ).History( c.Params( "table_id" ) )
	if history_err != nil {
		err = handlers.tableError( c , history_err )
		return
	}
	err = c.JSON( history )
	return
}

// historyStep runs one of undo / redo / resume, which take no arguments.
func ( handlers *Handlers ) historyStep( c fiber.Ctx , step func( id string ) error ) ( err error ) {
	var body csrfOnlyRequest
	if ok , decode_err := handlers.decode( c , &body , func() string { return body.CSRFToken } ); ok == false {
		err = decode_err
		return
	}
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , step( id ) )
	return
}

// @route("POST /api/tables/{table_id}/undo", summary="Undo", tag="Tables", use=[handlers.RequireRewind],
//     description="Take the last move back. The game is held until resume_table.",
//     mcp="undo_move", call=throughRoute,
// )
func ( handlers *Handlers ) Undo( c fiber.Ctx , in *undoIn ) ( err error ) {
	err = handlers.historyStep( c , handlers.hub( c ).Undo )
	return
}

// @route("POST /api/tables/{table_id}/redo", summary="Redo", tag="Tables", use=[handlers.RequireRewind],
//     description="Play the next undone move again.",
//     mcp="redo_move", call=throughRoute,
// )
func ( handlers *Handlers ) Redo( c fiber.Ctx , in *redoIn ) ( err error ) {
	err = handlers.historyStep( c , handlers.hub( c ).Redo )
	return
}

// @route("POST /api/tables/{table_id}/resume", summary="Resume", tag="Tables", use=[handlers.RequireRewind],
//     description="Let a held game go on from the move it stands at.",
//     mcp="resume_table", call=throughRoute,
// )
func ( handlers *Handlers ) Resume( c fiber.Ctx , in *resumeIn ) ( err error ) {
	err = handlers.historyStep( c , handlers.hub( c ).Resume )
	return
}

// @route("POST /api/tables/{table_id}/reset", summary="Reset to", tag="Tables", use=[handlers.RequireRewind],
//     description="Put the game back to how it stood after its first `to` moves. It is held until resume_table.",
//     mcp="reset_table_to", call=throughRoute,
// )
func ( handlers *Handlers ) ResetTo( c fiber.Ctx , in *resetToIn ) ( err error ) {
	body := in.resetRequest
	id := c.Params( "table_id" )
	err = handlers.tableResult( c , id , handlers.hub( c ).ResetTo( id , body.To ) )
	return
}

// @route("POST /api/tables/{table_id}/observers", summary="Set table observers", tag="Tables", role=ADMIN,
//     description="Whether people watching this table may see every hand.",
//     mcp="admin_set_table_observers", call=throughRoute,
// )
func ( handlers *Handlers ) SetTableObservers( c fiber.Ctx , in *setTableObserversIn ) ( err error ) {
	body := in.observersRequest
	id := c.Params( "table_id" )
	if handlers.hub( c ).AdminAt( id , security.UserFrom( c ) , true ) == false {
		err = handlers.tableError( c , tables.ErrNotHost )
		return
	}
	err = handlers.tableResult( c , id , handlers.hub( c ).SetObserversSeeAll( id , body.SeeAll ) )
	return
}

// SetTableTrickPause is the table's creator or host (or an admin) choosing
// this table's pause after a finished trick; 0 goes back to the app-wide
// default.
//
// @route("POST /api/tables/{table_id}/trick-pause", summary="Set table trick pause", tag="Tables",
//     description="How long a finished trick stays on this table, in milliseconds: 500, 800, 1100, 1500, 2000, 2500, "
//         "3000, 4000 or 5000, or 0 for the app's default.",
//     mcp="set_table_trick_pause", call=throughRoute,
// )
func ( handlers *Handlers ) SetTableTrickPause( c fiber.Ctx , in *setTableTrickPauseIn ) ( err error ) {
	body := in.trickPauseRequest
	id := c.Params( "table_id" )
	actor := security.ActorFrom( c )
	var user *models.User
	if actor != nil && handlers.hub( c ).AdminAt( id , actor.User , actor.IsAdmin() ) == false { user = actor.User }
	err = handlers.tableResult( c , id , handlers.hub( c ).SetTrickPause( id , user , body.MS ) )
	return
}

// SetTablePowers is the table's creator or host (or an admin) switching
// reshuffles, hints and undo on or off at this table. Each is off for a new
// table, and a player still needs the power on their account to use it.
// Fields left out stay as they are.
//
// @route("POST /api/tables/{table_id}/powers", summary="Set table powers", tag="Tables",
//     description="Allow or stop reshuffles, hints and undo at this table. Players still need the power on their "
//         "account; what is left out stays as it is. For the table's creator, its host or an admin.",
//     mcp="set_table_powers", call=throughRoute,
// )
func ( handlers *Handlers ) SetTablePowers( c fiber.Ctx , in *setTablePowersIn ) ( err error ) {
	body := in.tablePowersRequest
	id := c.Params( "table_id" )
	actor := security.ActorFrom( c )
	var user *models.User
	if actor != nil && handlers.hub( c ).AdminAt( id , actor.User , actor.IsAdmin() ) == false { user = actor.User }
	err = handlers.tableResult( c , id , handlers.hub( c ).SetTablePowers( id , user , body.TablePowers ) )
	return
}

// settingsResponse is the app-wide settings, plus what the Game settings
// screen needs to offer the names file: where it is, and how many names it
// had (0 when it is missing or unreadable).
type settingsResponse struct {
	models.AppSettings
	BotNamesFile      string `json:"bot_names_file"`
	BotNamesAvailable int    `json:"bot_names_available"`
	BotNamesDefault   int    `json:"bot_names_default_top"`
}

func ( handlers *Handlers ) settingsResult( c fiber.Ctx ) ( err error ) {
	err = c.JSON( settingsResponse{
		AppSettings:       handlers.hub( c ).Settings(),
		BotNamesFile:      handlers.cfg().BotNamesFile,
		BotNamesAvailable: len( handlers.FileBotNames ),
		BotNamesDefault:   botnames.DefaultTop,
	} )
	return
}

// @route("GET /api/admin/settings", summary="Get settings", tag="Admin", role=INSTANCE_ADMIN,
//     description="The game settings for the whole app: chat, watching, house rules and what a new account starts "
//         "with. For the owner and instance admins.",
// )
func ( handlers *Handlers ) GetSettings( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	err = handlers.settingsResult( c )
	return
}

// @route("POST /api/admin/settings", summary="Save settings", tag="Admin", role=INSTANCE_ADMIN,
//     description="Replace every game setting: read them, change what you want and send them all back. For "
//         "the owner and instance admins.",
// )
func ( handlers *Handlers ) SaveSettings( c fiber.Ctx , in *saveSettingsIn ) ( err error ) {
	body := in.settingsRequest
	if models.ValidTrickPause( body.TrickPauseMS ) == false {
		err = badRequest( c , "bad_trick_pause" )
		return
	}
	if models.ValidRookRank( body.RookRank ) == false || models.ValidBotNames( body.BotNames , body.BotNamesTop ) == false {
		err = badRequest( c , "bad_options" )
		return
	}
	if models.ValidNewUserLevel( body.NewUserHintLevel ) == false ||
		models.ValidNewUserLevel( body.NewUserBotLevel ) == false ||
		models.ValidNewUserLevel( body.NewUserAutoPlayLevel ) == false {
		err = badRequest( c , "bad_options" )
		return
	}
	if handlers.hub( c ).SetSettings( body.AppSettings ) != nil {
		err = serverError( c , nil )
		return
	}
	err = handlers.settingsResult( c )
	return
}

// @route("POST /api/admin/users/{user_id}/can-hint", summary="Set user can hint", tag="Admin", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Let a player use hints, or stop them.",
//     mcp="admin_set_user_can_hint", call=throughRoute,
// )
func ( handlers *Handlers ) SetUserCanHint( c fiber.Ctx , in *setUserCanHintIn ) ( err error ) {
	body := in.setCanHintRequest
	user_id , parse_err := strconv.ParseUint( c.Params( "user_id" ) , 10 , 64 )
	if parse_err != nil {
		err = badRequest( c , "invalid user id" )
		return
	}
	if models.SetUserCanHint( handlers.store( c ) , user_id , body.CanHint ) != nil {
		err = notFound( c , "no such user" )
		return
	}
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// SetUserCanUndo switches a player's power to step through the moves of the
// games they sit in. Their open tables are refreshed so the controls appear
// or go at once.
//
// @route("POST /api/admin/users/{user_id}/can-undo", summary="Set user can undo", tag="Admin", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Let a player step through the moves of the games they sit in, or stop them.",
//     mcp="admin_set_user_can_undo", call=throughRoute,
// )
func ( handlers *Handlers ) SetUserCanUndo( c fiber.Ctx , in *setUserCanUndoIn ) ( err error ) {
	body := in.setCanUndoRequest
	user_id , parse_err := strconv.ParseUint( c.Params( "user_id" ) , 10 , 64 )
	if parse_err != nil {
		err = badRequest( c , "invalid user id" )
		return
	}
	if models.SetUserCanUndo( handlers.store( c ) , user_id , body.CanUndo ) != nil {
		err = notFound( c , "no such user" )
		return
	}
	handlers.refreshTables( c , user_id )
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// SetUserCanReshuffle switches a player's power to deal a hand again before
// they bid. Their open tables are refreshed so the button appears or goes.
//
// @route("POST /api/admin/users/{user_id}/can-reshuffle", summary="Set user can reshuffle", tag="Admin", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Let a player deal a hand again before they bid, or stop them.",
//     mcp="admin_set_user_can_reshuffle", call=throughRoute,
// )
func ( handlers *Handlers ) SetUserCanReshuffle( c fiber.Ctx , in *setUserCanReshuffleIn ) ( err error ) {
	body := in.setCanReshuffleRequest
	user_id , parse_err := strconv.ParseUint( c.Params( "user_id" ) , 10 , 64 )
	if parse_err != nil {
		err = badRequest( c , "invalid user id" )
		return
	}
	if models.SetUserCanReshuffle( handlers.store( c ) , user_id , body.CanReshuffle ) != nil {
		err = notFound( c , "no such user" )
		return
	}
	handlers.refreshTables( c , user_id )
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// RequireAccountAdmin guards the routes that run other people's accounts
// (Rook's player powers): any admin may act, on the template's ladder --
// nobody acts on the owner's account or seat, and only the owner (or an
// instance admin, on admins below them) acts on another admin's
// (models.MayActOn). A route without a {user_id} needs only the admin role.
func ( handlers *Handlers ) RequireAccountAdmin( c fiber.Ctx ) ( err error ) {
	actor := security.ActorFrom( c )
	if actor == nil || actor.IsAdmin() == false {
		err = apidoc.Refuse( c , fiber.StatusForbidden , "forbidden" , apidoc.CodeNotAdmin )
		return
	}
	raw := c.Params( "user_id" )
	if raw == "" {
		err = c.Next()
		return
	}
	user_id , parse_err := strconv.ParseUint( raw , 10 , 64 )
	if parse_err != nil {
		err = badRequest( c , "invalid user id" )
		return
	}
	if refused := actOnRefusal( models.MayActOn( handlers.store( c ) , actor.User.ID , user_id ) , "change" ); refused != nil {
		err = refused.send( c )
		return
	}
	err = c.Next()
	return
}

// isOwner answers whether the caller runs this instance: the owner (in
// person, as the seat) or an instance admin. They set the game settings,
// delete games from the history and edit anyone's chat line.
func ( handlers *Handlers ) isOwner( c fiber.Ctx ) ( result bool ) {
	result = security.IsInstanceAdmin( c )
	return
}

// RequireRewind guards a table's move history: undo, redo, reset, resume.
// Admins may use it at any table; a player an admin gave can_undo to, only
// at a table they are sitting at whose owner allows undo.
func ( handlers *Handlers ) RequireRewind( c fiber.Ctx ) ( err error ) {
	actor := security.ActorFrom( c )
	allowed := actor != nil && handlers.hub( c ).MayUseHistory( c.Params( "table_id" ) , actor.User , actor.IsAdmin() )
	if allowed == false {
		err = apidoc.Refuse( c , fiber.StatusForbidden , "forbidden" , apidoc.CodeNotAdmin )
		return
	}
	err = c.Next()
	return
}
