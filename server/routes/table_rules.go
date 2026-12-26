package routes

import (
	strconv "strconv"
	strings "strings"

	game "rook/server/game"
	tables "rook/server/tables"
)

// tableRules is the rules a table is played by: the engine's facts, and the
// rest in sentences (rules_told in language.yaml), each option of the table
// worded the way it is set.
type tableRules struct {
	game.Rules
	How []string `json:"how_to_play"`
}

// tableReply is a table as the table routes answer it. The live stream sends
// the TableView alone: the rules never change under a page.
type tableReply struct {
	tables.TableView
	Rules tableRules `json:"rules"`
}

func ( handlers *Handlers ) rulesOf( options game.Options ) ( rules tableRules ) {
	rules = tableRules{ Rules: options.Rules() , How: []string{} }
	keys := []string{ "teams" , "bidding" , "kitty" , "following" , "winning" , "rook" }
	if options.RookAnytime { keys = append( keys , "rook_anytime" ) } else { keys = append( keys , "rook_follows" ) }
	if options.RookFirstTrick == false { keys = append( keys , "rook_not_first" ) }
	keys = append( keys , "last_trick" , "scoring" )
	if options.PlayTo == 0 { keys = append( keys , "one_hand" ) } else { keys = append( keys , "play_to" ) }
	swap := strings.NewReplacer(
		"{min}" , strconv.Itoa( rules.MinBid ) , "{max}" , strconv.Itoa( rules.MaxBid ) , "{step}" , strconv.Itoa( rules.BidStep ) ,
		"{play_to}" , strconv.Itoa( options.PlayTo ) ,
	)
	for _ , key := range keys { rules.How = append( rules.How , swap.Replace( handlers.Language.Get( "rules_told." + key ) ) ) }
	return
}
