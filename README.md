# Rook

The Rook card game, for four players in two teams, played in the browser. Any empty seat can be filled with a computer player at one of six strengths. The server is a single Go binary with the whole frontend compiled in. There's no database server to run and nothing to install on the clients.

- https://github.com/0187773933/Rook
- https://github.com/nfriend/Rook

## Contents

- [Features](#features)
- [Quick start](#quick-start)
- [Building and deploying](#building-and-deploying)
- [How the game is played](#how-the-game-is-played)
- [Computer players](#computer-players)
- [Hints and auto play](#hints-and-auto-play)
- [Shuffling and fairness](#shuffling-and-fairness)
- [Accounts and access](#accounts-and-access)
- [Configuration](#configuration)
- [Changing the wording](#changing-the-wording)
- [Project layout](#project-layout)
- [Development and tests](#development-and-tests)
- [HTTP API](#http-api)
- [Credits](#credits)

## Features

**At the table**
- Bidding, the kitty and naming trump, trick play, scoring, and games played to 100, 300, 500, a custom target, or a single hand.
- Rook rules, set by the owner in Game settings for every new table: where the Rook ranks, whether it may be played on any trick, and whether it is barred from the first trick.
- Cards you may not play are dimmed. The server decides what is legal, so the browser never has to know the rules.
- You can play by dragging, by tapping a card twice, or from the keyboard.

**Players and bots**
- Fill any seat with a computer player at one of six levels: Easy, Normal, Skilled, Hard, Expert or Master.
- Each player can set the level the "Add bot" picker starts on.
- A **hint button** that suggests a move at the level you choose in Settings.
- **Auto play**, which plays your cards for the rest of a hand at the level you choose in Settings.
- **Reshuffle**: deal your hand again before you have bid in it.
- Hints, undo and reshuffle each need the power on your account (an admin gives it) and the switch on at that table (its creator sets it). Admins need neither.
- Random bots get a name and a look, which the host can reshuffle or set by hand. A bot partner can be told to stop bidding once the other team has passed.
- Someone watching can ask to take over a bot's seat, even mid-hand. The bot keeps playing until the host (or an admin) answers.

**Around the table**
- Table chat, a global chat and direct messages (each message can be edited or deleted), a game log, the last trick, and the score sheet.
- Watch links for spectators, and join links that seat a signed-in player.
- A history of finished games, with every hand and trick.
- Undo, redo and "step back to any move", for admins and for players allowed to (see above). Undoing puts the table on hold, with bots and hints paused, until someone resumes.
- An optional pause after each finished trick, per table or app-wide.

**Accounts and the app**
- Accounts with no passwords: you sign in with one-time links. Sign-up links and invite links let people join, with an optional PIN on each account. API keys let scripts use the same API. Agents such as Claude Code can play and manage tables over MCP with the same keys (Settings > Account > MCP).
- Eleven built-in color themes, light and dark, which each player can edit and add to. The owner sets the defaults.
- Table pictures: upload your own table backgrounds, or use ones the owner shares.
- Adjustable card sizes, and chat docks you can put beside your hand.
- Every sentence on screen comes from [`config/language.yaml`](config/language.yaml), including the Rules and Strategy guide.

## Quick start

You need Go 1.26 or newer.

```bash
scripts/run.sh
```

`scripts/run.sh` builds `./rook` and starts it in this terminal (Ctrl-C stops it). Running it again from anywhere stops the copy this checkout started and takes over, so the loop is: edit, `scripts/run.sh`, reload. `scripts/run.sh stop` stops it.

**The first run** writes `config/config.yaml` and `config/secret.key` (both gitignored, mode 0600) and stops, so you can look at them first. If Rook has run on this machine before, its key is in `~/.config/rook/secret.key`: the first run copies it into `config/secret.key`, so the existing database stays readable, and leaves the old file where it was. Run `scripts/run.sh` again to start.

On a new database the server prints a **one-time login link** for the owner. Any time after that:

```bash
scripts/login.sh          # a login link for the owner (user 1)
scripts/login.sh 3        # for user 3
```

It prints a whole link (`http://127.0.0.1:9384/login/...`), from the local server if one is running, otherwise from the Docker container, otherwise by starting one.

> Over plain `http://localhost`, set `server.secure_cookies: false` in `config/config.yaml`. Browsers silently drop a Secure cookie on http, so the login appears to succeed and then does nothing. `scripts/run.sh` warns about this.

The data lives in the app directory, `~/.config/rook/` unless `server.app_dir` says otherwise: `control.db`, one folder per instance under `instances/`, and the activity log in `logs/`. Back up the app directory and `config/secret.key` together: the database is encrypted at rest, and losing the key makes it unreadable.

## Building and deploying

**Portable binaries.** `scripts/build.sh` cross-compiles self-contained executables into `dist/`. Each one has the frontend embedded, no libc dependency, and nothing else to install. Run one anywhere and it keeps its config, key and database in `~/.config/rook/`.

```bash
scripts/build.sh
```

That builds every target in `build.targets`. `scripts/build.sh linux/arm64` builds just one.

**Docker.** `docker/build.sh` builds the image, and `docker/run.sh` builds it and runs it hardened: a read-only filesystem, dropped capabilities, `config/config.yaml` and `config/secret.key` mounted in, and the database in `docker.data_dir` (`./data`).

```bash
docker/run.sh
```

**Account administration from the shell.** The same binary has a `manage` subcommand. It works whether the server is running (it talks to the server over a control socket) or stopped (it opens the database directly).

```bash
scripts/run.sh manage list-users
```

The commands are:

| Command | What it does |
|---|---|
| `list-instances` | id, name, status of every instance |
| `migrate-instances [--dry-run]` | move a server from before instances into one (server stopped) |
| `bootstrap-admin -name "Ada"` | create the owner (the control account) and a login link |
| `create-login -name "Grace" -role user [-uses 5] [-expires 7d]` | create an account and a login link |
| `reissue-login -user-id 3` | a fresh login link for an existing account |
| `list-users` | id, name, role, status |
| `set-disabled -user-id 3 [-enable]` | disable an account, or turn it back on |
| `revoke-access -user-id 3` | end every session, login link and API key |
| `reset-2fa -user-id 3` | take two-factor sign-in off an account |
| `delete-user -user-id 3 -yes` | remove an account for good |
| `list-keys [-user-id 3]` | API keys, whose they are, when last used |
| `create-key -user-id 3 -name "CI" [-role user] [-days 90]` | make an API key (`-days 0` never expires) |
| `revoke-key -key-id abc123` | stop one API key now |
| `create-invite -user-id 1 -label "Book club" [-uses 10] [-days 30]` | a sign-up link a group can join through |
| `portal-connect [-name ProjectPortal] [-days 365]` | ProjectPortal's control key |
| `backup [-out path]` | one file with the databases, config.yaml and storage, safe while running |
| `paths` | where the app keeps its state |

The account commands take `--instance <id>` once there is more than one instance; `--instance c` is the owner's own account.

The binary also answers `config check` (validate `config/config.yaml` and the key), `config set <section.key> <value>` (change one setting), `config init`, `config secret`, `config migrate`, `config shell server` (every resolved path and the URL), `config example` (rewrite `config/config.example.yaml` from the defaults), `health` and `version`.

## How the game is played

The full rules and a strategy guide are in the app: **Rules & strategy** in the lobby, or `#/rules` and `#/strategy`. In short:

**The cards and points**
- 57 cards: red, black, yellow and green, each numbered 1 to 14, plus the Rook.
- The 1 is the highest card of every color.
- The point cards are the 1s (15), 14s (10), 10s (10), 5s (5) and the Rook (20). That makes 180 points in all.

**A hand**
1. Each player gets 13 cards, and 5 go face down as the **kitty**.
2. Players bid in steps of 5. A pass is final.
3. The winner of the bid picks up the kitty, buries any five cards, names trump, and leads the first trick.
4. The Rook belongs to the trump color.
5. You must follow the color led if you can. The highest trump wins a trick, or the highest card of the color led if no trump was played.
6. The buried cards go to whoever wins the **last trick**.

**Scoring**
- If the bidding team takes at least its bid, it scores everything it took.
- Otherwise it is **set**: it loses the amount of its bid.
- The defenders always score what they took.
- The game ends after the hand in which either team reaches the target.

**Table options**: the three Rook rules are the owner's, in Game settings, and
copied into each new table; the target is chosen by whoever creates the table:
- **Rook rank:** highest (the default), 10½, or lowest.
- **Rook anytime:** the Rook may be played on any trick.
- **No Rook on trick 1.**
- **Play to:** 100, 300, 500 (the default), a custom target from 1 to 10000, or a single hand.

**Keyboard play:**
- Type a card (`r1`, `g10`, `y14`, or `R` for the Rook), then Enter. The number alone (`13`) is enough when only one card you may play has it.
- Tab and the arrow keys step through the cards you may play. Esc, or Shift on its own, clears the selection.
- To bury, type five cards (or ring them with Tab and the arrows, and press Space or Enter), then `t` and a color letter to name trump (`tr` for red). Enter with nothing typed presses Done, then Confirm.
- Ctrl+A toggles auto play.
- Ctrl+Z undoes, and Ctrl+Y or Ctrl+Shift+Z redoes, for players who have the undo buttons. Cmd works too on a Mac.

## Computer players

Any seated player can fill an empty seat with a bot by pressing **Add bot** and picking a level. The picker starts on your own default, which you set in **Settings → Bots you add**, so pressing **Enter** adds one at that level. The host or an admin can change a bot's level at any time by tapping its avatar. Mid-hand, the bot simply plays its next move at the new level.

### The six levels

| Level | How it plays |
|---|---|
| **Easy** | Like someone in their first few games. It bids timidly, wins tricks with its biggest card, throws whatever is lowest even when that gives points away, never helps its partner, and buries without a plan. About a third of its card choices are a random legal card. |
| **Normal** | The original bot. It uses simple rules: it wins a trick as cheaply as it can, throws points onto a trick its partner is winning, and otherwise plays its least valuable card. |
| **Skilled** | Plays the in-app strategy guide, rule by rule (see below), but does not count cards. It judges only from its own hand and the trick in front of it. |
| **Hard** | The same guide, plus card counting. |
| **Expert** | Hard, plus lookahead. For each card it plays it imagines **100 deals** of the cards it cannot see, plays every choice to the end of the hand, and picks the best average. Hints and auto play fall back to it for an account that has no level of its own. |
| **Master** | Expert that **reads the table**. Its imagined deals favour the ones that explain the bids, the passes and the trump call. |

**What Skilled and Hard do (the strategy guide):**
- As the bidder, it draws trump while the other team might still hold some, keeping one trump back for the last trick (which carries the kitty).
- Defending, it never leads trump. It leads low cards from long colors to make the bidder use trump.
- It throws points onto a trick its partner is sure to win, never trumps its partner's trick, and buries to empty short colors.

**What Hard adds (card counting):**
- It remembers every card played, so it knows which card is the top one still out in each color, and when to stop drawing trump.
- It notices when someone fails to follow a color, which shows they are out of it.
- Together these tell it whether a trick is really safe for its side. Skilled, which forgets each trick once it is over, has to guess, so it sometimes throws points onto a trick that gets taken away, or keeps drawing trump after the other team has run out.

**How Expert decides:**
- **Imagined deals.** Each imagined deal is consistent with everything Expert has seen: how many cards each player holds, the colors each player has shown they are out of, and the buried kitty if Expert buried it.
- **Card play.** Every legal card is played forward on the same 100 deals, with all four seats playing Hard, and scored by the real scoring (made or set, the kitty, the last trick).
- **Bidding.** It compares raising against passing on 32 deals. Bidding on 100 deals measured no better, so it stays at the cheaper 32. When playing to a target, it also allows for the score: it is more careful when going set could cost the game, and bolder when the other team is about to win.
- **Naming trump.** It tries each reasonable trump color, with a bury for each, on 100 deals.
- **Speed.** The slowest decision, the opening lead with 13 legal cards, takes about 65 ms (Master about 75 ms). Bots wait `bot_delay_ms` (900 ms by default) before moving anyway, so the search never slows the game. It also runs on a copy of the game outside the table's lock, so nobody else at the table waits on it.

**How Master reads the table:**

Expert treats every deal of the unseen cards that fits the known voids as equally likely. Master, like a strong player, uses what the other players chose:
- Someone who bid up to 120 holds a strong hand, and someone who passed at 75 does not.
- The bidder named the color they were longest and strongest in.

For each decision it draws 16 times as many candidate deals as it needs. It scores each one by how well it explains every bid, pass and the trump call, sizing up each imagined hand the way the bots do for bidding. It then keeps 100 of them in proportion to that score.

For example, after the trump call, Master's imagined deals give the bidder about 4.5 trump on average, against about 3.3 in deals drawn blind (`TestMasterReadsTheTrumpCall`).

Trusting the evidence loosely worked better than trusting it strictly. People and bots bid for reasons a rough estimate misses, and a strict reading throws away deals that really happen.

To support this, the game now records the bid that stood when each player passed (`passed_at`).

### No bot cheats

Every level decides from what that seat could know at a real table: its own hand, the bids, trump, the cards played, and the kitty only if it buried it. No level reads another player's hand, and Expert's and Master's imagined deals are drawn only from the cards that seat has not seen. Master's reading uses only public facts: the bids, the passes and the trump call.

### How strong each level is

These numbers come from a **duplicate league** (`server/game/bot_league_test.go`). Every deal is played twice, with the two levels swapping seats the second time, so neither side is helped by the cards. The edge is the average points per hand the stronger level scored over the weaker one.

| Matchup | Edge per hand | Deals |
|---|---|---|
| Normal over Easy | +20 | 3000 |
| Skilled over Normal | +22 | 3000 |
| Hard over Skilled | +14 | 3000 |
| Expert over Hard | +26 | 300 |
| Master over Expert | +9 | 300 |

Over three separate sets of 300 deals, Master beat Expert by +9, +10 and +12.

Run it yourself (it takes a few minutes):

```bash
ROOK_BOT_LEAGUE=1 go test ./server/game -run BotLevelsAreInOrder -v
```

Edges move by about ±5 from one set of 300 deals to another (Expert over Hard has measured between +19 and +30 on different sets), so treat them as rough sizes, not exact figures. A smaller version runs with the normal tests and fails if any level stops beating the one below it. It plays too few deals to see Master's small edge over Expert through the noise, so there it checks Master against Hard instead.

### Where the code is

| File | What it holds |
|---|---|
| `server/game/bot_level.go` | the six levels |
| `server/game/bot.go` | Normal, and the per-level dispatch |
| `server/game/bot_easy.go` | Easy |
| `server/game/bot_memory.go` | what a seat has seen: unseen cards, colors each player is out of, top cards |
| `server/game/bot_hard.go` | Skilled and Hard |
| `server/game/bot_expert.go` | Expert's search |
| `server/game/bot_reading.go` | how Master reads the table |
| `server/tables/bots.go` | when bots move, and the hint |

## Hints and auto play

Neither depends on the levels of the bots at the table. Each uses its own level, saved to your account and set in Settings: **Hints suggest as** and **Auto play plays as**. A new account starts both (and the Add bot picker) on whatever the owner chose under **Game settings → New players start with**, which is **Master** unless the owner changes it. An account with no level saved falls back to Expert.

**The hint button.** A player needs the Hints power (an admin gives it in Settings → Players) and the table's **Allow hints** switch, which is off for a new table. Admins need neither. It teaches before it plays, in three presses:
1. Say what the suggestion is ("Play the Green 14").
2. Show it: lift the card, set the bid, or pick the five cards and trump.
3. Do it.

A hint is worked out on the server from your own cards and what has been played, so it never knows more than you could. The same position always gets the same hint.

**Auto play** (⏩, or Ctrl+A) plays your cards for the rest of the current hand and turns itself off when the next hand is dealt. It plays cards only: you still bid and handle the kitty yourself.
- It plays at the level you pick in **Settings → Auto play plays as**. Any of the six levels works, for example to let a gentler bot finish a hand for you.
- The level is saved to your account. Changing it while auto play is on takes effect from your next move.
- The table shows which level is playing for you ("Auto play (Skilled) is playing your cards this hand").

## Shuffling and fairness

**The deals are truly random.**
- Every deal draws a fresh shuffle from Go's `math/rand/v2` generator. That is a cryptographic-strength generator (ChaCha8), seeded from the operating system's randomness when the server starts.
- No seed is chosen by anyone, and nothing is derived from the table, the time or the hand number.
- All tables share the one generator, so no two tables, hands or server restarts are related.
- The shuffle gives all 57! orders of the deck an equal chance.
- The "Random" first-dealer choice uses the same generator.

**The decks are kept on the server only.** Each deal's deck is saved in the table's move log. That is what lets undo, redo and "step back to any move" rebuild a position exactly. Redo after an undo therefore deals the same cards again, because it replays what happened. A new deal after undoing is a fresh shuffle.

Decks, hands and the buried kitty are never sent to a browser that should not see them. The server redacts every view, and the game record that players can see leaves them out.

**Bot reasoning is reproducible.** Expert's imagined deals and Easy's slips use randomness seeded from the position: the hand number, the phase, the bid standing, the seat, that seat's own cards and the cards played. So the same position always gets the same move or hint, and a recorded game replays the same way. This only affects what a bot chooses. It never touches the deal, and it reads no hidden cards.

The tests use fixed seeds so failures can be reproduced. That code never runs in the server.

## Accounts and access

**Signing in**
- There are no passwords. You sign in by opening a **one-time login link**, which then sets a session cookie (90 days by default).
- An admin can mint links in Settings → Players, or with `manage create-login`.
- **Sign-up links** (for players allowed to invite) let several people create accounts from one link, within a set number of uses (1 to 1000) and days (1 to 365). ProjectPortal sees and makes the same links as "invite links" (`/api/admin/invite-links`).
- When someone signs in through a sign-up link and picks an existing account, that account's **PIN** (if it has one) is asked for. Five wrong PINs lock it for 15 minutes. `auth.signin_pin: false` turns PINs off.
- An admin can give an account an expiry date, after which it can no longer sign in.
- **Sign in on another device:** any player can mint a one-time link to themselves from Settings.
- **Where you're signed in:** Settings → Account lists every device signed in to your account, with when it was last seen, and signs out any of them (or every one but this).

**The menu**
- The ☰ button beside the lobby's logo opens the sidebar: the lobby, Game history, Info (rules & strategy), Invites (for anyone allowed to invite), and each part of Settings, which for the owner and instance admins adds Admin (players, game settings, everyone's API keys) and Logs, and for the owner's seat a way back to the owner console. On a wide screen it stays open beside the lobby once opened (remembered in this browser); on a phone it slides in over the page.

**Roles and permissions**
- Rook runs on the go-webserver `instances` layout: `control.db` holds the **owner**'s own account, and each card room is an instance with its own database (`instances/<id>/app.db`), tables, chat and bots. The owner can let instances play together (Instances > **Plays with**): their players then share one lobby, tables, chat, direct messages and online list, while accounts, settings and admins stay each instance's own. An account can also move to another instance (ProjectPortal's **Move to another instance**, or `POST /api/owner/instances/{iid}/users/{user_id}/move`): its themes, pictures and preferences go along, its past games and direct messages stay behind, and browsers signed in to it stay signed in. A server from before instances moves into one instance, "Default", on its first start (`manage migrate-instances --dry-run` shows what would move).
- The ladder: **owner** > **instance admin** (the owner appoints them) > **admin** > **user** > **viewer** (reads what a user may, changes nothing). Nobody acts on the owner; only the owner on an instance admin; only the owner or an instance admin on an admin; any admin on a player.
- The owner signs in to the **owner console** (the control session: instances, two-factor sign-in, ProjectPortal, logs, jobs) through a control login link: `scripts/run.sh manage --instance c reissue-login -user-id 1` (in Docker, `docker exec rook /app/server manage --instance c reissue-login -user-id 1`). The owner also has a seat in each instance (in the moved "Default", the account that used to be the superadmin), which plays like any admin.
- Through the API (`/api/admin/users...`), any admin may run players' accounts: make them, send login links, set their powers, disable, revoke, delete. That is how ProjectPortal works. Game settings, everyone's API keys, the logs, deleting a finished game and editing anyone's chat line are the owner's and the instance admins'.
- Admins can see every hand while watching (everyone watching can too, if that is switched on for the table or the app), and step through any game's history.
- Per-player powers: **Can invite**, **Hints**, **Undo** (step back and forth through moves) and **Reshuffle**. Hints, undo and reshuffle also need the matching switch on at the table, which its creator sets and which starts off.
- **Game settings** (owner and instance admins): the Rook rules, the pause after a trick, whether watchers see every hand, turning global or table chat off, letting join links sign people up, random bot names, and what new players start with (their powers, their three bot levels, and display extras).

**ProjectPortal**
- The owner connects ProjectPortal from the owner console: sign in there, turn on two-factor sign-in under Account, then press **Connect** on the ProjectPortal card. That makes a control key (`c.…`) to paste into ProjectPortal → Control apps. `manage portal-connect` does the same from the command line.

**API keys**
- A key carries a role (admin, user or viewer), and never outranks the account that owns it. Keys last 90 days by default (`auth.api_key_ttl_seconds`).
- Send it as `Authorization: Bearer <id>.<secret>`.
- Keys can be switched off completely with `auth.api_keys: false`.

**Logs**
- The owner's **Logs** screen (sidebar → Admin) records every request, sign-in and sign-out. It is full width: a search bar (`kind:auth`, `status:5xx`, `user:ana`) with kind filters, a calendar to pick the day, a Live switch and Prune now; the day shows as a table whose rows open to the whole entry, and an address can be given a name by clicking it. Login links, keys and PINs are never written. It lives in `logs/` in the app directory, encrypted like the database, and old days are compressed and then deleted (`logs.*` in `config/config.yaml`).

## Configuration

Everything is configured in one file, `config/config.yaml`. Nothing reads environment variables. Every key is optional and falls back to [`config/defaults.yaml`](config/defaults.yaml); [`config/config.example.yaml`](config/config.example.yaml) is the same with every key and its comment, safe to commit. An unknown key is an error, not a silently ignored typo. `scripts/run.sh config check` validates it. `scripts/run.sh config set server.announcement "Back at 9"` changes one key in place, keeping every comment. A running server watches the file: keys marked `[live]` in `config/defaults.yaml` take effect within seconds, and the rest wait for a restart. A file that does not validate is reported and ignored.

Where it is read from, first match wins: `./config/config.yaml` in a checkout (and in the container, where `docker/run.sh` mounts it), otherwise `~/.config/rook/config.yaml` for a portable binary run anywhere else.

Commonly changed settings:

| Key | Default | Meaning |
|---|---|---|
| `server.port` / `server.host` | `9384` / `127.0.0.1` | where to listen (`0.0.0.0` for the network, with TLS in front) |
| `server.public_url` | empty | the address people use, for printed login links |
| `server.secure_cookies` | `true` | `false` only for plain `http://localhost` |
| `server.app_dir` | `~/.config/rook/` | where the database lives |
| `server.encrypt_at_rest` | `true` | encrypt every database value and log line with `secret.key` |
| `server.trust_proxy`, `server.trusted_proxies`, `server.proxy_header` | on, `172.17.0.1`, `127.0.0.1`, `::1`, `CF-Connecting-IP` | believe the client address a reverse proxy passes on (set up for a Cloudflare Tunnel; use `X-Forwarded-For` behind nginx or Caddy) |
| `server.announcement` | empty | a one-line banner at the top of every signed-in page |
| `auth.session_ttl_seconds` | 90 days | how long a sign-in lasts |
| `auth.login_token_ttl_seconds` | 3 days | how long a login link lasts |
| `auth.api_keys` | `true` | allow API keys at all |
| `server.mcp` | `true` | let agents (Claude Code and others) use the app at `/mcp` with an API key; needs `auth.api_keys` |
| `auth.signin_pin` | `true` | ask for an account's PIN when it is picked through a sign-up link |
| `logs.enabled`, `logs.retention_days` | on, 30 | the owner's activity log |
| `game.bot_delay_ms` | `900` | how long a bot "thinks" before moving |
| `game.table_retention_hours` | `72` | finished or idle tables are removed after this |
| `game.max_tables` | `50` | the most tables at once |
| `game.bot_names_file` | `misc/biblical-persons.csv` | a CSV of names random bots can use, once the owner picks it in Game settings |
| `docker.*`, `build.*` | | read by `docker/run.sh` and `scripts/build.sh` |

## Changing the wording

Every word on screen comes from [`config/language.yaml`](config/language.yaml). That covers buttons, errors, the bots' names and level descriptions, and the whole Rules & strategy guide. The server sends codes such as `not_your_turn`, never sentences, and the page looks each one up. Rewording the app is therefore a YAML edit.

In a checkout the server reads `static/` and `config/language.yaml` from disk, so a reload shows an edit with no rebuild. A built binary uses its embedded copies, unless a `language.yaml` sits in the app directory (`server.language_file` names another).

## Project layout

```
main.go, embed.go       entry point; the frontend and config defaults are embedded
config/                 language.yaml (every string the app shows), defaults.yaml,
                        config.example.yaml, api.json and api.md (the generated
                        API reference); config.yaml and secret.key are yours
scripts/                run.sh, login.sh (and .bat twins for both), build.sh,
                        api_docs.sh (regenerate the API reference),
                        contract_check.sh (check a running app against
                        ProjectPortal's contract), vendor.sh, art helpers
docker/                 Dockerfile, build.sh, run.sh, restart.sh, update.sh
                        (git pull and redeploy), logs.sh
misc/                   name lists for random bots (biblical-persons.csv)
static/                 the frontend: plain JS, no build step (js/, css/, index.html)
server/
  game/                 the rules engine: pure, no I/O. Dealing, bidding, kitty,
                        play, scoring, the per-seat views, and the bots
  tables/               live tables: seats, locks, timers, history, undo/redo,
                        chat, direct messages, archiving, and when bots move
  routes/               the HTTP API (Fiber); routes_generated.go is written
                        from each handler's // @route(...) declaration
  apidoc/               generates the route table, api.json and api.md
  models/               stored records (users, sessions, keys, tables, games...)
  db/, encryption/      the bolt database and encryption at rest
  security/, middleware/  sessions, CSRF, API keys, rate limiting
  config/, bootstrap/   configuration and first-run setup
  manage/, control/     the manage commands and the control socket they use
  logs/, stream/        the owner's activity log and live updates (SSE)
  assets/, static/      serving the frontend from disk or the embedded copy
  language/, botnames/  language.yaml and the bot names file
  livereload/, healthcheck/  page reload on a frontend change; the health command
```

The rules live only on the server. A hand of cards is hidden information, so the browser is told what it may show and which cards are legal, and the server is the only judge of a move.

## Development and tests

```bash
go test ./server/...          # everything (about two minutes)
go test ./server/... -short   # quicker
```

Notable tests:
- **`TestBotGamesKeepEveryInvariant`** plays thousands of complete bot games across every table option and every mix of levels. After each move it checks that no card was created or lost, that only legal moves were accepted, and that every hand's points add up to 180.
- **`TestBotLevelsAreInOrder`** checks that each level beats the one below it. With `ROOK_BOT_LEAGUE=1` it is the full league above.
- **`BenchmarkExpertPlay`**, **`BenchmarkExpertBid`** and **`BenchmarkMasterPlay`** time the searching levels' decisions:

```bash
go test ./server/game -run XXX -bench 'Expert|Master'
```

## HTTP API

The browser uses the same JSON API that scripts can. The full reference, every route with its inputs, replies and who may call it, is [`config/api.md`](config/api.md), with the machine-readable [`config/api.json`](config/api.json) beside it. Both are generated from the code by `scripts/api_docs.sh`, and `go test ./server/routes` fails while they are out of date. A running server also hands them out at `GET /api/api.md` and `GET /api/api.json` to anyone signed in, and renders the reference at `/docs/api`.

**Calling it**
- A browser session sends its cookie, and every `POST` carries the CSRF token from `GET /api/me`, as `csrf_token` in the body or an `X-CSRF-Token` header.
- A script sends an API key as `Authorization: Bearer <id>.<secret>` and needs no CSRF token. A few routes (minting keys, deleting your account) take a browser session only.
- Every request that changes something is a `POST`.
- A refusal is a JSON object: `error` says what went wrong (for game moves, a code such as `not_your_turn` that the page looks up under `errors:` in `language.yaml`), and on a 4xx `code` is one of a closed set a program can branch on (`not_authenticated`, `not_admin`, `owner_required`, `not_found`, `invalid`, `conflict`, `rate_limited` and a few more, listed in `api.md`).

The main groups:

| Path | What it covers |
|---|---|
| `/api/me`, `/api/account/...` | your account: name, avatar, PIN, bot, hint and auto play levels, themes, table pictures, signed-in devices, sign-in links |
| `/api/tables` | list and create tables |
| `/api/tables/{table_id}/...` | everything at a table (see below) |
| `/api/tables/{table_id}/events`, `/api/lobby/events`, `/api/global/events` | live Server-Sent Events streams |
| `/api/global`, `/api/dm/...`, `/api/players/{user_id}/presence` | global chat, direct messages, who is online |
| `/api/games` | finished games and their records |
| `/api/watch/{code}`, `/api/join/{code}` | watching through a watch link; taking a seat (or signing up) through a join link |
| `/api/signup/...`, `/api/signup-links` | creating an account through a sign-up link; making those links |
| `/api/admin/...` | player management (any admin, owner and other admins protected), invite links, shared table pictures and default themes, and the owner's game settings and everyone's keys |
| `/api/owner/...` | the owner's activity log and the ProjectPortal connection |
| `/api/keys` | your API keys |

The routes under `/api/tables/{table_id}/...` are:
- **Seats:** `sit`, `leave`, `assign`, `invite`, `bot` (with a `level`), `bot/remove`, `bot/level`, `seat/rename`, `seat/remove`, `seat/look`, `seat/shuffle`, `seat/unshuffle`, `takeover`, `takeover/answer`, `takeover/cancel`.
- **The game:** `start`, `bid`, `bury`, `play`, `continue`, `reshuffle`, `auto-play`, `hint`, `restart`.
- **The table:** `powers` (allow hints, undo and reshuffle), `observers`, `trick-pause`, `delete`.
- **Around it:** `chat`, `chat/{seq}/edit`, `chat/{seq}/delete`, `history`, `record`, `undo`, `redo`, `reset` (step to any move), `resume`.

## Credits

The biblical names in [`misc/biblical-persons.csv`](misc/biblical-persons.csv) were imported from the [babynames](https://github.com/dxdc/babynames) dataset by dxdc. They are the rows of its `all-names.csv` whose `biblical` column is `Person`, keeping `sex`, `name` and `total_count`. The owner can have random bots named from them in **Settings → Game settings → Random bot names**, using the most popular N (200 by default). The file is compiled into the binary, so the Docker image and a portable build have it too; a copy on disk at the default path takes precedence. Any CSV with `name` and `total_count` columns works the same way through `bot_names_file`.
