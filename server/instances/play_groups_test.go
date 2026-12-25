package instances

import (
	errors "errors"
	testing "testing"

	config "rook/server/config"
)

func TestPlayGroupsAreExactlyWhatWasAsked( t *testing.T ) {
	cfg , err := config.ForTest( t.TempDir() )
	if err != nil { t.Fatal( err ) }
	manager , err := Open( cfg )
	if err != nil { t.Fatal( err ) }
	ids := []string{}
	for _ , name := range []string{ "A" , "B" , "C" , "D" } {
		instance , create_err := manager.Create( name )
		if create_err != nil { t.Fatal( create_err ) }
		if int( instance.Number ) != len( ids ) + 1 { t.Fatalf( "%s has number %d" , name , instance.Number ) }
		ids = append( ids , instance.IID )
	}
	sizes := func( want ...int ) {
		t.Helper()
		for index , iid := range ids {
			if got := len( manager.PlaysWith( iid ) ); got != want[ index ] { t.Fatalf( "instance %d plays with %d, want %v" , index , got , want ) }
		}
	}
	set := func( iid string , with ...string ) {
		t.Helper()
		if set_err := manager.SetPlaysWith( iid , with ); set_err != nil { t.Fatal( set_err ) }
	}
	set( ids[ 0 ] , ids[ 1 ] )
	sizes( 1 , 1 , 0 , 0 )
	set( ids[ 2 ] , ids[ 3 ] )
	sizes( 1 , 1 , 1 , 1 )
	// C moves over; D, left by itself, is in no group.
	set( ids[ 0 ] , ids[ 1 ] , ids[ 2 ] )
	sizes( 2 , 2 , 2 , 0 )
	if err = manager.SetPlaysWith( ids[ 0 ] , []string{ NewIID() } ); !errors.Is( err , ErrUnknown ) { t.Fatalf( "%v" , err ) }
	sizes( 2 , 2 , 2 , 0 )
	set( ids[ 1 ] )
	sizes( 1 , 0 , 1 , 0 )
	// Two left out together stay together.
	set( ids[ 0 ] , ids[ 1 ] , ids[ 2 ] , ids[ 3 ] )
	set( ids[ 0 ] , ids[ 1 ] )
	sizes( 1 , 1 , 1 , 1 )
	set( ids[ 3 ] )
	sizes( 1 , 1 , 0 , 0 )

	manager.Close()
	if manager , err = Open( cfg ); err != nil { t.Fatal( err ) }
	defer manager.Close()
	sizes( 1 , 1 , 0 , 0 )
}
