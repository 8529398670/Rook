package db

import (
	bolt "go.etcd.io/bbolt"
)

// Rook's database from before instances had buckets the template names
// differently. These let the one-time move (models.AdoptRookLegacy) read a
// bucket this build no longer creates, and remove it once its records have
// moved.

// HasBucket is whether the bucket exists in this database.
func ( tx *Tx ) HasBucket( bucket string ) ( result bool ) {
	result = tx.tx.Bucket( []byte( bucket ) ) != nil
	return
}

// DropBucket removes a bucket and everything in it. A missing one is fine.
func ( tx *Tx ) DropBucket( bucket string ) ( err error ) {
	if tx.HasBucket( bucket ) == false { return }
	err = tx.tx.DeleteBucket( []byte( bucket ) )
	return
}

// ForEachReverse is ForEach from the last key to the first: newest first
// for a bucket keyed by sequence (Rook's game archive).
func ( store *Store ) ForEachReverse( bucket string , newItem func() any , visit func( key []byte , item any ) bool ) ( err error ) {
	err = store.bolt.View( func( tx *bolt.Tx ) ( tx_err error ) {
		cursor := tx.Bucket( []byte( bucket ) ).Cursor()
		for key , value := cursor.Last(); key != nil; key , value = cursor.Prev() {
			item := newItem()
			if tx_err = store.decode( bucket , key , value , item ); tx_err != nil { return }
			if visit( append( []byte( nil ) , key... ) , item ) == false { return }
		}
		return
	} )
	return
}

// EnsureBucket makes a bucket this build does not list, for a test that
// builds a database the way Rook's old build left it.
func ( tx *Tx ) EnsureBucket( bucket string ) ( err error ) {
	_ , err = tx.tx.CreateBucketIfNotExists( []byte( bucket ) )
	return
}
