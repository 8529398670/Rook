package tables

import (
	log "log"
	sort "sort"
	strings "strings"
	time "time"

	models "rook/server/models"
)

// The global chat is one conversation shared by everyone signed in, at any
// table or none. Its stream is also how the app knows who is online: every
// signed-in page keeps one open for as long as it is up, so "has a global
// stream open" is "has the app open".

const (
	maxGlobalLines  = 100
	viewGlobalLines = 50
)

// OnlineUser is one person on the "online now" list.
type OnlineUser struct {
	ID          uint64 `json:"id"`
	DisplayName string `json:"display_name"`
	Icon        string `json:"icon,omitempty"`
	Color       string `json:"color,omitempty"`
}

// GlobalView is the whole snapshot a global stream sends: like a table's
// view, never a delta.
type GlobalView struct {
	Enabled bool                    `json:"enabled"`
	Chat    []models.GlobalChatLine `json:"chat"`
	Online  []OnlineUser            `json:"online"`
}

// SubscribeGlobal opens a global stream. The first one a person opens brings
// them online, and everyone's list is rung.
func ( hub *Hub ) SubscribeGlobal( user_id uint64 ) ( subscriber *Subscriber ) {
	subscriber = newSubscriber( user_id , false )
	hub.global_mu.Lock()
	hub.global[ subscriber ] = struct{}{}
	hub.presence[ user_id ]++
	arrived := hub.presence[ user_id ] == 1 && hub.wasOnline( user_id ) == false
	// Opening the app is activity; a stream's routine reconnect is not.
	if arrived { hub.active_at[ user_id ] = time.Now() }
	hub.global_mu.Unlock()
	if arrived { hub.notifyGlobal() }
	return
}

// WatchGlobal opens a global stream that does not bring user_id online: a
// view link looking at the account. Nobody is rung.
func ( hub *Hub ) WatchGlobal( user_id uint64 ) ( subscriber *Subscriber ) {
	subscriber = newSubscriber( user_id , false )
	subscriber.Quiet = true
	hub.global_mu.Lock()
	hub.global[ subscriber ] = struct{}{}
	hub.global_mu.Unlock()
	return
}

// UnsubscribeGlobal closes a global stream. As with a table, a person whose
// last stream closed stays online for onlineGrace -- every stream ends on
// purpose every few seconds and reconnects -- and only then is everyone rung.
func ( hub *Hub ) UnsubscribeGlobal( subscriber *Subscriber ) {
	hub.global_mu.Lock()
	delete( hub.global , subscriber )
	if subscriber.Quiet {
		hub.global_mu.Unlock()
		return
	}
	user_id := subscriber.UserID
	hub.presence[ user_id ]--
	if hub.presence[ user_id ] <= 0 {
		delete( hub.presence , user_id )
		hub.presence_left[ user_id ] = time.Now()
	}
	hub.global_mu.Unlock()
	time.AfterFunc( onlineGrace + 100*time.Millisecond , func() {
		hub.global_mu.Lock()
		if left , ok := hub.presence_left[ user_id ]; ok && time.Since( left ) >= onlineGrace {
			delete( hub.presence_left , user_id )
		}
		hub.global_mu.Unlock()
		hub.notifyGlobal()
	} )
}

// wasOnline is true inside someone's grace period. Called with global_mu
// held.
func ( hub *Hub ) wasOnline( user_id uint64 ) ( result bool ) {
	left , ok := hub.presence_left[ user_id ]
	result = ok && time.Since( left ) < onlineGrace
	return
}

// globalList copies the global streams so they can be rung after the lock is
// released. Called with global_mu held.
func ( hub *Hub ) globalList() ( result []*Subscriber ) {
	result = make( []*Subscriber , 0 , len( hub.global ) )
	for subscriber := range hub.global {
		result = append( result , subscriber )
	}
	return
}

// notifyGlobal wakes everyone who shares this Hub's online list and chat.
func ( hub *Hub ) notifyGlobal() {
	hub.ringGlobalHere()
	for _ , there := range hub.linkedHubs() { there.ringGlobalHere() }
}

// saveGlobalChat is called with global_mu held, so two messages can never be
// written out of order. A failed write is logged, as with a table: the line
// is already in memory and the next message writes the whole list again.
func ( hub *Hub ) saveGlobalChat() {
	if err := models.SaveGlobalChat( hub.store , hub.global_chat ); err != nil {
		log.Printf( "[tables] could not save the global chat: %v" , err )
	}
}

func ( hub *Hub ) ringGlobalHere() {
	hub.global_mu.Lock()
	others := hub.globalList()
	hub.global_mu.Unlock()
	for _ , other := range others {
		other.ring()
	}
}

// GlobalChat adds a line to the shared chat. Plain text, rendered with
// textContent, like a table's chat.
func ( hub *Hub ) GlobalChat( user *models.User , text string ) ( err error ) {
	if hub.Settings().GlobalChatOff {
		err = ErrChatOff
		return
	}
	text , ok := validChat( text )
	if ok == false {
		err = ErrBadChat
		return
	}
	line := models.GlobalChatLine{
		UserID: user.ID , Name: user.DisplayName , Icon: user.Icon , Color: user.Color , Text: text , At: time.Now().UTC() ,
	}
	linked := hub.linkedHubs()
	if len( linked ) > 0 { line.Ref = newCode() }
	hub.addGlobalLine( line )
	hub.ringGlobalHere()
	for _ , there := range linked {
		copied := line
		copied.UserID = hub.toward( there , user.ID )
		there.receiveChat( copied )
	}
	return
}

// globalChange is an edit or a delete of the line at index of a lobby chat.
type globalChange func( lines []models.GlobalChatLine , index int ) ( changed []models.GlobalChatLine )

// changeGlobalChat runs change on the line seq, which must be user's own
// unless user is a moderator (the owner or an instance admin), then saves the
// chat and rings every global stream. Copies of the line in linked instances
// change with it when it is the user's own or someone's of this instance, or
// the user is the owner: an instance admin does not moderate what other
// instances see of their own players.
func ( hub *Hub ) changeGlobalChat( user *models.User , moderator bool , seq int , change globalChange ) ( err error ) {
	hub.global_mu.Lock()
	index := -1
	for candidate , line := range hub.global_chat {
		if line.Seq == seq {
			index = candidate
			break
		}
	}
	switch {
	case index < 0:
		err = ErrNoSuchMessage
	case moderator:
	case hub.global_chat[ index ].UserID != user.ID:
		err = ErrNotYourMessage
	}
	if err != nil {
		hub.global_mu.Unlock()
		return
	}
	line := hub.global_chat[ index ]
	hub.global_chat = change( hub.global_chat , index )
	hub.saveGlobalChat()
	hub.global_mu.Unlock()
	hub.ringGlobalHere()
	if line.UserID >> personShift == 0 || outranks( user , moderator ) { hub.changeCopies( line.Ref , change ) }
	return
}

// EditGlobalChat rewrites one of your own lines in the shared chat (anyone's,
// for a moderator).
func ( hub *Hub ) EditGlobalChat( user *models.User , moderator bool , seq int , text string ) ( err error ) {
	if hub.Settings().GlobalChatOff {
		err = ErrChatOff
		return
	}
	text , ok := validChat( text )
	if ok == false {
		err = ErrBadChat
		return
	}
	err = hub.changeGlobalChat( user , moderator , seq , func( lines []models.GlobalChatLine , index int ) ( changed []models.GlobalChatLine ) {
		// A fresh list: a snapshot may still be reading the old one.
		changed = append( []models.GlobalChatLine{} , lines... )
		changed[ index ].Text , changed[ index ].Edited = text , true
		return
	} )
	return
}

// DeleteGlobalChat takes one of your own lines out of the shared chat
// (anyone's, for a moderator).
func ( hub *Hub ) DeleteGlobalChat( user *models.User , moderator bool , seq int ) ( err error ) {
	err = hub.changeGlobalChat( user , moderator , seq , func( lines []models.GlobalChatLine , index int ) ( changed []models.GlobalChatLine ) {
		changed = append( lines[ :index:index ] , lines[ index+1: ]... )
		return
	} )
	return
}

// Global is the snapshot for a global stream. Names and avatars on the
// online list are read fresh, so a rename shows at once; a disabled or
// deleted account drops off.
func ( hub *Hub ) Global() ( view GlobalView ) {
	view = GlobalView{
		Enabled: hub.Settings().GlobalChatOff == false,
		Chat:    []models.GlobalChatLine{},
		Online:  []OnlineUser{},
	}
	hub.global_mu.Lock()
	chat := hub.global_chat
	if len( chat ) > viewGlobalLines { chat = chat[ len( chat )-viewGlobalLines: ] }
	for _ , line := range chat {
		line.Ref = ""
		view.Chat = append( view.Chat , line )
	}
	hub.global_mu.Unlock()

	view.Online = hub.onlineHere()
	for _ , there := range hub.linkedHubs() {
		for _ , person := range there.onlineHere() {
			person.ID = there.toward( hub , person.ID )
			view.Online = append( view.Online , person )
		}
	}
	sort.SliceStable( view.Online , func( a , b int ) bool {
		return strings.ToLower( view.Online[ a ].DisplayName ) < strings.ToLower( view.Online[ b ].DisplayName )
	} )
	return
}

// onlineHere is who of this instance is online.
func ( hub *Hub ) onlineHere() ( online []OnlineUser ) {
	online = []OnlineUser{}
	hub.global_mu.Lock()
	ids := []uint64{}
	for user_id := range hub.presence {
		ids = append( ids , user_id )
	}
	for user_id := range hub.presence_left {
		if _ , open := hub.presence[ user_id ]; open == false && hub.wasOnline( user_id ) { ids = append( ids , user_id ) }
	}
	hub.global_mu.Unlock()

	for _ , user_id := range ids {
		user , err := models.GetUser( hub.store , user_id )
		if err != nil || user.Disabled() { continue }
		online = append( online , OnlineUser{ ID: user.ID , DisplayName: user.DisplayName , Icon: user.Icon , Color: user.Color } )
	}
	return
}
