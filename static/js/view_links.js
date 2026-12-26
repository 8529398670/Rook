// View links: an account shown read-only to whoever holds the link, with no
// sign-in. Someone holding one can look at the lobby, tables and game history
// as that player, and can change nothing: the server refuses every write
// (security.ViewOnly), and the page hides the controls that write.
//
// Two places draw the same list: "View links" on Settings > Account (your own
// links), and the View links sheet an admin opens from a row of the Players
// table. Only the Api calls differ. The link itself is shown once, when it is
// made, like a login link: the server keeps only a hash.
const ViewLinks = {
  // Minutes; "" is the server's default (7 days), 0 never.
  EXPIRES: [
    [ "" , "expires_default" ],
    [ "60" , "expires_1h" ],
    [ "1440" , "expires_1d" ],
    [ "43200" , "expires_30d" ],
    [ "0" , "expires_never" ],
  ],

  own() {
    return {
      list: () => Api.viewLinks(),
      create: ( options ) => Api.createViewLink( options ),
      revoke: ( linkId ) => Api.revokeViewLink( linkId ),
    };
  },

  forUser( user ) {
    return {
      list: () => Api.userViewLinks( user.id ),
      create: ( options ) => Api.createUserViewLink( user.id , options ),
      revoke: ( linkId ) => Api.revokeUserViewLink( user.id , linkId ),
    };
  },

  // Settings > Account. Someone looking through a view link, a viewer, an
  // API key, or the owner's seat in an instance makes none.
  async init( me ) {
    if ( me.viewing || me.role === "viewer" || me.kind === "owner" || me.auth === "api_key" ) return;
    Dom.show( Dom.get( "view-links-card" ) , true );
    await this.draw( Dom.get( "view-links-body" ) , this.own() );
  },

  // An admin's sheet for one player.
  async showFor( user ) {
    Dom.text( Dom.get( "user-view-links-heading" ) , I18n.format( "view_links.user_heading" , { name: user.display_name } ) );
    const mount = Dom.get( "user-view-links-body" );
    Dom.clear( mount );
    Sheet.open( "sheet-view-links" , { focus: false } );
    await this.draw( mount , this.forUser( user ) );
  },

  expiry( link ) {
    if ( !link.expires_at ) return I18n.get( "view_links.never_expires" );
    return new Date( link.expires_at ).toLocaleString( undefined , { dateStyle: "medium" , timeStyle: "short" } );
  },

  uses( link ) {
    return I18n.format( link.max_uses > 0 ? "view_links.uses_of" : "view_links.uses_no_limit" , { used: link.uses , max: link.max_uses } );
  },

  // Short notes for the link's two choices, shown in its row's details.
  options( link ) {
    const notes = [];
    if ( link.show_banner ) notes.push( I18n.get( "view_links.option_banner" ) );
    if ( link.auto_open ) notes.push( I18n.get( "view_links.option_auto_open" ) );
    return notes;
  },

  status( link ) {
    if ( link.live ) return I18n.get( "view_links.status_live" );
    if ( link.revoked_at ) return I18n.get( "view_links.status_revoked" );
    return I18n.get( "view_links.status_ended" );
  },

  // The make form, the box a made link shows in, and the list.
  async draw( mount , calls ) {
    let links = [];
    try {
      links = ( await calls.list() ).links || [];
    } catch ( error ) {
      Toast.error( error );
      return;
    }
    const redraw = () => this.draw( mount , calls );
    const label = Dom.el( "input" , { attrs: { maxlength: "80" , autocomplete: "off" , placeholder: I18n.get( "view_links.label_help" ) } } );
    const expires = Dom.el( "select" , { children: this.EXPIRES.map( ( [ value , key ] ) =>
      Dom.el( "option" , { text: I18n.get( "view_links." + key ) , attrs: { value: value } } ) ) } );
    const field = ( key , input ) => Dom.el( "label" , { class: "field" , children: [ Dom.el( "span" , { text: I18n.get( key ) } ) , input ] } );
    const choice = ( key , input ) => Dom.el( "label" , { class: "switch-row" , children: [
      Dom.el( "span" , { children: [
        Dom.el( "span" , { class: "switch-title" , text: I18n.get( key + "_label" ) } ),
        Dom.el( "span" , { class: "switch-help" , text: I18n.get( key + "_help" ) } ),
      ] } ),
      input,
    ] } );
    const showBanner = Dom.el( "input" , { attrs: { type: "checkbox" , role: "switch" } } );
    const autoOpen = Dom.el( "input" , { attrs: { type: "checkbox" , role: "switch" } } );
    const slot = Dom.el( "div" );
    const form = Dom.el( "form" , {
      class: "view-link-form",
      attrs: { autocomplete: "off" },
      children: [
        field( "view_links.label_label" , label ),
        field( "view_links.expires_label" , expires ),
        choice( "view_links.show_banner" , showBanner ),
        choice( "view_links.auto_open" , autoOpen ),
        Dom.el( "button" , { text: I18n.get( "view_links.make_button" ) , attrs: { type: "submit" } } ),
      ],
      on: { submit: async ( event ) => {
        event.preventDefault();
        const body = {};
        if ( label.value.trim() ) body.label = label.value.trim();
        if ( expires.value !== "" ) body.expires_in_minutes = Number( expires.value );
        if ( showBanner.checked ) body.show_banner = true;
        if ( autoOpen.checked ) body.auto_open = true;
        try {
          const made = await calls.create( body );
          await redraw();
          this.showMade( mount , made );
        } catch ( error ) {
          Toast.error( error );
        }
      } },
    } );
    const rows = links.map( ( link ) => this.row( link , async () => {
      await calls.revoke( link.id );
      Toast.show( I18n.get( "view_links.revoked_toast" ) );
      await redraw();
    } ) );
    const list = links.length === 0
      ? Dom.el( "p" , { class: "muted" , text: I18n.get( "view_links.empty" ) } )
      : Dom.el( "ul" , { class: "session-list view-link-list" , children: rows } );
    mount.replaceChildren( form , slot , list );
    mount.made = slot;
  },

  // The link just made, with its full address and a copy button. Shown once.
  showMade( mount , made ) {
    const value = Dom.el( "code" , { text: window.location.origin + made.view_path } );
    const copied = Dom.el( "span" , { class: "muted" , text: I18n.get( "device_link.copied" ) } );
    copied.hidden = true;
    mount.made.replaceChildren( Dom.el( "div" , { class: "notice notice-link" , children: [
      Dom.el( "p" , { text: I18n.get( "view_links.link_notice" ) } ),
      value,
      Dom.el( "button" , { class: "secondary" , text: I18n.get( "view_links.copy_button" ) , attrs: { type: "button" } , on: { click: () => Dom.copy( value , copied ) } } ),
      copied,
    ] } ) );
  },

  row( link , revoke ) {
    const name = link.label || I18n.get( "view_links.no_label" );
    const details = [
      this.status( link ),
      this.uses( link ),
      I18n.get( "view_links.table_expires" ) + " " + this.expiry( link ),
      I18n.get( "view_links.table_last_used" ) + " " + ( link.last_used_at ? new Date( link.last_used_at ).toLocaleString() : I18n.get( "view_links.never_used" ) ),
      ...this.options( link ),
    ].join( " · " );
    const revokeButton = !link.live ? null : Dom.el( "button" , {
      class: "secondary small danger-text",
      text: I18n.get( "view_links.revoke_button" ),
      attrs: { type: "button" },
      on: { click: async () => {
        const question = I18n.get( "view_links.revoke_confirm" );
        if ( question !== "" && !window.confirm( question ) ) return;
        try {
          await revoke();
        } catch ( error ) { Toast.error( error ); }
      } },
    } );
    return Dom.el( "li" , { children: [
      Dom.el( "div" , { children: [
        Dom.el( "strong" , { text: name } ),
        Dom.el( "div" , { class: "muted" , text: details } ),
      ] } ),
      revokeButton,
    ].filter( Boolean ) } );
  },
};
