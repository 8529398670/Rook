package routes

import (
	strconv "strconv"

	fiber "github.com/gofiber/fiber/v3"

	security "rook/server/security"
)

// The game history: every finished or abandoned game, open to any signed-in
// player; only the owner may delete one. See tables/archive.go for what is
// kept and when.

const (
	gamesPageDefault = 50
	gamesPageMax     = 200
)

// @route("GET /api/games", summary="List games", tag="Games",
//     description="Finished games, a page at a time; more says whether there are others after these.",
//     mcp="list_games", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) ListGames( c fiber.Ctx , in *listGamesIn ) ( err error ) {
	offset , offset_err := strconv.Atoi( c.Query( "offset" , "0" ) )
	if offset_err != nil || offset < 0 { offset = 0 }
	limit , limit_err := strconv.Atoi( c.Query( "limit" , "0" ) )
	if limit_err != nil || limit <= 0 { limit = gamesPageDefault }
	if limit > gamesPageMax { limit = gamesPageMax }

	games , list_err := handlers.hub( c ).Games( offset , limit+1 )
	if list_err != nil {
		err = serverError( c , nil )
		return
	}
	more := len( games ) > limit
	if more { games = games[ :limit ] }
	err = c.JSON( fiber.Map{ "games": games , "more": more } )
	return
}

// @route("GET /api/games/{game_id}", summary="Get game", tag="Games",
//     description="One finished game from the history.",
//     mcp="get_game", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetGame( c fiber.Ctx , in *getGameIn ) ( err error ) {
	entry , get_err := handlers.hub( c ).Game( c.Params( "game_id" ) )
	if get_err != nil {
		err = handlers.tableError( c , get_err )
		return
	}
	err = c.JSON( entry )
	return
}

// DeleteGame removes a game from the history. Registered behind RequireInstanceAdmin: the owner or an instance admin.
// With instances linked, an instance admin removes their own instance's copy
// and the owner every copy.
//
// @route("POST /api/games/{game_id}/delete", summary="Delete game", tag="Games", role=INSTANCE_ADMIN,
//     description="Remove a finished game from the history for good. For the owner and instance admins.",
// )
func ( handlers *Handlers ) DeleteGame( c fiber.Ctx , in *deleteGameIn ) ( err error ) {
	remove := handlers.hub( c ).DeleteGame
	if security.UserFrom( c ).IsSeat() { remove = handlers.hub( c ).DeleteGameEverywhere }
	if delete_err := remove( c.Params( "game_id" ) ); delete_err != nil {
		err = handlers.tableError( c , delete_err )
		return
	}
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}
