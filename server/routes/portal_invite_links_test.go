package routes

import (
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	models "rook/server/models"
)

// ProjectPortal's invite-link contract, served over Rook's sign-up links
// (portal_invite_links.go). The tests use the admin key the portal holds.

func portalAdminKey( t *testing.T , fixture *authFixture ) ( credential string ) {
	t.Helper()
	credential , _ , err := models.IssueAPIKey( fixture.store , fixture.owner.ID , "portal" , models.RoleAdmin , 12 * 24 * time.Hour )
	if err != nil { t.Fatal( err ) }
	return
}

func TestInviteLinksAreAListedCapability( t *testing.T ) {
	fixture := newAuthFixture( t )
	_ , me := fixture.withKey( t , portalAdminKey( t , fixture ) , http.MethodGet , "/api/me" , nil )
	if strings.Contains( strings.Join( anyStrings( me[ "capabilities" ] ) , "," ) , "invite_links" ) == false {
		t.Fatalf( "invite_links missing: %v" , me[ "capabilities" ] )
	}
}

func anyStrings( value any ) ( result []string ) {
	for _ , item := range value.( []any ) { result = append( result , item.( string ) ) }
	return
}

func TestAnAdminKeyMakesListsAndRevokesInviteLinks( t *testing.T ) {
	fixture := newAuthFixture( t )
	key := portalAdminKey( t , fixture )

	status , made := fixture.withKey( t , key , http.MethodPost , "/api/admin/invite-links" , fiber.Map{ "label": "Chess club" , "max_uses": 3 , "days": 2 } )
	if status != fiber.StatusCreated { t.Fatalf( "create: %d %v" , status , made ) }
	path , _ := made[ "join_path" ].( string )
	if strings.HasPrefix( path , "/join/" ) == false || len( path ) < 20 { t.Fatalf( "join_path %q" , path ) }
	if made[ "label" ] != "Chess club" || made[ "max_uses" ] != float64( 3 ) || made[ "remaining" ] != float64( 3 ) || made[ "role" ] != "user" || made[ "live" ] != true || made[ "revoked" ] != false {
		t.Fatalf( "%v" , made )
	}
	if _ , err := time.Parse( time.RFC3339 , made[ "expires_at" ].( string ) ); err != nil { t.Fatalf( "expires_at: %v" , made[ "expires_at" ] ) }

	// What it opens: a person signing up through the credential.
	credential := strings.TrimPrefix( path , "/join/" )
	signup := fixture.browser()
	if status , reply := signup.post( t , "/api/signup/info" , fiber.Map{ "credential": credential } ); status != fiber.StatusForbidden && status != fiber.StatusOK {
		t.Fatalf( "info: %d %v" , status , reply )
	}
	link , err := models.LoadSignupLink( fixture.store , credential )
	if err != nil || link.MaxUses != 3 || link.CreatedBy != fixture.owner.ID { t.Fatalf( "%v %v" , link , err ) }

	// A second, with the defaults and the explicit default role.
	status , second := fixture.withKey( t , key , http.MethodPost , "/api/admin/invite-links" , fiber.Map{ "label": "Defaults" , "role": "user" } )
	if status != fiber.StatusCreated || second[ "max_uses" ] != float64( portalLinkDefaultUses ) { t.Fatalf( "defaults: %d %v" , status , second )}

	status , list := fixture.withKey( t , key , http.MethodGet , "/api/admin/invite-links?limit=200" , nil )
	rows , _ := list[ "invite_links" ].([]any)
	if status != fiber.StatusOK || len( rows ) != 2 { t.Fatalf( "list: %d %v" , status , list ) }
	if rows[ 0 ].( map[ string ]any )[ "label" ] != "Defaults" { t.Fatalf( "not newest first: %v" , rows ) }
	for _ , row := range rows {
		if _ , leaked := row.( map[ string ]any )[ "join_path" ]; leaked { t.Fatalf( "list shows a credential: %v" , row ) }
	}

	id := made[ "id" ].( string )
	status , reply := fixture.withKey( t , key , http.MethodPost , "/api/admin/invite-links/" + id + "/revoke" , fiber.Map{} )
	if status != fiber.StatusOK { t.Fatalf( "revoke: %d %v" , status , reply ) }
	if _ , err := models.LoadSignupLink( fixture.store , credential ); err == nil { t.Fatal( "a revoked link still loads" ) }
	_ , list = fixture.withKey( t , key , http.MethodGet , "/api/admin/invite-links" , nil )
	for _ , item := range list[ "invite_links" ].([]any ) {
		row := item.( map[ string ]any )
		if row[ "id" ] == id && ( row[ "revoked" ] != true || row[ "live" ] != false ) { t.Fatalf( "%v" , row ) }
	}
	if status , _ := fixture.withKey( t , key , http.MethodPost , "/api/admin/invite-links/nosuch/revoke" , fiber.Map{} ); status != fiber.StatusNotFound { t.Fatalf( "unknown: %d" , status ) }
}

func TestInviteLinkRoutesRefuseBadInputAndNonAdmins( t *testing.T ) {
	fixture := newAuthFixture( t )
	key := portalAdminKey( t , fixture )
	for _ , body := range []fiber.Map{
		{ "max_uses": 3 } , { "label": strings.Repeat( "x" , 81 ) } , { "label": "a" , "max_uses": 1001 } ,
		{ "label": "a" , "days": 366 } , { "label": "a" , "max_uses": -1 } , { "label": "a" , "role": "admin" } , { "label": "a" , "role": "viewer" } ,
	} {
		if status , reply := fixture.withKey( t , key , http.MethodPost , "/api/admin/invite-links" , body ); status != fiber.StatusBadRequest { t.Errorf( "%v: %d %v" , body , status , reply ) }
	}
	// A plain user's key, and nobody at all.
	if status , _ := fixture.withKey( t , fixture.userKey , http.MethodGet , "/api/admin/invite-links" , nil ); status != fiber.StatusForbidden { t.Errorf( "user key list: %d" , status ) }
	if status , _ := fixture.withKey( t , fixture.userKey , http.MethodPost , "/api/admin/invite-links" , fiber.Map{ "label": "x" } ); status != fiber.StatusForbidden { t.Errorf( "user key create: %d" , status ) }
	if status , _ := fixture.browser().do( t , http.MethodGet , "/api/admin/invite-links" , nil ); status != fiber.StatusUnauthorized { t.Errorf( "anonymous: %d" , status ) }
}

func TestJoinPathLandsOnTheSignupPage( t *testing.T ) {
	fixture := newAuthFixture( t )
	request , _ := http.NewRequest( http.MethodGet , "/join/abc123.def-456_x" , nil )
	response , err := fixture.app.Test( request , fiber.TestConfig{ Timeout: 10 * time.Second } )
	if err != nil { t.Fatal( err ) }
	if response.StatusCode != fiber.StatusFound || response.Header.Get( "Location" ) != "/#/signup/abc123.def-456_x" || response.Header.Get( "Referrer-Policy" ) != "no-referrer" {
		t.Fatalf( "%d %v" , response.StatusCode , response.Header )
	}
	request , _ = http.NewRequest( http.MethodGet , "/join/bad%0d%0aX:y" , nil )
	response , err = fixture.app.Test( request , fiber.TestConfig{ Timeout: 10 * time.Second } )
	if err != nil { t.Fatal( err ) }
	if response.Header.Get( "Location" ) != "/" { t.Fatalf( "odd credential: %d %v" , response.StatusCode , response.Header )}
}
