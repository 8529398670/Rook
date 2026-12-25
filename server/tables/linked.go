package tables

import (
	log "log"
	sync "sync"
	time "time"

	models "rook/server/models"
)

// Linked card rooms: the owner may let several instances see and play with
// each other (instances/play_groups.go). To their players it is one card
// room; underneath, every Hub still keeps only its own database.
//
//   - A table lives in the instance of whoever opened it. The lobby lists the
//     tables of every linked Hub, and an action on one goes to the Hub that
//     has it (away). The rules and chat switches there are that instance's.
//   - The lobby chat and direct messages are copied: each side keeps its own
//     copy of what was said while linked, and nothing from before. A finished
//     game goes into the history of every linked instance.
//   - Unlinking (evict) empties the seats of players who are strangers again,
//     as if they had left. Each instance keeps its copies.
//
// Player ids. Every instance counts its accounts from 1, so the same id is a
// different person in each. A Hub knows its own players by their account id
// and everyone else by number<<32 | account id, where number is their
// instance's (Instance.Number). The same person therefore has a different id
// in each Hub, and an id must be translated (toward) whenever it goes from
// one Hub to another. That happens only in this package: routes hand their
// own Hub their own ids, and get back ids that mean the same people to them.
//
// Locks. A Hub never holds one of its own locks while taking one of a linked
// Hub's.

const (
	personShift = 32
	personMask  = 1<<personShift - 1
)

// linkedHubs is the open Hubs of the instances this one plays with.
func ( hub *Hub ) linkedHubs() ( linked []*Hub ) {
	if stored := hub.linked.Load(); stored != nil { linked = *stored }
	return
}

// toward translates a player's id from this Hub's into there's.
func ( hub *Hub ) toward( there *Hub , user_id uint64 ) ( result uint64 ) {
	if user_id == 0 { return }
	number , account := user_id >> personShift , user_id & personMask
	if number == 0 { number = hub.number }
	result = account
	if number != there.number { result = number << personShift | account }
	return
}

// guest is user as there knows them.
func ( hub *Hub ) guest( there *Hub , user *models.User ) ( result *models.User ) {
	if user == nil { return }
	copied := *user
	copied.ID = hub.toward( there , user.ID )
	result = &copied
	return
}

// homeOf is the Hub a player's account is in, and their id there: this one,
// a linked one, or nil for a stranger.
func ( hub *Hub ) homeOf( user_id uint64 ) ( home *Hub , account uint64 ) {
	number := user_id >> personShift
	account = user_id & personMask
	if number == 0 || number == hub.number {
		home = hub
		return
	}
	for _ , there := range hub.linkedHubs() {
		if there.number == number {
			home = there
			return
		}
	}
	return
}

// Person is the account behind an id, here or in a linked instance, or nil.
// Its ID is the one this Hub knows it by.
func ( hub *Hub ) Person( user_id uint64 ) ( user *models.User ) {
	home , account := hub.homeOf( user_id )
	if home == nil { return }
	found , err := models.GetUser( home.store , account )
	if err != nil || found == nil { return }
	user = home.guest( hub , found )
	return
}

// LinkedPeople is everyone with an enabled account of their own in a linked
// instance: not its owner seat (the owner has one here too), nor a service.
func ( hub *Hub ) LinkedPeople() ( people []*models.User ) {
	for _ , there := range hub.linkedHubs() {
		users , err := models.ListUsers( there.store )
		if err != nil { continue }
		for _ , user := range users {
			if user.Disabled() || user.IsSeat() || user.IsService() { continue }
			people = append( people , there.guest( hub , user ) )
		}
	}
	return
}

// holder is the linked Hub that has table id, or nil when it is here, or
// nowhere.
func ( hub *Hub ) holder( id string ) ( there *Hub ) {
	if hub.table( id ) != nil { return }
	for _ , candidate := range hub.linkedHubs() {
		if candidate.table( id ) != nil {
			there = candidate
			return
		}
	}
	return
}

// away is the first line of everything a person does at a table: when the
// table is in a linked instance, the Hub to do it in and the person as that
// Hub knows them. A method that forgets it answers ErrNoSuchTable; it never
// acts as someone else.
func ( hub *Hub ) away( id string , user *models.User ) ( there *Hub , guest *models.User ) {
	if there = hub.holder( id ); there != nil { guest = hub.guest( there , user ) }
	return
}

// outranks is whether an admin is still one at a linked instance's table.
// Only the owner is: an instance's admins run their own instance.
func outranks( user *models.User , admin bool ) ( result bool ) {
	result = admin && user != nil && user.IsSeat()
	return
}

// AdminAt is whether user, an admin here or not, has an admin's powers at
// table id.
func ( hub *Hub ) AdminAt( id string , user *models.User , admin bool ) ( result bool ) {
	result = admin
	if hub.holder( id ) != nil { result = outranks( user , admin ) }
	return
}

// Views from a linked Hub, put into this Hub's ids. Every slice in them was
// made for the view, so they are changed in place.

func ( hub *Hub ) seatsFrom( there *Hub , seats *[4]SeatInfo ) {
	for index := range seats { seats[ index ].UserID = there.toward( hub , seats[ index ].UserID ) }
}

func ( hub *Hub ) viewFrom( there *Hub , view *TableView ) {
	hub.seatsFrom( there , &view.Seats )
	for index := range view.Requests { view.Requests[ index ].UserID = there.toward( hub , view.Requests[ index ].UserID ) }
	for index := range view.Chat { view.Chat[ index ].UserID = there.toward( hub , view.Chat[ index ].UserID ) }
}

// Direct messages between two instances. Each side has the whole
// conversation. A change is made to this side's copy, then written over the
// other's. dm_copy_mu covers both steps, so changes from the two ends cannot
// overwrite each other.
var dm_copy_mu sync.Mutex

// copyDM starts a change to user_id's conversation with other_id. Call done
// when the change is made: it brings the other side's copy up to date and
// wakes the other person. For two people of this instance it does nothing.
func ( hub *Hub ) copyDM( user_id uint64 , other_id uint64 ) ( done func() ) {
	done = func() {}
	there , account := hub.homeOf( other_id )
	if there == nil || there == hub { return }
	dm_copy_mu.Lock()
	done = func() {
		defer dm_copy_mu.Unlock()
		hub.global_mu.Lock()
		conversation := hub.dms[ models.DMKey( user_id , other_id ) ]
		var copied *models.DMConversation
		if conversation != nil { copied = hub.dmToward( there , conversation ) }
		hub.global_mu.Unlock()
		if copied == nil { return }
		there.global_mu.Lock()
		there.dms[ models.DMKey( copied.Users[ 0 ] , copied.Users[ 1 ] ) ] = copied
		there.saveDM( copied )
		there.global_mu.Unlock()
		there.ringHere( account )
	}
	return
}

func ( hub *Hub ) dmToward( there *Hub , conversation *models.DMConversation ) ( copied *models.DMConversation ) {
	copied = &models.DMConversation{ Seq: conversation.Seq , Lines: make( []models.DMLine , len( conversation.Lines ) ) , Read: map[ uint64 ]int{} , Open: map[ uint64 ]bool{} }
	a , b := hub.toward( there , conversation.Users[ 0 ] ) , hub.toward( there , conversation.Users[ 1 ] )
	copied.Users = [2]uint64{ min( a , b ) , max( a , b ) }
	for index , line := range conversation.Lines {
		line.UserID = hub.toward( there , line.UserID )
		copied.Lines[ index ] = line
	}
	for user_id , seq := range conversation.Read { copied.Read[ hub.toward( there , user_id ) ] = seq }
	for user_id , open := range conversation.Open { copied.Open[ hub.toward( there , user_id ) ] = open }
	return
}

// setLinked is called by Hubs when who this Hub plays with may have changed.
// linked is the open Hubs; numbers is every instance of the group, one that
// is not open right now included.
func ( hub *Hub ) setLinked( linked []*Hub , numbers map[ uint64 ]bool ) {
	before := hub.linkedHubs()
	hub.linked.Store( &linked )
	hub.evict( numbers )
	same := len( before ) == len( linked )
	if same {
		known := map[ *Hub ]bool{}
		for _ , there := range before { known[ there ] = true }
		for _ , there := range linked { same = same && known[ there ] }
	}
	if same == false { hub.ringEveryone() }
}

// evict empties the seats of players whose instance is not in numbers, and
// drops their requests: exactly as if they had left.
func ( hub *Hub ) evict( numbers map[ uint64 ]bool ) {
	stranger := func( user_id uint64 ) ( result bool ) {
		number := user_id >> personShift
		result = number != 0 && number != hub.number && numbers[ number ] == false
		return
	}
	for _ , table := range hub.allTables() {
		table.mu.Lock()
		found := false
		for _ , seat := range table.Seats { found = found || ( seat.Kind == KindHuman && stranger( seat.UserID ) ) }
		for _ , request := range table.Requests { found = found || stranger( request.UserID ) }
		table.mu.Unlock()
		if found == false { continue }
		err := hub.mutate( table.ID , func( table *Table ) ( fn_err error ) {
			for index , seat := range table.Seats {
				if seat.Kind == KindHuman && stranger( seat.UserID ) { table.Seats[ index ] = Seat{} }
			}
			kept := []SeatRequest{}
			for _ , request := range table.Requests {
				if stranger( request.UserID ) == false { kept = append( kept , request ) }
			}
			table.Requests = kept
			return
		} )
		if err != nil { log.Printf( "[tables] could not empty seats at table %s: %v" , table.ID , err ) }
	}
}

// ringEveryone wakes every stream this Hub has open: tables, lobby and
// global.
func ( hub *Hub ) ringEveryone() {
	for _ , table := range hub.allTables() {
		table.mu.Lock()
		subscribers := table.subscriberList()
		table.mu.Unlock()
		for _ , subscriber := range subscribers { subscriber.ring() }
	}
	hub.ringLobbyHere()
	hub.ringGlobalHere()
}

func ( hub *Hub ) allTables() ( tables []*Table ) {
	hub.mu.RLock()
	tables = make( []*Table , 0 , len( hub.tables ) )
	for _ , table := range hub.tables { tables = append( tables , table ) }
	hub.mu.RUnlock()
	return
}

// receiveChat adds a linked instance's lobby chat line to this one's, unless
// this instance has its lobby chat off.
func ( hub *Hub ) receiveChat( line models.GlobalChatLine ) {
	if hub.Settings().GlobalChatOff { return }
	hub.addGlobalLine( line )
	hub.ringGlobalHere()
}

// addGlobalLine numbers a line, keeps it and saves the chat.
func ( hub *Hub ) addGlobalLine( line models.GlobalChatLine ) {
	hub.global_mu.Lock()
	defer hub.global_mu.Unlock()
	hub.global_seq++
	line.Seq = hub.global_seq
	if line.At.IsZero() { line.At = time.Now().UTC() }
	hub.global_chat = append( hub.global_chat , line )
	if len( hub.global_chat ) > maxGlobalLines {
		hub.global_chat = append( []models.GlobalChatLine( nil ) , hub.global_chat[ len( hub.global_chat )-maxGlobalLines: ]... )
	}
	hub.saveGlobalChat()
}

// changeCopies makes the same change to every linked instance's copy of a
// lobby chat line.
func ( hub *Hub ) changeCopies( ref string , change globalChange ) {
	if ref == "" { return }
	for _ , there := range hub.linkedHubs() {
		there.global_mu.Lock()
		for index , line := range there.global_chat {
			if line.Ref != ref { continue }
			there.global_chat = change( there.global_chat , index )
			there.saveGlobalChat()
			break
		}
		there.global_mu.Unlock()
		there.ringGlobalHere()
	}
}
