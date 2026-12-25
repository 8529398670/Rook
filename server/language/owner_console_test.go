package language

import (
	os "os"
	filepath "path/filepath"
	regexp "regexp"
	strings "strings"
	testing "testing"
)

// Every label the owner's console (static/owner) names has text in
// language.yaml. A blank one hides its button, and a blank question skips the
// "are you sure", so each is a mistake unless it is listed here.
var blank_on_purpose = map[ string ]bool{
	"undo.nothing":   true, // nothing left to undo: no toast
	"docs.mcp_title": true, // Rook has no MCP reference
}

var (
	marked_label = regexp.MustCompile( `data-(?:i18n|empty)="([a-z0-9_]+\.[a-z0-9_]+)"` )
	marked_attrs = regexp.MustCompile( `data-i18n-attr="([^"]+)"` )
	quoted_label = regexp.MustCompile( `"([a-z0-9_]+)\.([a-z0-9_]*[a-z0-9])"` )
	js_comment   = regexp.MustCompile( `(?m)^\s*//.*$` )
	job_name     = regexp.MustCompile( `registry\.Register\( "([a-z-]+)"` )
	expires_key  = regexp.MustCompile( `"(expires_[a-z0-9]+)" \]` )
)

func TestEveryOwnerConsoleLabelHasText( t *testing.T ) {
	raw , err := os.ReadFile( "../../config/language.yaml" )
	if err != nil { t.Fatal( err ) }
	lang , err := Parse( raw )
	if err != nil { t.Fatal( err ) }

	used := map[ string ]string{}
	page , err := os.ReadFile( "../../static/owner/index.html" )
	if err != nil { t.Fatal( err ) }
	for _ , match := range marked_label.FindAllStringSubmatch( string( page ) , -1 ) { used[ match[ 1 ] ] = "index.html" }
	for _ , match := range marked_attrs.FindAllStringSubmatch( string( page ) , -1 ) {
		for _ , pair := range strings.Split( match[ 1 ] , "," ) {
			if _ , key , ok := strings.Cut( pair , ":" ); ok { used[ strings.TrimSpace( key ) ] = "index.html" }
		}
	}

	scripts , _ := filepath.Glob( "../../static/owner/js/*.js" )
	if len( scripts ) == 0 { t.Fatal( "no owner console scripts found" ) }
	for _ , path := range scripts {
		source , err := os.ReadFile( path )
		if err != nil { t.Fatal( err ) }
		name , code := filepath.Base( path ) , js_comment.ReplaceAllString( string( source ) , "" )
		for _ , match := range quoted_label.FindAllStringSubmatch( code , -1 ) {
			// Only names whose first half is a section of language.yaml.
			if _ , section := lang.values[ match[ 1 ] ]; section { used[ match[ 1 ] + "." + match[ 2 ] ] = name }
		}
		if name == "login_links.js" {
			for _ , match := range expires_key.FindAllStringSubmatch( code , -1 ) { used[ "login_links." + match[ 1 ] ] = name }
		}
	}
	for _ , key := range []string{ "live" , "live_unlimited" , "my_live" , "my_live_unlimited" } { used[ "login_links." + key ] = "login_links.js" }

	// The Jobs screen names each job from jobs.job_<name>.
	for _ , path := range []string{ "../../main.go" , "../jobs/housekeeping.go" } {
		source , err := os.ReadFile( path )
		if err != nil { t.Fatal( err ) }
		for _ , match := range job_name.FindAllStringSubmatch( string( source ) , -1 ) {
			used[ "jobs.job_" + strings.ReplaceAll( match[ 1 ] , "-" , "_" ) ] = filepath.Base( path )
		}
	}

	if len( used ) < 300 { t.Fatalf( "only %d labels found, so the search is broken" , len( used ) ) }
	for key , where := range used {
		if lang.Get( key ) == "" && blank_on_purpose[ key ] == false { t.Errorf( "%s has no text (%s)" , key , where ) }
	}
}
