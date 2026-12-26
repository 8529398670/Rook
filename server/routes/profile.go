package routes

import (
	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	game "rook/server/game"
	models "rook/server/models"
	security "rook/server/security"
)

// A player's own look, sign-in PIN, and the level of the bots they add.

type avatarRequest struct {
	Icon      string `json:"icon,omitempty"`
	Color     string `json:"color,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}


// GetProfileOptions lists the icons and colors a player may pick from. The
// server is the authority on the list because it validates the choice.
//
// @route("GET /api/profile/options", summary="Get profile options", tag="Account",
//     description="The icons and colors a player, or a computer player, may have.",
//     mcp="get_profile_options", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetProfileOptions( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	err = c.JSON( fiber.Map{ "icons": models.Icons , "colors": models.Colors } )
	return
}

// refreshTables shows a renamed or re-iconed player at their tables at once.
func ( handlers *Handlers ) refreshTables( c fiber.Ctx , user_id uint64 ) {
	if user , get_err := models.GetUser( handlers.store( c ) , user_id ); get_err == nil {
		handlers.hub( c ).RefreshUser( user )
	}
}

// @route("POST /api/account/avatar", summary="Set avatar", tag="Account",
//     description="Pick your icon and color, from the ones get_profile_options lists.",
//     mcp="set_avatar", call=throughRoute,
// )
func ( handlers *Handlers ) SetAvatar( c fiber.Ctx , in *setAvatarIn ) ( err error ) {
	body := in.avatarRequest
	user := security.UserFrom( c )
	if models.SetUserAvatar( handlers.store( c ) , user.ID , body.Icon , body.Color ) != nil {
		err = badRequest( c , "bad_avatar" )
		return
	}
	handlers.refreshTables( c , user.ID )
	err = c.JSON( fiber.Map{ "ok": true , "icon": body.Icon , "color": body.Color } )
	return
}

type botLevelRequest struct {
	Level     string `json:"level,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// botLevelOf is the level the Add bot picker starts on for user.
func botLevelOf( user *models.User ) ( level string ) {
	parsed , _ := game.ParseLevel( user.BotLevel )
	level = string( parsed )
	return
}

// SetBotLevel saves the player's default level for the bots they add.
//
// @route("POST /api/account/bot-level", summary="Set bot level", tag="Account",
//     description="Your default level for the computer players you add: easy, normal, skilled, hard, expert or "
//         "master.",
//     mcp="set_my_bot_level", call=throughRoute,
// )
func ( handlers *Handlers ) SetBotLevel( c fiber.Ctx , in *setBotLevelIn ) ( err error ) {
	body := in.botLevelRequest
	if _ , ok := game.ParseLevel( body.Level ); ok == false || body.Level == "" {
		err = badRequest( c , string( game.ErrBadLevel ) )
		return
	}
	user := security.UserFrom( c )
	if models.SetUserBotLevel( handlers.store( c ) , user.ID , body.Level ) != nil {
		err = serverError( c , nil )
		return
	}
	err = c.JSON( fiber.Map{ "ok": true , "bot_level": body.Level } )
	return
}

// SetAutoPlayLevel saves the level auto play plays the player's cards at. A
// table where their auto play is already on switches over at their next move.
//
// @route("POST /api/account/auto-play-level", summary="Set auto play level", tag="Account",
//     description="The level auto play plays your cards at: easy, normal, skilled, hard, expert or master.",
//     mcp="set_my_auto_play_level", call=throughRoute,
// )
func ( handlers *Handlers ) SetAutoPlayLevel( c fiber.Ctx , in *setAutoPlayLevelIn ) ( err error ) {
	body := in.botLevelRequest
	if _ , ok := game.ParseLevel( body.Level ); ok == false || body.Level == "" {
		err = badRequest( c , string( game.ErrBadLevel ) )
		return
	}
	user := security.UserFrom( c )
	if models.SetUserAutoPlayLevel( handlers.store( c ) , user.ID , body.Level ) != nil {
		err = serverError( c , nil )
		return
	}
	handlers.refreshTables( c , user.ID )
	err = c.JSON( fiber.Map{ "ok": true , "auto_play_level": body.Level } )
	return
}

// SetHintLevel saves the level the hint button suggests at for the player.
//
// @route("POST /api/account/hint-level", summary="Set hint level", tag="Account",
//     description="The level hints are given to you at: easy, normal, skilled, hard, expert or master.",
//     mcp="set_my_hint_level", call=throughRoute,
// )
func ( handlers *Handlers ) SetHintLevel( c fiber.Ctx , in *setHintLevelIn ) ( err error ) {
	body := in.botLevelRequest
	if _ , ok := game.ParseLevel( body.Level ); ok == false || body.Level == "" {
		err = badRequest( c , string( game.ErrBadLevel ) )
		return
	}
	user := security.UserFrom( c )
	if models.SetUserHintLevel( handlers.store( c ) , user.ID , body.Level ) != nil {
		err = serverError( c , nil )
		return
	}
	err = c.JSON( fiber.Map{ "ok": true , "hint_level": body.Level } )
	return
}

type partnerBotOutbidsRequest struct {
	On        bool   `json:"on,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

// SetPartnerBotOutbids saves whether the player's bot partner may keep
// raising them once both opponents have passed. Their open tables follow
// the change at once.
//
// @route("POST /api/account/partner-bot-outbids", summary="Set partner bot outbids", tag="Account",
//     description="Whether a computer partner may keep raising your bid once both opponents have passed.",
//     mcp="set_partner_bot_outbids", call=throughRoute,
// )
func ( handlers *Handlers ) SetPartnerBotOutbids( c fiber.Ctx , in *setPartnerBotOutbidsIn ) ( err error ) {
	body := in.partnerBotOutbidsRequest
	user := security.UserFrom( c )
	if models.SetUserPartnerBotOutbids( handlers.store( c ) , user.ID , body.On ) != nil {
		err = serverError( c , nil )
		return
	}
	handlers.refreshTables( c , user.ID )
	err = c.JSON( fiber.Map{ "ok": true , "partner_bot_outbids": body.On } )
	return
}

