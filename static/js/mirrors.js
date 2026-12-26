// Mirrors (admins only): one player's data kept copied into another's. An
// admin opens the Mirrors sheet from a row of the Players table; it lists the
// mirrors that player is on, with Sync now and Delete, and adds new ones. The
// server does the copying (models/mirror.go) and says what each part did.
const Mirrors = {
  // Display names by account id, from the Players table.
  names: {},
  others: [],
  shownFor: null,

  nameOf( id ) {
    return this.names[ id ] || I18n.format( "mirrors.unknown_account" , { id: id } );
  },

  async showFor( user , users ) {
    this.shownFor = user;
    this.names = {};
    ( users || [] ).forEach( ( each ) => { this.names[ each.id ] = each.display_name; } );
    this.others = ( users || [] ).filter( ( each ) => each.id !== user.id && !each.owner && each.kind !== "service" );
    Dom.text( Dom.get( "mirrors-heading" ) , I18n.format( "mirrors.heading" , { name: user.display_name } ) );
    Dom.clear( Dom.get( "mirrors-body" ) );
    Sheet.open( "sheet-mirrors" , { focus: false } );
    await this.draw();
  },

  async draw() {
    const mount = Dom.get( "mirrors-body" );
    let mirrors = [];
    try {
      mirrors = ( await Api.mirrors( this.shownFor.id ) ).mirrors || [];
    } catch ( error ) {
      Toast.error( error );
      return;
    }
    const list = mirrors.length === 0
      ? Dom.el( "p" , { class: "muted" , text: I18n.get( "mirrors.empty" ) } )
      : Dom.el( "ul" , { class: "session-list mirror-list" , children: mirrors.map( ( mirror ) => this.row( mirror ) ) } );
    mount.replaceChildren( Dom.el( "p" , { class: "muted" , text: I18n.get( "mirrors.description" ) } ) , list , this.form() );
  },

  row( mirror ) {
    const user = this.shownFor;
    const outgoing = mirror.from_user_id === user.id;
    const other = this.nameOf( outgoing ? mirror.to_user_id : mirror.from_user_id );
    let title = I18n.format( outgoing ? "mirrors.direction_to" : "mirrors.direction_from" , { name: user.display_name , other: other } );
    if ( mirror.two_way ) title += " · " + I18n.get( "mirrors.two_way_badge" );
    const lines = [
      Dom.el( "strong" , { text: title } ),
      Dom.el( "div" , { class: "muted" , text: mirror.last_sync_at
        ? I18n.format( "mirrors.last_sync" , { time: new Date( mirror.last_sync_at ).toLocaleString() } )
        : I18n.get( "mirrors.never_synced" ) } ),
    ];
    ( mirror.last_report || [] ).forEach( ( part ) => {
      lines.push( Dom.el( "div" , { class: "muted" , text: I18n.format( "mirrors.report_line" , part ) } ) );
    } );
    ( mirror.not_mirrored || [] ).forEach( ( part ) => {
      lines.push( Dom.el( "div" , { class: "muted" , text: I18n.format( "mirrors.not_mirrored_line" , part ) } ) );
    } );
    if ( mirror.last_error ) lines.push( Dom.el( "div" , { class: "danger-text" , text: I18n.format( "mirrors.error_label" , { error: mirror.last_error } ) } ) );
    // run answers false when the admin backed out, so nothing is redrawn.
    const button = ( key , extra , run ) => Dom.el( "button" , {
      class: "secondary small" + extra,
      text: I18n.get( key ),
      attrs: { type: "button" },
      on: { click: async () => {
        try {
          if ( await run() !== false ) await this.draw();
        } catch ( error ) { Toast.error( error ); }
      } },
    } );
    return Dom.el( "li" , { children: [
      Dom.el( "div" , { children: lines } ),
      Dom.el( "div" , { class: "row-actions" , children: [
        button( "mirrors.sync_button" , "" , async () => {
          await Api.syncMirror( mirror.id );
          Toast.show( I18n.get( "mirrors.synced_toast" ) );
        } ),
        button( "mirrors.delete_button" , " danger-text" , async () => {
          if ( !window.confirm( I18n.get( "mirrors.delete_heading" ) + "? " + I18n.get( "mirrors.delete_help" ) ) ) return false;
          const removeCopies = window.confirm( I18n.get( "mirrors.remove_copies_label" ) + "?" );
          const done = await Api.deleteMirror( mirror.id , removeCopies );
          Toast.show( removeCopies ? I18n.format( "mirrors.deleted_removed_toast" , { count: done.removed || 0 } ) : I18n.get( "mirrors.deleted_toast" ) );
        } ),
      ] } ),
    ] } );
  },

  // Add a mirror: the other player, which way, and what to do on a name clash.
  form() {
    const select = ( options ) => Dom.el( "select" , { children: options.map( ( [ value , text ] ) =>
      Dom.el( "option" , { text: text , attrs: { value: String( value ) } } ) ) } );
    const field = ( key , input ) => Dom.el( "label" , { class: "field" , children: [ Dom.el( "span" , { text: I18n.get( key ) } ) , input ] } );
    const other = select( this.others.map( ( each ) => [ each.id , each.display_name ] ) );
    const direction = select( [ [ "to" , I18n.get( "mirrors.direction_to_option" ) ] , [ "from" , I18n.get( "mirrors.direction_from_option" ) ] ] );
    const clash = select( [ [ "suffix" , I18n.get( "mirrors.clash_suffix_option" ) ] , [ "skip" , I18n.get( "mirrors.clash_skip_option" ) ] ] );
    const twoWay = Dom.el( "input" , { attrs: { type: "checkbox" , role: "switch" } } );
    return Dom.el( "form" , {
      class: "mirror-form",
      attrs: { autocomplete: "off" },
      children: [
        Dom.el( "h3" , { text: I18n.get( "mirrors.create_heading" ) } ),
        field( "mirrors.other_label" , other ),
        field( "mirrors.direction_label" , direction ),
        Dom.el( "label" , { class: "switch-row" , children: [ Dom.el( "span" , { class: "switch-title" , text: I18n.get( "mirrors.two_way_label" ) } ) , twoWay ] } ),
        field( "mirrors.clash_label" , clash ),
        Dom.el( "button" , { text: I18n.get( "mirrors.create_submit" ) , attrs: { type: "submit" } } ),
      ],
      on: { submit: async ( event ) => {
        event.preventDefault();
        if ( other.value === "" ) return;
        const me = this.shownFor.id;
        const them = Number( other.value );
        const from = direction.value === "to" ? me : them;
        const to = direction.value === "to" ? them : me;
        try {
          await Api.createMirror( from , to , twoWay.checked , clash.value );
          Toast.show( I18n.get( "mirrors.created_toast" ) );
          await this.draw();
        } catch ( error ) { Toast.error( error ); }
      } },
    } );
  },
};
