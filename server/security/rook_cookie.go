package security

import (
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	encryption "rook/server/encryption"
	models "rook/server/models"
)

// Rook's cookies from before its upgrade to the template's sealing were named
// server.cookie_name itself ("session", no __Host- prefix) and sealed with
// secret.key directly rather than its cookie subkey. A browser still holding
// one is signed in from it once, and given the current cookie in its place.
//
// A two-part session credential from before instances is rewritten the same
// way, as "<scope>.<id>.<secret>" for the same session, so its player stays
// signed in after two-part credentials are turned off.
//
// TEMPORARY: such a cookie's session is at most auth.session_ttl_seconds (90
// days) old, so after 2027-03-11 none is left. Remove this file then, with
// its calls in resolveSession.

// rookLegacyCookie is the credential an old-style cookie holds, if there is
// one.
func ( guard *Guard ) rookLegacyCookie( c fiber.Ctx ) ( credential string , ok bool ) {
	cfg := guard.cfg()
	if cfg.CookieName == cfg.SessionCookieName() { return }
	raw := c.Cookies( cfg.CookieName )
	if raw == "" { return }
	credential , err := encryption.ChaChaDecryptBase64String( cfg.SecretKey , raw )
	ok = err == nil && credential != ""
	return
}

// upgradeRookLegacyCookie writes the current cookie for the session an old
// one named, and removes the old one.
func ( guard *Guard ) upgradeRookLegacyCookie( c fiber.Ctx , credential string , session *models.Session ) {
	cfg := guard.cfg()
	lifetime := time.Until( session.ExpiresAt )
	if lifetime <= 0 { return }
	sealed , err := encryption.ChaChaEncryptString( encryption.SubKey( cfg.SecretKey , encryption.PurposeCookie ) , credential )
	if err != nil { return }
	guard.writeSessionCookie( c , sealed , lifetime )
	c.Cookie( &fiber.Cookie{
		Name:     cfg.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   cfg.SecureCookies,
		HTTPOnly: true,
		SameSite: "Strict",
	} )
}

// scopeRookSessionCookie writes the cookie again for a two-part session
// credential, now scoped. The cookie's name does not change, so nothing is
// removed.
func ( guard *Guard ) scopeRookSessionCookie( c fiber.Ctx , credential string , session *models.Session ) {
	lifetime := time.Until( session.ExpiresAt )
	if lifetime <= 0 { return }
	sealed , err := encryption.ChaChaEncryptString( encryption.SubKey( guard.cfg().SecretKey , encryption.PurposeCookie ) , credential )
	if err != nil { return }
	guard.writeSessionCookie( c , sealed , lifetime )
}
