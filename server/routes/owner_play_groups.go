package routes

import (
	errors "errors"

	fiber "github.com/gofiber/fiber/v3"

	instances "rook/server/instances"
	logs "rook/server/logs"
)

// Rook's own: which instances' players see and play with each other
// (instances/play_groups.go, tables/linked.go).

type playsWithRequest struct {
	instancePath
	IIDs []string `json:"iids" jsonschema:"maxItems=1000" jsonschema_description:"The other instances it plays with, all of them. Empty: it plays on its own."`
}

type playsWithReply struct {
	Ok        bool     `json:"ok"`
	PlaysWith []string `json:"plays_with" jsonschema_description:"The other instances it now plays with."`
}

// @route("POST /api/owner/instances/{iid}/plays-with", summary="Choose who an instance plays with",
//     tag="Instances", role=OWNER, use=[handlers.Guard.RequireControl], errors=(404,409,410),
//     description="Makes this instance and the ones listed one group, whose players share the lobby, tables, chat, direct messages and online list without being told they are in different instances. "
//         "The list is the whole group: one listed that was in another group moves to this one, and any left out of the old group stay together without this one. "
//         "Players who no longer play together lose their seats at each other's tables at once. Accounts and settings are never shared.",
// )
func ( handlers *Handlers ) setPlaysWith( c fiber.Ctx , in *playsWithRequest ) ( reply *playsWithReply , err error ) {
	change_err := handlers.Instances.SetPlaysWith( in.IID , in.IIDs )
	if errors.Is( change_err , instances.ErrBadPlayGroup ) {
		err = refuse( fiber.StatusConflict , change_err.Error() )
		return
	}
	if change_err != nil {
		err = instanceRefusal( change_err )
		return
	}
	handlers.Hubs.Relink()
	reply = &playsWithReply{ Ok: true , PlaysWith: []string{} }
	for _ , other := range handlers.Instances.PlaysWith( in.IID ) { reply.PlaysWith = append( reply.PlaysWith , other.IID ) }
	handlers.audit( c , logs.KindAdmin , "instance plays with set" , fiber.Map{ "instance": in.IID , "plays_with": reply.PlaysWith } )
	return
}
