package security

import (
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "rook/server/db"
	encryption "rook/server/encryption"
	models "rook/server/models"
)

// movedSessionHops is how many moves in a row one cookie follows: a browser
// away while its account moved twice still finds it, and forwards can never
// send a request round in circles.
const movedSessionHops = 4

// foundSession is a live session and where it was found. release must be
// called on every one, found or not.
type foundSession struct {
	scope      string
	store      *db.Store
	session    *models.Session
	user       *models.User
	credential string
	// moved is true when the account moved to another instance since the
	// credential was issued (models/session_move.go): credential is then the
	// one that names the session now.
	moved   bool
	release func()
}

// findSession is the session a credential names, following an account that
// moved to another instance. user is nil when there is none; err is why a
// scope could not be opened.
func ( guard *Guard ) findSession( credential string ) ( found foundSession , err error ) {
	found = foundSession{ credential: credential , release: func() {} }
	for hop := 0; ; hop++ {
		scope , ok := ScopeOf( found.credential )
		if ok == false { return }
		store , release , open_err := guard.open( scope )
		if open_err != nil {
			err = open_err
			return
		}
		found.scope , found.store , found.release = scope , store , release
		if found.session , found.user = models.LoadSession( store , found.credential ); found.user != nil { return }
		next := ""
		if hop < movedSessionHops { next = models.FollowMovedSession( store , found.credential ) }
		if next == "" { return }
		release()
		found = foundSession{ credential: next , moved: true , release: func() {} }
	}
}

// reissueSessionCookie writes the cookie again for the same session under
// another credential: one that now names its instance. The cookie's name does
// not change, so it replaces the old one.
func ( guard *Guard ) reissueSessionCookie( c fiber.Ctx , credential string , session *models.Session ) {
	lifetime := time.Until( session.ExpiresAt )
	if lifetime <= 0 { return }
	sealed , err := encryption.ChaChaEncryptString( encryption.SubKey( guard.cfg().SecretKey , encryption.PurposeCookie ) , credential )
	if err != nil { return }
	guard.writeSessionCookie( c , sealed , lifetime )
}
