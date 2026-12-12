// Boot and routing. Load the language file, ask /api/me once, then show one
// of four screens based on the URL hash:
//
//   #/                 the lobby
//   #/t/<id>           a table
//   #/settings/<part>  one settings page: account, play, invites or
//                      admin (bare #/settings is account)
//   #/logs             the activity log (the owner's)
//   #/appearance       the themes: pick, make and edit them
//                      (themes_editor.js). #/display and
//                      #/settings/display, from before, land here.
//   #/games            the game history (#/games/<id> for one game)
//   #/rules            the rules (#/strategy for the strategy tips, #/bots
//                      for the computer players, #/about for the app)
//   #/join/<code>      a table's join link
//   #/watch/<code>     a table's watch link
//   #/signup/<cred>    a multi-use sign-up link
//
// A view link, /view/<credential>, is a path like a login link: it shows
// one account read-only (see showViewConfirm and showViewing).
//
// The last three, and the rules and strategy, also work signed out: they are how people get in. So does
// a one-time login link, /login/<credential> -- a path, not a hash, because
// the server answers it with this page (see showLoginConfirm).
//
// Do not re-check the session anywhere else -- the server is the authority,
// and a second client-side notion of "am I logged in" is how the two drift
// apart. Each screen is its own file with enter() and leave(); this file only
// decides which one is showing.
const App = {
  me: null,
  screen: null,

  async init() {
    try {
      await I18n.load();
      I18n.apply();
    } catch ( error ) {
      // Without the language file every label is blank. This is the one
      // place that can afford a hardcoded string.
      document.body.textContent = "Could not load the language file.";
      return;
    }

    Cards.init();
    Sheet.init();
    Fullscreen.init();
    this.drawArt();

    let me = { authenticated: false };
    try {
      me = await Api.me();
    } catch ( error ) {
      Toast.show( I18n.get( "errors.network" ) , "error" );
    }

    this.me = me.authenticated ? me : null;
    if ( this.loginCredential() !== "" ) {
      this.showLoginConfirm();
      return;
    }
    if ( this.viewCredential() !== "" ) {
      await this.showViewConfirm();
      return;
    }
    if ( this.me ) this.showViewing( this.me );
    Join.init();
    Signup.init();
    Table.init( this.me );
    if ( this.me ) {
      Settings.init( me );
      Profile.init( me );
      Lobby.init( me );
      // Before Nav: it loads the account's themes, which repaints the page in
      // the one this account uses if this browser had another.
      ThemeEditor.init( me );
      Nav.init( me );
      Player.init();
      Global.start( me );
      // A newer build or a saved frontend file (fresh.js, live.js).
      Fresh.init( me );
      Live.init( me );
    }
    ThemeMenu.init();
    // With a newer build waiting, the switch is a page load instead (fresh.js).
    window.addEventListener( "hashchange" , () => {
      if ( !Fresh.swap() ) this.route();
    } );
    this.route();
  },

  showSignedOut() {
    this.show( "screen-signed-out" );
    // An old-style login redirect lands here with ?login=invalid rather than
    // explaining what was wrong with the link -- see routes/auth.go.
    const params = new URLSearchParams( window.location.search );
    if ( params.get( "login" ) === "invalid" && I18n.get( "signed_out.invalid_link" ) !== "" ) {
      Dom.show( Dom.get( "invalid-link" ) , true );
    }
  },

  // A login link is /login/<credential>, and the server answers it with this
  // page. Nothing has been redeemed at that point.
  loginCredential() {
    const prefix = "/login/";
    const path = window.location.pathname;
    if ( path.indexOf( prefix ) !== 0 ) return "";
    try {
      return decodeURIComponent( path.slice( prefix.length ) ).replace( /\/+$/ , "" );
    } catch ( error ) {
      return "";
    }
  },

  // Only looking: a viewer account, or a browser opened through a view link.
  // The page hides every [data-write] control and makes no writes of its
  // own; the server refuses them anyway (security.ViewOnly).
  readOnly() {
    return Boolean( this.me && ( this.me.viewing || this.me.role === "viewer" ) );
  },

  // A view link is /view/<credential>: the same page, nothing spent yet.
  viewCredential() {
    const prefix = "/view/";
    const path = window.location.pathname;
    if ( path.indexOf( prefix ) !== 0 ) return "";
    try {
      return decodeURIComponent( path.slice( prefix.length ) ).replace( /\/+$/ , "" );
    } catch ( error ) {
      return "";
    }
  },

  // Opening a view link only shows this, for the same reason as a login
  // link. Someone signed in is told that opening the view signs them out of
  // their own account: the browser then holds only the viewing session.
  //
  // A link made with auto_open opens without the button: the page asks the
  // server first (auto), and a link without it answers 409, spending
  // nothing, so the question is shown after all. Someone signed in to their
  // own account here is always asked, so a link never signs them out of it
  // silently.
  async showViewConfirm() {
    if ( !this.me || this.me.viewing ) {
      try {
        await Api.openView( this.viewCredential() , true );
        window.location.replace( "/" );
        return;
      } catch ( error ) {
        if ( error.status === 400 ) {
          window.history.replaceState( null , "" , "/" );
          this.show( "screen-view" );
          Dom.show( Dom.get( "view-confirm-button" ) , false );
          Dom.show( Dom.get( "view-body" ) , false );
          Dom.show( Dom.get( "view-invalid" ) , true );
          return;
        }
        // 409: the link wants the button. Anything else (rate limited,
        // network) spent nothing either, so the button can try again.
      }
    }
    this.show( "screen-view" );
    // Someone already viewing has no account of their own here to lose.
    if ( this.me && !this.me.viewing ) {
      const warning = I18n.format( "view_confirm.switch_warning" , { name: this.me.display_name } );
      if ( warning !== "" ) {
        const box = Dom.get( "view-switch-warning" );
        Dom.text( box , warning );
        Dom.show( box , true );
      }
    }
    const button = Dom.get( "view-confirm-button" );
    button.addEventListener( "click" , async () => {
      button.disabled = true;
      try {
        await Api.openView( this.viewCredential() );
        window.location.replace( "/" );
      } catch ( error ) {
        if ( error.status === 400 ) {
          window.history.replaceState( null , "" , "/" );
          Dom.show( button , false );
          Dom.show( Dom.get( "view-body" ) , false );
          Dom.show( Dom.get( "view-switch-warning" ) , false );
          Dom.show( Dom.get( "view-invalid" ) , true );
          return;
        }
        button.disabled = false;
        Toast.error( error );
      }
    } );
  },

  // Mark the page read-only for a viewer or a view link (style.css hides
  // [data-write], and [data-sign-in] while viewing), and through a view link
  // made with show_banner say whose account this is, with the way out.
  showViewing( me ) {
    document.documentElement.toggleAttribute( "data-view-only" , this.readOnly() );
    const viewing = Boolean( me.viewing );
    document.documentElement.toggleAttribute( "data-viewing" , viewing );
    // Only a link made with show_banner says whose account this is and
    // offers the way out; otherwise nothing says it is a view.
    const banner = viewing && Boolean( me.viewing.show_banner );
    Dom.show( Dom.get( "viewing-banner" ) , banner );
    if ( !banner ) return;
    Dom.text( Dom.get( "viewing-text" ) , I18n.format( "app.viewing_body" , { name: me.display_name } ) );
    const label = me.viewing.label || "";
    Dom.text( Dom.get( "viewing-label" ) , label ? I18n.format( "app.viewing_label" , { label: label } ) : "" );
    Dom.show( Dom.get( "viewing-label" ) , label !== "" );
    Dom.get( "viewing-stop-button" ).addEventListener( "click" , async () => {
      try {
        await Api.logout();
      } catch ( error ) { /* signed out or not, start again */ }
      window.location.replace( "/" );
    } );
  },

  // Opening a login link only shows this. The link is spent by the POST the
  // button sends, so a chat app's link preview or a mail scanner fetching the
  // URL cannot use it up, and someone already signed in is told they are
  // about to switch accounts rather than being switched silently.
  showLoginConfirm() {
    this.show( "screen-login" );
    if ( this.me ) {
      const warning = I18n.format( "login_confirm.switch_warning" , { name: this.me.display_name } );
      if ( warning !== "" ) {
        const box = Dom.get( "login-switch-warning" );
        Dom.text( box , warning );
        Dom.show( box , true );
      }
    }

    const button = Dom.get( "login-confirm-button" );
    button.addEventListener( "click" , async () => {
      button.disabled = true;
      try {
        await Api.login( this.loginCredential() );
        // replace, not assign: the link should not stay in the back button.
        window.location.replace( "/" );
      } catch ( error ) {
        if ( error.status === 400 ) {
          // Spent, expired, or never valid. Say so here, and take the dead
          // link out of the address bar so a refresh does not ask again.
          window.history.replaceState( null , "" , "/" );
          Dom.show( button , false );
          Dom.show( Dom.get( "login-body" ) , false );
          Dom.show( Dom.get( "login-switch-warning" ) , false );
          Dom.show( Dom.get( "login-invalid" ) , true );
          return;
        }
        // Anything else (rate limited, network) leaves the link unspent,
        // so let them try again.
        button.disabled = false;
        Toast.error( error );
      }
    } );
  },

  // Fill every [data-art] slot with its drawing.
  drawArt() {
    Dom.all( "[data-art]" ).forEach( function ( slot ) {
      Dom.clear( slot );
      switch ( slot.getAttribute( "data-art" ) ) {
        case "splash":
          slot.appendChild( Art.wordmarkSvg( "wordmark-art" ) );
          slot.appendChild( Art.birdSvg( "bird-art" ) );
          break;
        case "wordmark":
          slot.appendChild( Art.wordmarkSvg( "wordmark-art" ) );
          break;
        case "bird":
          slot.appendChild( Art.birdSvg( "bird-art" ) );
          break;
      }
    } );
  },

  route() {
    let hash = window.location.hash || "#/";
    // Where the themes used to be: they are Appearance now.
    if ( hash === "#/display" || hash === "#/settings/display" ) {
      hash = "#/appearance";
      window.history.replaceState( null , "" , hash );
    }
    const match = function ( prefix ) {
      const found = hash.match( new RegExp( "^#/" + prefix + "/([A-Za-z0-9_.-]+)$" ) );
      return found ? found[ 1 ] : null;
    };
    let next = Lobby;
    let argument = null;
    if ( match( "t" ) ) {
      next = Table;
      argument = { id: match( "t" ) };
    } else if ( match( "watch" ) ) {
      next = Table;
      argument = { watch: match( "watch" ) };
    } else if ( match( "join" ) ) {
      next = Join;
      argument = match( "join" );
    } else if ( match( "signup" ) ) {
      next = Signup;
      argument = match( "signup" );
    } else if ( hash === "#/settings" ) {
      next = Settings;
    } else if ( match( "settings" ) ) {
      next = Settings;
      argument = match( "settings" );
    } else if ( hash === "#/logs" && this.me && this.me.game_admin ) {
      next = Logs;
    } else if ( hash === "#/appearance" && !this.readOnly() ) {
      next = ThemeEditor;
    } else if ( [ "#/rules" , "#/strategy" , "#/bots" , "#/about" ].indexOf( hash ) >= 0 ) {
      next = Guide;
      argument = hash.slice( 2 );
    } else if ( hash === "#/games" ) {
      next = Games;
    } else if ( match( "games" ) ) {
      next = Games;
      argument = match( "games" );
    }

    // Signed out, only the link screens are open.
    const open = next === Join || next === Signup || next === Guide || ( next === Table && argument.watch );
    if ( !this.me && !open ) {
      if ( this.screen ) this.screen.leave();
      this.screen = null;
      this.showSignedOut();
      return;
    }

    if ( this.screen && this.screen !== next ) this.screen.leave();
    Sheet.close( true );
    Title.set( I18n.get( "app.title" ) ); // a table puts its own name here
    this.screen = next;
    if ( this.me ) Nav.mark( this.navHash( hash ) );
    this.show( next.screenId );
    next.enter( argument );
  },

  // The sidebar link a hash belongs to: every page of the guide is Info, one
  // game is Game history, and bare Settings is its first section.
  navHash( hash ) {
    if ( [ "#/rules" , "#/strategy" , "#/bots" , "#/about" ].indexOf( hash ) >= 0 ) return "#/rules";
    if ( hash.indexOf( "#/games/" ) === 0 ) return "#/games";
    if ( hash === "#/settings" ) return "#/settings/account";
    return hash;
  },

  go( hash ) {
    if ( window.location.hash === hash ) {
      this.route();
      return;
    }
    window.location.hash = hash;
  },

  show( id ) {
    Dom.all( ".screen" ).forEach( function ( screen ) { screen.hidden = screen.id !== id; } );
    document.body.setAttribute( "data-screen" , id );
    window.scrollTo( 0 , 0 );
  },

  // Kept for the template's keys.js, which reports failures through here.
  showError( message ) {
    Toast.show( message || I18n.get( "errors.generic" ) , "error" );
  },
};

document.addEventListener( "DOMContentLoaded" , function () {
  App.init();
} );
