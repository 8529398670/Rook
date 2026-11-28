package tables

import (
	errors "errors"
	testing "testing"
)

func TestTablePowersStartOffAndAreTheOwners( t *testing.T ) {
	hub , store , _ := testHub( t )
	ana := testUser( t , store , "Ana" )
	ben := testUser( t , store , "Ben" )
	id := soloTable( t , hub , ana )
	ana.CanHint , ana.CanUndo , ana.CanReshuffle = true , true , true

	view := func() ( result TableView ) {
		result , err := hub.View( id , Viewer{ User: ana } , ViewOptions{} )
		if err != nil { t.Fatal( err ) }
		return
	}
	if v := view(); v.AllowHints || v.AllowUndo || v.AllowReshuffle || v.CanHint || v.CanRewind {
		t.Fatalf( "a new table has a power on: %+v" , v )
	}
	if _ , err := hub.Hint( id , ana , false ); !errors.Is( err , ErrNotAllowedHere ) {
		t.Fatalf( "hint at a table that does not allow it: %v" , err )
	}
	// An admin's own hints work anywhere.
	if _ , err := hub.Hint( id , ana , true ); errors.Is( err , ErrNotAllowedHere ) {
		t.Fatalf( "an admin was refused a hint: %v" , err )
	}
	if v , _ := hub.View( id , Viewer{ User: ana , Admin: true } , ViewOptions{} ); v.CanHint == false || v.CanRewind == false {
		t.Fatalf( "an admin lost hints or undo: %+v" , v )
	}

	// Only the owner (or an admin) may switch them.
	on , off := true , false
	if err := hub.SetTablePowers( id , ben , TablePowers{ AllowHints: &on } ); !errors.Is( err , ErrNotHost ) {
		t.Fatalf( "someone else switched hints: %v" , err )
	}
	if err := hub.SetTablePowers( id , ana , TablePowers{ AllowHints: &on } ); err != nil { t.Fatal( err ) }
	if v := view(); v.AllowHints == false || v.CanHint == false || v.AllowUndo || v.CanRewind {
		t.Fatalf( "hints on: %+v" , v )
	}
	// A nil user is an admin; a field left out stays as it is.
	if err := hub.SetTablePowers( id , nil , TablePowers{ AllowUndo: &on } ); err != nil { t.Fatal( err ) }
	if v := view(); v.AllowHints == false || v.CanRewind == false {
		t.Fatalf( "undo on: %+v" , v )
	}

	// A player without the account grant still has none of them.
	ana.CanHint = false
	if v := view(); v.CanHint {
		t.Fatalf( "hints offered without the account grant" )
	}
	if err := hub.SetTablePowers( id , ana , TablePowers{ AllowHints: &off , AllowUndo: &off } ); err != nil { t.Fatal( err ) }
	if v := view(); v.AllowHints || v.AllowUndo {
		t.Fatalf( "switches did not go off: %+v" , v )
	}
}
