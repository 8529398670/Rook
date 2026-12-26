package routes

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	url "net/url"
	regexp "regexp"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"
	fasthttp "github.com/valyala/fasthttp"

	mcp "rook/server/mcp"
	security "rook/server/security"
)

// The game's tools: tables, play, chat, games and profiles.
//
// These routes write their own replies, read their ids from the path, and
// have guards of their own in use= (RequireRewind, RequireAccountAdmin). A tool that called the handler directly would skip
// those guards, so throughRoute sends the call through the app again as the
// HTTP request it stands for, with the same key: what a tool may do is what
// that key may do over HTTP, by construction.

var relayPathValue = regexp.MustCompile( `^[A-Za-z0-9_.-]+$` )
var relayPathName = regexp.MustCompile( `\{(\w+)\}` )

// throughRoute is the call= of every tool whose route writes its own reply.
// The arguments have been checked against in by the time it runs.
func throughRoute[ In any ]( call *mcp.Call , in *In ) ( reply any , err error ) {
	arguments := map[ string ]json.RawMessage{}
	if trimmed := bytes.TrimSpace( call.Args ); len( trimmed ) > 0 {
		if err = json.Unmarshal( trimmed , &arguments ); err != nil { return }
	}
	method , path , _ := strings.Cut( call.Route , " " )
	path , err = relayPath( path , arguments )
	if err != nil { return }

	var request fasthttp.Request
	call.Ctx.Request().Header.CopyTo( &request.Header )
	request.Header.SetMethod( method )
	request.Header.Del( fiber.HeaderContentEncoding )
	request.Header.Del( fiber.HeaderAcceptEncoding )
	request.Header.Del( fiber.HeaderTransferEncoding )
	if method == fiber.MethodGet {
		request.Header.Del( fiber.HeaderContentType )
		request.Header.SetContentLength( 0 )
		if query := relayQuery( arguments ); query != "" { path += "?" + query }
	} else {
		body , encode_err := json.Marshal( arguments )
		if encode_err != nil {
			err = encode_err
			return
		}
		request.Header.SetContentType( fiber.MIMEApplicationJSON )
		request.SetBody( body )
	}
	request.SetRequestURI( path )

	var inner fasthttp.RequestCtx
	inner.Init( &request , call.Ctx.RequestCtx().RemoteAddr() , nil )
	security.MarkRelayed( &inner )
	call.Ctx.App().Server().Handler( &inner )

	status , body := inner.Response.StatusCode() , bytes.Clone( inner.Response.Body() )
	if status >= 200 && status < 300 && json.Valid( body ) {
		reply = json.RawMessage( body )
		return
	}
	var refusal struct {
		Error string `json:"error"`
	}
	// 503 is a refusal with a reason too: too_many_tables.
	if ( status >= 400 && status < 500 || status == fiber.StatusServiceUnavailable ) && json.Unmarshal( body , &refusal ) == nil && refusal.Error != "" {
		err = mcp.Refuse( refusal.Error )
		return
	}
	err = fmt.Errorf( "%s answered %d" , call.Route , status )
	return
}

// relayPath fills a route's {parameters} from the arguments, taking each out
// so it is not sent twice. An id is letters, digits, _ - and . (an instance's
// share code has one); anything else could name a different path.
func relayPath( path string , arguments map[ string ]json.RawMessage ) ( filled string , err error ) {
	filled = relayPathName.ReplaceAllStringFunc( path , func( match string ) ( value string ) {
		name := match[ 1 : len( match )-1 ]
		value = relayText( arguments[ name ] )
		delete( arguments , name )
		if relayPathValue.MatchString( value ) == false || strings.Trim( value , "." ) == "" {
			err = errors.Join( err , mcp.Refuse( "invalid " + name ) )
		}
		return
	} )
	return
}

func relayQuery( arguments map[ string ]json.RawMessage ) ( query string ) {
	values := url.Values{}
	for name , raw := range arguments { values.Set( name , relayText( raw ) ) }
	query = values.Encode()
	return
}

// relayText is an argument as a URL has it: a string without its quotes, a
// number as it was written.
func relayText( raw json.RawMessage ) ( text string ) {
	if json.Unmarshal( raw , &text ) != nil { text = string( raw ) }
	return
}
