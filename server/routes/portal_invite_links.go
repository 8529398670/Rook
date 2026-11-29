package routes

import (
	regexp "regexp"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	logs "rook/server/logs"
	models "rook/server/models"
	security "rook/server/security"
)

// ProjectPortal's invite-link contract (the "invite_links" capability),
// served over Rook's own multi-use sign-up links (signup_links.go). Rook has
// no separate invite-link feature: a sign-up link is the same thing, so these
// routes are thin admin wrappers that let an admin API key list, make and
// switch off the same links the Settings page does.
//
// The credential of a new link comes back once, as join_path
// (/join/<credential>). A browser opening that path is sent on to the
// sign-up page, #/signup/<credential> (ShowJoinPage).

// credentialShape is what a sign-up credential looks like (<id>.<secret>,
// URL-safe characters), the same set the page's #/signup/ route accepts.
var credentialShape = regexp.MustCompile( `^[A-Za-z0-9_.-]+$` )

const (
	// What a link gets when the caller leaves max_uses or days out.
	portalLinkDefaultUses = 10
	portalLinkDefaultDays = 7
	portalLinkListMax     = 500
)

type portalInviteLinksListIn struct {
	Limit  int `json:"limit,omitempty" query:"limit"`
	Offset int `json:"offset,omitempty" query:"offset"`
}

type portalInviteLinkIn struct {
	Label   string `json:"label,omitempty"`
	MaxUses int    `json:"max_uses,omitempty"`
	Days    int    `json:"days,omitempty"`
	Role    string `json:"role,omitempty"`
}

type portalInviteLinkRevokeIn struct {
	pathLinkID
}

// portalInviteLinkRow is a sign-up link as the invite-link contract shows
// it: the same row the Settings page gets, plus the role each person who
// signs up through it receives (always user: see models.CreateUser in
// SignupCreate).
func ( handlers *Handlers ) portalInviteLinkRow( link *models.SignupLink ) ( row fiber.Map ) {
	row = handlers.signupLinkRow( link )
	row[ "role" ] = models.RoleUser
	return
}

// ListPortalInviteLinks is every sign-up link, newest first, for an admin.
//
// @route("GET /api/admin/invite-links", summary="List invite links", tag="Invite links", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Rook's multi-use sign-up links, newest first: label, places used and left, expiry, and "
//         "whether each still works. limit is 1-500 (default 500). The links themselves are never shown "
//         "again after creation. Answers {invite_links: [...]}.",
// )
func ( handlers *Handlers ) ListPortalInviteLinks( c fiber.Ctx , in *portalInviteLinksListIn ) ( err error ) {
	limit := in.Limit
	if limit == 0 { limit = portalLinkListMax }
	if limit < 1 || limit > portalLinkListMax || in.Offset < 0 {
		err = badRequest( c , "limit must be 1-500 and offset 0 or more" )
		return
	}
	links , list_err := models.ListSignupLinks( handlers.Store )
	if list_err != nil {
		err = serverError( c )
		return
	}
	rows := []fiber.Map{}
	for index , link := range links {
		if index < in.Offset { continue }
		if len( rows ) >= limit { break }
		rows = append( rows , handlers.portalInviteLinkRow( link ) )
	}
	err = c.JSON( fiber.Map{ "invite_links": rows } )
	return
}

// CreatePortalInviteLink makes a sign-up link and answers with its path, the
// only time it is shown. Like any sign-up link it belongs to the caller (the
// account behind the key).
//
// @route("POST /api/admin/invite-links", summary="Create an invite link", tag="Invite links", role=ADMIN, use=[handlers.RequireAccountAdmin], status=201,
//     description="One link for a group: each person who opens it types a name and joins as a new account "
//         "with role user, up to max_uses people (default 10), for days days (default 7). role may be left "
//         "out or be user: Rook's sign-up links make no other role. Answers with join_path "
//         "(/join/<credential>, shown only now) and the link's details.",
// )
func ( handlers *Handlers ) CreatePortalInviteLink( c fiber.Ctx , in *portalInviteLinkIn ) ( err error ) {
	label := in.Label
	max_uses := in.MaxUses
	days := in.Days
	if max_uses == 0 { max_uses = portalLinkDefaultUses }
	if days == 0 { days = portalLinkDefaultDays }
	if in.Role != "" && in.Role != models.RoleUser {
		err = badRequest( c , "role must be user" )
		return
	}
	// The same limits as POST /api/signup-links.
	if len( label ) < 1 || len( label ) > 80 || max_uses < 1 || max_uses > 1000 || days < 1 || days > 365 {
		err = badRequest( c , "label must be 1-80 characters, uses 1-1000, days 1-365" )
		return
	}
	credential , link , issue_err := models.IssueSignupLink( handlers.Store , label , max_uses , time.Duration( days )*24*time.Hour , security.UserFrom( c ).ID )
	if issue_err != nil {
		err = serverError( c )
		return
	}
	handlers.audit( c , logs.KindAdmin , "invite link created" , fiber.Map{ "link_id": link.ID , "label": link.Label , "max_uses": link.MaxUses } )
	row := handlers.portalInviteLinkRow( link )
	row[ "join_path" ] = "/join/" + credential
	err = c.Status( fiber.StatusCreated ).JSON( row )
	return
}

// RevokePortalInviteLink switches a link off. The accounts it made keep
// working.
//
// @route("POST /api/admin/invite-links/{link_id}/revoke", summary="Switch off an invite link", tag="Invite links", role=ADMIN, use=[handlers.RequireAccountAdmin],
//     description="Stop an invite link from letting anyone else join or sign in through it. Accounts it "
//         "already made keep working.",
// )
func ( handlers *Handlers ) RevokePortalInviteLink( c fiber.Ctx , in *portalInviteLinkRevokeIn ) ( err error ) {
	link , get_err := models.GetSignupLink( handlers.Store , c.Params( "link_id" ) )
	if get_err != nil || models.RevokeSignupLink( handlers.Store , link.ID ) != nil {
		err = notFound( c , "no such invite link" )
		return
	}
	handlers.audit( c , logs.KindAdmin , "invite link revoked" , fiber.Map{ "link_id": link.ID } )
	err = c.JSON( fiber.Map{ "ok": true } )
	return
}

// ShowJoinPage is what a link from the invite-link contract opens:
// /join/<credential> goes on to the sign-up page. A redirect, so the page
// that loads is the one an ordinary sign-up link opens, and the credential
// is in the fragment, which the browser never sends back to the server. The
// referrer is withheld for the same reason as the login page (ShowLoginPage).
func ( handlers *Handlers ) ShowJoinPage( c fiber.Ctx ) ( err error ) {
	c.Set( fiber.HeaderReferrerPolicy , "no-referrer" )
	credential := c.Params( "*" )
	if credential == "" || len( credential ) > 200 || credentialShape.MatchString( credential ) == false {
		err = c.Redirect().Status( fiber.StatusFound ).To( "/" )
		return
	}
	err = c.Redirect().Status( fiber.StatusFound ).To( "/#/signup/" + credential )
	return
}
