package routes

import (
	strconv "strconv"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	logs "rook/server/logs"
	models "rook/server/models"
	security "rook/server/security"
)

// Rook's own account routes, beside the template's in account.go and
// admin.go.

type setCanInviteRequest struct {
	CanInvite bool   `json:"can_invite"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type setUserCanInviteIn struct {
	pathUserID
	setCanInviteRequest
}

// DeleteMyAccount deletes your own account for good: the account, every way
// to sign in as it, and its seats at open tables. The owner's seat and the
// last admin standing cannot. Session only: an API key must not be able to
// delete the account it belongs to.
//
// @route("POST /api/account/delete", summary="Delete my account", tag="Account", access=SESSION_ONLY,
// )
func ( handlers *Handlers ) DeleteMyAccount( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	store := handlers.store( c )
	user := security.UserFrom( c )
	owner_id , owner_err := models.OwnerID( store )
	if owner_err != nil {
		err = serverError( c , owner_err )
		return
	}
	if user.IsSeat() || user.ID == owner_id {
		err = apidoc.Refuse( c , fiber.StatusBadRequest , "owner" , apidoc.CodeOwnerProtected )
		return
	}
	if user.IsAdmin() && user.Disabled() == false {
		admins , count_err := models.CountActiveAdmins( store )
		if count_err != nil {
			err = serverError( c , count_err )
			return
		}
		if admins <= 1 {
			err = badRequest( c , "last_admin" )
			return
		}
	}
	// Actor 0: the checks above are the rules for deleting yourself; the
	// ladder's "nobody deletes themselves" is for deleting other people.
	if _ , delete_err := models.DeleteUser( store , user.ID , 0 ); delete_err != nil {
		err = serverError( c , delete_err )
		return
	}
	handlers.hub( c ).ForgetUser( user.ID )
	handlers.audit( c , logs.KindAdmin , "own account deleted" , fiber.Map{ "user_id": user.ID } )
	handlers.Guard.ClearSessionCookie( c )
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// SetUserCanInvite hands one person the ability to bring new players in from
// a table's empty seat (see InviteToSeat) and to make sign-up links. Admins
// can always invite, so the flag only means anything on a plain player.
//
// @route("POST /api/admin/users/{user_id}/can-invite", summary="Set user can invite", tag="Admin", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Let a player bring new people in, from an empty seat or with sign-up links, or stop them.",
//     mcp="admin_set_user_can_invite", call=throughRoute,
// )
func ( handlers *Handlers ) SetUserCanInvite( c fiber.Ctx , in *setUserCanInviteIn ) ( err error ) {
	user_id , parse_err := strconv.ParseUint( c.Params( "user_id" ) , 10 , 64 )
	if parse_err != nil {
		err = badRequest( c , "invalid user id" )
		return
	}
	if _ , get_err := models.GetUser( handlers.store( c ) , user_id ); get_err != nil {
		err = notFound( c , "no such user" )
		return
	}
	if set_err := models.SetUserCanInvite( handlers.store( c ) , user_id , in.CanInvite ); set_err != nil {
		err = serverError( c , set_err )
		return
	}
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// AdminSetAvatar picks someone's icon and color for them.
//
// @route("POST /api/admin/users/{user_id}/avatar", summary="Admin set avatar", tag="Admin", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Pick someone's icon and color for them, from the ones get_profile_options lists.",
//     mcp="admin_set_user_avatar", call=throughRoute,
// )
func ( handlers *Handlers ) AdminSetAvatar( c fiber.Ctx , in *adminSetAvatarIn ) ( err error ) {
	user_id , parse_err := strconv.ParseUint( c.Params( "user_id" ) , 10 , 64 )
	if parse_err != nil {
		err = badRequest( c , "invalid user id" )
		return
	}
	if _ , get_err := models.GetUser( handlers.store( c ) , user_id ); get_err != nil {
		err = notFound( c , "no such user" )
		return
	}
	if models.SetUserAvatar( handlers.store( c ) , user_id , in.Icon , in.Color ) != nil {
		err = badRequest( c , "bad_avatar" )
		return
	}
	handlers.refreshTables( c , user_id )
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}
