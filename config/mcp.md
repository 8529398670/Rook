# Rook MCP tools

This file is generated: do not edit it. Change the tools next to their handlers and run `scripts/api_docs.sh`. Every route is in [api.md](api.md).

Every tool POST /mcp offers. Written by scripts/api_docs.sh from the registered tools; do not edit by hand. A key sees the tools its role allows (adminOnly ones need an admin key), and a tool whose feature is switched off answers like one that does not exist. route is the HTTP route the tool stands for, with the same rules; http_only are the routes a key may call that have no tool, and why.

|  |  |
|---|---|
| Endpoint | `POST /mcp` |
| Transport | Streamable HTTP, stateless: one JSON-RPC message per POST, a JSON reply |
| Auth | Authorization: Bearer <API key> |

| Tool | Route | Who | What |
|---|---|---|---|
| [`add_bot`](#add_bot) | [`POST /api/tables/{table_id}/bot`](api.md#post-apitablestable_idbot) | any key | Add bot |
| [`admin_cancel_login_link`](#admin_cancel_login_link) | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) | admin keys | Stop an account's login link working (admin) |
| [`admin_cancel_login_link_bulk`](#admin_cancel_login_link_bulk) | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) | admin keys | Stop an account's login link working, for many at once (admin) |
| [`admin_copy_user_data`](#admin_copy_user_data) | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) | admin keys | Copy another account's data into this one (admin) |
| [`admin_create_invite_link`](#admin_create_invite_link) | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) | admin keys | Create an invite link (admin) |
| [`admin_create_mirror`](#admin_create_mirror) | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) | admin keys | Mirror one account's data into another (admin) |
| [`admin_create_user`](#admin_create_user) | [`POST /api/admin/users`](api.md#post-apiadminusers) | admin keys | Create an account (admin) |
| [`admin_create_view_link`](#admin_create_view_link) | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) | admin keys | Make a view link to an account (admin) |
| [`admin_delete_invite_link`](#admin_delete_invite_link) | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) | admin keys | Delete an invite link (admin) |
| [`admin_delete_invite_link_bulk`](#admin_delete_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) | admin keys | Delete an invite link, for many at once (admin) |
| [`admin_delete_mirror`](#admin_delete_mirror) | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) | admin keys | End a mirror (admin) |
| [`admin_delete_user`](#admin_delete_user) | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) | admin keys | Delete an account (admin) |
| [`admin_delete_user_bulk`](#admin_delete_user_bulk) | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) | admin keys | Delete an account, for many at once (admin) |
| [`admin_get_theme_defaults`](#admin_get_theme_defaults) | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) | admin keys | Default themes (admin) |
| [`admin_list_invite_links`](#admin_list_invite_links) | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) | admin keys | List invite links (admin) |
| [`admin_list_mirrors`](#admin_list_mirrors) | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) | admin keys | Mirrors between accounts (admin) |
| [`admin_list_user_sessions`](#admin_list_user_sessions) | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) | admin keys | An account's signed-in devices (admin) |
| [`admin_list_users`](#admin_list_users) | [`GET /api/admin/users`](api.md#get-apiadminusers) | admin keys | List users (admin) |
| [`admin_list_view_links`](#admin_list_view_links) | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) | admin keys | An account's view links (admin) |
| [`admin_reissue_login`](#admin_reissue_login) | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) | admin keys | A new login link for an account (admin) |
| [`admin_rename_invite_link`](#admin_rename_invite_link) | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) | admin keys | Rename an invite link (admin) |
| [`admin_rename_user`](#admin_rename_user) | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) | admin keys | Rename someone (admin) |
| [`admin_reset_two_factor`](#admin_reset_two_factor) | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) | admin keys | Turn off an account's two-factor (admin) |
| [`admin_reset_two_factor_bulk`](#admin_reset_two_factor_bulk) | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) | admin keys | Turn off an account's two-factor, for many at once (admin) |
| [`admin_restore_invite_link`](#admin_restore_invite_link) | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) | admin keys | Undo deleting an invite link (admin) |
| [`admin_restore_invite_link_bulk`](#admin_restore_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) | admin keys | Undo deleting an invite link, for many at once (admin) |
| [`admin_revoke_access`](#admin_revoke_access) | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) | admin keys | Revoke a user's access (admin) |
| [`admin_revoke_access_bulk`](#admin_revoke_access_bulk) | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) | admin keys | Revoke a user's access, for many at once (admin) |
| [`admin_revoke_invite_link`](#admin_revoke_invite_link) | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) | admin keys | Switch off an invite link (admin) |
| [`admin_revoke_invite_link_bulk`](#admin_revoke_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) | admin keys | Switch off an invite link, for many at once (admin) |
| [`admin_revoke_user_session`](#admin_revoke_user_session) | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) | admin keys | Sign out one of an account's devices (admin) |
| [`admin_revoke_user_session_bulk`](#admin_revoke_user_session_bulk) | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) | admin keys | Sign out one of an account's devices, for many at once (admin) |
| [`admin_revoke_view_link`](#admin_revoke_view_link) | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) | admin keys | Stop an account's view link (admin) |
| [`admin_set_invite_link_limits`](#admin_set_invite_link_limits) | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) | admin keys | Change an invite link's places and expiry (admin) |
| [`admin_set_table_observers`](#admin_set_table_observers) | [`POST /api/tables/{table_id}/observers`](api.md#post-apitablestable_idobservers) | admin keys | Set table observers (admin) |
| [`admin_set_theme_defaults`](#admin_set_theme_defaults) | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) | admin keys | Replace the default themes (admin) |
| [`admin_set_user_avatar`](#admin_set_user_avatar) | [`POST /api/admin/users/{user_id}/avatar`](api.md#post-apiadminusersuser_idavatar) | admin keys | Admin set avatar (admin) |
| [`admin_set_user_can_hint`](#admin_set_user_can_hint) | [`POST /api/admin/users/{user_id}/can-hint`](api.md#post-apiadminusersuser_idcan-hint) | admin keys | Set user can hint (admin) |
| [`admin_set_user_can_invite`](#admin_set_user_can_invite) | [`POST /api/admin/users/{user_id}/can-invite`](api.md#post-apiadminusersuser_idcan-invite) | admin keys | Set user can invite (admin) |
| [`admin_set_user_can_reshuffle`](#admin_set_user_can_reshuffle) | [`POST /api/admin/users/{user_id}/can-reshuffle`](api.md#post-apiadminusersuser_idcan-reshuffle) | admin keys | Set user can reshuffle (admin) |
| [`admin_set_user_can_undo`](#admin_set_user_can_undo) | [`POST /api/admin/users/{user_id}/can-undo`](api.md#post-apiadminusersuser_idcan-undo) | admin keys | Set user can undo (admin) |
| [`admin_set_user_disabled`](#admin_set_user_disabled) | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) | admin keys | Disable or enable a user (admin) |
| [`admin_set_user_disabled_bulk`](#admin_set_user_disabled_bulk) | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) | admin keys | Disable or enable a user, for many at once (admin) |
| [`admin_set_user_expiry`](#admin_set_user_expiry) | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) | admin keys | Set when an account expires (admin) |
| [`admin_set_user_role`](#admin_set_user_role) | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) | admin keys | Change an account's role (admin) |
| [`admin_set_user_role_bulk`](#admin_set_user_role_bulk) | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) | admin keys | Change an account's role, for many at once (admin) |
| [`admin_set_user_theme`](#admin_set_user_theme) | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) | admin keys | Give an account a theme (admin) |
| [`admin_switch_on_invite_link`](#admin_switch_on_invite_link) | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) | admin keys | Switch an invite link back on (admin) |
| [`admin_switch_on_invite_link_bulk`](#admin_switch_on_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) | admin keys | Switch an invite link back on, for many at once (admin) |
| [`admin_sync_mirror`](#admin_sync_mirror) | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) | admin keys | Bring a mirror up to date now (admin) |
| [`answer_takeover`](#answer_takeover) | [`POST /api/tables/{table_id}/takeover/answer`](api.md#post-apitablestable_idtakeoveranswer) | any key | Answer takeover |
| [`assign_seat`](#assign_seat) | [`POST /api/tables/{table_id}/assign`](api.md#post-apitablestable_idassign) | any key | Assign seat |
| [`bid`](#bid) | [`POST /api/tables/{table_id}/bid`](api.md#post-apitablestable_idbid) | any key | Play: bid or pass |
| [`bury`](#bury) | [`POST /api/tables/{table_id}/bury`](api.md#post-apitablestable_idbury) | any key | Play: put back five cards and name trump |
| [`cancel_my_login_link`](#cancel_my_login_link) | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) | any key | Stop your own login link working |
| [`cancel_takeover`](#cancel_takeover) | [`POST /api/tables/{table_id}/takeover/cancel`](api.md#post-apitablestable_idtakeovercancel) | any key | Cancel takeover |
| [`chat_at_table`](#chat_at_table) | [`POST /api/tables/{table_id}/chat`](api.md#post-apitablestable_idchat) | any key | Chat at table |
| [`close_direct_messages`](#close_direct_messages) | [`POST /api/dm/{user_id}/close`](api.md#post-apidmuser_idclose) | any key | Close direct message |
| [`continue_hand`](#continue_hand) | [`POST /api/tables/{table_id}/continue`](api.md#post-apitablestable_idcontinue) | any key | Play: go on to the next hand |
| [`create_my_login_link`](#create_my_login_link) | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) | any key | A login link for yourself |
| [`create_table`](#create_table) | [`POST /api/tables`](api.md#post-apitables) | any key | Play: start a game or open a table |
| [`delete_background`](#delete_background) | [`POST /api/account/backgrounds/{background_id}/delete`](api.md#post-apiaccountbackgroundsbackground_iddelete) | any key | Delete a table picture |
| [`delete_direct_message`](#delete_direct_message) | [`POST /api/dm/{user_id}/{seq}/delete`](api.md#post-apidmuser_idseqdelete) | any key | Delete direct message |
| [`delete_global_chat`](#delete_global_chat) | [`POST /api/global/chat/{seq}/delete`](api.md#post-apiglobalchatseqdelete) | any key | Delete global chat |
| [`delete_table`](#delete_table) | [`POST /api/tables/{table_id}/delete`](api.md#post-apitablestable_iddelete) | any key | Delete table |
| [`delete_table_chat`](#delete_table_chat) | [`POST /api/tables/{table_id}/chat/{seq}/delete`](api.md#post-apitablestable_idchatseqdelete) | any key | Delete chat at table |
| [`edit_direct_message`](#edit_direct_message) | [`POST /api/dm/{user_id}/{seq}/edit`](api.md#post-apidmuser_idseqedit) | any key | Edit direct message |
| [`edit_global_chat`](#edit_global_chat) | [`POST /api/global/chat/{seq}/edit`](api.md#post-apiglobalchatseqedit) | any key | Edit global chat |
| [`edit_table_chat`](#edit_table_chat) | [`POST /api/tables/{table_id}/chat/{seq}/edit`](api.md#post-apitablestable_idchatseqedit) | any key | Edit chat at table |
| [`get_game`](#get_game) | [`GET /api/games/{game_id}`](api.md#get-apigamesgame_id) | any key | Get game |
| [`get_global`](#get_global) | [`GET /api/global`](api.md#get-apiglobal) | any key | Get global |
| [`get_guide`](#get_guide) | [`GET /api/guide`](api.md#get-apiguide) | any key | Learn: rules and strategy |
| [`get_hint`](#get_hint) | [`GET /api/tables/{table_id}/hint`](api.md#get-apitablestable_idhint) | any key | Get hint |
| [`get_player_presence`](#get_player_presence) | [`GET /api/players/{user_id}/presence`](api.md#get-apiplayersuser_idpresence) | any key | Player presence |
| [`get_profile_options`](#get_profile_options) | [`GET /api/profile/options`](api.md#get-apiprofileoptions) | any key | Get profile options |
| [`get_table`](#get_table) | [`GET /api/tables/{table_id}`](api.md#get-apitablestable_id) | any key | Get table |
| [`get_table_history`](#get_table_history) | [`GET /api/tables/{table_id}/history`](api.md#get-apitablestable_idhistory) | any key | Get history |
| [`get_table_record`](#get_table_record) | [`GET /api/tables/{table_id}/record`](api.md#get-apitablestable_idrecord) | any key | Get record |
| [`invite_player`](#invite_player) | [`POST /api/invite`](api.md#post-apiinvite) | any key | Invite player |
| [`join_table_by_code`](#join_table_by_code) | [`POST /api/table-join/{code}`](api.md#post-apitable-joincode) | any key | Join table |
| [`label_my_session`](#label_my_session) | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) | any key | Name one of your devices |
| [`leave_table`](#leave_table) | [`POST /api/tables/{table_id}/leave`](api.md#post-apitablestable_idleave) | any key | Leave table |
| [`list_games`](#list_games) | [`GET /api/games`](api.md#get-apigames) | any key | List games |
| [`list_my_backgrounds`](#list_my_backgrounds) | [`GET /api/account/backgrounds`](api.md#get-apiaccountbackgrounds) | any key | Your table pictures |
| [`list_my_sessions`](#list_my_sessions) | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) | any key | Your signed-in devices |
| [`list_tables`](#list_tables) | [`GET /api/tables`](api.md#get-apitables) | any key | List tables |
| [`list_team`](#list_team) | [`GET /api/team`](api.md#get-apiteam) | any key | List team |
| [`mark_direct_messages_read`](#mark_direct_messages_read) | [`POST /api/dm/{user_id}/read`](api.md#post-apidmuser_idread) | any key | Mark direct messages read |
| [`mint_api_key`](#mint_api_key) | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) | any key | Make a short-lived key for an agent |
| [`open_direct_messages`](#open_direct_messages) | [`POST /api/dm/{user_id}/open`](api.md#post-apidmuser_idopen) | any key | Open direct message |
| [`play_card`](#play_card) | [`POST /api/tables/{table_id}/play`](api.md#post-apitablestable_idplay) | any key | Play: play a card |
| [`redo_move`](#redo_move) | [`POST /api/tables/{table_id}/redo`](api.md#post-apitablestable_idredo) | any key | Redo |
| [`remove_bot`](#remove_bot) | [`POST /api/tables/{table_id}/bot/remove`](api.md#post-apitablestable_idbotremove) | any key | Remove bot |
| [`remove_player`](#remove_player) | [`POST /api/tables/{table_id}/seat/remove`](api.md#post-apitablestable_idseatremove) | any key | Remove player |
| [`rename_account`](#rename_account) | [`POST /api/account/rename`](api.md#post-apiaccountrename) | any key | Rename your account |
| [`rename_seat`](#rename_seat) | [`POST /api/tables/{table_id}/seat/rename`](api.md#post-apitablestable_idseatrename) | any key | Rename seat |
| [`request_takeover`](#request_takeover) | [`POST /api/tables/{table_id}/takeover`](api.md#post-apitablestable_idtakeover) | any key | Request takeover |
| [`reset_table_to`](#reset_table_to) | [`POST /api/tables/{table_id}/reset`](api.md#post-apitablestable_idreset) | any key | Reset to |
| [`reshuffle`](#reshuffle) | [`POST /api/tables/{table_id}/reshuffle`](api.md#post-apitablestable_idreshuffle) | any key | Reshuffle |
| [`restart_table`](#restart_table) | [`POST /api/tables/{table_id}/restart`](api.md#post-apitablestable_idrestart) | any key | Restart table |
| [`resume_table`](#resume_table) | [`POST /api/tables/{table_id}/resume`](api.md#post-apitablestable_idresume) | any key | Resume |
| [`revoke_my_other_sessions`](#revoke_my_other_sessions) | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) | any key | Sign out all your devices |
| [`revoke_my_session`](#revoke_my_session) | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) | any key | Sign out one of your devices |
| [`revoke_my_session_bulk`](#revoke_my_session_bulk) | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) | any key | Sign out one of your devices, for many at once |
| [`send_direct_message`](#send_direct_message) | [`POST /api/dm/{user_id}`](api.md#post-apidmuser_id) | any key | Send direct message |
| [`send_global_chat`](#send_global_chat) | [`POST /api/global/chat`](api.md#post-apiglobalchat) | any key | Global chat |
| [`set_auto_play`](#set_auto_play) | [`POST /api/tables/{table_id}/auto-play`](api.md#post-apitablestable_idauto-play) | any key | Set auto play |
| [`set_avatar`](#set_avatar) | [`POST /api/account/avatar`](api.md#post-apiaccountavatar) | any key | Set avatar |
| [`set_bot_level`](#set_bot_level) | [`POST /api/tables/{table_id}/bot/level`](api.md#post-apitablestable_idbotlevel) | any key | Set seat bot level |
| [`set_bot_look`](#set_bot_look) | [`POST /api/tables/{table_id}/seat/look`](api.md#post-apitablestable_idseatlook) | any key | Set seat bot look |
| [`set_my_auto_play_level`](#set_my_auto_play_level) | [`POST /api/account/auto-play-level`](api.md#post-apiaccountauto-play-level) | any key | Set auto play level |
| [`set_my_bot_level`](#set_my_bot_level) | [`POST /api/account/bot-level`](api.md#post-apiaccountbot-level) | any key | Set bot level |
| [`set_my_hint_level`](#set_my_hint_level) | [`POST /api/account/hint-level`](api.md#post-apiaccounthint-level) | any key | Set hint level |
| [`set_partner_bot_outbids`](#set_partner_bot_outbids) | [`POST /api/account/partner-bot-outbids`](api.md#post-apiaccountpartner-bot-outbids) | any key | Set partner bot outbids |
| [`set_table_powers`](#set_table_powers) | [`POST /api/tables/{table_id}/powers`](api.md#post-apitablestable_idpowers) | any key | Set table powers |
| [`set_table_trick_pause`](#set_table_trick_pause) | [`POST /api/tables/{table_id}/trick-pause`](api.md#post-apitablestable_idtrick-pause) | any key | Set table trick pause |
| [`set_theme`](#set_theme) | [`POST /api/account/theme`](api.md#post-apiaccounttheme) | any key | Pick your theme |
| [`set_themes`](#set_themes) | [`POST /api/account/themes`](api.md#post-apiaccountthemes) | any key | Replace your own themes |
| [`shuffle_bot_look`](#shuffle_bot_look) | [`POST /api/tables/{table_id}/seat/shuffle`](api.md#post-apitablestable_idseatshuffle) | any key | Shuffle seat bot |
| [`sit_at_table`](#sit_at_table) | [`POST /api/tables/{table_id}/sit`](api.md#post-apitablestable_idsit) | any key | Sit at table |
| [`start_table`](#start_table) | [`POST /api/tables/{table_id}/start`](api.md#post-apitablestable_idstart) | any key | Play: deal |
| [`undo_move`](#undo_move) | [`POST /api/tables/{table_id}/undo`](api.md#post-apitablestable_idundo) | any key | Undo |
| [`unshuffle_bot_look`](#unshuffle_bot_look) | [`POST /api/tables/{table_id}/seat/unshuffle`](api.md#post-apitablestable_idseatunshuffle) | any key | Unshuffle seat bot |
| [`wait_for_turn`](#wait_for_turn) | [`GET /api/tables/{table_id}/turn`](api.md#get-apitablestable_idturn) | any key | Play: wait for your turn |
| [`whoami`](#whoami) | [`GET /api/me`](api.md#get-apime) | any key | Who am I |

## add_bot

Put a computer player in an empty seat. level is easy, normal, skilled, hard, expert or master.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/bot`](api.md#post-apitablestable_idbot) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `level` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## admin_cancel_login_link

Void an account's live login link without making a new one: a link that went somewhere it should not have. Devices it already signed in stay signed in; admin_revoke_access ends those too. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_cancel_login_link_bulk

Runs admin_cancel_login_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_copy_user_data

Copies what from_user_id made in the app (its themes and shortcuts, its files, and the app's own records) to user_id, as new records, in one step: all of it or none. Sessions, API keys, login and invite links, webhooks, the password, the PIN and two-factor are never copied. Themes and shortcuts are copied only to an account with none of its own. 409 when either account is the owner, an owner seat or a service account; the owner rule applies to both accounts. dry_run says what would be copied and writes nothing.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | no |  | Say what would be copied, and write nothing. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is copied. user_id, in the path, receives the copy. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the target already has: suffix (the default) copies it with " (from <source's name>)" added; merge puts its items into the target's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_create_invite_link

One link for a group: each person who opens it joins as a new account with role (user, the default, or viewer), up to max_uses people, for days days. Answers with join_url (shown only now) and the link's details. Revoking or deleting this API key switches the link off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer | yes | 1 to 365 |  |
| `label` | string | yes | 1 to 80 characters |  |
| `max_uses` | integer | yes | 1 to 1000 |  |
| `role` | string | no | one of `user`, `viewer`; default `user` | The role each person who joins gets: user, or viewer (reads only). |

## admin_create_mirror

Copies what from_user_id makes in the app to to_user_id, and keeps the copies current: new records, changes and deletes follow within about a minute. two_way mirrors to_user_id's back as well; when a record changed on both sides, the later change wins. Records that arrived through a mirror are never mirrored onward. The parts are copy-from's (themes and shortcuts are not mirrored); the refusals are copy-from's, plus 409 when the two accounts already have a mirror. The first sync runs now, and the reply carries its report.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `from_user_id` | integer | yes | at least 1 | The account whose data is mirrored. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the other account already has: suffix (the default) copies it with " (from <name>)" added; skip leaves it out. merge is suffix here. |
| `to_user_id` | integer | yes | at least 1 | The account that receives the copies. |
| `two_way` | boolean | no |  | Mirror to_user_id's data back to from_user_id too. When a record changed on both sides, the later change wins. |

## admin_create_user

Make a new account and its first login link, to hand to the person. role is admin, user or viewer (reads only). account_expires_at, when given, is when the account stops working. Answers with user_id and the link. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users`](api.md#post-apiadminusers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_expires_at` | string (date-time) or null | no |  | When the account stops working (RFC 3339). Left out: never. expires_in_minutes is the login link's expiry, not this. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `kind` | string | no | one of `person`, `service`; default `person` | person, the default. service is refused (403 service_account): a service account is made by Connect on the owner's API keys screen. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |

## admin_create_view_link

A link that shows the account to whoever opens it, read-only, with no sign-in: what the person sees, minus their sign-in settings. It lasts 7 days and any number of visits unless you say otherwise. The owner rule applies; an owner seat and a service account have none. The path is shown only now.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_invite_link

Take an invite link off the list and stop it working. The accounts it made stay. admin_restore_invite_link undoes it for a few minutes.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_delete_invite_link_bulk

Runs admin_delete_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_delete_mirror

The mirror stops. Its copies stay, as ordinary records of the account they are in, unless remove_copies is true.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |
| `remove_copies` | boolean | no |  | Delete the copies the mirror made too. Without it they stay, as ordinary records of the account they are in. |

## admin_delete_user

Remove an account for good, with its sessions, login link and API keys. Cannot be undone: admin_set_user_disabled is the reversible version. Only the owner deletes an admin; nobody deletes the owner or themselves.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_user_bulk

Runs admin_delete_user once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

## admin_get_theme_defaults

The theme list everyone without their own list sees. themes is null while the built-in ones apply.

|  |  |
|---|---|
| Route | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_list_invite_links

Group invite links, a page at a time: label, places used and left, expiry, and whether each still works. The links themselves are never shown again after creation. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep links whose label or maker contains this, in any case. |
| `sort` | string | no | one of `label`, `used`, `expires_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_mirrors

Every mirror, or with user_id only those that account is on, with each one's last sync, its report and any error.

|  |  |
|---|---|
| Route | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | no | at least 0 | Only the mirrors this account is on, either side. |

## admin_list_user_sessions

Where an account is signed in: every session, with when it started and was last seen. Addresses are shown to the owner and service accounts only. Nobody sees the owner's, and only the owner sees another admin's.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_list_users

Accounts, a page at a time, including disabled ones, with each one's role and which is the owner. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/users`](api.md#get-apiadminusers) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep accounts whose name or username contains this, in any case. |
| `sort` | string | no | one of `display_name`, `role`, `disabled`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_view_links

The account's view links, newest first, with what each allows and whether it still opens the account. Revoked and expired ones stay listed for 30 days.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reissue_login

For someone who lost their device or their link: a fresh login link for their account. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_rename_invite_link

Change the label people see on an invite link's join page (1-80 characters). expect, when given, is the label you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The label you think it has. Answers 409 if it has another. |
| `label` | string | yes | 1 to 80 characters | 1-80 characters. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_rename_user

Change another account's display name (1-80 characters). Only the owner, or an instance admin, renames an admin. expect, when given, is the name you think it has now; if it changed meanwhile the rename is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `expect` | string or null | no |  | The name you think they have. Answers 409 if it is another. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor

For someone who lost both their phone and their recovery codes: switches their two-factor sign-in off so a login link lets them in again. Only the owner resets an admin's; the owner's is reset from a shell.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor_bulk

Runs admin_reset_two_factor once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_restore_invite_link

Bring back an invite link deleted in the last few minutes, working as before. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_restore_invite_link_bulk

Runs admin_restore_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_access

For an account that may be compromised: ends every session and voids its live login link and every API key it holds, at once. The account stays enabled; admin_reissue_login lets its owner back in. The owner and your own account cannot be revoked.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_access_bulk

Runs admin_revoke_access once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_invite_link

Stop an invite link from letting anyone else join or sign in through it. Accounts it already made keep working. Cannot be switched back on.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_revoke_invite_link_bulk

Runs admin_revoke_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_user_session

End one of an account's sessions, rather than all of them with admin_revoke_access.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_user_session_bulk

Runs admin_revoke_user_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_view_link

The link stops working, and every view it has open ends. The owner rule applies.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_invite_link_limits

Set how many people the link may take in (never fewer than have joined) and, when days is given, a new expiry counted from now. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer or null | no | 1 to 365 | Counted from now. Leave out to keep the expiry. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `max_uses` | integer | yes | 1 to 1000 | Not fewer than have joined. |

## admin_set_table_observers

Whether people watching this table may see every hand.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/observers`](api.md#post-apitablestable_idobservers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `see_all` | boolean | no |  |  |
| `table_id` | string | yes |  |  |

## admin_set_theme_defaults

Replace the theme list everyone without their own list sees, 1 to 40 themes in the Theme schema of the API reference. null puts the built-in themes back.

|  |  |
|---|---|
| Route | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `themes` | array of object or null | no |  | 1 to 40 themes. null goes back to the built-in ones. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].table` | object or null | no |  | How the game table looks. Left out: light maple in light mode, green baize in dark. |
| `themes[].table.dim` | integer | no |  | How much the picture is darkened, 0 to 70 percent. |
| `themes[].table.image` | string | no |  | With look image: a picture's id from GET /api/account/backgrounds. |
| `themes[].table.look` | string | no |  | maple, baize, blue, red, walnut, slate, plain, or image for a picture. Left out: maple in light mode, baize in dark. |
| `themes[].table.x` | integer or null | no |  | The picture's focal point across, 0 to 100 percent: what stays in view when a screen crops it. Left out: 50. |
| `themes[].table.y` | integer or null | no |  | The picture's focal point down, 0 to 100 percent. Left out: 50. |

## admin_set_user_avatar

Pick someone's icon and color for them, from the ones get_profile_options lists.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/avatar`](api.md#post-apiadminusersuser_idavatar) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `color` | string | no |  |  |
| `csrf_token` | string | no |  |  |
| `icon` | string | no |  |  |
| `user_id` | string | yes |  |  |

## admin_set_user_can_hint

Let a player use hints, or stop them.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/can-hint`](api.md#post-apiadminusersuser_idcan-hint) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `can_hint` | boolean | no |  |  |
| `csrf_token` | string | no |  |  |
| `user_id` | string | yes |  |  |

## admin_set_user_can_invite

Let a player bring new people in, from an empty seat or with sign-up links, or stop them.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/can-invite`](api.md#post-apiadminusersuser_idcan-invite) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `can_invite` | boolean | yes |  |  |
| `csrf_token` | string | no |  |  |
| `user_id` | string | yes |  |  |

## admin_set_user_can_reshuffle

Let a player deal a hand again before they bid, or stop them.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/can-reshuffle`](api.md#post-apiadminusersuser_idcan-reshuffle) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `can_reshuffle` | boolean | no |  |  |
| `csrf_token` | string | no |  |  |
| `user_id` | string | yes |  |  |

## admin_set_user_can_undo

Let a player step through the moves of the games they sit in, or stop them.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/can-undo`](api.md#post-apiadminusersuser_idcan-undo) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `can_undo` | boolean | no |  |  |
| `csrf_token` | string | no |  |  |
| `user_id` | string | yes |  |  |

## admin_set_user_disabled

Switch an account off (disabled: true) or back on (false). Disabling signs it out everywhere and voids its live login link; its API keys stop working while it is off. Reversible. The owner and your own account cannot be disabled.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `disabled` | boolean | yes |  |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_disabled_bulk

Runs admin_set_user_disabled once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].disabled` | boolean | no |  |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.disabled` | boolean | no |  |  |

## admin_set_user_expiry

expires_at is when the account stops working (RFC 3339), or null for never. Once it passes the account counts as disabled: sign-in, its sessions and its keys stop, and housekeeping disables it and revokes its access. A later expiry does not re-enable an account housekeeping already disabled. It must be in the future. The owner's account never expires, nobody sets their own, and only the owner sets an admin's.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | When the account stops working (RFC 3339), or null for never. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role

Make an account an admin, an ordinary user, or a viewer, who may read but change nothing. Only the owner takes an admin's rights away; the owner is always an admin, and nobody changes their own role. Becoming an admin ends the account's sessions and live login link. Inside an instance, only the owner makes or unmakes an instance_admin, and an instance_admin may take an admin's rights away.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role_bulk

Runs admin_set_user_role once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |

## admin_set_user_theme

Put one theme (the Theme schema) on another account and make it the one it uses. It starts from the list the account sees now (its own, else the defaults, else the built-in ones), replaces the theme with the same id or adds it at the end (at most 40), and saves that as the account's own list. Only the owner does this to an admin, and nobody to the owner.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme` | object | yes |  | The theme to put on the account and make its pick, in the Theme schema. One with the same id replaces it. |
| `theme.accent` | string | yes |  | The main color: what you can press. |
| `theme.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `theme.button.case` | string | no | one of `normal`, `upper` |  |
| `theme.button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `theme.button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `theme.button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `theme.dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `theme.dark.accent` | string | yes |  | The main color: what you can press. |
| `theme.dark.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `theme.light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `theme.light.accent` | string | yes |  | The main color: what you can press. |
| `theme.light.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.mode` | string | yes | one of `light`, `dark` |  |
| `theme.name` | string | yes |  | 1 to 60 characters. |
| `theme.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.table` | object or null | no |  | How the game table looks. Left out: light maple in light mode, green baize in dark. |
| `theme.table.dim` | integer | no |  | How much the picture is darkened, 0 to 70 percent. |
| `theme.table.image` | string | no |  | With look image: a picture's id from GET /api/account/backgrounds. |
| `theme.table.look` | string | no |  | maple, baize, blue, red, walnut, slate, plain, or image for a picture. Left out: maple in light mode, baize in dark. |
| `theme.table.x` | integer or null | no |  | The picture's focal point across, 0 to 100 percent: what stays in view when a screen crops it. Left out: 50. |
| `theme.table.y` | integer or null | no |  | The picture's focal point down, 0 to 100 percent. Left out: 50. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_switch_on_invite_link

Undo admin_revoke_invite_link: anyone still holding the link can use it again. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_switch_on_invite_link_bulk

Runs admin_switch_on_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_sync_mirror

Runs the mirror's sync now and answers with it; the sync also runs on its own every 30 seconds or so.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

## answer_takeover

Say yes (accept true) or no to user_id, who asked to take over a computer player's seat: the host's or an admin's call.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/takeover/answer`](api.md#post-apitablestable_idtakeoveranswer) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accept` | boolean | no |  |  |
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `user_id` | integer | no |  |  |

## assign_seat

Hold an empty seat for someone who already has an account (list_team has the ids). For the host, and anyone allowed to invite.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/assign`](api.md#post-apitablestable_idassign) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |
| `user_id` | integer | no |  |  |

## bid

Bid on your turn in the auction: amount is a multiple of 5 from game.min_bid to game.max_bid, or 0 to pass. With wait, the answer is as wait_for_turn gives it.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/bid`](api.md#post-apitablestable_idbid) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `amount` | integer | no |  |  |
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `teach` | boolean | no |  | With wait: add a lesson to the answer, as wait_for_turn does. |
| `wait` | integer | no | 0 to 20 | Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds. |

## bury

After winning the auction: put exactly five of your cards back and name trump (red, black, yellow or green). Cards are G14, green 14 or the Rook. With wait, the answer is as wait_for_turn gives it.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/bury`](api.md#post-apitablestable_idbury) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `cards` | array of string | no |  |  |
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `teach` | boolean | no |  | With wait: add a lesson to the answer, as wait_for_turn does. |
| `trump` | string | no |  |  |
| `wait` | integer | no | 0 to 20 | Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds. |

## cancel_my_login_link

Void your account's live login link without making a new one. Devices it already signed in stay signed in. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## cancel_takeover

Withdraw your request to take over a seat.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/takeover/cancel`](api.md#post-apitablestable_idtakeovercancel) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## chat_at_table

Say something in a table's chat.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/chat`](api.md#post-apitablestable_idchat) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `text` | string | no |  |  |

## close_direct_messages

Close a conversation's tab; the next message opens it again and nothing is deleted.

|  |  |
|---|---|
| Route | [`POST /api/dm/{user_id}/close`](api.md#post-apidmuser_idclose) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | string | yes |  |  |

## continue_hand

Say you are ready for the next hand once one is over. With wait, the answer is as wait_for_turn gives it.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/continue`](api.md#post-apitablestable_idcontinue) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `teach` | boolean | no |  | With wait: add a lesson to the answer, as wait_for_turn does. |
| `wait` | integer | no | 0 to 20 | Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds. |

## create_my_login_link

A link that signs your own account in on a browser or another device. An API key may ask only if your account let it, from a browser session (POST /api/keys/{key_id}/sign-in); its link works once, for at most 15 minutes. Only works if this key was allowed to make sign-in links, on the API keys card. Answers with login_url (open it to sign in; it works once, for at most 15 minutes), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

## create_table

Open a table called name, with you in seat 0 as its host. options.play_to is the winning total (default 500; 0 is a single hand). bots fills the other seats with computer players of that level and deals, which is the quickest way to a game; without it, fill the seats and call start_table. Answers with your view of the table, or with wait as wait_for_turn gives it.

|  |  |
|---|---|
| Route | [`POST /api/tables`](api.md#post-apitables) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `bots` | string | no |  | Start a game right away: fill the other three seats with computer players of this level (easy, normal, skilled, hard, expert or master) and deal. |
| `csrf_token` | string | no |  |  |
| `name` | string | no |  |  |
| `options` | object | no |  |  |
| `options.play_to` | integer or null | no |  |  |
| `options.rook_anytime` | boolean | no |  |  |
| `options.rook_first_trick` | boolean | no |  |  |
| `options.rook_rank` | string | no |  |  |
| `teach` | boolean | no |  | With wait: add a lesson to the answer, as wait_for_turn does. |
| `trick_pause_ms` | integer | no |  |  |
| `wait` | integer | no | 0 to 20 | Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds. |

## delete_background

Delete one of your own pictures (an admin may delete shared ones too). Your themes that used it, and for a shared one the default themes, go back to the look underneath.

|  |  |
|---|---|
| Route | [`POST /api/account/backgrounds/{background_id}/delete`](api.md#post-apiaccountbackgroundsbackground_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `background_id` | string | yes |  |  |

## delete_direct_message

Delete a direct message you wrote.

|  |  |
|---|---|
| Route | [`POST /api/dm/{user_id}/{seq}/delete`](api.md#post-apidmuser_idseqdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `seq` | string | yes |  |  |
| `user_id` | string | yes |  |  |

## delete_global_chat

Delete a line you wrote in the shared chat.

|  |  |
|---|---|
| Route | [`POST /api/global/chat/{seq}/delete`](api.md#post-apiglobalchatseqdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `seq` | string | yes |  |  |

## delete_table

Remove a table and its game for everyone. The call of the table's creator, its host or an admin.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/delete`](api.md#post-apitablestable_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## delete_table_chat

Delete a line you wrote in a table's chat.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/chat/{seq}/delete`](api.md#post-apitablestable_idchatseqdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `seq` | string | yes |  |  |
| `table_id` | string | yes |  |  |

## edit_direct_message

Change the text of a direct message you wrote.

|  |  |
|---|---|
| Route | [`POST /api/dm/{user_id}/{seq}/edit`](api.md#post-apidmuser_idseqedit) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seq` | string | yes |  |  |
| `text` | string | no |  |  |
| `user_id` | string | yes |  |  |

## edit_global_chat

Change the text of a line you wrote in the shared chat.

|  |  |
|---|---|
| Route | [`POST /api/global/chat/{seq}/edit`](api.md#post-apiglobalchatseqedit) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seq` | string | yes |  |  |
| `text` | string | no |  |  |

## edit_table_chat

Change the text of a line you wrote in a table's chat.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/chat/{seq}/edit`](api.md#post-apitablestable_idchatseqedit) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seq` | string | yes |  |  |
| `table_id` | string | yes |  |  |
| `text` | string | no |  |  |

## get_game

One finished game from the history.

|  |  |
|---|---|
| Route | [`GET /api/games/{game_id}`](api.md#get-apigamesgame_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `game_id` | string | yes |  |  |

## get_global

The chat everyone shares, who is online, your direct messages and your invitations.

|  |  |
|---|---|
| Route | [`GET /api/global`](api.md#get-apiglobal) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## get_guide

Rook's own guide, to teach from: the rules, the strategy (sizing up a hand, bidding, the kitty and trump, playing as bidder, partner or defender, the Rook, playing to the score) and how the computer players think. For a lesson about the hand being played, call wait_for_turn with teach.

|  |  |
|---|---|
| Route | [`GET /api/guide`](api.md#get-apiguide) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `section` | string | no |  | One section of the topic, by its id. Left out, all of them. |
| `topic` | string | no | one of `rules`, `strategy`, `bots` | rules: how the game is played. strategy: how to play it well. bots: how the computer players think. Left out, the answer lists every topic's sections. |

## get_hint

The move a computer player would make in your seat. Nothing is played. For players given hints, at a table that allows them.

|  |  |
|---|---|
| Route | [`GET /api/tables/{table_id}/hint`](api.md#get-apitablestable_idhint) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## get_player_presence

Whether a player is online, and whether and since when they have been idle.

|  |  |
|---|---|
| Route | [`GET /api/players/{user_id}/presence`](api.md#get-apiplayersuser_idpresence) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | string | yes |  |  |

## get_profile_options

The icons and colors a player, or a computer player, may have.

|  |  |
|---|---|
| Route | [`GET /api/profile/options`](api.md#get-apiprofileoptions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## get_table

Your view of a table: seats, chat and, in game, the phase, whose turn it is, your hand and the cards you may play (game.legal). Each of seats has its seat number, 0 to 3 clockwise, and its team: 0 and 2 are team 0, 1 and 3 team 1, and scores and other pairs are in team order. rules has the order cards rank in, the points on each, and how the game is played at this table. Cards are written R1 to R14 (red), B (black), Y (yellow), G (green) and ROOK.

|  |  |
|---|---|
| Route | [`GET /api/tables/{table_id}`](api.md#get-apitablestable_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## get_table_history

The moves of a table's game, to step through with undo_move, redo_move and reset_table_to. For an admin, or a player allowed to undo at a table that allows it.

|  |  |
|---|---|
| Route | [`GET /api/tables/{table_id}/history`](api.md#get-apitablestable_idhistory) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## get_table_record

The game so far, hand by hand and trick by trick.

|  |  |
|---|---|
| Route | [`GET /api/tables/{table_id}/record`](api.md#get-apitablestable_idrecord) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## invite_player

Hold a seat for a player as your partner or opponent (as), at the waiting table table_id where you sit, or at a new one called name. They get a notice.

|  |  |
|---|---|
| Route | [`POST /api/invite`](api.md#post-apiinvite) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `as` | string | no |  |  |
| `csrf_token` | string | no |  |  |
| `name` | string | no |  |  |
| `table_id` | string | no |  |  |
| `user_id` | integer | no |  |  |

## join_table_by_code

Open the table a join code leads to and take its first free seat. With none free but a computer player there, this asks the host to let you take its seat (requested). Answers with table_id.

|  |  |
|---|---|
| Route | [`POST /api/table-join/{code}`](api.md#post-apitable-joincode) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes |  |  |

## label_my_session

Give one of your devices a name (at most 80 characters; empty clears it). expect, when given, is the name you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `label` | string | yes | at most 80 characters | At most 80 characters. |
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## leave_table

Give up your seat. In the middle of a game the table waits until someone takes the seat; when the last person leaves, the table may go.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/leave`](api.md#post-apitablestable_idleave) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## list_games

Finished games, a page at a time; more says whether there are others after these.

|  |  |
|---|---|
| Route | [`GET /api/games`](api.md#get-apigames) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | string | no |  | Games to return, as a number. |
| `offset` | string | no |  | Games to skip, as a number. Default 0. |

## list_my_backgrounds

The pictures you may put on the game table in a theme: your own, then the ones an admin shared for the default themes.

|  |  |
|---|---|
| Route | [`GET /api/account/backgrounds`](api.md#get-apiaccountbackgrounds) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## list_my_sessions

Where your account is signed in, a page at a time: id, when it started and was last seen, the browser, and the name you gave it. Through an API key no device is current. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## list_tables

Every open table: its status, seats, options and scores, your own first, then those with a free seat.

|  |  |
|---|---|
| Route | [`GET /api/tables`](api.md#get-apitables) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## list_team

People with an active account, a page at a time: id and display name. Use the id wherever another tool asks for a user. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/team`](api.md#get-apiteam) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## mark_direct_messages_read

Mark a conversation read up to the message seq.

|  |  |
|---|---|
| Route | [`POST /api/dm/{user_id}/read`](api.md#post-apidmuser_idread) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seq` | integer | no |  |  |
| `user_id` | string | yes |  |  |

## mint_api_key

Makes an agent key: acts as the same account as the calling key, an hour by default (expires_in_minutes, 1-1440, never past the calling key's expiry), with the calling key's role or a lower one. Use it to call this HTTP API directly, with Authorization: Bearer <credential>, for bulk work, large data or a route that has no MCP tool. It is revoked with the calling key, cannot make agent keys itself, and a key holds at most 5 live ones. Answers the key and its credential (shown only now), the server's base_url, the API reference's address and the address that revokes it.

|  |  |
|---|---|
| Route | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 1 to 1440 | 1-1440 (24 hours). Default 60. Never later than the calling key's own expiry. |
| `name` | string | no | at most 80 characters | A label for the key list. Default: Agent key. |
| `role` | string | no | one of `admin`, `user`, `viewer` | Default: the calling key's role. May be lower, never higher. |

## open_direct_messages

Open your conversation with a player, starting one if there is none.

|  |  |
|---|---|
| Route | [`POST /api/dm/{user_id}/open`](api.md#post-apidmuser_idopen) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | string | yes |  |  |

## play_card

Play one card on your turn, from can_play in wait_for_turn (game.legal in get_table): G14, green 14 or the Rook. With wait, the answer is as wait_for_turn gives it.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/play`](api.md#post-apitablestable_idplay) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `card` | string | no |  |  |
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `teach` | boolean | no |  | With wait: add a lesson to the answer, as wait_for_turn does. |
| `wait` | integer | no | 0 to 20 | Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds. |

## redo_move

Play the next undone move again.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/redo`](api.md#post-apitablestable_idredo) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## remove_bot

Take the computer player out of a seat.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/bot/remove`](api.md#post-apitablestable_idbotremove) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## remove_player

Take someone else out of their seat: the host's or an admin's call.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/seat/remove`](api.md#post-apitablestable_idseatremove) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## rename_account

Change your own display name (1-80 characters). expect, when given, is the name you think it has now; if someone changed it meanwhile the rename is refused with the current name, so nothing is overwritten unseen.

|  |  |
|---|---|
| Route | [`POST /api/account/rename`](api.md#post-apiaccountrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters |  |
| `expect` | string or null | no |  |  |

## rename_seat

Give the player in a seat another name at this table only; an empty name gives them their own back. The host's or an admin's call.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/seat/rename`](api.md#post-apitablestable_idseatrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `name` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## request_takeover

Ask the host to let you take over a computer player's seat.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/takeover`](api.md#post-apitablestable_idtakeover) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## reset_table_to

Put the game back to how it stood after its first `to` moves. It is held until resume_table.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/reset`](api.md#post-apitablestable_idreset) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |
| `to` | integer | no |  |  |

## reshuffle

Deal the hand again, before you have bid or passed in it. For an admin, or a player allowed to at a table that allows it.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/reshuffle`](api.md#post-apitablestable_idreshuffle) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## restart_table

Start the game over with the same players, scores back to zero. The call of the table's creator, its host or an admin.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/restart`](api.md#post-apitablestable_idrestart) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## resume_table

Let a held game go on from the move it stands at.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/resume`](api.md#post-apitablestable_idresume) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## revoke_my_other_sessions

End every session your account has: through an API key there is no current device to keep, so every browser signs in again. API keys keep working. Answers with how many were removed.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## revoke_my_session

End one of your signed-in sessions; that browser has to sign in again.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## revoke_my_session_bulk

Runs revoke_my_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## send_direct_message

Send a player a direct message (list_team has the ids).

|  |  |
|---|---|
| Route | [`POST /api/dm/{user_id}`](api.md#post-apidmuser_id) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `text` | string | no |  |  |
| `user_id` | string | yes |  |  |

## send_global_chat

Say something in the chat everyone shares.

|  |  |
|---|---|
| Route | [`POST /api/global/chat`](api.md#post-apiglobalchat) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `text` | string | no |  |  |

## set_auto_play

Have your cards played for you for the rest of this hand (on true), or stop (false).

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/auto-play`](api.md#post-apitablestable_idauto-play) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `on` | boolean | no |  |  |
| `table_id` | string | yes |  |  |

## set_avatar

Pick your icon and color, from the ones get_profile_options lists.

|  |  |
|---|---|
| Route | [`POST /api/account/avatar`](api.md#post-apiaccountavatar) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `color` | string | no |  |  |
| `csrf_token` | string | no |  |  |
| `icon` | string | no |  |  |

## set_bot_level

Change how well the computer player in a seat plays: easy, normal, skilled, hard, expert or master. The host's or an admin's call.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/bot/level`](api.md#post-apitablestable_idbotlevel) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `level` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## set_bot_look

Pick a computer player's emoji and color, from the ones get_profile_options lists. Empty is the plain robot.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/seat/look`](api.md#post-apitablestable_idseatlook) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `color` | string | no |  |  |
| `csrf_token` | string | no |  |  |
| `icon` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## set_my_auto_play_level

The level auto play plays your cards at: easy, normal, skilled, hard, expert or master.

|  |  |
|---|---|
| Route | [`POST /api/account/auto-play-level`](api.md#post-apiaccountauto-play-level) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `level` | string | no |  |  |

## set_my_bot_level

Your default level for the computer players you add: easy, normal, skilled, hard, expert or master.

|  |  |
|---|---|
| Route | [`POST /api/account/bot-level`](api.md#post-apiaccountbot-level) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `level` | string | no |  |  |

## set_my_hint_level

The level hints are given to you at: easy, normal, skilled, hard, expert or master.

|  |  |
|---|---|
| Route | [`POST /api/account/hint-level`](api.md#post-apiaccounthint-level) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `level` | string | no |  |  |

## set_partner_bot_outbids

Whether a computer partner may keep raising your bid once both opponents have passed.

|  |  |
|---|---|
| Route | [`POST /api/account/partner-bot-outbids`](api.md#post-apiaccountpartner-bot-outbids) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `on` | boolean | no |  |  |

## set_table_powers

Allow or stop reshuffles, hints and undo at this table. Players still need the power on their account; what is left out stays as it is. For the table's creator, its host or an admin.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/powers`](api.md#post-apitablestable_idpowers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `allow_hints` | boolean or null | no |  |  |
| `allow_reshuffle` | boolean or null | no |  |  |
| `allow_undo` | boolean or null | no |  |  |
| `csrf_token` | string | no |  |  |
| `table_id` | string | yes |  |  |

## set_table_trick_pause

How long a finished trick stays on this table, in milliseconds: 500, 800, 1100, 1500, 2000, 2500, 3000, 4000 or 5000, or 0 for the app's default.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/trick-pause`](api.md#post-apitablestable_idtrick-pause) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `ms` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## set_theme

Switch to another theme from your list (or the defaults), by its id.

|  |  |
|---|---|
| Route | [`POST /api/account/theme`](api.md#post-apiaccounttheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme_id` | string | yes |  | A theme's id. Empty for the first in the list. |

## set_themes

Replace your whole list of color themes (1 to 40) and pick the one you use. themes: null goes back to following the app's defaults. A theme is the Theme schema in the API reference (config/api.json): id, name, mode light|dark, accent, second, and optional colors as #rrggbb. whoami shows the current list.

|  |  |
|---|---|
| Route | [`POST /api/account/themes`](api.md#post-apiaccountthemes) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `theme_id` | string | no |  | The theme you use. |
| `themes` | array of object or null | no |  | Your whole list, 1 to 40 themes. null goes back to following the app's defaults. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), ledRing (the card that led the trick), winRing (the card that won it), the game screen's table (the felt), tableText, tablePanel (seat names, the auction), tablePanelText, tableBar (the game screen's top bar), tableBarText, tray (the tray and hand along the bottom), trayText, us (your team) and them, and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].table` | object or null | no |  | How the game table looks. Left out: light maple in light mode, green baize in dark. |
| `themes[].table.dim` | integer | no |  | How much the picture is darkened, 0 to 70 percent. |
| `themes[].table.image` | string | no |  | With look image: a picture's id from GET /api/account/backgrounds. |
| `themes[].table.look` | string | no |  | maple, baize, blue, red, walnut, slate, plain, or image for a picture. Left out: maple in light mode, baize in dark. |
| `themes[].table.x` | integer or null | no |  | The picture's focal point across, 0 to 100 percent: what stays in view when a screen crops it. Left out: 50. |
| `themes[].table.y` | integer or null | no |  | The picture's focal point down, 0 to 100 percent. Left out: 50. |

## shuffle_bot_look

Give the computer player in a seat a new random name, emoji and color.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/seat/shuffle`](api.md#post-apitablestable_idseatshuffle) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## sit_at_table

Take an empty seat, 0 to 3.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/sit`](api.md#post-apitablestable_idsit) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## start_table

Deal, once all four seats are filled: the host's call. dealer is the seat that deals first, random_dealer draws one, and with neither it is the host. After a finished game this starts a rematch. With wait, the answer is as wait_for_turn gives it.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/start`](api.md#post-apitablestable_idstart) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `dealer` | integer or null | no |  |  |
| `random_dealer` | boolean | no |  |  |
| `table_id` | string | yes |  |  |
| `teach` | boolean | no |  | With wait: add a lesson to the answer, as wait_for_turn does. |
| `wait` | integer | no | 0 to 20 | Send 20 when playing for someone: answer like GET /api/tables/{table_id}/turn (wait_for_turn) instead of with the whole table. A tool answers as soon as there is news, a plain HTTP call at their next decision or after this many seconds. |

## undo_move

Take the last move back. The game is held until resume_table.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/undo`](api.md#post-apitablestable_idundo) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `table_id` | string | yes |  |  |

## unshuffle_bot_look

Put back the name, emoji and color a computer player had before its last shuffle.

|  |  |
|---|---|
| Route | [`POST /api/tables/{table_id}/seat/unshuffle`](api.md#post-apitablestable_idseatunshuffle) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  |  |
| `seat` | integer | no |  |  |
| `table_id` | string | yes |  |  |

## wait_for_turn

Waits for something to tell this player, then answers with say, sentences to read out: what happened and what they can do now. As a tool it answers each time something happens and tells each thing once; over plain HTTP it answers when they have something to decide. todo names the decision: bid, bury, play, continue (next hand), start (deal), fill_seats, held, over or watching. On wait there is nothing to decide yet: tell the news and call it again. showing is news their screen shows only in in_ms milliseconds, such as the score while the last trick still lies there: never say it before then. The next decision comes once the screen has shown it all. hand and can_play name the cards as people say them, such as green 14 or the Rook, and the moves take them that way. players has each seat's number and team, and who it is to you. rules has the order cards rank in, the points on each, and how the game is played at this table. To teach while playing, send teach.

|  |  |
|---|---|
| Route | [`GET /api/tables/{table_id}/turn`](api.md#get-apitablestable_idturn) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `since` | integer | no | at least 0 | The cursor of an answer, to hear again what came after it. Left out, a tool tells what this key has not heard yet, and a plain HTTP call what came after your own last move. |
| `table_id` | string | yes |  |  |
| `teach` | boolean | no |  | Add lesson, to teach this player: what a careful player would have counted by now, and the strategy that fits this turn. |
| `wait` | integer or null | no | 0 to 20 | The most seconds to wait for news or a decision. Default 20; 0 answers at once. |

## whoami

The account this API key belongs to, the role it acts with (role -- never higher than the key's own scope), and the account's own role.

|  |  |
|---|---|
| Route | [`GET /api/me`](api.md#get-apime) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## HTTP only

Routes an API key may call that have no tool, and why.

| Route | Why |
|---|---|
| [`GET /api/admin/users/{user_id}/keys`](api.md#get-apiadminusersuser_idkeys) | Manages API keys, which no MCP tool does. |
| [`GET /api/api.json`](api.md#get-apiapijson) | The API reference itself; GET /api/mcp.json is the MCP one. |
| [`GET /api/api.md`](api.md#get-apiapimd) | The API reference itself, for people; GET /api/api.json is the same as JSON. |
| [`GET /api/backgrounds/{background_id}`](api.md#get-apibackgroundsbackground_id) | The reply is the picture's bytes, which an MCP message cannot carry: get them from this route with the same key. |
| [`GET /api/global/events`](api.md#get-apiglobalevents) | A stream of events, which an MCP reply cannot carry; get_global gives the same picture. |
| [`GET /api/lobby/events`](api.md#get-apilobbyevents) | A stream of events, which an MCP reply cannot carry; list_tables gives the same list. |
| [`GET /api/mcp.json`](api.md#get-apimcpjson) | The MCP reference itself; tools/list gives the same list. |
| [`GET /api/mcp.md`](api.md#get-apimcpmd) | The MCP reference itself, for people; tools/list gives the same list. |
| [`GET /api/owner/instances`](api.md#get-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`GET /api/tables/{table_id}/events`](api.md#get-apitablestable_idevents) | A stream of events, which an MCP reply cannot carry; get_table gives the same view. |
| [`POST /api/account/backgrounds`](api.md#post-apiaccountbackgrounds) | The body is the picture's bytes, which an MCP message cannot carry: send them to this route with the same key. |
| [`POST /api/activity`](api.md#post-apiactivity) | An open page's sign that someone is at it; an agent has none to give. |
| [`POST /api/admin/backgrounds`](api.md#post-apiadminbackgrounds) | The body is the picture's bytes, which an MCP message cannot carry: send them to this route with the same key. |
| [`POST /api/admin/keys/{key_id}/revoke`](api.md#post-apiadminkeyskey_idrevoke) | Manages API keys, which no MCP tool does. |
| [`POST /api/admin/users/{user_id}/export`](api.md#post-apiadminusersuser_idexport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/import`](api.md#post-apiadminusersuser_idimport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/keys`](api.md#post-apiadminusersuser_idkeys) | Makes an API key, which no MCP tool does. |
| [`POST /api/keys/self/revoke`](api.md#post-apikeysselfrevoke) | Revokes the calling key: over MCP it would end the connection's own key. |
| [`POST /api/keys/self/rotate`](api.md#post-apikeysselfrotate) | Makes an API key's credential, which no MCP tool does. |
| [`POST /api/logout`](api.md#post-apilogout) | Ends a browser session; a key has none to end. |
| [`POST /api/logs/events`](api.md#post-apilogsevents) | The browser's own activity reports (track.js), not an action. |
| [`POST /api/owner/instances`](api.md#post-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/admins`](api.md#post-apiownerinstancesiidadmins) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/rename`](api.md#post-apiownerinstancesiidrename) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/users/{user_id}/move`](api.md#post-apiownerinstancesiidusersuser_idmove) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/portal/owner-login-link`](api.md#post-apiportalowner-login-link) | ProjectPortal's own call: a way in as the owner is never an agent's tool. |
| [`POST /mcp`](api.md#post-mcp) | The MCP endpoint itself. |
