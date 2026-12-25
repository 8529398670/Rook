// Every call to the server goes through here, so the things that are easy to
// forget -- sending the cookie, attaching the CSRF token, turning a non-2xx
// response into a real Error -- happen once instead of at each call site.
const Api = {
  csrfToken: null,
  statusCodes: { 401: "signed_out" , 403: "forbidden" , 429: "rate_limited" },

  async request( path , options ) {
    const settings = options || {};
    const response = await fetch( path , {
      method: settings.method || "GET",
      // The session cookie is the only credential; without this an
      // authenticated request silently arrives as an anonymous one.
      credentials: "same-origin",
      headers: { "Content-Type": "application/json" },
      body: settings.body ? JSON.stringify( settings.body ) : undefined,
    } );

    // Which build answered: a page left open across a deploy hears about it
    // here (fresh.js). Not every page loads fresh.js.
    if ( typeof Fresh !== "undefined" ) Fresh.heard( response.headers.get( "X-App-Version" ) );

    let payload = {};
    try {
      payload = await response.json();
    } catch ( parseError ) {
      payload = {};
    }

    if ( !response.ok ) {
      const error = new Error( payload.error || response.statusText );
      error.status = response.status;
      // Game and table refusals are codes ("must_follow_suit"), which the
      // page turns into a sentence with I18n.error( code ). The template's
      // own refusals are short English phrases instead; for those the HTTP
      // status is the useful part.
      const code = String( payload.error || "" );
      error.code = /^[a-z_]+$/.test( code ) ? code : ( this.statusCodes[ response.status ] || "generic" );
      throw error;
    }
    return payload;
  },

  // Any state-changing call carries the per-session CSRF token in the body.
  // Wrapping it here means a new endpoint cannot forget it.
  async post( path , body ) {
    return this.request( path , {
      method: "POST",
      body: Object.assign( {} , body || {} , { csrf_token: this.csrfToken } ),
    } );
  },

  async me() {
    try {
      const payload = await this.request( "/api/me" );
      this.csrfToken = payload.csrf_token;
      return payload;
    } catch ( error ) {
      if ( error.status === 401 ) return { authenticated: false };
      throw error;
    }
  },

  // The one POST with no CSRF token: there is no session yet to hold one.
  // The server guards it by requiring this JSON body instead -- see
  // server/routes/auth.go.
  login( credential ) {
    return this.request( "/api/login" , { method: "POST" , body: { credential: credential } } );
  },

  rename( displayName )        { return this.post( "/api/account/rename" , { display_name: displayName } ); },
  logout()                     { return this.post( "/api/logout" ); },
  sessions()                   { return this.request( "/api/account/sessions" ); },
  // Logs (owner only; the server answers anyone else with 404). q is the
  // search box as typed; the server parses it.
  logDays( query )             { return this.request( "/api/owner/logs/days" + ( query ? "?q=" + encodeURIComponent( query ) : "" ) ); },
  logDay( day , query , before ) {
    const params = new URLSearchParams();
    if ( query ) params.set( "q" , query );
    if ( before !== null && before !== undefined ) params.set( "before" , String( before ) );
    const tail = params.toString();
    return this.request( "/api/owner/logs/days/" + encodeURIComponent( day ) + ( tail ? "?" + tail : "" ) );
  },
  logStreamPath()              { return "/api/owner/logs/stream"; },
  logDownloadPath( day )       { return "/api/owner/logs/days/" + encodeURIComponent( day ) + "/download"; },
  deleteLogDay( day )          { return this.post( "/api/owner/logs/days/" + encodeURIComponent( day ) + "/delete" ); },
  pruneLogs()                  { return this.post( "/api/owner/logs/prune" ); },
  ipNames()                    { return this.request( "/api/owner/logs/ip-names" ); },
  setIpName( target , name )   { return this.post( "/api/owner/logs/ip-names" , { target: target , name: name } ); },
  deleteIpName( target )       { return this.post( "/api/owner/logs/ip-names/delete" , { target: target } ); },
  // Your whole list of themes (null: back to the defaults), the built-in
  // themes it has seen and the one you use; or only the one you use. See theme.js.
  setThemes( themes , id , builtins ) { return this.post( "/api/account/themes" , { themes: themes , theme_id: id , builtins: builtins || 0 } ); },
  setTheme( id )               { return this.post( "/api/account/theme" , { theme_id: id } ); },
  // The themes everyone without their own list sees (admins); null is the
  // built-in ones.
  themeDefaults()              { return this.request( "/api/admin/theme-defaults" ); },
  // Table pictures (backgrounds.js). An upload's body is the JPEG itself,
  // so its CSRF token goes in a header instead.
  backgrounds()                { return this.request( "/api/account/backgrounds" ); },
  deleteBackground( id )       { return this.post( "/api/account/backgrounds/" + encodeURIComponent( id ) + "/delete" ); },
  async uploadBackground( blob , shared ) {
    let response;
    try {
      response = await fetch( shared ? "/api/admin/backgrounds" : "/api/account/backgrounds" , {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "image/jpeg" , "X-CSRF-Token": this.csrfToken || "" },
        body: blob,
      } );
    } catch ( networkError ) {
      const error = new Error( "network" );
      error.code = "network";
      throw error;
    }
    let payload = {};
    try { payload = await response.json(); } catch ( parseError ) { payload = {}; }
    if ( !response.ok ) {
      const error = new Error( payload.error || response.statusText );
      error.status = response.status;
      const code = String( payload.error || "" );
      error.code = /^[a-z_]+$/.test( code ) ? code : ( response.status === 413 ? "background_too_big" : this.statusCodes[ response.status ] || "generic" );
      throw error;
    }
    return payload;
  },
  // The one POST with no CSRF token, like login: opening a view link spends it.
  // auto is the page opening it with no button pressed; a link not made for
  // that answers 409 and spends nothing.
  openView( credential , auto ) {
    const body = { credential: credential };
    if ( auto ) body.auto = true;
    return this.request( "/api/view" , { method: "POST" , body: body } );
  },
  // View links: this account shown read-only to whoever holds the link.
  // options is the request body: label, max_uses, expires_in_minutes.
  viewLinks()                  { return this.request( "/api/account/view-links" ); },
  createViewLink( options )    { return this.post( "/api/account/view-links" , options ); },
  revokeViewLink( linkId )     { return this.post( "/api/account/view-links/" + encodeURIComponent( linkId ) + "/revoke" ); },
  userViewLinks( userId )      { return this.request( "/api/admin/users/" + userId + "/view-links" ); },
  createUserViewLink( userId , options ) { return this.post( "/api/admin/users/" + userId + "/view-links" , options ); },
  revokeUserViewLink( userId , linkId ) {
    return this.post( "/api/admin/users/" + userId + "/view-links/" + encodeURIComponent( linkId ) + "/revoke" );
  },
  // Mirrors (admin only): one account's data kept copied into another's.
  mirrors( userId )            { return this.request( "/api/admin/mirrors?user_id=" + encodeURIComponent( userId ) ); },
  createMirror( fromUserId , toUserId , twoWay , onNameClash ) {
    return this.post( "/api/admin/mirrors" , { from_user_id: fromUserId , to_user_id: toUserId , two_way: twoWay , on_name_clash: onNameClash } );
  },
  syncMirror( mirrorId )       { return this.post( "/api/admin/mirrors/" + encodeURIComponent( mirrorId ) + "/sync" ); },
  deleteMirror( mirrorId , removeCopies ) {
    return this.post( "/api/admin/mirrors/" + encodeURIComponent( mirrorId ) + "/delete" , { remove_copies: removeCopies } );
  },
  setThemeDefaults( themes , builtins ) { return this.post( "/api/admin/theme-defaults" , { themes: themes , builtins: builtins || 0 } ); },
  revokeSession( id )          { return this.post( "/api/account/sessions/" + encodeURIComponent( id ) + "/revoke" ); },
  revokeOtherSessions()        { return this.post( "/api/account/sessions/revoke-others" ); },
  async listTeam()             { return ( await this.request( "/api/team" ) ).members; },
  async listUsers()            { return ( await this.request( "/api/admin/users" ) ).users; },
  createUser( name , role )    { return this.post( "/api/admin/users" , { display_name: name , role: role } ); },
  reissueLogin( userId )       { return this.post( "/api/admin/users/" + userId + "/reissue-login" ); },
  setDisabled( userId , flag ) { return this.post( "/api/admin/users/" + userId + "/disabled" , { disabled: flag } ); },
  revokeAccess( userId )       { return this.post( "/api/admin/users/" + userId + "/revoke-access" ); },
  adminRename( userId , name ) { return this.post( "/api/admin/users/" + userId + "/rename" , { display_name: name } ); },
  adminSetAvatar( userId , icon , color ) {
    return this.post( "/api/admin/users/" + userId + "/avatar" , { icon: icon , color: color } );
  },
  deleteUser( userId )         { return this.post( "/api/admin/users/" + userId + "/delete" ); },
  setRole( userId , role )     { return this.post( "/api/admin/users/" + userId + "/role" , { role: role } ); },

  // The chat everyone shares, and who is online (global.js).
  globalChat( text )           { return this.post( "/api/global/chat" , { text: text } ); },
  editGlobalChat( seq , text ) { return this.post( "/api/global/chat/" + seq + "/edit" , { text: text } ); },
  deleteGlobalChat( seq )      { return this.post( "/api/global/chat/" + seq + "/delete" ); },

  // Direct messages and invitations to play. Each answers with the global
  // snapshot, as the global stream sends it.
  sendDM( userId , text )      { return this.post( "/api/dm/" + userId , { text: text } ); },
  openDM( userId )             { return this.post( "/api/dm/" + userId + "/open" ); },
  closeDM( userId )            { return this.post( "/api/dm/" + userId + "/close" ); },
  readDM( userId , seq )       { return this.post( "/api/dm/" + userId + "/read" , { seq: seq } ); },
  editDM( userId , seq , text ) { return this.post( "/api/dm/" + userId + "/" + seq + "/edit" , { text: text } ); },
  deleteDM( userId , seq )     { return this.post( "/api/dm/" + userId + "/" + seq + "/delete" ); },
  // Presence: "I am using the app" (so you do not show as idle), and whether
  // someone else is online and idle.
  activity()                   { return this.post( "/api/activity" ); },
  presence( userId )           { return this.request( "/api/players/" + userId + "/presence" ); },
  invitePlayer( userId , as , tableId , name ) { return this.post( "/api/invite" , { user_id: userId , as: as , table_id: tableId || "" , name: name || "" } ); },

  // The game history: finished and abandoned games, newest first.
  listGames( offset )          { return this.request( "/api/games?offset=" + ( offset || 0 ) ); },
  getGame( id )                { return this.request( "/api/games/" + encodeURIComponent( id ) ); },
  deleteGame( id )             { return this.post( "/api/games/" + encodeURIComponent( id ) + "/delete" ); },

  // API keys. createKey's expiresInDays is passed through as-is including null,
  // because the server reads absent as "use the default" and 0 as "never
  // expires" -- collapsing them here would lose the distinction.
  async listKeys()             { return ( await this.request( "/api/keys" ) ).keys; },
  createKey( name , role , expiresInDays ) {
    return this.post( "/api/keys" , { name: name , role: role , expires_in_days: expiresInDays } );
  },
  revokeKey( keyId )           { return this.post( "/api/keys/" + encodeURIComponent( keyId ) + "/revoke" ); },
  setKeySignIn( keyId , on )   { return this.post( "/api/keys/" + encodeURIComponent( keyId ) + "/sign-in" , { may_sign_in: on } ); },
  async listAllKeys()          { return ( await this.request( "/api/admin/keys" ) ).keys; },
  revokeAnyKey( keyId )        { return this.post( "/api/admin/keys/" + encodeURIComponent( keyId ) + "/revoke" ); },
  deleteAnyKey( keyId )        { return this.post( "/api/admin/keys/" + encodeURIComponent( keyId ) + "/delete" ); },
  setCanInvite( userId , flag ) { return this.post( "/api/admin/users/" + userId + "/can-invite" , { can_invite: flag } ); },

  setCanHint( userId , flag )  { return this.post( "/api/admin/users/" + userId + "/can-hint" , { can_hint: flag } ); },
  setCanUndo( userId , flag )  { return this.post( "/api/admin/users/" + userId + "/can-undo" , { can_undo: flag } ); },
  setCanReshuffle( userId , flag ) { return this.post( "/api/admin/users/" + userId + "/can-reshuffle" , { can_reshuffle: flag } ); },
  getSettings()                { return this.request( "/api/admin/settings" ); },
  saveSettings( settings )     { return this.post( "/api/admin/settings" , settings ); },
  // Sign-up links: anyone who may invite manages their own; admins see all.
  listSignupLinks()            { return this.request( "/api/signup-links" ); },
  createSignupLink( label , maxUses , days ) {
    return this.post( "/api/signup-links" , { label: label , max_uses: maxUses , days: days } );
  },
  revokeSignupLink( id )       { return this.post( "/api/signup-links/" + encodeURIComponent( id ) + "/revoke" ); },
  deleteSignupLink( id )       { return this.post( "/api/signup-links/" + encodeURIComponent( id ) + "/delete" ); },

  // A one-time link that signs another device in as you.
  myLoginLink()                { return this.post( "/api/account/login-link" ); },
  deleteMe()                   { return this.post( "/api/account/delete" ); },
  // The one stream a page keeps open to hear what changed (changes.js).
  changesPath( topics )        { return "/api/changes" + ( topics ? "?topics=" + encodeURIComponent( topics ) : "" ); },

  // Your own look and PIN.
  profileOptions()             { return this.request( "/api/profile/options" ); },
  setAvatar( icon , color )    { return this.post( "/api/account/avatar" , { icon: icon , color: color } ); },
  setPin( pin )                { return this.post( "/api/account/pin" , { pin: pin } ); },
  setDefaultBotLevel( level )  { return this.post( "/api/account/bot-level" , { level: level } ); },
  setAutoPlayLevel( level )    { return this.post( "/api/account/auto-play-level" , { level: level } ); },
  setHintLevel( level )        { return this.post( "/api/account/hint-level" , { level: level } ); },
  setPartnerBotOutbids( on )   { return this.post( "/api/account/partner-bot-outbids" , { on: on } ); },

  // Join links and multi-use sign-up links. The sign-up credential goes in
  // the body, never the URL, so it stays out of server logs.
  joinInfo( code )             { return this.request( "/api/table-join/" + encodeURIComponent( code ) ); },
  joinTable( code )            { return this.post( "/api/table-join/" + encodeURIComponent( code ) ); },
  joinSignup( code , name )    { return this.post( "/api/table-join/" + encodeURIComponent( code ) + "/signup" , { display_name: name } ); },
  signupInfo( credential )     { return this.post( "/api/join/info" , { credential: credential } ); },
  signupMatch( credential , name ) { return this.post( "/api/join/match" , { credential: credential , display_name: name } ); },
  signupClaim( credential , userId , pin ) { return this.post( "/api/join/claim" , { credential: credential , user_id: userId , pin: pin || "" } ); },
  signupCreate( credential , name ) { return this.post( "/api/join/create" , { credential: credential , display_name: name } ); },

  // Card tables. Every action answers with the caller's fresh table view, so
  // the screen can update at once rather than waiting for the stream. The
  // query is a watcher's ?seat=N&all=1, kept on every call so the answer is
  // drawn from the seat they are watching.
  tableQuery: "",
  tablePath( id , action ) {
    return "/api/tables/" + encodeURIComponent( id ) + ( action ? "/" + action : "" ) + this.tableQuery;
  },
  watchPath( code , events ) {
    return "/api/watch/" + encodeURIComponent( code ) + ( events ? "/events" : "" ) + this.tableQuery;
  },
  listTables()                 { return this.request( "/api/tables" ); },
  createTable( name , options , trickPauseMs ) { return this.post( "/api/tables" , { name: name , options: options , trick_pause_ms: trickPauseMs || 0 } ); },
  getTable( id )               { return this.request( this.tablePath( id ) ); },
  getWatch( code )             { return this.request( this.watchPath( code ) ); },
  hint( id )                   { return this.request( this.tablePath( id , "hint" ) ); },
  autoPlay( id , on )          { return this.post( this.tablePath( id , "auto-play" ) , { on: on } ); },
  history( id )                { return this.request( this.tablePath( id , "history" ) ); },
  undo( id )                   { return this.post( this.tablePath( id , "undo" ) ); },
  redo( id )                   { return this.post( this.tablePath( id , "redo" ) ); },
  reshuffle( id )              { return this.post( this.tablePath( id , "reshuffle" ) ); },
  resetTo( id , to )           { return this.post( this.tablePath( id , "reset" ) , { to: to } ); },
  resume( id )                 { return this.post( this.tablePath( id , "resume" ) ); },
  setObservers( id , seeAll )  { return this.post( this.tablePath( id , "observers" ) , { see_all: seeAll } ); },
  setTrickPause( id , ms )     { return this.post( this.tablePath( id , "trick-pause" ) , { ms: ms } ); },
  setTablePowers( id , powers ) { return this.post( this.tablePath( id , "powers" ) , powers ); },
  sit( id , seat )             { return this.post( this.tablePath( id , "sit" ) , { seat: seat } ); },
  leave( id )                  { return this.post( this.tablePath( id , "leave" ) ); },
  addBot( id , seat , level )  { return this.post( this.tablePath( id , "bot" ) , { seat: seat , level: level } ); },
  setBotLevel( id , seat , level ) { return this.post( this.tablePath( id , "bot/level" ) , { seat: seat , level: level } ); },
  removeBot( id , seat )       { return this.post( this.tablePath( id , "bot/remove" ) , { seat: seat } ); },
  invite( id , seat , name )   { return this.post( this.tablePath( id , "invite" ) , { seat: seat , display_name: name } ); },
  assignSeat( id , seat , userId ) { return this.post( this.tablePath( id , "assign" ) , { seat: seat , user_id: userId } ); },
  removePlayer( id , seat )    { return this.post( this.tablePath( id , "seat/remove" ) , { seat: seat } ); },
  renameSeat( id , seat , name ) { return this.post( this.tablePath( id , "seat/rename" ) , { seat: seat , name: name } ); },
  shuffleBot( id , seat )      { return this.post( this.tablePath( id , "seat/shuffle" ) , { seat: seat } ); },
  unshuffleBot( id , seat )    { return this.post( this.tablePath( id , "seat/unshuffle" ) , { seat: seat } ); },
  setBotLook( id , seat , icon , color ) {
    return this.post( this.tablePath( id , "seat/look" ) , { seat: seat , icon: icon , color: color } );
  },
  // dealer: a seat number or "random" for a new table's first deal; left
  // out, whoever pressed Deal deals (and a rematch just moves the deal on).
  start( id , dealer ) {
    const body = dealer === "random" ? { random_dealer: true } : ( typeof dealer === "number" ? { dealer: dealer } : {} );
    return this.post( this.tablePath( id , "start" ) , body );
  },
  restart( id )                { return this.post( this.tablePath( id , "restart" ) ); },
  deleteTable( id )            { return this.post( this.tablePath( id , "delete" ) ); },
  bid( id , amount )           { return this.post( this.tablePath( id , "bid" ) , { amount: amount } ); },
  pass( id )                   { return this.post( this.tablePath( id , "bid" ) , { amount: 0 } ); },
  bury( id , cards , trump )   { return this.post( this.tablePath( id , "bury" ) , { cards: cards , trump: trump } ); },
  play( id , card )            { return this.post( this.tablePath( id , "play" ) , { card: card } ); },
  continueHand( id )           { return this.post( this.tablePath( id , "continue" ) ); },
  chat( id , text )            { return this.post( this.tablePath( id , "chat" ) , { text: text } ); },
  editChat( id , seq , text )  { return this.post( this.tablePath( id , "chat/" + seq + "/edit" ) , { text: text } ); },
  deleteChat( id , seq )       { return this.post( this.tablePath( id , "chat/" + seq + "/delete" ) ); },
  watchChat( code , name , text ) {
    return this.post( "/api/watch/" + encodeURIComponent( code ) + "/chat" + this.tableQuery , { name: name , text: text } );
  },

  // Taking over a bot's seat: a watcher asks, the host (or an admin) answers.
  requestSeat( id , seat )     { return this.post( this.tablePath( id , "takeover" ) , { seat: seat } ); },
  cancelRequest( id )          { return this.post( this.tablePath( id , "takeover/cancel" ) ); },
  answerRequest( id , userId , accept ) {
    return this.post( this.tablePath( id , "takeover/answer" ) , { user_id: userId , accept: accept } );
  },

  // The whole game so far, hand by hand, for the game log.
  record( id )                 { return this.request( "/api/tables/" + encodeURIComponent( id ) + "/record" ); },
  watchRecord( code )          { return this.request( "/api/watch/" + encodeURIComponent( code ) + "/record" ); },
};
