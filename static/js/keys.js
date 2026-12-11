// The API keys screen: what has standing, non-browser access to this app.
//
// Its own file with its own init(), per the convention in the frontend
// reference -- app.js stays the account/admin screen rather than growing a
// second one. app.js calls Keys.init( me ) once it knows who is signed in.
//
// Two sections, and the difference matters: "my keys" is for every signed-in
// user, and the all-keys table is the owner's answer to "who and what can get
// in". A key created here carries a role from the same set users have, and can
// never be given more than the account that owns it.
const Keys = {
  me: null,

  async init( me ) {
    this.me = me;
    // The server can switch the whole feature off (API_KEYS=false). When it
    // has, the endpoints are gone, so showing the panel would only produce a
    // form that 404s.
    if ( me.api_keys_enabled === false ) return;

    Dom.show( Dom.get( "api-keys-panel" ) , true );
    // What a key can call: api.json in app.repo, else the server's own, and
    // the same reference written for people, config/api.md: where the
    // repository's site renders it when app.repo is set, else this server's
    // own /docs/api page.
    if ( me.openapi_url ) {
      Dom.get( "key-spec-link" ).setAttribute( "href" , me.openapi_url );
      Dom.show( Dom.get( "key-spec-line" ) , true );
      // The same reference written for people, config/api.md: where the
      // repository's site renders it when app.repo is set, else this
      // server's own /docs/api page.
      if ( me.api_doc_url ) {
        Dom.get( "key-doc-link" ).setAttribute( "href" , me.api_doc_url );
        Dom.show( Dom.get( "key-doc-part" ) , true );
      }
    }
    // Only an admin is offered the role choice. A non-admin has exactly one
    // option, and an "admin" entry the server would refuse is worse than no
    // choice at all.
    Dom.show( Dom.get( "key-role-field" ) , me.role === "admin" );
    Dom.get( "create-key-form" ).addEventListener( "submit" , this.onCreate.bind( this ) );
    Dom.get( "copy-key-button" ).addEventListener( "click" , this.onCopy.bind( this ) );
    await this.refresh();

    // Everyone's keys: the owner's view alone.
    if ( !me.game_admin ) return;
    Dom.show( Dom.get( "admin-keys-panel" ) , true );
    await this.refreshAll();
  },

  // A key is shown once, on creation, and is unrecoverable afterwards -- the
  // server stores only a hash. Saying so next to the value is the whole reason
  // this box exists rather than a toast that disappears.
  showSecret( credential ) {
    Dom.text( Dom.get( "key-secret-value" ) , credential );
    Dom.show( Dom.get( "key-secret-box" ) , true );
  },

  async onCopy() {
    await Dom.copy( Dom.get( "key-secret-value" ) , Dom.get( "key-copied-notice" ) );
  },

  async onCreate( event ) {
    event.preventDefault();
    const name = Dom.get( "key-name" ).value.trim();
    const role = this.me.role === "admin" ? Dom.get( "key-role" ).value : "user";

    // An empty field means "no opinion", which the server reads as its
    // configured default. Sending 0 instead would ask for a key that never
    // expires, which is a different thing and has to be typed on purpose.
    const rawDays = Dom.get( "key-days" ).value.trim();
    const expiresInDays = rawDays === "" ? null : Number( rawDays );

    try {
      const created = await Api.createKey( name , role , expiresInDays );
      this.showSecret( created.credential );
      Dom.get( "key-name" ).value = "";
      await this.refresh();
      if ( this.me.game_admin ) await this.refreshAll();
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  // Dates are rendered in the viewer's own timezone, and a key with no expiry
  // says so rather than showing a blank cell.
  formatWhen( value ) {
    if ( !value ) return I18n.get( "api_keys.never" );
    const parsed = new Date( value );
    if ( isNaN( parsed.getTime() ) ) return I18n.get( "api_keys.never" );
    return parsed.toLocaleString();
  },

  statusText( key ) {
    if ( key.revoked ) return I18n.get( "api_keys.status_revoked" );
    if ( key.expired ) return I18n.get( "api_keys.status_expired" );
    // A key that may make sign-in links is as good as a browser session, so
    // it says so in both tables.
    if ( key.may_sign_in ) return I18n.get( "api_keys.status_active" ) + ", " + I18n.get( "api_keys.status_sign_in" );
    return I18n.get( "api_keys.status_active" );
  },

  // The Sign-in links switch on one of your own keys: on, the key may make
  // your account a one-time login link (15 minutes at most). Only on your own
  // table -- nobody else may flip it, not even the owner. Turning it on asks
  // first; turning it off does not, and voids any unused link the key made.
  signInButton( key ) {
    if ( !key.live && !key.may_sign_in ) return null;
    const text = I18n.get( key.may_sign_in ? "api_keys.sign_in_on_button" : "api_keys.sign_in_off_button" );
    if ( text === "" ) return null;
    return Dom.el( "button" , {
      class: key.may_sign_in ? "small" : "secondary small",
      text: text,
      attrs: { "aria-pressed": key.may_sign_in ? "true" : "false" },
      on: { click: async function () {
        const on = !key.may_sign_in;
        if ( on ) {
          const question = I18n.get( "api_keys.sign_in_confirm" );
          if ( question !== "" && !window.confirm( question ) ) return;
        }
        try {
          await Api.setKeySignIn( key.id , on );
          await Keys.refresh();
          if ( Keys.me.game_admin ) await Keys.refreshAll();
        } catch ( error ) { App.showError( error.message ); }
      } },
    } );
  },

  // revokeButton is shared by both tables: the only difference is which
  // endpoint kills the key, so that is the parameter.
  revokeButton( key , revoke ) {
    if ( !key.live ) return Dom.el( "span" , { class: "muted" , text: "" } );
    return this.actionButton( "api_keys.revoke_button" , "api_keys.revoke_confirm" , function () { return revoke( key.id ); } );
  },

  // deleteButton removes any key outright, live or dead -- the All API keys
  // table only.
  deleteButton( key ) {
    return this.actionButton( "api_keys.delete_button" , "api_keys.delete_confirm" , function () { return Api.deleteAnyKey( key.id ); } );
  },

  actionButton( textKey , confirmKey , run ) {
    return Dom.el( "button" , {
      class: "secondary small",
      text: I18n.get( textKey ),
      on: { click: async function () {
        // An empty confirm message means "do not ask", following the same
        // language.yaml rule as every other string here.
        const question = I18n.get( confirmKey );
        if ( question !== "" && !window.confirm( question ) ) return;
        try {
          await run();
          await Keys.refresh();
          if ( Keys.me.game_admin ) await Keys.refreshAll();
        } catch ( error ) { App.showError( error.message ); }
      } },
    } );
  },

  async refresh() {
    const body = Dom.get( "keys-table" ).querySelector( "tbody" );
    let keys = [];
    try {
      keys = await Api.listKeys();
    } catch ( error ) {
      App.showError( error.message );
      return;
    }

    Dom.clear( body );
    keys.forEach( function ( key ) {
      // createElement + textContent throughout: a key's name is free text its
      // owner typed. See the note at the top of dom.js.
      body.appendChild( Dom.el( "tr" , { children: [
        Dom.el( "td" , { text: key.name } ),
        Dom.el( "td" , { text: key.role } ),
        Dom.el( "td" , { text: Keys.statusText( key ) } ),
        Dom.el( "td" , { text: Keys.formatWhen( key.last_used_at ) } ),
        Dom.el( "td" , { text: Keys.formatWhen( key.expires_at ) } ),
        Dom.el( "td" , { children: [
          Dom.el( "div" , { class: "row-actions" , children: [
            Keys.signInButton( key ),
            Keys.revokeButton( key , function ( id ) { return Api.revokeKey( id ); } ),
          ].filter( Boolean ) } ),
        ] } ),
      ] } ) );
    } );
  },

  async refreshAll() {
    const body = Dom.get( "admin-keys-table" ).querySelector( "tbody" );
    let keys = [];
    try {
      keys = await Api.listAllKeys();
    } catch ( error ) {
      App.showError( error.message );
      return;
    }

    Dom.clear( body );
    keys.forEach( function ( key ) {
      body.appendChild( Dom.el( "tr" , { children: [
        Dom.el( "td" , { text: key.display_name || ( "#" + key.user_id ) } ),
        Dom.el( "td" , { text: key.name } ),
        Dom.el( "td" , { text: key.role } ),
        Dom.el( "td" , { text: Keys.statusText( key ) } ),
        Dom.el( "td" , { text: Keys.formatWhen( key.last_used_at ) } ),
        Dom.el( "td" , { children: [
          Dom.el( "div" , { class: "row-actions" , children: [
            Keys.revokeButton( key , function ( id ) { return Api.revokeAnyKey( id ); } ),
            Keys.deleteButton( key ),
          ] } ),
        ] } ),
      ] } ) );
    } );
  },
};
