package security

import (
	fiber "github.com/gofiber/fiber/v3"
	fasthttp "github.com/valyala/fasthttp"
)

// relayedKey marks a request the server makes to itself: an MCP tool running
// the HTTP route it stands for (routes/mcp_tools_rook.go). It is a value on the
// request's context, which nothing a client sends can set.
type relayedKey struct{}

func MarkRelayed( inner *fasthttp.RequestCtx ) {
	inner.SetUserValue( relayedKey{} , true )
}

// IsRelayed is true inside such a request. The rate limiter asks, so one tool
// call counts once, and turn.go, which answers an agent with news as it
// happens; the key and every guard are checked again.
func IsRelayed( c fiber.Ctx ) ( result bool ) {
	result , _ = c.RequestCtx().UserValue( relayedKey{} ).( bool )
	return
}
