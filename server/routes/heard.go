package routes

import (
	strings "strings"
	sync "sync"

	fiber "github.com/gofiber/fiber/v3"

	security "rook/server/security"
	tables "rook/server/tables"
)

// What each agent has been told of a table, so that it hears every event once
// and is not answered at once, over and over, with news it has. Kept in
// memory: after a restart an agent hears again what happened since the
// player's own last move.

// heardKeeps is how many are kept. Past it they start over.
const heardKeeps = 10_000

// listener is one API key at one table.
type listener struct {
	scope    string
	table_id string
	key_id   string
}

type heardUpTo struct {
	edition int
	seq     int
	is_told bool
	// waiting is the newest request of this agent's that waits.
	waiting uint64
}

type hearing struct {
	mu     sync.Mutex
	agents map[ listener ]heardUpTo
	calls  uint64
}

// agentAt is the agent a request comes from: an MCP tool call with an API
// key. ok is false for everyone else, and the HTTP routes answer a script
// with a key as they always did.
func agentAt( c fiber.Ctx , table_id string ) ( agent listener , ok bool ) {
	actor := security.ActorFrom( c )
	if actor == nil || actor.ViaAPIKey() == false || security.IsRelayed( c ) == false { return }
	// Copied: what a request holds is written over by the next one.
	agent , ok = listener{ scope: strings.Clone( security.ScopeFrom( c ) ) , table_id: strings.Clone( table_id ) , key_id: strings.Clone( actor.KeyID() ) } , true
	return
}

// wait makes this request the one that is told the news. An earlier one still
// waiting was given up on by its client, and must not use the news up.
func ( heard *hearing ) wait( agent listener ) ( call uint64 ) {
	heard.mu.Lock()
	defer heard.mu.Unlock()
	if heard.agents == nil || len( heard.agents ) >= heardKeeps { heard.agents = map[ listener ]heardUpTo{} }
	heard.calls++
	call = heard.calls
	now := heard.agents[ agent ]
	now.waiting = call
	heard.agents[ agent ] = now
	return
}

// upTo is the last event agent was told of, in the log as screen has it now.
func ( heard *hearing ) upTo( agent listener , screen *tables.Screen ) ( seq int , ok bool ) {
	heard.mu.Lock()
	defer heard.mu.Unlock()
	now := heard.agents[ agent ]
	if ok = now.is_told; ok { seq = screen.Heard( now.edition , now.seq ) }
	return
}

// tell notes that call is answered with the news up to seq. It is false for a
// request that a later one replaced: that one tells it.
func ( heard *hearing ) tell( agent listener , call uint64 , edition int , seq int ) ( ok bool ) {
	heard.mu.Lock()
	defer heard.mu.Unlock()
	now := heard.agents[ agent ]
	if now.waiting != call { return }
	ok = true
	heard.agents[ agent ] = heardUpTo{ edition: edition , seq: seq , is_told: true , waiting: call }
	return
}
