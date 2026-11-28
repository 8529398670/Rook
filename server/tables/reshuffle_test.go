package tables

import (
	errors "errors"
	slices "slices"
	testing "testing"
	time "time"

	game "rook/server/game"
	models "rook/server/models"
)

func TestReshuffleIsAMoveUndoCanStepOver( t *testing.T ) {
	hub , store , _ := testHub( t )
	ana := testUser( t , store , "Ana" )
	ben := testUser( t , store , "Ben" )
	id , err := hub.Create( ana , "Two" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }
	if err = hub.Sit( id , ben , 1 ); err != nil { t.Fatal( err ) }
	for seat := 2; seat < 4; seat++ {
		if err = hub.AddBot( id , ana , seat , "" ); err != nil { t.Fatal( err ) }
	}
	// Ana deals, so Ben (seat 1) opens the bidding.
	if err = hub.Start( id , ana , DealerHost ); err != nil { t.Fatal( err ) }
	if err = hub.Bid( id , ben , 70 ); err != nil { t.Fatal( err ) }
	deadline := time.Now().Add( 5 * time.Second )
	for {
		view , _ := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
		if view.Game.Turn == 0 && view.Game.Phase == game.PhaseBidding { break }
		if time.Now().After( deadline ) { t.Fatalf( "the bots never passed the bidding to Ana" ) }
		time.Sleep( 2 * time.Millisecond )
	}
	before := gameJSON( t , hub , id )
	// New accounts start with reshuffle; take it away to test without it.
	ana.CanReshuffle = false
	view , _ := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	if view.CanReshuffle {
		t.Fatalf( "a player without can_reshuffle is offered it" )
	}
	ana.CanReshuffle = true
	// The account grant is not enough: the table's owner has to allow it.
	view , _ = hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	if view.CanReshuffle {
		t.Fatalf( "reshuffle offered at a table that does not allow it" )
	}
	if err = hub.Reshuffle( id , ana , false ); !errors.Is( err , ErrNotAllowedHere ) {
		t.Fatalf( "reshuffle at a table that does not allow it: %v" , err )
	}
	on := true
	if err = hub.SetTablePowers( id , ana , TablePowers{ AllowReshuffle: &on } ); err != nil { t.Fatal( err ) }
	view , _ = hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	if view.CanReshuffle == false {
		t.Fatalf( "Ana has not bid yet and may reshuffle" )
	}
	hand := slices.Clone( view.Game.Hand )

	if err = hub.Reshuffle( id , ana , false ); err != nil { t.Fatal( err ) }
	view , _ = hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	if view.Game.HandNumber != 1 || view.Game.Turn != 1 || len( view.Game.Auction ) != 0 || slices.Equal( view.Game.Hand , hand ) {
		t.Fatalf( "after the reshuffle: hand %d turn %d auction %+v" , view.Game.HandNumber , view.Game.Turn , view.Game.Auction )
	}
	record , err := hub.Record( id )
	if err != nil { t.Fatal( err ) }
	if len( record.Hands ) != 1 || len( record.Hands[ 0 ].Bids ) != 0 {
		t.Fatalf( "the record kept bids from before the reshuffle: %+v" , record.Hands )
	}
	after := gameJSON( t , hub , id )

	// Undo goes back to the old cards and their bids; redo deals the same
	// reshuffled hands again.
	if err = hub.Undo( id ); err != nil { t.Fatal( err ) }
	if gameJSON( t , hub , id ) != before {
		t.Fatalf( "undo did not restore the hand before the reshuffle" )
	}
	if err = hub.Redo( id ); err != nil { t.Fatal( err ) }
	if gameJSON( t , hub , id ) != after {
		t.Fatalf( "redo did not deal the reshuffled hands" )
	}
	if err = hub.Resume( id ); err != nil { t.Fatal( err ) }

	// Once Ben bids on the new cards he may not reshuffle them.
	if err = hub.Bid( id , ben , 70 ); err != nil { t.Fatal( err ) }
	if err = hub.Reshuffle( id , ben , false ); !errors.Is( err , game.ErrAlreadyBid ) {
		t.Fatalf( "reshuffle after bidding: %v" , err )
	}
}

func TestRandomBotLook( t *testing.T ) {
	hub , store , _ := testHub( t )
	ana := testUser( t , store , "Ana" )
	id , err := hub.Create( ana , "Looks" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }
	look := BotLook{ Names: []string{ "Pip" , "Fig" } , Icons: models.BotIcons }
	if err = hub.AddBotLooking( id , ana , 1 , "" , look ); err != nil { t.Fatal( err ) }
	if err = hub.AddBotLooking( id , ana , 2 , "" , look ); err != nil { t.Fatal( err ) }
	if err = hub.AddBot( id , ana , 3 , "" ); err != nil { t.Fatal( err ) }
	view , _ := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	first , second , plain := view.Seats[ 1 ] , view.Seats[ 2 ] , view.Seats[ 3 ]
	if first.Name == second.Name || slices.Contains( look.Names , first.Name ) == false || slices.Contains( look.Names , second.Name ) == false {
		t.Fatalf( "names %q and %q" , first.Name , second.Name )
	}
	for _ , seat := range []SeatInfo{ first , second } {
		if slices.Contains( models.BotIcons , seat.Icon ) == false || seat.Color == "" || models.ValidColor( seat.Color ) == false {
			t.Fatalf( "look %q %q" , seat.Icon , seat.Color )
		}
	}
	if plain.Name != "" || plain.Icon != "" || plain.Color != "" {
		t.Fatalf( "a plain bot was dressed: %+v" , plain )
	}
}

func TestShuffleBotLook( t *testing.T ) {
	hub , store , _ := testHub( t )
	ana := testUser( t , store , "Ana" )
	ben := testUser( t , store , "Ben" )
	id , err := hub.Create( ana , "Shuffle" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }
	if err = hub.AddBot( id , ana , 1 , "" ); err != nil { t.Fatal( err ) }
	if err = hub.RenameSeat( id , ana , false , 1 , "Boss" ); err != nil { t.Fatal( err ) }
	look := BotLook{ Names: []string{ "Pip" , "Fig" } , Icons: models.BotIcons }
	if err = hub.ShuffleBot( id , ben , false , 1 , look ); errors.Is( err , ErrNotHost ) == false { t.Fatalf( "non-host shuffle: %v" , err ) }
	if err = hub.ShuffleBot( id , ana , false , 0 , look ); errors.Is( err , ErrNotABot ) == false { t.Fatalf( "shuffle a person: %v" , err ) }
	before := ""
	for range 5 {
		if err = hub.ShuffleBot( id , ana , false , 1 , look ); err != nil { t.Fatal( err ) }
		view , _ := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
		bot := view.Seats[ 1 ]
		if slices.Contains( look.Names , bot.Name ) == false || bot.Renamed || bot.Name == before {
			t.Fatalf( "name %q after %q (renamed %v)" , bot.Name , before , bot.Renamed )
		}
		if slices.Contains( models.BotIcons , bot.Icon ) == false || models.ValidColor( bot.Color ) == false {
			t.Fatalf( "look %q %q" , bot.Icon , bot.Color )
		}
		before = bot.Name
	}
}

func TestUnshuffleBotLook( t *testing.T ) {
	hub , store , _ := testHub( t )
	ana := testUser( t , store , "Ana" )
	ben := testUser( t , store , "Ben" )
	id , err := hub.Create( ana , "Unshuffle" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }
	if err = hub.AddBot( id , ana , 1 , "" ); err != nil { t.Fatal( err ) }
	if err = hub.RenameSeat( id , ana , false , 1 , "Boss" ); err != nil { t.Fatal( err ) }
	seat := func() SeatInfo {
		view , _ := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
		return view.Seats[ 1 ]
	}
	if seat().CanUnshuffle { t.Fatal( "undo offered before any shuffle" ) }
	if err = hub.UnshuffleBot( id , ana , false , 1 ); errors.Is( err , ErrNothingToUndo ) == false { t.Fatalf( "undo with no shuffle: %v" , err ) }
	look := BotLook{ Names: []string{ "Pip" , "Fig" , "Sol" } , Icons: models.BotIcons }
	looks := []SeatInfo{ seat() }
	for range 3 {
		if err = hub.ShuffleBot( id , ana , false , 1 , look ); err != nil { t.Fatal( err ) }
		looks = append( looks , seat() )
	}
	if err = hub.UnshuffleBot( id , ben , false , 1 ); errors.Is( err , ErrNotHost ) == false { t.Fatalf( "non-host undo: %v" , err ) }
	for step := len( looks ) - 2 ; step >= 0 ; step-- {
		if got := seat(); got.CanUnshuffle == false || got.PreviousName != looks[ step ].Name {
			t.Fatalf( "step %d: can %v previous %q, want %q" , step , got.CanUnshuffle , got.PreviousName , looks[ step ].Name )
		}
		if err = hub.UnshuffleBot( id , ana , false , 1 ); err != nil { t.Fatal( err ) }
		got , want := seat() , looks[ step ]
		if got.Name != want.Name || got.Renamed != want.Renamed || got.Icon != want.Icon || got.Color != want.Color {
			t.Fatalf( "step %d: got %+v, want %+v" , step , got , want )
		}
	}
	if got := seat(); got.Name != "Boss" || got.Renamed == false || got.CanUnshuffle {
		t.Fatalf( "not back to the start: %+v" , got )
	}
	if err = hub.UnshuffleBot( id , ana , false , 1 ); errors.Is( err , ErrNothingToUndo ) == false { t.Fatalf( "undo past the start: %v" , err ) }
}

func TestSetBotLook( t *testing.T ) {
	hub , store , _ := testHub( t )
	ana := testUser( t , store , "Ana" )
	ben := testUser( t , store , "Ben" )
	id , err := hub.Create( ana , "Look" , game.DefaultOptions() )
	if err != nil { t.Fatal( err ) }
	if err = hub.AddBot( id , ana , 1 , "" ); err != nil { t.Fatal( err ) }
	icon := models.BotIcons[ 0 ]
	if err = hub.SetBotLook( id , ben , false , 1 , icon , "teal" ); errors.Is( err , ErrNotHost ) == false { t.Fatalf( "non-host: %v" , err ) }
	if err = hub.SetBotLook( id , ana , false , 0 , icon , "teal" ); errors.Is( err , ErrNotABot ) == false { t.Fatalf( "a person: %v" , err ) }
	if err = hub.SetBotLook( id , ana , false , 1 , "nope" , "teal" ); errors.Is( err , ErrBadLook ) == false { t.Fatalf( "bad icon: %v" , err ) }
	if err = hub.SetBotLook( id , ana , false , 1 , icon , "h400" ); errors.Is( err , ErrBadLook ) == false { t.Fatalf( "bad color: %v" , err ) }
	if err = hub.SetBotLook( id , ana , false , 1 , icon , "h200" ); err != nil { t.Fatal( err ) }
	view , _ := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	if view.Seats[ 1 ].Icon != icon || view.Seats[ 1 ].Color != "h200" { t.Fatalf( "look %+v" , view.Seats[ 1 ] ) }
	// Back to the robot, keeping a color.
	if err = hub.SetBotLook( id , ana , false , 1 , "" , "plum" ); err != nil { t.Fatal( err ) }
	view , _ = hub.View( id , Viewer{ User: ana } , ViewOptions{} )
	if view.Seats[ 1 ].Icon != "" || view.Seats[ 1 ].Color != "plum" { t.Fatalf( "look %+v" , view.Seats[ 1 ] ) }
}
