// Settings panels about how people get in and what watchers see: the
// app-wide game settings (the owner only), and multi-use sign-up links, which
// anyone allowed to invite may make. An admin sees everyone's links, with
// who made each; anyone else only their own.
const Links = {
  settingsReady: false,
  linksReady: false,
  showMaker: false,
  isOwner: false,

  // The pauses on offer after a finished trick, in ms -- the same list as
  // models.TrickPauses on the server.
  trickPauses: [ 500 , 800 , 1100 , 1500 , 2000 , 2500 , 3000 , 4000 , 5000 ],

  pauseText( ms ) {
    return I18n.format( "trick_pause.seconds" , { seconds: ( ms / 1000 ).toLocaleString( undefined , { maximumFractionDigits: 1 } ) } );
  },

  // Fill a select with the pauses. With defaultMs, the first choice is
  // "Default (x s)", value 0 -- a table following the app-wide setting.
  fillPauses( select , defaultMs ) {
    Dom.clear( select );
    if ( defaultMs ) {
      select.appendChild( Dom.el( "option" , { text: I18n.format( "trick_pause.default" , { time: this.pauseText( defaultMs ) } ) , attrs: { value: "0" } } ) );
    }
    this.trickPauses.forEach( function ( ms ) {
      select.appendChild( Dom.el( "option" , { text: Links.pauseText( ms ) , attrs: { value: String( ms ) } } ) );
    } );
  },

  // What a new account starts with: switch or select id, settings field.
  newUserSwitches: [
    [ "setting-new-invite" , "new_user_no_invite" ],
    [ "setting-new-hint" , "new_user_no_hint" ],
    [ "setting-new-undo" , "new_user_no_undo" ],
    [ "setting-new-reshuffle" , "new_user_no_reshuffle" ],
    [ "setting-new-player-scores" , "new_user_no_player_scores" ],
    [ "setting-new-led-glow" , "new_user_no_led_glow" ],
    [ "setting-new-win-glow" , "new_user_no_win_glow" ],
  ],
  newUserLevels: [
    [ "setting-new-hint-level" , "new_user_hint_level" ],
    [ "setting-new-bot-level" , "new_user_bot_level" ],
    [ "setting-new-auto-play-level" , "new_user_auto_play_level" ],
  ],

  async initGameSettings() {
    if ( this.settingsReady ) return;
    this.settingsReady = true;
    Dom.show( Dom.get( "game-settings-panel" ) , true );
    this.fillPauses( Dom.get( "setting-trick-pause" ) );
    Dom.all( "[data-new-user-level]" ).forEach( function ( select ) {
      Table.botLevels.forEach( function ( level ) {
        select.appendChild( Dom.el( "option" , { text: I18n.get( "bots.level_" + level ) , attrs: { value: level } } ) );
      } );
    } );
    [ "setting-join-signup" , "setting-observers-all" , "setting-table-chat" , "setting-global-chat" , "setting-trick-pause" , "setting-rook-anytime" , "setting-rook-rank" , "setting-rook-first-trick" , "setting-bot-names" , "setting-bot-names-top" ].concat( this.newUserSwitches.map( function ( pair ) { return pair[ 0 ]; } ) , this.newUserLevels.map( function ( pair ) { return pair[ 0 ]; } ) ).forEach( function ( id ) {
      Dom.get( id ).addEventListener( "change" , Links.saveSettings.bind( Links ) );
    } );
    try {
      const settings = await Api.getSettings();
      Dom.get( "setting-join-signup" ).checked = settings.allow_join_signup;
      Dom.get( "setting-observers-all" ).checked = settings.observers_see_all;
      // Stored as "off" so older databases read as on; shown as "on".
      Dom.get( "setting-table-chat" ).checked = !settings.table_chat_off;
      Dom.get( "setting-global-chat" ).checked = !settings.global_chat_off;
      // 0 (never set) is the built-in pause, which is on the list.
      Dom.get( "setting-trick-pause" ).value = String( settings.trick_pause_ms || 2000 );
      Dom.get( "setting-rook-anytime" ).checked = settings.rook_anytime;
      Dom.get( "setting-rook-first-trick" ).checked = !settings.rook_first_trick_off;
      Dom.get( "setting-rook-rank" ).value = settings.rook_rank || "high";
      // Stored as "off" so older databases read as on; shown as "on".
      this.newUserSwitches.forEach( function ( pair ) { Dom.get( pair[ 0 ] ).checked = !settings[ pair[ 1 ] ]; } );
      // "" (never set) is Master.
      this.newUserLevels.forEach( function ( pair ) { Dom.get( pair[ 0 ] ).value = settings[ pair[ 1 ] ] || "master"; } );
      this.renderBotNames( settings );
    } catch ( error ) {
      Toast.error( error );
    }
  },

  // Where random bots' names come from: the built-in list, or the names
  // file from config.yaml (bot_names_file), which can only be picked when
  // the server found names in it. With the file, how many of its most
  // popular names to use.
  botNamesDefaultTop: 200,

  renderBotNames( settings ) {
    const available = settings.bot_names_available || 0;
    const select = Dom.get( "setting-bot-names" );
    const fileOption = select.querySelector( "option[value=file]" );
    this.botNamesDefaultTop = settings.bot_names_default_top || this.botNamesDefaultTop;
    fileOption.disabled = available === 0 && settings.bot_names !== "file";
    select.value = settings.bot_names === "file" ? "file" : "";
    Dom.text( Dom.get( "setting-bot-names-help" ) , available > 0
      ? I18n.format( "game_settings.bot_names_help" , { file: settings.bot_names_file , count: available.toLocaleString() } )
      : I18n.format( "game_settings.bot_names_missing" , { file: settings.bot_names_file || "bot_names_file" } ) );
    const top = Dom.get( "setting-bot-names-top" );
    top.max = String( Math.max( 1 , available ) );
    top.value = String( Math.min( settings.bot_names_top || this.botNamesDefaultTop , Math.max( 1 , available ) ) );
    Dom.text( Dom.get( "setting-bot-names-top-help" ) , I18n.format( "game_settings.bot_names_top_help" , { count: available.toLocaleString() , default: this.botNamesDefaultTop } ) );
    Dom.show( Dom.get( "setting-bot-names-top-row" ) , select.value === "file" );
  },

  async initSignupLinks( me ) {
    if ( this.linksReady ) return;
    this.linksReady = true;
    this.showMaker = me.role === "admin";
    this.isOwner = me.role === "admin" || me.role === "instance_admin";
    Dom.show( Dom.get( "signup-links-panel" ) , true );
    Dom.show( Dom.get( "signup-links-by-head" ) , this.showMaker );
    Dom.get( "signup-link-form" ).addEventListener( "submit" , this.onCreate.bind( this ) );
    Dom.get( "signup-link-copy" ).addEventListener( "click" , function () {
      Dom.copy( Dom.get( "signup-link-value" ) , Dom.get( "signup-link-copied" ) );
    } );
    await this.refresh();
  },

  // The top box as a whole number from 1 up; empty or nonsense is the
  // default.
  botNamesTop() {
    const value = Math.floor( Number( Dom.get( "setting-bot-names-top" ).value ) );
    return value >= 1 ? Math.min( value , 100000 ) : this.botNamesDefaultTop;
  },

  async saveSettings() {
    // Save replaces every setting, so the new-player defaults go too.
    const newUser = {};
    this.newUserSwitches.forEach( function ( pair ) { newUser[ pair[ 1 ] ] = !Dom.get( pair[ 0 ] ).checked; } );
    this.newUserLevels.forEach( function ( pair ) { newUser[ pair[ 1 ] ] = Dom.get( pair[ 0 ] ).value; } );
    try {
      const saved = await Api.saveSettings( Object.assign( newUser , {
        allow_join_signup: Dom.get( "setting-join-signup" ).checked,
        observers_see_all: Dom.get( "setting-observers-all" ).checked,
        table_chat_off: !Dom.get( "setting-table-chat" ).checked,
        global_chat_off: !Dom.get( "setting-global-chat" ).checked,
        trick_pause_ms: Number( Dom.get( "setting-trick-pause" ).value ),
        rook_anytime: Dom.get( "setting-rook-anytime" ).checked,
        rook_first_trick_off: !Dom.get( "setting-rook-first-trick" ).checked,
        rook_rank: Dom.get( "setting-rook-rank" ).value,
        bot_names: Dom.get( "setting-bot-names" ).value,
        bot_names_top: this.botNamesTop(),
      } ) );
      this.renderBotNames( saved );
      Toast.show( I18n.get( "game_settings.saved" ) );
    } catch ( error ) {
      Toast.error( error );
    }
  },

  async onCreate( event ) {
    event.preventDefault();
    try {
      const created = await Api.createSignupLink(
        Dom.get( "signup-link-label" ).value.trim(),
        Number( Dom.get( "signup-link-uses" ).value ),
        Number( Dom.get( "signup-link-days" ).value ),
      );
      // Shown once: the server keeps only a hash of it.
      Dom.text( Dom.get( "signup-link-value" ) , window.location.origin + "/#/signup/" + created.credential );
      Dom.show( Dom.get( "signup-link-box" ) , true );
      Dom.get( "signup-link-label" ).value = "";
      await this.refresh();
    } catch ( error ) {
      Toast.error( error );
    }
  },

  async refresh() {
    const body = Dom.get( "signup-links-table" ).querySelector( "tbody" );
    let links = [];
    try {
      links = await Api.listSignupLinks();
    } catch ( error ) {
      Toast.error( error );
      return;
    }
    Dom.clear( body );
    links.forEach( function ( link ) {
      const state = link.revoked ? "signup_links.revoked" : ( link.live ? "signup_links.live" : "signup_links.expired" );
      const actions = Dom.el( "td" );
      if ( link.live ) {
        actions.appendChild( Dom.el( "button" , {
          class: "secondary small",
          text: I18n.get( "signup_links.revoke" ),
          attrs: { type: "button" },
          on: { click: async function () {
            try {
              await Api.revokeSignupLink( link.id );
              await Links.refresh();
            } catch ( error ) {
              Toast.error( error );
            }
          } },
        } ) );
      }
      if ( Links.isOwner ) {
        actions.appendChild( Dom.el( "button" , {
          class: "secondary small danger-text",
          text: I18n.get( "signup_links.delete" ),
          attrs: { type: "button" },
          on: { click: async function () {
            const question = I18n.format( "signup_links.delete_confirm" , { label: link.label } );
            if ( question !== "" && !window.confirm( question ) ) return;
            try {
              await Api.deleteSignupLink( link.id );
              await Links.refresh();
            } catch ( error ) {
              Toast.error( error );
            }
          } },
        } ) );
      }
      body.appendChild( Dom.el( "tr" , { children: [
        Dom.el( "td" , { text: link.label } ),
        Links.showMaker ? Dom.el( "td" , { text: link.created_by_name || "—" } ) : null,
        Dom.el( "td" , { text: I18n.format( "signup_links.used_of" , { used: link.used , max: link.max_uses } ) } ),
        Dom.el( "td" , { text: I18n.get( state ) } ),
        actions,
      ].filter( Boolean ) } ) );
    } );
  },
};
