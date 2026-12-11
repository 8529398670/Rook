package routes

import (
	http "net/http"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	models "rook/server/models"
)

// Rook's player powers (can-hint, can-undo, can-reshuffle, can-invite,
// avatar) are account routes on the template's ladder (RequireAccountAdmin):
// a second admin -- the account the project portal works through -- sets them
// on players, never on the owner's seat or another admin. Game settings are
// the owner's or an instance admin's (RequireInstanceAdmin).

var playerPowers = map[ string ]fiber.Map{
	"can-hint":      { "can_hint": true },
	"can-undo":      { "can_undo": true },
	"can-reshuffle": { "can_reshuffle": true },
	"can-invite":    { "can_invite": true },
	"avatar":        { "icon": "" , "color": "" },
}

func TestASecondAdminSetsAPlayersPowers( t *testing.T ) {
	fixture := newAuthFixture( t )
	admin , err := models.CreateUser( fixture.store , "Pia" , models.RoleAdmin )
	if err != nil { t.Fatal( err ) }
	key , _ , err := models.IssueAPIKey( fixture.store , admin.ID , "portal" , models.RoleAdmin , time.Hour )
	if err != nil { t.Fatal( err ) }
	for action , body := range playerPowers {
		if status , reply := fixture.withKey( t , key , http.MethodPost , userPath( fixture.alice , action ) , body ); status != fiber.StatusOK {
			t.Fatalf( "%s on a player: %d %v" , action , status , reply )
		}
	}
	alice , err := models.GetUser( fixture.store , fixture.alice.ID )
	if err != nil { t.Fatal( err ) }
	if alice.CanHint == false || alice.CanUndo == false || alice.CanReshuffle == false || alice.CanInvite == false {
		t.Fatalf( "the powers did not stick: %+v" , alice )
	}
}

func TestASecondAdminLeavesTheOwnerAndOtherAdminsAlone( t *testing.T ) {
	fixture := newAuthFixture( t )
	admin , err := models.CreateUser( fixture.store , "Pia" , models.RoleAdmin )
	if err != nil { t.Fatal( err ) }
	peer , err := models.CreateUser( fixture.store , "Pat" , models.RoleAdmin )
	if err != nil { t.Fatal( err ) }
	key , _ , err := models.IssueAPIKey( fixture.store , admin.ID , "portal" , models.RoleAdmin , time.Hour )
	if err != nil { t.Fatal( err ) }
	for _ , target := range []*models.User{ fixture.owner , peer } {
		for action , body := range playerPowers {
			if status , reply := fixture.withKey( t , key , http.MethodPost , userPath( target , action ) , body ); status != fiber.StatusForbidden {
				t.Fatalf( "a second admin's %s on %s: %d %v, want 403" , action , target.DisplayName , status , reply )
			}
		}
	}

	// Game settings are not a second admin's: the route is not there for them.
	if status , reply := fixture.withKey( t , key , http.MethodGet , "/api/admin/settings" , nil ); status != fiber.StatusNotFound {
		t.Fatalf( "a second admin reading game settings: %d %v, want 404" , status , reply )
	}
	// The owner's own session has them.
	if status , reply := fixture.signIn( t , fixture.owner.ID ).do( t , http.MethodGet , "/api/admin/settings" , nil ); status != fiber.StatusOK {
		t.Fatalf( "the owner reading game settings: %d %v" , status , reply )
	}
}

func TestAPlayerIsNoAccountAdmin( t *testing.T ) {
	fixture := newAuthFixture( t )
	key , _ , err := models.IssueAPIKey( fixture.store , fixture.alice.ID , "mine" , models.RoleUser , time.Hour )
	if err != nil { t.Fatal( err ) }
	if status , reply := fixture.withKey( t , key , http.MethodPost , userPath( fixture.owner , "can-hint" ) , fiber.Map{ "can_hint": true } ); status != fiber.StatusForbidden {
		t.Fatalf( "a player setting powers: %d %v, want 403" , status , reply )
	}
}
