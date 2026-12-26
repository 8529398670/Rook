package game

import (
	slices "slices"
	strconv "strconv"
)

// Rules is how the cards work at a table with these options, for a player
// that has to be told: worked out from the same rank and Points the engine
// plays by, so the two cannot disagree.
type Rules struct {
	// Order is a color that is not trump, strongest first; TrumpOrder is
	// trump, with the Rook in its place.
	Order      []string `json:"order_high_to_low"`
	TrumpOrder []string `json:"trump_order_high_to_low"`
	// Points is what each card counts for its taker; one not here counts 0.
	Points      map[ string ]int `json:"card_points"`
	TotalPoints int              `json:"points_in_a_hand"`
	MinBid      int              `json:"lowest_bid"`
	MaxBid      int              `json:"highest_bid"`
	BidStep     int              `json:"bid_step"`
}

const rookName = "Rook"

func ( options Options ) Rules() ( rules Rules ) {
	cards := []Card{ TheRook }
	for number := 1; number <= 14; number++ { cards = append( cards , Card{ Color: Red , Number: number } ) }
	slices.SortFunc( cards , func( a Card , b Card ) int { return b.rank( options.RookRank ) - a.rank( options.RookRank ) } )
	rules = Rules{
		Points: map[ string ]int{} , TotalPoints: TotalPoints ,
		MinBid: OpeningBid + BidStep , MaxBid: MaxBid , BidStep: BidStep ,
	}
	for _ , card := range cards {
		name := strconv.Itoa( card.Number )
		if card.IsRook() { name = rookName } else { rules.Order = append( rules.Order , name ) }
		rules.TrumpOrder = append( rules.TrumpOrder , name )
		if points := card.Points(); points > 0 { rules.Points[ name ] = points }
	}
	return
}
