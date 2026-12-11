package routes

import (
	http "net/http"
	strings "strings"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "rook/server/models"
)

// A table's join and watch codes name its instance: "<iid>.<code>". The
// code reaches the route whole, dot and all; a bare code, as links from
// before instances were, is looked up in the request's own instance; and a
// code naming another instance finds nothing.
func TestATablesJoinCodeNamesItsInstance( t *testing.T ) {
	fixture := newAuthFixture( t )
	// The fixture's config is bare; game.max_tables is a real config's.
	fixture.cfg.MaxTables = 10
	host := fixture.signIn( t , fixture.owner.ID )
	status , reply := send( t , host , "/api/tables" , fiber.Map{ "name": "Friday" } )
	if status != fiber.StatusOK && status != fiber.StatusCreated { t.Fatalf( "create: %d %v" , status , reply ) }
	code , _ := reply[ "join_code" ].( string )
	scope := fixture.store.Scope()
	if strings.HasPrefix( code , scope + "." ) == false { t.Fatalf( "the join code should start with the instance: %q (scope %q)" , code , scope ) }

	bob , err := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	if err != nil { t.Fatal( err ) }
	guest := fixture.signIn( t , bob.ID )
	if status , reply := guest.do( t , http.MethodGet , "/api/table-join/" + code , nil ); status != fiber.StatusOK {
		t.Fatalf( "join info: %d %v" , status , reply )
	}
	bare := strings.TrimPrefix( code , scope + "." )
	if status , reply := guest.do( t , http.MethodGet , "/api/table-join/" + bare , nil ); status != fiber.StatusOK {
		t.Fatalf( "an old bare code: %d %v" , status , reply )
	}
	if status , _ := guest.do( t , http.MethodGet , "/api/table-join/abcdefghijkl." + bare , nil ); status != fiber.StatusNotFound {
		t.Fatalf( "a code naming another instance should find nothing, got %d" , status )
	}
}
