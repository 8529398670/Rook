package game

import (
	strings "strings"
	testing "testing"
)

func TestTheRulesSayWhereTheRookRanks( t *testing.T ) {
	for rank , want := range map[ RookRank ]string{
		RookHigh:    "Rook 1 14 13 12 11 10 9 8 7 6 5 4 3 2",
		RookTenHalf: "1 14 13 12 11 Rook 10 9 8 7 6 5 4 3 2",
		RookLow:     "1 14 13 12 11 10 9 8 7 6 5 4 3 2 Rook",
	} {
		rules := Options{ RookRank: rank }.Rules()
		if got := strings.Join( rules.TrumpOrder , " " ); got != want { t.Errorf( "%s: %s" , rank , got ) }
		if got := strings.Join( rules.Order , " " ); got != "1 14 13 12 11 10 9 8 7 6 5 4 3 2" { t.Errorf( "%s, not trump: %s" , rank , got ) }
		total := rules.Points[ "Rook" ]
		for name , points := range rules.Points {
			if name != "Rook" { total += 4 * points }
		}
		if total != rules.TotalPoints { t.Errorf( "the points add up to %d, not %d" , total , rules.TotalPoints ) }
	}
}
