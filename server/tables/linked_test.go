package tables

import (
	errors "errors"
	testing "testing"
	time "time"

	config "rook/server/config"
	db "rook/server/db"
	game "rook/server/game"
	instances "rook/server/instances"
	models "rook/server/models"
)

type linkedRoom struct {
	iid   string
	store *db.Store
	hub   *Hub
}

// linkedFixture is three instances with one player each. The players all
// have the same account id, as accounts of different instances do.
type linkedFixture struct {
	manager *instances.Manager
	hubs    *Hubs
	rooms   [3]linkedRoom
	people  [3]*models.User
}

func newLinkedFixture( t *testing.T ) ( fixture *linkedFixture ) {
	t.Helper()
	cfg , err := config.ForTest( t.TempDir() )
	if err != nil { t.Fatal( err ) }
	cfg.BotDelay = 0
	manager , err := instances.Open( cfg )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( func() { manager.Close() } )
	fixture = &linkedFixture{ manager: manager , hubs: NewHubs( manager , config.NewHolder( cfg ) ) }
	t.Cleanup( fixture.hubs.Close )
	for index , name := range []string{ "Ana" , "Ben" , "Cat" } {
		instance , create_err := manager.Create( name + "'s" )
		if create_err != nil { t.Fatal( create_err ) }
		store , release , acquire_err := manager.Acquire( instance.IID )
		if acquire_err != nil { t.Fatal( acquire_err ) }
		t.Cleanup( release )
		hub , hub_err := fixture.hubs.For( instance.IID )
		if hub_err != nil { t.Fatal( hub_err ) }
		fixture.rooms[ index ] = linkedRoom{ iid: instance.IID , store: store , hub: hub }
		fixture.people[ index ] = testUser( t , store , name )
	}
	if fixture.people[ 0 ].ID != fixture.people[ 1 ].ID { t.Fatal( "the players should share an account id" ) }
	return
}

func ( fixture *linkedFixture ) link( t *testing.T , room int , with ...int ) {
	t.Helper()
	iids := []string{}
	for _ , other := range with { iids = append( iids , fixture.rooms[ other ].iid ) }
	if err := fixture.manager.SetPlaysWith( fixture.rooms[ room ].iid , iids ); err != nil { t.Fatal( err ) }
	fixture.hubs.Relink()
}

func onlineNames( hub *Hub ) ( names map[ string ]uint64 ) {
	names = map[ string ]uint64{}
	for _ , person := range hub.Global().Online { names[ person.DisplayName ] = person.ID }
	return
}

func TestUnlinkedInstancesShareNothing( t *testing.T ) {
	fixture := newLinkedFixture( t )
	a , b := fixture.rooms[ 0 ].hub , fixture.rooms[ 1 ].hub
	ana , ben := fixture.people[ 0 ] , fixture.people[ 1 ]
	id , _ := a.Create( ana , "Cards" , game.DefaultOptions() )
	a.SubscribeGlobal( ana.ID )
	if err := a.GlobalChat( ana , "hello" ); err != nil { t.Fatal( err ) }
	fixture.link( t , 0 , 2 )
	if len( b.List( ben ) ) != 0 || len( b.Global().Online ) != 0 || len( b.Global().Chat ) != 0 { t.Fatal( "an unlinked instance shows" ) }
	if err := b.Sit( id , ben , 1 ); !errors.Is( err , ErrNoSuchTable ) { t.Fatalf( "sat at an unlinked table: %v" , err ) }
	there := uint64( 1 )<<personShift | ana.ID
	if b.Person( there ) != nil { t.Fatal( "found a stranger" ) }
	if err := b.SendDM( ben , there , "hi" ); !errors.Is( err , ErrNoSuchUser ) { t.Fatalf( "messaged a stranger: %v" , err ) }
}

func TestLinkedPlayersPlayAGame( t *testing.T ) {
	fixture := newLinkedFixture( t )
	fixture.link( t , 0 , 1 )
	a , b := fixture.rooms[ 0 ].hub , fixture.rooms[ 1 ].hub
	ana , ben := fixture.people[ 0 ] , fixture.people[ 1 ]
	id , err := a.Create( ana , "Cards" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }

	// The same account id is not the same person.
	listed := b.List( ben )
	if len( listed ) != 1 || listed[ 0 ].You != -1 || listed[ 0 ].CanManage || listed[ 0 ].Seats[ 0 ].UserID == ben.ID { t.Fatalf( "%+v" , listed ) }
	if err = b.Leave( id , ben ); !errors.Is( err , ErrNotSeated ) { t.Fatalf( "left as Ana: %v" , err ) }
	if err = b.Delete( id , ben , false ); !errors.Is( err , ErrNotHost ) { t.Fatalf( "deleted as Ana: %v" , err ) }
	if b.IsHost( id , ben.ID ) || b.IsSeated( id , ben.ID ) { t.Fatal( "taken for Ana" ) }

	if err = b.Sit( id , ben , 1 ); err != nil { t.Fatal( err ) }
	mine , _ := a.View( id , Viewer{ User: ana } , ViewOptions{} )
	his , _ := b.View( id , Viewer{ User: ben } , ViewOptions{} )
	if mine.You != 0 || mine.Seats[ 0 ].UserID != ana.ID || mine.IsHost == false { t.Fatalf( "Ana's view: %+v" , mine.Seats ) }
	if his.You != 1 || his.Seats[ 1 ].UserID != ben.ID || his.Seats[ 0 ].UserID == ben.ID || his.IsHost { t.Fatalf( "Ben's view: %+v" , his.Seats ) }
	if his.Seats[ 0 ].UserID != onlineOr( b , a , ana.ID ) { t.Fatal( "Ana has two ids for Ben" ) }

	for _ , seat := range []int{ 2 , 3 } {
		if err = b.AddBot( id , ben , seat , "" ); err != nil { t.Fatal( err ) }
	}
	if err = a.Start( id , ana , 0 ); err != nil { t.Fatal( err ) }
	if err = b.Bid( id , ben , 100 ); err != nil { t.Fatalf( "Ben opens the bidding: %v" , err ) }
	hers , _ := a.View( id , Viewer{ User: ana } , ViewOptions{} )
	his , _ = b.View( id , Viewer{ User: ben } , ViewOptions{} )
	if len( his.Game.Hand ) == 0 || his.Game.Hand[ 0 ] == hers.Game.Hand[ 0 ] && his.Game.Hand[ 1 ] == hers.Game.Hand[ 1 ] { t.Fatal( "Ben sees Ana's cards" ) }

	if err = b.Chat( id , ben , "good luck" ); err != nil { t.Fatal( err ) }
	hers , _ = a.View( id , Viewer{ User: ana } , ViewOptions{} )
	line := hers.Chat[ len( hers.Chat )-1 ]
	if line.UserID == ana.ID { t.Fatal( "Ben's line shows as Ana's" ) }
	if err = a.EditChat( id , ana , false , line.Seq , "x" ); !errors.Is( err , ErrNotYourMessage ) { t.Fatalf( "edited Ben's line: %v" , err ) }
	if err = b.EditChat( id , ben , false , line.Seq , "good luck!" ); err != nil { t.Fatal( err ) }

	// Given up on, the game is in both histories, under one id.
	if err = a.Delete( id , ana , false ); err != nil { t.Fatal( err ) }
	in_a , _ := a.Games( 0 , 10 )
	in_b , _ := b.Games( 0 , 10 )
	in_c , _ := fixture.rooms[ 2 ].hub.Games( 0 , 10 )
	if len( in_a ) != 1 || len( in_b ) != 1 || in_a[ 0 ].ID != in_b[ 0 ].ID || len( in_c ) != 0 { t.Fatalf( "%v %v %v" , in_a , in_b , in_c ) }
}

func onlineOr( hub *Hub , home *Hub , user_id uint64 ) ( result uint64 ) {
	result = home.toward( hub , user_id )
	return
}

// An admin's powers stop at their own instance; the owner's do not.
func TestAnAdminIsNoAdminAtALinkedTable( t *testing.T ) {
	fixture := newLinkedFixture( t )
	fixture.link( t , 0 , 1 )
	a , b := fixture.rooms[ 0 ].hub , fixture.rooms[ 1 ].hub
	ana := fixture.people[ 0 ]
	id , _ := a.Create( ana , "Cards" , game.DefaultOptions() )
	for _ , seat := range []int{ 1 , 2 , 3 } { a.AddBot( id , ana , seat , "" ) }
	if err := a.Start( id , ana , 0 ); err != nil { t.Fatal( err ) }
	admin , _ := models.CreateUser( fixture.rooms[ 1 ].store , "Dee" , models.RoleAdmin )
	view , err := b.View( id , Viewer{ User: admin , Admin: true } , ViewOptions{ AllHands: true } )
	if err != nil || view.IsAdmin || view.CanManage || view.AllHands || view.HandsHidden == false || len( view.Game.Hand ) != 0 || view.JoinCode != "" { t.Fatalf( "%v %+v" , err , view ) }
	if b.AdminAt( id , admin , true ) || b.MayUseHistory( id , admin , true ) { t.Fatal( "an admin of another instance" ) }
	if err = b.Delete( id , admin , true ); !errors.Is( err , ErrNotHost ) { t.Fatalf( "%v" , err ) }
	if err = b.RemovePlayer( id , admin , true , 0 ); !errors.Is( err , ErrNotHost ) { t.Fatalf( "%v" , err ) }
	seat_id , _ := models.OwnerID( fixture.rooms[ 1 ].store )
	owner , _ := models.GetUser( fixture.rooms[ 1 ].store , seat_id )
	if view , _ = b.View( id , Viewer{ User: owner , Admin: true } , ViewOptions{ AllHands: true } ); view.AllHands == false { t.Fatal( "the owner sees less" ) }
	if err = b.Delete( id , owner , true ); err != nil { t.Fatal( err ) }
}

func TestLinkedChatIsCopied( t *testing.T ) {
	fixture := newLinkedFixture( t )
	a , b := fixture.rooms[ 0 ].hub , fixture.rooms[ 1 ].hub
	ana , ben := fixture.people[ 0 ] , fixture.people[ 1 ]
	if err := a.GlobalChat( ana , "before" ); err != nil { t.Fatal( err ) }
	fixture.link( t , 0 , 1 )
	stream := b.SubscribeGlobal( ben.ID )
	drain( stream )
	a.SubscribeGlobal( ana.ID )
	if names := onlineNames( b ); len( names ) != 2 || names[ "Ben" ] != ben.ID || names[ "Ana" ] == ben.ID { t.Fatalf( "%v" , names ) }
	if rang( stream ) == false { t.Fatal( "Ben was not told Ana is online" ) }
	if err := a.GlobalChat( ana , "together" ); err != nil { t.Fatal( err ) }
	if rang( stream ) == false { t.Fatal( "Ben was not told of the message" ) }
	chat := b.Global().Chat
	if len( chat ) != 1 || chat[ 0 ].Text != "together" || chat[ 0 ].UserID == ben.ID || chat[ 0 ].Ref != "" { t.Fatalf( "%+v" , chat ) }
	if err := b.EditGlobalChat( ben , false , chat[ 0 ].Seq , "mine" ); !errors.Is( err , ErrNotYourMessage ) { t.Fatalf( "%v" , err ) }
	if err := a.EditGlobalChat( ana , false , 2 , "all together" ); err != nil { t.Fatal( err ) }
	if chat = b.Global().Chat; chat[ 0 ].Text != "all together" || chat[ 0 ].Edited == false { t.Fatalf( "%+v" , chat ) }
	// An instance admin tidies their own copy only.
	if err := b.DeleteGlobalChat( ben , true , chat[ 0 ].Seq ); err != nil { t.Fatal( err ) }
	if len( b.Global().Chat ) != 0 || len( a.Global().Chat ) != 2 { t.Fatal( "the wrong copies went" ) }

	fixture.link( t , 0 )
	a.GlobalChat( ana , "apart" )
	if len( b.Global().Chat ) != 0 || len( onlineNames( b ) ) != 1 { t.Fatal( "still linked" ) }
}

func drain( subscriber *Subscriber ) { for rangNow( subscriber ) {} }

func rangNow( subscriber *Subscriber ) ( result bool ) {
	select {
	case <-subscriber.Notify:
		result = true
	default:
	}
	return
}

func rang( subscriber *Subscriber ) ( result bool ) {
	select {
	case <-subscriber.Notify:
		result = true
	case <-time.After( time.Second ):
	}
	return
}

func TestLinkedDirectMessages( t *testing.T ) {
	fixture := newLinkedFixture( t )
	fixture.link( t , 0 , 1 )
	a , b := fixture.rooms[ 0 ].hub , fixture.rooms[ 1 ].hub
	ana , ben := fixture.people[ 0 ] , fixture.people[ 1 ]
	ben_to_ana , ana_to_ben := b.toward( a , ben.ID ) , a.toward( b , ana.ID )
	stream := b.SubscribeGlobal( ben.ID )
	drain( stream )
	if err := a.SendDM( ana , ben_to_ana , "hi Ben" ); err != nil { t.Fatal( err ) }
	if rang( stream ) == false { t.Fatal( "Ben was not told" ) }
	his := b.GlobalFor( ben.ID ).DMs
	if len( his ) != 1 || his[ 0 ].UserID != ana_to_ben || his[ 0 ].DisplayName != "Ana" || his[ 0 ].Unread != 1 || his[ 0 ].Lines[ 0 ].UserID != ana_to_ben { t.Fatalf( "%+v" , his ) }
	if err := b.SendDM( ben , ana_to_ben , "hi Ana" ); err != nil { t.Fatal( err ) }
	if err := b.EditDM( ben , ana_to_ben , 1 , "x" ); !errors.Is( err , ErrNotYourMessage ) { t.Fatalf( "%v" , err ) }
	hers := a.GlobalFor( ana.ID ).DMs
	if len( hers ) != 1 || len( hers[ 0 ].Lines ) != 2 || hers[ 0 ].Unread != 1 || hers[ 0 ].Lines[ 0 ].UserID != ana.ID { t.Fatalf( "%+v" , hers ) }
	// Both ends at once, and neither side loses a line.
	done := make( chan error , 40 )
	for count := 0; count < 20; count++ {
		go func() { done <- a.SendDM( ana , ben_to_ana , "a" ) }()
		go func() { done <- b.SendDM( ben , ana_to_ben , "b" ) }()
	}
	for count := 0; count < 40; count++ {
		if err := <-done; err != nil { t.Fatal( err ) }
	}
	hers , his = a.GlobalFor( ana.ID ).DMs , b.GlobalFor( ben.ID ).DMs
	if len( hers[ 0 ].Lines ) != 42 || len( his[ 0 ].Lines ) != 42 { t.Fatalf( "%d and %d lines" , len( hers[ 0 ].Lines ) , len( his[ 0 ].Lines ) ) }
	// Kept while apart, out of sight, and back with the link.
	fixture.link( t , 0 )
	if len( a.GlobalFor( ana.ID ).DMs ) != 0 { t.Fatal( "a stranger's messages show" ) }
	if err := a.SendDM( ana , ben_to_ana , "hello?" ); !errors.Is( err , ErrNoSuchUser ) { t.Fatalf( "%v" , err ) }
	fixture.link( t , 1 , 0 )
	if len( a.GlobalFor( ana.ID ).DMs ) != 1 { t.Fatal( "the conversation is gone" ) }
	b.ForgetUser( ben.ID )
	if len( a.dms ) != 0 || len( b.dms ) != 0 { t.Fatal( "a deleted account's messages stayed" ) }
}

func TestLinkedInvitesJoinLinksAndRenames( t *testing.T ) {
	fixture := newLinkedFixture( t )
	fixture.link( t , 0 , 1 , 2 )
	a , b , c := fixture.rooms[ 0 ].hub , fixture.rooms[ 1 ].hub , fixture.rooms[ 2 ].hub
	ana , ben , cat := fixture.people[ 0 ] , fixture.people[ 1 ] , fixture.people[ 2 ]
	id , err := a.Invite( ana , false , b.toward( a , ben.ID ) , InviteAsPartner , "" , "" )
	if err != nil { t.Fatal( err ) }
	invites := b.GlobalFor( ben.ID ).Invites
	if len( invites ) != 1 || invites[ 0 ].TableID != id || invites[ 0 ].FromID != a.toward( b , ana.ID ) { t.Fatalf( "%+v" , invites ) }
	stream , err := b.SubscribeTable( id , ben.ID , false )
	if err != nil { t.Fatal( err ) }
	if len( b.GlobalFor( ben.ID ).Invites ) != 0 { t.Fatal( "Ben arrived and is still invited" ) }
	b.UnsubscribeTable( id , stream )

	view , _ := b.View( id , Viewer{ User: ben } , ViewOptions{} )
	joined , err := c.Join( view.JoinCode , cat )
	if err != nil || joined != id || c.IsSeated( id , cat.ID ) == false { t.Fatalf( "%s %v" , joined , err ) }
	cat.DisplayName = "Catherine"
	c.RefreshUser( cat )
	if view , _ = a.View( id , Viewer{ User: ana } , ViewOptions{} ); view.Seats[ 1 ].Name != "Catherine" { t.Fatalf( "%+v" , view.Seats ) }

	// A third instance leaving takes only its own players along.
	watching , _ := c.SubscribeTable( id , cat.ID , false )
	drain( watching )
	fixture.link( t , 0 , 1 )
	if view , _ = a.View( id , Viewer{ User: ana } , ViewOptions{} ); view.Seats[ 1 ].Kind != KindEmpty || view.Seats[ 2 ].Name != "Ben" { t.Fatalf( "%+v" , view.Seats ) }
	if rang( watching ) == false { t.Fatal( "Cat's page was not told" ) }
	if _ , err = c.View( id , Viewer{ User: cat } , ViewOptions{} ); !errors.Is( err , ErrNoSuchTable ) { t.Fatalf( "%v" , err ) }
	c.UnsubscribeTable( id , watching )
	if len( a.table( id ).subscribers ) != 0 { t.Fatal( "a stream was left open" ) }
}

func TestLinksOutliveARestartAndAnArchive( t *testing.T ) {
	fixture := newLinkedFixture( t )
	fixture.link( t , 0 , 1 )
	ana , ben := fixture.people[ 0 ] , fixture.people[ 1 ]
	id , _ := fixture.rooms[ 0 ].hub.Create( ana , "Cards" , game.DefaultOptions() )
	if err := fixture.rooms[ 1 ].hub.Sit( id , ben , 1 ); err != nil { t.Fatal( err ) }

	fixture.hubs.Close()
	hubs := NewHubs( fixture.manager , fixture.rooms[ 0 ].hub.conf )
	t.Cleanup( hubs.Close )
	hubs.Start()
	b , _ := hubs.For( fixture.rooms[ 1 ].iid )
	if b.IsSeated( id , ben.ID ) == false { t.Fatal( "Ben lost his seat in a restart" ) }

	if err := fixture.manager.Archive( fixture.rooms[ 1 ].iid ); err != nil { t.Fatal( err ) }
	a , _ := hubs.For( fixture.rooms[ 0 ].iid )
	if view , _ := a.View( id , Viewer{ User: ana } , ViewOptions{} ); view.Seats[ 1 ].Kind != KindEmpty { t.Fatal( "an archived instance's player kept a seat" ) }
	if err := fixture.manager.Restore( fixture.rooms[ 1 ].iid ); err != nil { t.Fatal( err ) }
	if len( a.linkedHubs() ) != 1 { t.Fatal( "not linked again" ) }
}
