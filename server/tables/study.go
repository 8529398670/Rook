package tables

import (
	game "rook/server/game"
	models "rook/server/models"
)

// Study is what the user could have worked out from their seat (game.Study).
// Unlike Hint it suggests nothing, so it needs no permission: everything in
// it is in their own hand or was played in front of them. ok is false with no
// hand to study, or no seat.
func ( hub *Hub ) Study( id string , user *models.User ) ( study game.Study , ok bool ) {
	if there , guest := hub.away( id , user ); there != nil {
		study , ok = there.Study( id , guest )
		return
	}
	table := hub.table( id )
	if table == nil || user == nil { return }
	table.mu.Lock()
	defer table.mu.Unlock()
	seat := table.seatOf( user.ID )
	if seat < 0 || table.Game == nil { return }
	study , ok = table.Game.Study( seat ) , true
	return
}
