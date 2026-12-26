package game

import (
	reflect "reflect"
	testing "testing"
)

func TestAStudyCountsWhatTheSeatHasSeen( t *testing.T ) {
	state := playingState( t , DefaultOptions() , Red , [4][]string{
		{ "R14" , "G14" , "G5" } , { "R2" , "G1" , "B2" } , { "B3" , "B4" , "B6" } , { "R3" , "G2" , "B7" } ,
	} )
	state.Bidder , state.Bid , state.Turn = 1 , 120 , 1
	for _ , id := range []string{ "G1" , "B3" , "G2" } {
		if err := state.PlayCard( state.Turn , card( t , id ) ); err != nil { t.Fatal( err ) }
	}
	study := state.Study( 0 )
	if study.Role != RoleDefender || study.Winning != 1 || study.TrickPoints != 15 || study.HandPoints != 25 { t.Errorf( "the trick: %+v" , study ) }
	if study.ToMake != 120 || study.ToSet != 65 || study.ToTake != 180 || study.RookOut == false { t.Errorf( "the points: %+v" , study ) }
	red , green := study.Colors[ 0 ] , study.Colors[ 3 ]
	// The Rook is a red card now, and the strongest still out.
	if red.Trump == false || red.Held != 1 || red.Out != 14 || red.TopOut.IsRook() == false || red.TopHeld { t.Errorf( "red: %+v" , red ) }
	// The green 1 is on the table, so the 14 in hand is the top green card.
	if green.Out != 10 || green.TopOut.ID() != "G13" || green.TopHeld == false || reflect.DeepEqual( green.Without , []int{ 2 } ) == false { t.Errorf( "green: %+v" , green ) }
}

// A study is the same whatever the hands it cannot see hold.
func TestAStudyNeverLooksAtAnotherHand( t *testing.T ) {
	mine := []string{ "R14" , "G14" , "G5" }
	one := playingState( t , DefaultOptions() , Red , [4][]string{ mine , { "R2" , "G1" , "B2" } , { "B3" , "B4" , "B6" } , { "R3" , "G2" , "B7" } } )
	two := playingState( t , DefaultOptions() , Red , [4][]string{ mine , { "Y2" , "Y1" , "ROOK" } , { "G3" , "G4" , "G6" } , { "B3" , "B2" , "R7" } } )
	if first , second := one.Study( 0 ) , two.Study( 0 ); reflect.DeepEqual( first , second ) == false { t.Errorf( "%+v\n%+v" , first , second ) }
}
