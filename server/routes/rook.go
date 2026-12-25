package routes

import (
	bytes "bytes"
	errors "errors"
	fs "io/fs"
	log "log"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	botnames "rook/server/botnames"
	db "rook/server/db"
	instances "rook/server/instances"
	models "rook/server/models"
	security "rook/server/security"
	tables "rook/server/tables"
)

// Rook's own helpers for its card-game routes.

// hub is the card room of the instance this request is bound to. Every game
// route reads its tables, chat and players only through this, so one
// instance's games are never seen from another (spec INST-7) unless the owner
// lets the two play together; the Hub then reaches them (tables/linked.go).
func ( handlers *Handlers ) hub( c fiber.Ctx ) ( hub *tables.Hub ) {
	hub , err := handlers.Hubs.For( handlers.store( c ).Scope() )
	if err != nil {
		// A request bound to an instance that just went away (archived or
		// taken offline mid-request) has no room: answer as a server error
		// would, through the recover middleware, never another instance's.
		panic( err )
	}
	return
}

// backgrounds is the table pictures of the instance this request is bound
// to: its records in that instance's database, its files under that
// instance's storage, sealed under that instance's root key.
func ( handlers *Handlers ) backgrounds( c fiber.Ctx ) ( result *models.Backgrounds ) {
	store := handlers.store( c )
	result = backgroundsOf( store )
	return
}

func backgroundsOf( store *db.Store ) ( result *models.Backgrounds ) {
	result = models.NewBackgrounds( store , store.StorageDir() , store.Root() )
	return
}

// LoadBotNames reads bot_names_file from disk. When that is the default
// path and nothing is there, embedded -- the copy compiled into the binary --
// stands in, the same disk-first rule as the frontend. A path someone set
// themselves never falls back, so a typo shows in the log instead of quietly
// giving biblical names.
func ( handlers *Handlers ) LoadBotNames( embedded []byte ) {
	cfg := handlers.cfg()
	path := cfg.BotNamesFile
	if path == "" { return }
	names , err := botnames.Load( path )
	source := path
	if errors.Is( err , fs.ErrNotExist ) && cfg.BotNamesFileIsDefault && len( embedded ) > 0 {
		names , err = botnames.Parse( bytes.NewReader( embedded ) )
		source = "embedded " + path
	}
	if err != nil {
		log.Printf( "[bots] no names from %s: %v" , source , err )
		return
	}
	handlers.FileBotNames = names
	log.Printf( "[bots] %d names from %s" , len( names ) , source )
}

func badRequest( c fiber.Ctx , message string ) ( err error ) {
	err = apidoc.Refuse( c , fiber.StatusBadRequest , message , "" )
	return
}

func conflict( c fiber.Ctx , message string , extra fiber.Map ) ( err error ) {
	body := apidoc.ErrorBody( fiber.StatusConflict , message , "" )
	for name , value := range extra {
		body[ name ] = value
	}
	err = c.Status( fiber.StatusConflict ).JSON( body )
	return
}

// bindTableCode binds a request that came through a table's join or watch
// link to the instance the link names. A link carries "<iid>.<code>"
// (tables.Hub.ShareCode); one made before instances carries the bare code
// and belongs to the instance the old database moved into, or, with no such
// instance, to the server's only one.
//
// A signed-in request is already bound to its session's instance, and the
// session is never moved. A link to an instance it plays with works from
// there; one to any other answers as a link that does not exist. A signed-out one (watching, or signing up from a
// join link) is bound here before anything is read.
func ( handlers *Handlers ) bindTableCode( c fiber.Ctx , shared string ) ( err error ) {
	iid , _ := tables.SplitShareCode( shared )
	if iid == "" {
		if legacy , _ := handlers.Instances.Legacy(); legacy != "" {
			iid = legacy
		} else if only , ok := handlers.Instances.Only(); ok {
			iid = only
		}
	}
	if bound := security.BoundStore( c ); bound != nil {
		if iid != bound.Scope() && handlers.Hubs.Linked( bound.Scope() , iid ) == false { err = tables.ErrNoSuchLink }
		return
	}
	if iid == "" {
		err = tables.ErrNoSuchLink
		return
	}
	if _ , bind_err := handlers.Guard.BindScope( c , iid ); bind_err != nil {
		err = tables.ErrNoSuchLink
	}
	return
}

// tableByCode binds the request to the link's instance (bindTableCode) and
// finds the table its {code} points at.
func ( handlers *Handlers ) tableByCode( c fiber.Ctx , watch bool ) ( id string , err error ) {
	shared := c.Params( "code" )
	if err = handlers.bindTableCode( c , shared ); err != nil { return }
	id , err = handlers.hub( c ).ByCode( shared , watch )
	return
}

// csrfOnlyRequest is the body of a POST that carries nothing but its CSRF
// token.
type csrfOnlyRequest struct {
	CSRFToken string `json:"csrf_token,omitempty"`
}

// addGameFields fills in /api/me's Rook fields: the player's powers, avatar
// and game settings, and the instance's trick pause. Control has no card
// room, so there they stay empty.
func ( handlers *Handlers ) addGameFields( c fiber.Ctx , reply *meReply , user *models.User ) {
	cfg := handlers.cfg()
	reply.CanInvite = user.MayInvite()
	reply.CanHint = user.CanHint
	reply.CanUndo = user.CanUndo
	reply.CanReshuffle = user.CanReshuffle
	reply.Icon = user.Icon
	reply.Color = user.Color
	reply.SigninPinEnabled = cfg.SigninPinOff == false
	reply.BotLevel = botLevelOf( user )
	reply.AutoPlayLevel = string( tables.AutoPlayLevelOf( user ) )
	reply.HintLevel = string( tables.HintLevelOf( user ) )
	// Where the table's display switches start on a device where the player
	// has not flipped them (see models.User).
	reply.PlayerScores = user.PlayerScores != nil && *user.PlayerScores
	reply.LedGlow = user.LedGlow != nil && *user.LedGlow
	reply.WinGlow = user.WinGlow == nil || *user.WinGlow
	reply.PartnerBotOutbids = user.PartnerBotOutbids
	if security.InControl( c ) { return }
	reply.GameAdmin = handlers.isOwner( c )
	if hub , err := handlers.Hubs.For( handlers.store( c ).Scope() ); err == nil {
		reply.TrickPauseDefault = int( hub.Settings().TrickPause() )
	}
}

// OwnerConsole is the page the owner's control session gets: the template's
// own console (static/owner), with the instances, two-factor sign-in and the
// ProjectPortal card. Every instance session, and everyone signed out, gets
// Rook's card room. A login link for the control session opens on the
// console too, so its two-factor step is there.
const OwnerConsole = "owner/index.html"

func ownerConsole( c fiber.Ctx ) ( name string ) {
	if security.ScopeFrom( c ) == instances.ControlScope {
		name = OwnerConsole
		return
	}
	if credential , found := strings.CutPrefix( c.Path() , "/login/" ); found {
		if scope , ok := security.ScopeOf( credential ); ok && scope == instances.ControlScope { name = OwnerConsole }
	}
	return
}
