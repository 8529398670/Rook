package routes

import (
	fiber "github.com/gofiber/fiber/v3"

	logs "rook/server/logs"
	models "rook/server/models"
	security "rook/server/security"
	tables "rook/server/tables"
)

// Join links: every table has one. Opening it signed in takes a free seat.
// Opening it signed out shows the table's name and either a "your name" box
// -- when an admin has allowed sign-up through join links -- or a note to ask
// for a login link.

type joinSignupRequest struct {
	DisplayName string `json:"display_name,omitempty"`
}

// GetJoin is public: it says what the link leads to and what the visitor
// can do about it, and nothing about the cards.
//
// @route("GET /api/table-join/{code}", summary="Get join", tag="Join", access=PUBLIC,
// )
func ( handlers *Handlers ) GetJoin( c fiber.Ctx , in *getJoinIn ) ( err error ) {
	id , code_err := handlers.tableByCode( c , false )
	if code_err != nil {
		err = handlers.tableError( c , code_err )
		return
	}
	view , view_err := handlers.hub( c ).View( id , tables.Viewer{} , tables.ViewOptions{} )
	if view_err != nil {
		err = handlers.tableError( c , view_err )
		return
	}
	open_seats , bot_seats := 0 , 0
	for _ , seat := range view.Seats {
		switch seat.Kind {
		case tables.KindEmpty:
			open_seats++
		case tables.KindBot:
			bot_seats++
		}
	}
	err = c.JSON( fiber.Map{
		"name":           view.Name,
		"status":         view.Status,
		"open_seats":     open_seats,
		"bot_seats":      bot_seats,
		"signup_allowed": handlers.hub( c ).Settings().AllowJoinSignup,
		"signed_in":      security.ActorFrom( c ) != nil,
	} )
	return
}

// JoinTable is for someone signed in: sit at the first free seat, if any.
//
// @route("POST /api/table-join/{code}", summary="Join table", tag="Join",
//     description="Open the table a join code leads to and take its first free seat. With none free but a computer "
//         "player there, this asks the host to let you take its seat (requested). Answers with table_id.",
//     mcp="join_table_by_code", call=throughRoute,
// )
func ( handlers *Handlers ) JoinTable( c fiber.Ctx , in *joinTableIn ) ( err error ) {
	user := security.UserFrom( c )
	if code_err := handlers.bindTableCode( c , c.Params( "code" ) ); code_err != nil {
		err = handlers.tableError( c , code_err )
		return
	}
	id , join_err := handlers.hub( c ).Join( c.Params( "code" ) , user )
	if join_err != nil {
		err = handlers.tableError( c , join_err )
		return
	}
	err = c.JSON( fiber.Map{ "table_id": id , "requested": handlers.requested( c , id , user ) } )
	return
}

// JoinSignup creates an account from a join link, signs the browser in, and
// seats them. Only while the admin's "sign up through join links" setting is
// on; the new account is always a plain player.
//
// @route("POST /api/table-join/{code}/signup", summary="Join signup", tag="Join", access=PUBLIC,
//     status=201, use=[sameOrigin( joinElsewhere )],
// )
func ( handlers *Handlers ) JoinSignup( c fiber.Ctx , in *joinSignupIn ) ( err error ) {
	code := c.Params( "code" )
	if _ , code_err := handlers.tableByCode( c , false ); code_err != nil {
		err = handlers.tableError( c , code_err )
		return
	}
	if handlers.hub( c ).Settings().AllowJoinSignup == false {
		err = forbidden( c , "signup_closed" )
		return
	}
	body := in.joinSignupRequest
	if models.ValidDisplayName( body.DisplayName ) == false {
		err = badRequest( c , "bad_name" )
		return
	}
	if err = handlers.accountRoom( c ); err != nil { return }
	session_credential , user , create_err := models.CreateUserSignedIn( handlers.store( c ) , body.DisplayName , models.RoleUser , handlers.cfg().SessionTTL )
	if create_err != nil {
		err = serverError( c , create_err )
		return
	}
	handlers.auditAs( c , handlers.logUser( c , user.ID , security.MethodSession ) , logs.KindAuth , logs.LevelInfo , "signed up through a table's join link" , nil )
	if _ , err = handlers.signIn( c , &models.SignIn{ UserID: user.ID , SessionCredential: session_credential } ); err != nil { return }
	id , join_err := handlers.hub( c ).Join( code , user )
	if join_err != nil {
		err = handlers.tableError( c , join_err )
		return
	}
	err = c.Status( fiber.StatusCreated ).JSON( fiber.Map{ "table_id": id , "requested": handlers.requested( c , id , user ) } )
	return
}

// requested says whether joining left the person asking the host for a
// bot's seat rather than sitting down, so the join page can say so.
func ( handlers *Handlers ) requested( c fiber.Ctx , id string , user *models.User ) ( result bool ) {
	view , view_err := handlers.hub( c ).View( id , tables.Viewer{ User: user } , tables.ViewOptions{} )
	result = view_err == nil && view.You < 0 && view.MyRequest >= 0
	return
}
