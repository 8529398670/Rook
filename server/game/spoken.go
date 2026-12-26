package game

import (
	strconv "strconv"
	strings "strings"
)

var spokenNumbers = map[ string ]int{
	"one": 1 , "two": 2 , "three": 3 , "four": 4 , "five": 5 , "six": 6 , "seven": 7 , "eight": 8 ,
	"nine": 9 , "ten": 10 , "eleven": 11 , "twelve": 12 , "thirteen": 13 , "fourteen": 14 ,
}

// ReadCard is ParseCard for a card as a person says it: "green 14", "the
// green fourteen", "14 of green", "g14", "the Rook" or "bird", besides the
// wire form. Exactly one color and one number, or the bird: anything else is
// refused rather than guessed at.
func ReadCard( text string ) ( card Card , err error ) {
	if card , err = ParseCard( text ); err == nil { return }
	card , err = Card{ Color: NoColor } , ErrBadCard
	color , number , bird := NoColor , 0 , false
	words := strings.FieldsFunc( strings.ToLower( text ) , func( letter rune ) bool {
		return letter == ' ' || letter == '-' || letter == '_' || letter == ',' || letter == '.'
	} )
	for _ , word := range words {
		if word == "the" || word == "of" || word == "card" { continue }
		if word == "rook" || word == "bird" {
			bird = true
			continue
		}
		if found , ok := ReadColor( word ); ok && color == NoColor {
			color = found
			continue
		}
		found , ok := spokenNumbers[ word ]
		if ok == false {
			if short , short_err := ParseCard( strings.ToUpper( word ) ); short_err == nil && color == NoColor && number == 0 {
				color , number = short.Color , short.Number
				continue
			}
			found , _ = strconv.Atoi( word )
		}
		if found < 1 || found > 14 || number != 0 { return }
		number = found
	}
	switch {
	case bird && color == NoColor && number == 0:
		card , err = TheRook , nil
	case bird == false && color != NoColor && number != 0:
		card , err = Card{ Color: color , Number: number } , nil
	}
	return
}

// ReadColor is ParseColor in any case, and by the letter cards are written
// with.
func ReadColor( text string ) ( color Color , ok bool ) {
	text = strings.ToLower( strings.TrimSpace( text ) )
	if color , ok = ParseColor( text ); ok { return }
	for _ , candidate := range Colors {
		if strings.ToLower( colorLetters[ candidate ] ) == text {
			color , ok = candidate , true
			return
		}
	}
	return
}
