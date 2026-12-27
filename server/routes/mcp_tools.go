package routes

import (
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	mcp "rook/server/mcp"
)

// The tools /mcp offers (see server/mcp for the protocol and the rules a tool
// follows). A tool is declared with its route, by mcp="tool_name" in the
// handler's @route(...), and the route table (routes_generated.go) registers it with
// mcp.ForRoute: the same handler, the same checks on its arguments, so the
// two doors answer the same way and refuse for the same reasons. A tool that
// adds to its route's answer (where to send a file's bytes) names a call=
// that does; those live here and in mcp_tools_accounts.go.
//
// The rule: every route an API key may call has a tool, or an mcp_http
// reason in its declaration for staying HTTP only. mcp_parity_test.go fails
// until that holds. What a key may not call -- managing API keys, setting
// your own password, PIN or two-factor, other people's files, and the
// owner's screens -- needs a browser session (access=SessionOnly), so it has
// no tool either.
//
// After adding or changing a tool, run scripts/api_docs.sh to rewrite the
// route table, config/mcp.json and config/api.md; the tests fail until they
// are current.
//
// An app's tools that stand for no route go in a new file in this package
// (mcp_tools_<feature>.go), registered from registerMCPTools below.

func ( handlers *Handlers ) registerMCPTools( server *mcp.Server ) {
	handlers.registerDeclaredTools( server )
}

// mcpInstructions is what initialize tells the model before any tool (spec
// MCP-18): the tools are the HTTP API, and when one call at a time is not
// enough, mint_api_key gives the agent a short-lived key to call that API
// itself, from a script or a VM. The addresses are the ones this client
// reached, so they work wherever the app is served.
func ( handlers *Handlers ) mcpInstructions( c fiber.Ctx ) ( text string ) {
	base := strings.TrimRight( c.BaseURL() , "/" )
	text = "This is Rook, the four-player partnership card game, and you can play it for the person you act for, by voice " +
		"or text. To start a game, call create_table with bots (a level) and wait 20; to go on with one, find it in " +
		"list_tables (your_turn marks those waiting on them) and call wait_for_turn. Read say out loud, ask what they want " +
		"to do, and make that move with bid, bury, play_card or continue_hand, always with wait 20. The answer " +
		"comes as soon as there is news, while the others are still playing, and tells each thing once. While todo is wait " +
		"there is nothing to decide: tell the news, then call wait_for_turn again, until todo names a decision. Talk along " +
		"with the screen: happened is what the player can see now, and showing what they will see in in_ms milliseconds, such " +
		"as the score while the last trick still lies on the table. Never say or hint at that before its time: talk about " +
		"what is on the table meanwhile (a short sentence takes about 2 seconds), then say it. A little late is better than " +
		"early. Never ask for a move that no answer has asked for. Make their choices for them only if they ask you to; a refusal " +
		"such as must_follow_suit changes nothing, so say why and ask again. You can teach too: if they are learning, or ask " +
		"why, send teach with each call. The answer's lesson has what a careful player would have counted by now and the " +
		"strategy that fits the turn; explain their options in those terms, in a sentence or two, then let them choose. " +
		"get_guide has the whole rules and strategy guide, get_table_record a hand to go back over, and get_hint the move a " +
		"strong player would make, where hints are allowed. Rules: seats across are partners. Bid in fives, " +
		"up to 180, for the right to name trump and take the five-card kitty; the bidder puts five cards back. Follow the " +
		"color led if you can; trump beats other colors, and the Rook is a trump. Each answer's rules has the order cards rank " +
		"in at that table, the points on each and the rest; players has who sits where and on which team. " +
		"These tools are this app's HTTP API, one route each, run with your key's role. " +
		"For bulk work (many calls), large data, or a route with no tool, call mint_api_key: it returns a short-lived " +
		"API key (one hour unless you ask for up to 24) and this server's base_url. Use it from a shell, script or VM " +
		"with the header Authorization: Bearer <credential> against " + base + "/api/..."
	text += ". The API reference, as Markdown, is at " + base + "/api/api.md (send the same header)"
	text += ". When the job is done, POST {} to " + base + "/api/keys/self/revoke with that key to revoke it."
	return
}

