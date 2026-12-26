package routes

import (
	fiber "github.com/gofiber/fiber/v3"

	apidoc "rook/server/apidoc"
	game "rook/server/game"
	tables "rook/server/tables"
)

// Teaching: the Rules and Strategy pages people read (guide.* in
// language.yaml), for an agent to teach from, and beside a turn the part of
// them that fits it with what a careful player would have counted by then.

type getGuideIn struct {
	Topic   string `json:"topic,omitempty" query:"topic" jsonschema:"enum=rules,enum=strategy,enum=bots" jsonschema_description:"rules: how the game is played. strategy: how to play it well. bots: how the computer players think. Left out, the answer lists every topic's sections." error:"topic must be rules, strategy or bots"`
	Section string `json:"section,omitempty" query:"section" jsonschema_description:"One section of the topic, by its id. Left out, all of them."`
}

var guideTopics = []string{ "rules" , "strategy" , "bots" }

type guideReply struct {
	Topic    string           `json:"topic,omitempty"`
	Sections []map[string]any `json:"sections,omitempty"`
	// Topics is each topic's sections, by id and heading.
	Topics map[ string ][]guideEntry `json:"topics,omitempty"`
}

type guideEntry struct {
	ID      string `json:"id"`
	Heading string `json:"heading"`
}

// guideSections is a guide page, or the sections of it named in ids.
func ( handlers *Handlers ) guideSections( topic string , ids ...string ) ( sections []map[string]any ) {
	sections = []map[string]any{}
	add := func( section map[string]any ) {
		told := map[string]any{}
		// style is how the page draws it.
		for key , value := range section { if key != "style" { told[ key ] = value } }
		sections = append( sections , told )
	}
	all := handlers.Language.List( "guide." + topic )
	if len( ids ) == 0 {
		for _ , section := range all { add( section ) }
		return
	}
	for _ , id := range ids {
		for _ , section := range all {
			if section[ "id" ] == id { add( section ) }
		}
	}
	return
}

// @route("GET /api/guide", summary="Learn: rules and strategy", tag="Tables",
//     description="Rook's own guide, to teach from: the rules, the strategy (sizing up a hand, bidding, the kitty and "
//         "trump, playing as bidder, partner or defender, the Rook, playing to the score) and how the computer "
//         "players think. For a lesson about the hand being played, call wait_for_turn with teach.",
//     mcp="get_guide", read_only=True, call=throughRoute,
// )
func ( handlers *Handlers ) GetGuide( c fiber.Ctx , in *getGuideIn ) ( err error ) {
	reply := guideReply{ Topic: in.Topic }
	if in.Topic == "" {
		reply.Topics = map[ string ][]guideEntry{}
		for _ , topic := range guideTopics {
			for _ , section := range handlers.guideSections( topic ) {
				id , _ := section[ "id" ].( string )
				heading , _ := section[ "heading" ].( string )
				reply.Topics[ topic ] = append( reply.Topics[ topic ] , guideEntry{ ID: id , Heading: heading } )
			}
		}
		err = c.JSON( reply )
		return
	}
	if in.Section == "" {
		reply.Sections = handlers.guideSections( in.Topic )
	} else if reply.Sections = handlers.guideSections( in.Topic , in.Section ); len( reply.Sections ) == 0 {
		err = apidoc.Refuse( c , fiber.StatusNotFound , "no such section" , "" )
		return
	}
	err = c.JSON( reply )
	return
}

type lessonColor struct {
	Color string `json:"color"`
	Trump bool   `json:"trump"`
	Held  int    `json:"you_hold"`
	Out   int    `json:"still_out"`
	// TopOut is the strongest card of the color you have not seen.
	TopOut  string   `json:"highest_still_out,omitempty"`
	TopHeld bool     `json:"you_hold_the_highest"`
	Without []string `json:"known_to_have_none,omitempty"`
}

type lessonTrick struct {
	Winning string `json:"winning"`
	Ours    bool   `json:"your_team_is_winning"`
	Points  int    `json:"points"`
}

// lesson goes with a turn asked for with teach.
type lesson struct {
	Role       string        `json:"role"`
	HandPoints int           `json:"points_in_your_hand"`
	Colors     []lessonColor `json:"colors"`
	RookOut    bool          `json:"rook_still_out"`
	Trick      *lessonTrick  `json:"trick,omitempty"`
	ToMake     int           `json:"bidders_need,omitempty"`
	ToSet      int           `json:"defenders_need,omitempty"`
	ToTake     int           `json:"points_still_to_take"`
	// Read is the strategy sections that fit this turn. Theory is their
	// text, sent once a stage of the hand: the bidding, the kitty, and the
	// first trick.
	Read   []string         `json:"strategy_sections"`
	Theory []map[string]any `json:"theory,omitempty"`
}

func ( handlers *Handlers ) lessonFor( c fiber.Ctx , view *tables.TableView ) ( told *lesson ) {
	study , ok := handlers.hub( c ).Study( view.ID , viewerFrom( c ).User )
	if ok == false || view.Game == nil { return }
	tell := &teller{ handlers: handlers , view: view }
	told = &lesson{
		Role: study.Role , HandPoints: study.HandPoints , RookOut: study.RookOut ,
		ToMake: study.ToMake , ToSet: study.ToSet , ToTake: study.ToTake , Colors: []lessonColor{} ,
	}
	for _ , color := range study.Colors {
		entry := lessonColor{ Color: tell.color( color.Color.String() ) , Trump: color.Trump , Held: color.Held , Out: color.Out , TopHeld: color.TopHeld }
		if color.TopOut != nil { entry.TopOut = tell.card( color.TopOut.ID() ) }
		for _ , seat := range color.Without { entry.Without = append( entry.Without , tell.name( seat ) ) }
		told.Colors = append( told.Colors , entry )
	}
	if study.Winning >= 0 {
		told.Trick = &lessonTrick{ Winning: tell.name( study.Winning ) , Ours: game.TeamOf( study.Winning ) == game.TeamOf( view.You ) , Points: study.TrickPoints }
	}
	fresh := true
	switch view.Game.Phase {
	case game.PhaseBidding:
		told.Read = []string{ "hand" , "bidding" , "score" }
		// Once the seat has bid it has had these.
		fresh = view.Game.Seats[ view.You ].LastBid == 0
	case game.PhaseKitty:
		told.Read = []string{ "kitty" , "rook" }
	case game.PhasePlaying:
		told.Read = map[ string ][]string{
			game.RoleBidder: { "bidder" , "partner" , "rook" } , game.RolePartner: { "partner" , "rook" } , game.RoleDefender: { "defending" , "partner" , "rook" } ,
		}[ study.Role ]
		fresh = view.Game.TrickNumber == 1
	default:
		told.Read = []string{ "points_not_tricks" , "score" }
	}
	if fresh { told.Theory = handlers.guideSections( "strategy" , told.Read... ) }
	return
}
