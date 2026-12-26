package routes

import (
	bufio "bufio"
	strconv "strconv"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	security "rook/server/security"
	tables "rook/server/tables"
)

// The global chat and the "online now" list: one snapshot, one stream, one
// way to talk. Any signed-in player. The stream is opened by every signed-in
// page and kept for as long as it is up, which is what puts someone on the
// online list (see tables/global.go).

type globalChatRequest struct {
	Text      string `json:"text,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// @route("GET /api/global", summary="Get global", tag="Global chat",
//     description="The chat everyone shares, who is online, your direct messages and your invitations.",
//     mcp="get_global", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetGlobal( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	err = c.JSON( handlers.hub( c ).GlobalFor( security.UserFrom( c ).ID ) )
	return
}

// @route("GET /api/global/events", summary="Global events", tag="Global chat",
//     mcp_http="A stream of events, which an MCP reply cannot carry; get_global gives the same picture.",
// )
func ( handlers *Handlers ) GlobalEvents( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	user_id := security.UserFrom( c ).ID
	hub := handlers.hub( c )
	lifetime := handlers.cfg().EventStreamLifetime
	// A view link's stream does not bring the account it shows online.
	var subscriber *tables.Subscriber
	if actor := security.ActorFrom( c ); actor != nil && actor.Viewing() {
		subscriber = hub.WatchGlobal( user_id )
	} else {
		subscriber = hub.SubscribeGlobal( user_id )
	}

	prepareStream( c )
	err = c.SendStreamWriter( func( writer *bufio.Writer ) {
		defer hub.UnsubscribeGlobal( subscriber )
		streamLoop( writer , hub , subscriber , lifetime , func() bool {
			return writeEvent( writer , "global" , hub.GlobalFor( user_id ) )
		} )
	} )
	return
}

// @route("POST /api/global/chat", summary="Global chat", tag="Global chat",
//     description="Say something in the chat everyone shares.",
//     mcp="send_global_chat", call=throughRoute,
// )
func ( handlers *Handlers ) GlobalChat( c fiber.Ctx , in *globalChatIn ) ( err error ) {
	body := in.globalChatRequest
	if chat_err := handlers.hub( c ).GlobalChat( security.UserFrom( c ) , body.Text ); chat_err != nil {
		err = handlers.tableError( c , chat_err )
		return
	}
	err = c.JSON( handlers.hub( c ).GlobalFor( security.UserFrom( c ).ID ) )
	return
}

// chatSeq reads the :seq of a chat line from the path.
func chatSeq( c fiber.Ctx ) ( seq int , ok bool ) {
	seq , parse_err := strconv.Atoi( c.Params( "seq" ) )
	ok = parse_err == nil && seq > 0
	return
}

// EditGlobalChat and DeleteGlobalChat change one of the caller's own lines,
// or anyone's for the owner.
//
// @route("POST /api/global/chat/{seq}/edit", summary="Edit global chat", tag="Global chat",
//     description="Change the text of a line you wrote in the shared chat.",
//     mcp="edit_global_chat", call=throughRoute,
// )
func ( handlers *Handlers ) EditGlobalChat( c fiber.Ctx , in *editGlobalChatIn ) ( err error ) {
	body := in.globalChatRequest
	seq , ok := chatSeq( c )
	if ok == false {
		err = badRequest( c , "no_such_message" )
		return
	}
	if chat_err := handlers.hub( c ).EditGlobalChat( security.UserFrom( c ) , handlers.isOwner( c ) , seq , body.Text ); chat_err != nil {
		err = handlers.tableError( c , chat_err )
		return
	}
	err = c.JSON( handlers.hub( c ).GlobalFor( security.UserFrom( c ).ID ) )
	return
}

// @route("POST /api/global/chat/{seq}/delete", summary="Delete global chat", tag="Global chat",
//     description="Delete a line you wrote in the shared chat.",
//     mcp="delete_global_chat", destructive=True, call=throughRoute,
// )
func ( handlers *Handlers ) DeleteGlobalChat( c fiber.Ctx , in *deleteGlobalChatIn ) ( err error ) {
	seq , ok := chatSeq( c )
	if ok == false {
		err = badRequest( c , "no_such_message" )
		return
	}
	if chat_err := handlers.hub( c ).DeleteGlobalChat( security.UserFrom( c ) , handlers.isOwner( c ) , seq ); chat_err != nil {
		err = handlers.tableError( c , chat_err )
		return
	}
	err = c.JSON( handlers.hub( c ).GlobalFor( security.UserFrom( c ).ID ) )
	return
}

// Activity tells the server the caller is using the app, so they do not show
// as idle. Open pages send it on a click, tap, key or scroll, at most once a
// minute.
//
// @route("POST /api/activity", summary="Report activity", tag="Global chat",
//     mcp_http="An open page's sign that someone is at it; an agent has none to give.",
// )
func ( handlers *Handlers ) Activity( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	handlers.hub( c ).Touch( security.UserFrom( c ).ID )
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// PlayerPresence is what the player menu shows: whether someone is online,
// and whether -- and since when -- they have been idle (no activity for five
// minutes).
//
// @route("GET /api/players/{user_id}/presence", summary="Player presence", tag="Global chat",
//     description="Whether a player is online, and whether and since when they have been idle.",
//     mcp="get_player_presence", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) PlayerPresence( c fiber.Ctx , in *dmUserIn ) ( err error ) {
	other , ok := dmUser( c )
	if ok == false {
		err = badRequest( c , "no_such_user" )
		return
	}
	presence := tables.Presence{}
	if user := handlers.hub( c ).Person( other ); user != nil && user.Disabled() == false {
		presence = handlers.hub( c ).PresenceOf( other )
	}
	err = c.JSON( presence )
	return
}
