package instances

import (
	errors "errors"
	slices "slices"

	db "rook/server/db"
	encryption "rook/server/encryption"
)

// Play groups are Rook's own exception to instances being closed worlds: the
// owner may let the players of several instances see and play with each other.
// Only the card room is shared (server/tables/linked.go): the lobby, tables,
// chat, direct messages and who is online. Accounts, sign-in, settings, logs
// and files stay each instance's own.
//
// Instances in the same group carry the same PlayGroup. An instance is in at
// most one group, so who plays with whom is never one-sided.

// ErrBadPlayGroup refuses a group naming an instance that cannot be in one.
var ErrBadPlayGroup = errors.New( "instances: only instances that are not deleted can play together" )

// nextNumberLocked is the next free instance number. Numbers start at 1 and
// are never reused, because a purged instance keeps its row.
func ( manager *Manager ) nextNumberLocked() ( number uint32 ) {
	for _ , instance := range manager.registry { number = max( number , instance.Number ) }
	number++
	return
}

// numberAll numbers every instance made before numbers existed, oldest first.
func ( manager *Manager ) numberAll() ( err error ) {
	for _ , instance := range manager.List() {
		if instance.Number != 0 { continue }
		manager.mu.Lock()
		instance.Number = manager.nextNumberLocked()
		manager.mu.Unlock()
		if err = manager.control.Put( db.BucketInstances , []byte( instance.IID ) , &instance ); err != nil { return }
		manager.mu.Lock()
		manager.registry[ instance.IID ] = instance
		manager.mu.Unlock()
	}
	return
}

// SetPlaysWith makes iid and the instances in with one play group, exactly:
// an instance in with that was in another group moves to this one, and anyone
// left out of iid's old group no longer plays with iid but still plays with
// the others left out. An empty with leaves iid on its own. All the rows
// change in one transaction.
func ( manager *Manager ) SetPlaysWith( iid string , with []string ) ( err error ) {
	manager.groupMu.Lock()
	defer manager.groupMu.Unlock()
	wanted := map[string]bool{ iid: true }
	for _ , other := range with { wanted[ other ] = true }
	for member := range wanted {
		instance , ok := manager.Get( member )
		switch {
		case ok == false:
			err = ErrUnknown
		case instance.Status == StatusPurged && member == iid:
			err = ErrPurged
		case instance.Status == StatusPurged:
			err = ErrBadPlayGroup
		}
		if err != nil { return }
	}

	group := ""
	if len( wanted ) > 1 { group = encryption.GenerateURLToken( iidBytes ) }
	groups := map[string]string{}
	for _ , instance := range manager.List() {
		groups[ instance.IID ] = instance.PlayGroup
		if wanted[ instance.IID ] { groups[ instance.IID ] = group }
	}
	// A group of one is no group.
	sizes := map[string]int{}
	for _ , name := range groups { sizes[ name ]++ }
	for member , name := range groups {
		if sizes[ name ] < 2 { groups[ member ] = "" }
	}

	changed := []Instance{}
	err = manager.control.Write( func( tx *db.Tx ) ( tx_err error ) {
		for member , name := range groups {
			row := &Instance{}
			if tx_err = tx.Get( db.BucketInstances , []byte( member ) , row ); tx_err != nil { return }
			if row.PlayGroup == name { continue }
			row.PlayGroup = name
			if tx_err = tx.Put( db.BucketInstances , []byte( member ) , row ); tx_err != nil { return }
			changed = append( changed , *row )
		}
		return
	} )
	if err != nil { return }
	manager.mu.Lock()
	for _ , row := range changed {
		current := manager.registry[ row.IID ]
		current.PlayGroup = row.PlayGroup
		manager.registry[ row.IID ] = current
	}
	manager.mu.Unlock()
	return
}

// PlaysWith is every other instance in iid's play group, whatever its
// status, oldest first.
func ( manager *Manager ) PlaysWith( iid string ) ( result []Instance ) {
	instance , ok := manager.Get( iid )
	if ok == false || instance.PlayGroup == "" { return }
	result = slices.DeleteFunc( manager.List() , func( other Instance ) bool {
		return other.IID == iid || other.PlayGroup != instance.PlayGroup
	} )
	return
}

// OnActive registers fn to run when an instance comes back into use: brought
// back from the archive, or online after a restore. Register before serving.
func ( manager *Manager ) OnActive( fn func( iid string ) ) {
	manager.mu.Lock()
	manager.onActive = append( manager.onActive , fn )
	manager.mu.Unlock()
}

func ( manager *Manager ) notifyActive( iid string ) {
	manager.mu.Lock()
	hooks := slices.Clone( manager.onActive )
	manager.mu.Unlock()
	for _ , hook := range hooks { hook( iid ) }
}
