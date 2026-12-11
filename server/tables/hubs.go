package tables

import (
	errors "errors"
	log "log"
	sync "sync"

	config "rook/server/config"
	instances "rook/server/instances"
)

// ErrNoHub is the answer for a scope that has no card room: control, an
// unknown or archived instance, or a server that is shutting down.
var ErrNoHub = errors.New( "tables: no card room in this scope" )

// Hubs is every instance's card room, one Hub per instance id. Nothing in a
// Hub is shared with another: tables, the lobby, global chat, direct
// messages, who is online and the bots all live in the Hub of the instance
// they belong to, and each Hub reads and writes only its own instance's
// database (spec INST-7).
//
// A Hub borrows its instance's database for as long as it lives, so bot
// timers and open streams always have it. It is closed, and the database
// given back, as soon as the instance stops being active (archived, taken
// offline for a restore, purged): see instances.Manager.OnInactive. The next
// request after the instance comes back opens a fresh Hub from the database.
type Hubs struct {
	manager  *instances.Manager
	settings *config.Holder

	mu     sync.Mutex
	hubs   map[ string ]*hubEntry
	closed bool
}

type hubEntry struct {
	hub     *Hub
	release func()
}

// NewHubs makes the registry and hooks it to the instance lifecycle.
func NewHubs( manager *instances.Manager , settings *config.Holder ) ( hubs *Hubs ) {
	hubs = &Hubs{
		manager:  manager,
		settings: settings,
		hubs:     map[ string ]*hubEntry{},
	}
	manager.OnInactive( hubs.Drop )
	return
}

// Start opens the Hub of every active instance, so a computer player whose
// turn it was when the server stopped plays on without waiting for a visitor.
// One instance that fails to load is logged and skipped.
func ( hubs *Hubs ) Start() {
	for _ , instance := range hubs.manager.Active() {
		if _ , err := hubs.For( instance.IID ); err != nil {
			log.Printf( "[tables] instance %s: %v" , instance.IID , err )
		}
	}
}

// For is the Hub of one instance, opened on first use.
func ( hubs *Hubs ) For( iid string ) ( hub *Hub , err error ) {
	if iid == "" || iid == instances.ControlScope {
		err = ErrNoHub
		return
	}
	hubs.mu.Lock()
	defer hubs.mu.Unlock()
	if hubs.closed {
		err = ErrNoHub
		return
	}
	if entry , ok := hubs.hubs[ iid ]; ok {
		hub = entry.hub
		return
	}
	store , release , acquire_err := hubs.manager.Acquire( iid )
	if acquire_err != nil {
		err = errors.Join( ErrNoHub , acquire_err )
		return
	}
	if hub , err = New( store , hubs.settings ); err != nil {
		release()
		hub = nil
		return
	}
	hubs.hubs[ iid ] = &hubEntry{ hub: hub , release: release }
	return
}

// Drop closes one instance's Hub, if it is open, and gives its database back.
func ( hubs *Hubs ) Drop( iid string ) {
	hubs.mu.Lock()
	entry , ok := hubs.hubs[ iid ]
	delete( hubs.hubs , iid )
	hubs.mu.Unlock()
	if ok == false { return }
	entry.hub.Close()
	entry.release()
}

// Each visits every open Hub, for the container-wide jobs (the purge loop).
func ( hubs *Hubs ) Each( visit func( iid string , hub *Hub ) ) {
	hubs.mu.Lock()
	open := make( map[ string ]*Hub , len( hubs.hubs ) )
	for iid , entry := range hubs.hubs { open[ iid ] = entry.hub }
	hubs.mu.Unlock()
	for iid , hub := range open { visit( iid , hub ) }
}

// Close closes every Hub and gives every database back. Called on shutdown,
// before the instance manager closes.
func ( hubs *Hubs ) Close() {
	hubs.mu.Lock()
	hubs.closed = true
	open := hubs.hubs
	hubs.hubs = map[ string ]*hubEntry{}
	hubs.mu.Unlock()
	for _ , entry := range open {
		entry.hub.Close()
		entry.release()
	}
}
