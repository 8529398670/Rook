package game

import (
	testing "testing"
)

func TestReadCardTakesCardsAsPeopleSayThem( t *testing.T ) {
	for text , want := range map[ string ]string{
		"G14": "G14" , "g14": "G14" , "green 14": "G14" , "The Green Fourteen": "G14" , "14 of green": "G14" , "red-one": "R1" ,
		"B 5": "B5" , "ROOK": "ROOK" , "the rook": "ROOK" , "Rook bird": "ROOK" ,
	} {
		card , err := ReadCard( text )
		if err != nil || card.ID() != want { t.Errorf( "%q: %v %v, not %s" , text , card , err , want ) }
	}
	for _ , text := range []string{ "" , "green" , "14" , "green 15" , "green 0" , "green 5 6" , "green red 5" , "green rook" , "G14 5" , "green -3x" , "blue 4" } {
		if card , err := ReadCard( text ); err == nil { t.Errorf( "%q was read as %v" , text , card ) }
	}
	for number := 1; number <= 14; number++ {
		for _ , color := range Colors {
			want := Card{ Color: color , Number: number }
			if card , err := ReadCard( want.ID() ); err != nil || card != want { t.Errorf( "%v: %v %v" , want , card , err ) }
		}
	}
}
