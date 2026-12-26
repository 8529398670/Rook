package game

// Study is what a careful player in one seat would have worked out by now:
// what is still out, who has shown they are out of a color, and what each
// side still needs. It is counted from that seat's own cards, the kitty if it
// buried it, and the cards everyone saw played -- the same memory the Hard
// bot plays from -- so it is teaching, never a look at another hand.
type Study struct {
	// Role is bidding, bidder, bidders_partner or defender.
	Role string
	// HandPoints is the point cards still in the seat's own hand.
	HandPoints int
	Colors     []ColorStudy
	// RookOut: the seat has not seen the Rook.
	RookOut bool
	// ToMake is what the bidding team still needs for its bid, and ToSet
	// what the others still need to stop it. Zero once it is settled that
	// way, and before the bid is won.
	ToMake int
	ToSet  int
	// ToTake is the points nobody has taken yet, the buried ones included.
	ToTake int
	// Winning is who holds the trick on the table, -1 with none, and
	// TrickPoints what is in it.
	Winning     int
	TrickPoints int
}

type ColorStudy struct {
	Color Color
	Held  int
	// Out is how many of the color the seat has not seen, and TopOut the
	// strongest of them; TopHeld says the seat holds one that beats it.
	Out     int
	TopOut  *Card
	TopHeld bool
	Trump   bool
	// Without is the other seats that have shown they have none.
	Without []int
}

const (
	RoleBidding  = "bidding"
	RoleBidder   = "bidder"
	RolePartner  = "bidders_partner"
	RoleDefender = "defender"
)

func ( state *State ) Study( seat int ) ( study Study ) {
	memory := state.remember( seat )
	rook_rank := state.Options.RookRank
	study = Study{ Role: RoleBidding , Winning: state.CurrentWinner() , RookOut: memory.unseen[ cardIndex( TheRook ) ] }
	for _ , card := range state.Hands[ seat ] { study.HandPoints += card.Points() }
	for _ , play := range state.Trick.Plays { study.TrickPoints += play.Card.Points() }

	for _ , color := range Colors {
		found := ColorStudy{ Color: color , Trump: color == state.Trump , Without: []int{} }
		best := 0
		for _ , card := range state.Hands[ seat ] {
			if state.suitOf( card ) != color { continue }
			found.Held++
			best = max( best , card.rank( rook_rank ) )
		}
		top := 0
		for index , unseen := range memory.unseen {
			card := cardAt( index )
			if unseen == false || state.suitOf( card ) != color { continue }
			found.Out++
			if rank := card.rank( rook_rank ); rank > top { top , found.TopOut = rank , &card }
		}
		found.TopHeld = found.Held > 0 && best > top
		for other := 0; other < 4; other++ {
			if other != seat && memory.void[ other ][ colorIndex( color ) ] { found.Without = append( found.Without , other ) }
		}
		study.Colors = append( study.Colors , found )
	}

	study.ToTake = TotalPoints - state.Taken[ 0 ] - state.Taken[ 1 ]
	if state.Bidder < 0 { return }
	bidders := TeamOf( state.Bidder )
	study.ToMake = max( 0 , state.Bid-state.Taken[ bidders ] )
	study.ToSet = max( 0 , TotalPoints+BidStep-state.Bid-state.Taken[ 1-bidders ] )
	switch {
	case seat == state.Bidder:
		study.Role = RoleBidder
	case TeamOf( seat ) == bidders:
		study.Role = RolePartner
	default:
		study.Role = RoleDefender
	}
	return
}
