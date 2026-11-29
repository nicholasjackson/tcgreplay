---
created_date: "2026-11-28"
document_status: final
closed_date: "2026-11-28"
---

# Plan: 20261128111900-f6bcdee8-saved-games-and-findings

<!-- Metadata -->
<!-- Created: 2026-11-28T12:37:47Z -->
<!-- Commit: 82619a8 -->
<!-- Branch: main -->
<!-- Repository: tcgreplay (github.com/nicholasjackson/tcgreplay) -->

## Overview

Players' games, practice lines and coaching findings vanish when a session ends, so coaching cannot build on past games. This plan lets the playmat save a complete game (both hands, every move and practice line, and structured findings) as one private file per game. Players can list, reopen and delete saved games, and reviews and drills start from a short summary of their recurring mistakes. It works on the hosted playmat, in the shared store per player, and on the desktop, on the player's own computer.

## Conventions

- **Every player-visible change ships with a What's new entry (`site/src/data/whats-new.yaml`)** — new tools, a changed `annotate`, guide changes and saved games are all player-visible, and they change tools and guides, so the entry needs `refresh: true`.
- **Update the privacy page with any new outside resource or remembered setting** — saved games are new stored personal data in DigitalOcean Spaces; the privacy page's "held in memory only" promise, its retention list and its removal section must change in the same change.
- **Guide text and packaging** — the review, replay-drill, import and before-you-move guides gain text about saving and history; it must never say "Claude" or "Nic ", and `internal/guides` stays embedded.
- **While the maintainer is tweaking the design, iterate fast: targeted specs only** — applies only if the maintainer reviews live; the full Go, board and site suites still run once at the end before handing off.
Dropped: **board never scrolls** and **signed-off design wins** — the spec adds no board UI (non-goal).

## Architecture & Design Decisions

The feature has three layers, all in the single `tcgreplay` repo. **The game layer** learns to export and rebuild itself. `internal/store` gains an exported, JSON-tagged `Snapshot` of a `Log` (header, every event, actions in order, branches, the current branch, annotations and reads) and a validating `FromSnapshot` that refuses ids out of sequence, parents that do not exist, branch heads or annotations pointing at missing events. Today the Log has no serialization at all (internal/store/store.go:59-71). `internal/game` wraps that snapshot in a versioned **saved-game file** (`tcgreplay_saved_game: 1`) together with what lives outside the log: the sealed import record when there is one, the `draws_like_main` branches, the mode, and listing metadata (deck labels, result, finding count). `Manager.Open` rebuilds a Game from it through the same `game.Load` every other path uses (internal/game/game.go:110-122) and makes it current with `setCurrent`, so the board, presence and hub hooks behave exactly as after an import. Replay needs no random state, because shuffles, coin flips and assumed cards are all recorded in event payloads (internal/state/events.go:121-125; internal/game/infer.go:94-143). The `Basis` and knowledge marks that keep hidden cards hidden are folded from events too, so a restore reproduces the coach and reveal views without any extra work.

**The storage layer** is a new `internal/savedgames` package modelled on `internal/importreports` (internal/importreports/importreports.go:32-269). It has the same small `Store` interface (`Put/Get/List/Delete`), satisfied by `*spaces.Client` in hosted mode and by a new directory-backed store on the desktop (`<data dir>/saved-games/`). A `Service` keeps each player's games under `saved-games/<player>/<game id>.json`, plus a small per-player `index.json` holding each game's listing metadata and its findings. Listing, the history tool and the guide summary read only the index, never every game file. The index can always be rebuilt from the game files if it is missing or damaged, and writes are serialised per player in-process. The hosted player key is the pseudonymous player ID (`Recorder.ID(acct.PlayerKey())`, internal/usergames/mcp.go:79-99); the desktop has a single local player. Retention runs as a `Sweep`/`Run` loop like the import reports. It uses each object's last-modified time from the Spaces listing, so `ListPage` gains modification times, and opening a game re-writes it to count as use. A hosted-only sweep deletes games unused for 12 months; the desktop never sweeps. Opponent names are removed when a game is saved, by targeted replacement in the known fields rather than a blind text replace that could hit a card with the same name. The fields are the setup names, the profile's opponent in setup and assume events, action labels, the game id and header, the record's log (re-sealed afterwards), and annotation text. The placeholder is "Opponent".

**The tool layer.** `annotate` gains optional finding fields (`category`, `verdict`, `decision`, `outcome`, `better`, `principle`), validated against the review guide's nine categories and six verdicts. The note text is derived in the existing `Finding (…)` format, so the timeline, captions and the replay drill's parsing are unchanged (internal/game/ui.go:96-102,240-242). A structured finding saves the game automatically. Five new tools cover the rest: `save_game`, `saved_games` (the list, opening with the count and how to delete), `open_saved_game` (replacing, so destructive like `import_log`), `delete_saved_game` (one game or all) and `get_history`. They avoid the retired `list_games`/`load_game` names that the tests ban (internal/mcpserver/server_test.go:433-437; internal/guides/guides_test.go:68). The tools reach storage through one new nil-gated `Server` hook that resolves the calling player's saved games for this call, following the existing hosted-hook pattern (internal/mcpserver/server.go:17-84). In hosted mode `usergames` implements it with the player ID and records `game_saved`, `game_opened`, `game_deleted` and `history_read` events, which carry a new `game` field and no content. On the desktop `newServer` implements it over the local store, with no telemetry. The `guide` tool asks the same hook for the player's summary (at most 2,000 characters: top categories with counts and matchups, up to five recent principles) and appends it to the review-game, replay-drill and before-you-move guides. The static MCP prompts stay untouched (internal/mcpserver/guides.go:29-53).

This beats the alternatives because it reuses the two proven patterns already in the code: the single `game.Load` constructor and the import-reports store. It keeps the portable record format byte-for-byte unchanged. Rebuilding a log through the public store API leaves stray branches, and reviving the old JSONL stream or re-importing the record either complicates sanitising or depends on the importer, which the spec forbids. Not adding the count to `get_account` keeps ChatGPT's profile-tool contract intact; the user moved the count into the list. See [research.md § Alternatives considered and rejected](research.md#alternatives-considered-and-rejected). The website and docs follow the project conventions: the privacy page and its retention test (privacy-page-tracks-outside-services), a What's new entry with `refresh: true` (whats-new-entries), and guide text that never names one assistant (skills-text-and-packaging). The hosted tool list grows past its 41,000-byte ceiling, which the metadata test says to raise deliberately with a new measurement.

## Component Breakdown

- **Event log snapshot (changed: store).** Owns turning a game's whole event tree into a plain, versioned snapshot and back: every event, action, branch, the current branch, notes and the hidden-information read audit. Rebuilding validates the tree (ids in sequence, parents and branch heads exist, notes point at real events) and refuses anything else. Used only by the saved-game file.
- **Structured findings (changed: store notes, game, `annotate` tool).** A note can carry a finding: category, verdict, decision, outcome, better line and principle. The game owns validation against the review guide's lists and derives the note text in the existing `Finding (…)` form, so the board timeline, playback captions and the replay drill see the same text as today. Recording a note now also tells the board to refresh.
- **Saved-game file (new, in game).** Owns the complete, self-contained file for one game: the snapshot, the import record when there is one, the branches that repeat the real game's draws, the mode, and listing metadata (deck labels, result, number of findings, saved and used times). It also owns removing the opponent's name from every field that carries it before the file leaves the game.
- **Game manager open (changed: game manager).** Owns opening a saved-game file as the current game: rebuild the log, load the game with the playmat's current card snapshot, restore the record, draw-repeating branches and mode, and make it current exactly as an import does, so the board and the turn-wait machinery follow.
- **Saved games service (new package).** Owns each player's saved games behind a small object-store interface: save (create or update), list, read, delete one or all, the history of findings with filters, the guide summary capped at 2,000 characters, and the retention sweep. Keeps a per-player index of listing metadata and findings so list, history and summary never read every game, and rebuilds that index from the game files when needed. It has two stores: the shared private object store (hosted) and a folder on the player's own computer (desktop).
- **Object store listing (changed: Spaces client).** Listings also report each object's last-modified time, which the retention sweep uses.
- **Saved-games hook (changed: MCP server).** One optional hook that resolves the calling player's saved games for a tool call. When it is set, the server offers the five saved-game tools, saves automatically when `annotate` records a finding, and appends the player's summary to the review and drill guides. When it is unset, none of this appears. The static prompts never carry player data.
- **New tools (MCP server).** `save_game`, `saved_games` (the list, which opens with the count and how to delete), `open_saved_game` (replaces the current game), `delete_saved_game` (one game or all) and `get_history` (findings across saved games, filtered by category, verdict or matchup).
- **Hosted wiring (changed: usergames, hosted start-up).** Implements the hook for a signed-in account, using the pseudonymous player ID as the storage key. Records `game_saved`, `game_opened`, `game_deleted` and `history_read` usage events with a game ID and no content, builds the service on the shared store when one is configured, and runs the retention sweep.
- **Desktop wiring (changed: desktop start-up).** Implements the hook over the local folder for the single local player, with no telemetry and no sweep.
- **Usage records (changed: telemetry, observability sink).** A new `game` field and the four new events, documented in the runbook's event table.
- **Guides (changed).** Review-game records findings with the structured fields and says games are saved automatically. Replay-drill picks positions from the history and opens saved games instead of saying findings last only for the session. Import-game's triage and closing choice mention saving. The game-expiry notice points to saved games.
- **Website and runbook (changed).** A privacy page saved-games section, with the "held in memory only" wording, retention, outside services and removal updated. The docs pages that say games, branches or findings last only for the session. A What's new entry. The observability runbook's events, retention table and "stores nothing of its own" line.

## Data Structures & Interfaces

**`store.Snapshot`**: the portable form of one game's event tree. Its fields are exported and JSON-tagged. `Log.Snapshot()` produces it and `store.FromSnapshot` rebuilds a Log, refusing a tree that does not validate.

```go
type Snapshot struct {
    Header      Header
    Events      []state.Event   // in id order, ids 1..n
    Actions     []Action        // in insertion order
    Branches    map[string]int  // branch → head event id
    Current     string
    Annotations []Annotation
    Reads       []Read
}
func (l *Log) Snapshot() Snapshot
func FromSnapshot(s Snapshot) (*Log, error)
```

**`store.Finding`** and **`store.Annotation.Finding`**: an optional structured finding on a note. `Annotation.Text` stays the text shown everywhere; when a finding is present, the text is derived from it.

```go
type Finding struct {
    Category  string // one of the nine review categories
    Verdict   string // one of the six verdicts
    Decision  string // good | poor
    Outcome   string // good | bad
    Better    string
    Principle string
}
type Annotation struct { Event int; Author, Text string; Time time.Time; Finding *Finding }
```

**`game.SavedGame`**: the versioned saved-game file, one per game. Its JSON marker key carries the version, as the game record's does.

```go
type SavedGame struct {
    Version   int        `json:"tcgreplay_saved_game"` // 1
    ID        string     // stable across re-saves of the same game
    Saved     time.Time
    Source    string     // import | play
    Mode      string     // review | play
    Players   map[state.Seat]string // opponent already replaced by "Opponent"
    Owner     state.Seat // the player's seat
    Labels    map[state.Seat]string // deck labels for listing and matchups
    Result    string     // "" while unfinished, else the winning seat
    LikeMain  []string   // branches whose draws repeat main's
    Record    *Record    // sealed, names replaced; nil for new_game games
    Log       store.Snapshot
}
func (g *Game) Saved(labels map[state.Seat]string) (SavedGame, error) // snapshot under the lock, names removed
func (m *Manager) Open(sg SavedGame) (*Game, error)                    // rebuild and make current
```

**`savedgames.Store`**: the private object store, satisfied by `*spaces.Client` and by the desktop folder store.

```go
type Store interface {
    Put(ctx, key string, body []byte, o spaces.PutOptions) error
    Get(ctx, key string) ([]byte, error)
    List(ctx, prefix, token string) (spaces.ListPage, error) // ListPage gains Modified []time.Time
    Delete(ctx, keys []string) error
}
```

**`savedgames.Service`** and **`savedgames.Player`**: the service holds the store, clock, retention and logger. `For(player)` binds it to one player. The MCP hook hands the tools a `Player`.

```go
type Player interface {
    Save(ctx, sg game.SavedGame) (Entry, error)        // create or update by sg.ID
    List(ctx) ([]Entry, error)                          // newest first
    Get(ctx, id string) (game.SavedGame, error)         // counts as use; ErrNotFound
    Delete(ctx, id string) error
    DeleteAll(ctx) (int, error)
    History(ctx, f Filter) ([]FindingRef, error)
    Summary(ctx) (string, error)                        // "" with no findings; ≤ 2,000 chars
}
type Entry struct { ID string; Saved time.Time; Labels map[state.Seat]string; Owner state.Seat; Result string; Findings int }
type FindingRef struct { Game string; Event, Turn int; Seat state.Seat; Matchup string; store.Finding }
type Filter struct { Category, Verdict, Matchup string; Limit int }
```

Keys: `saved-games/<player>/<id>.json` for games and `saved-games/<player>/index.json` for the index (the entries and their findings). A key is built only from a validated player key and a validated game id.

**MCP hook**: one optional field on `mcpserver.Server`. When it is nil, no saved-game tools, no automatic save and no summary.

```go
SavedGames func(ctx context.Context, extra *mcp.RequestExtra) (savedgames.Player, error)
```

**Tool inputs** (new and changed):
- `annotate`: `event_id`, `text`, plus optional `category`, `verdict`, `decision`, `outcome`, `better`, `principle`. With `category` present the note is a finding, and `text` becomes "what happened".
- `save_game`: `my_deck`, `opp_deck` (optional labels).
- `saved_games`: no input. Returns the count, how to delete, and the entries.
- `open_saved_game`: `id`.
- `delete_saved_game`: `id`, or `all: true`.
- `get_history`: `category`, `verdict`, `matchup`, `limit` (all optional).

**`telemetry.Event.Game`**: a new string field, the saved game's ID. The new event names are `game_saved`, `game_opened`, `game_deleted` and `history_read`.

**Unchanged**: the portable `game.Record` format and its check, `get_account`'s `{id}` output, and the static MCP prompts.

## Implementation Detail

- **The playmat stops being memory-only, in one place.** The game and store packages still write nothing to disk; they only learn to export and rebuild a game, and the existing "nothing written" guard on the game manager stays as it is. All persistence lives in the new saved-games package, reached only through the MCP hook. A reader looking for "what is stored, where" finds one package, one key layout and one hook.
- **One constructor, one way in.** Opening a saved game goes through the same game-loading and make-current path as importing and starting a game. Nothing new about presence, the board hub or turn waits needs learning, and listeners subscribe exactly once per game, as the listener gotcha requires.
- **Follows the import-reports shape.** The saved-games service copies the import-reports service: a store interface the Spaces client already satisfies, keys validated by regular expression (which also stops path traversal), paged listing, batch delete, and a `Sweep`/`Run` retention loop started from hosted start-up. The new desktop folder store implements the same interface, so the service never knows which store it has. Tests use the existing Spaces fake and a temp directory.
- **Follows the hosted-hook shape.** The new server hook has the same shape as the existing account and report hooks: optional, taking the request's token, nil meaning the feature is absent. The difference is that the desktop sets it too. Telemetry happens in the hosted implementation of the hook, as the import report does, so the server package stays free of accounts and emails.
- **Findings become data, text stays compatible.** A finding is structured on the note itself. Every renderer still reads the note's text, which is derived from the fields in the existing `Finding (…)` form, so the board, playback, `get_log` and the replay drill need no change. Free-text findings written by older assistants still display and are simply not counted in the history.
- **Removing names is explicit and tested field by field.** One scrubbing step in the game package names every field that can hold the opponent's name and has a test per field. This avoids a blind text replace whose risk (a card sharing a player's name) would break exact restore.
- **The per-player index is a cache, never the truth.** Game files are authoritative. The index holds listing metadata and findings, is rewritten on every save and delete under a per-player lock, and is rebuilt from the game files when missing or unreadable. A crash between writing a game and its index costs at most a stale list until the next save or rebuild.
- **The guide tool becomes per-player only when it has to.** With no hook, or a player with no findings, the guide text is exactly the static guide, so the existing equality tests between the guide tool, the prompts and hosted vs desktop keep holding for the empty case. With findings, a short "This player's history" section is appended.
- **Tool surface grows deliberately.** Five tools are added with the full metadata the metadata test requires ("Use this when", "Do not use", input descriptions, labels). `open_saved_game` and `delete_saved_game` join the destructive set. The desktop tool-name list and the hosted tool-list size ceiling are updated with fresh measurements.

## Dependencies

- **Design documents this plan was built on:** none. The spec carries no design references.
- **The coaching guide changes made on 2026-11-28** (key-moments review, prize map, walk back, opening review; uncommitted in the working tree when this plan was written). The guide tasks here edit those new texts, so they must stay in the tree or land first.
- **Game store package**: provides the event tree. Gains the snapshot and a validating rebuild.
- **Game package (manager, loading, record, views)**: provides the single game constructor, make-current, the portable record and the hidden-information views. Gains the saved-game file, name removal and open. The record format is unchanged.
- **State package**: event payloads and folding. Unchanged, and relied on because random results and hidden-card marks are recorded in events.
- **Importer**: its name detection is reused to find the opponent's name in a record's log. Unchanged.
- **Import reports package**: the pattern copied for the saved-games service. Unchanged; it shares nothing at runtime.
- **Spaces client and its test fake**: the hosted store. Listings gain last-modified times, and the fake must report them.
- **DigitalOcean Spaces bucket** (external service, already in use): holds saved games as private objects under a new prefix. No new bucket or credentials.
- **Player ID key (`TCGREPLAY_PLAYER_ID_KEY`)**: saved games are keyed by the pseudonymous player ID derived from it. Rotating the key would orphan every player's saved games, so the runbook must say so.
- **usergames registry and hosted start-up**: account resolution, the recorder and wiring. Gain the saved-games hook, its events and the sweep loop.
- **Desktop start-up (daemon and in-process)**: builds the server and passes the data directory to the daemon. Gains the local saved-games store under the data directory.
- **MCP Go SDK** (`github.com/modelcontextprotocol/go-sdk`, already used): tool registration and request extras. No version change.
- **Telemetry recorder and observability sink**: gain the `game` field and four events.
- **Website (Astro) and its Playwright suites**: the privacy page, docs pages, What's new and the privacy retention test.
- **Prior spec `20261017112555-30c99ab1-memory-store-record`**: made the playmat memory-only. This plan deliberately reverses "no lasting game storage" for saved games, by the user's decision. The portable record it introduced stays unchanged.
- No new third-party libraries.

## Testing Approach

**Kinds of tests.** Go unit tests for the store snapshot, the saved-game file, name removal, structured findings and the saved-games service. Integration tests through the MCP server over both transports (in-memory and HTTP), as the existing server tests do. Hosted end-to-end tests in the command package, signing in two accounts against the Spaces fake. Site Playwright tests for the privacy page and docs. No board browser tests: the board's rendering of notes is unchanged, and notes have no browser path (board-browser-test-blind-spots gotcha).

**Most coverage: restore fidelity and privacy.** These carry the spec's hardest promises.
- **Round trip on the corpus.** Every corpus battle log, with and without an assumed opponent list, is imported, played on with two branches (one repeating main's draws), annotated with findings, saved, and opened in a fresh manager. The existing `sameGame` comparison then holds for every branch: the same event paths, head and state at several points. The coach view still hides, and the reveal view still marks as assumed, every card the log never showed.
- **Importer independence.** A saved file opens to the same game when the importer is replaced by one that would build it differently, or is never called at all.
- **Played games.** A `new_game` game with branches round-trips the same way.
- **Name removal.** One test per field that can carry the opponent's name, plus a whole-file check that the saved bytes contain the name nowhere, while the owner's name and every card name survive. A player named like a card does not break the restore.
- **Validation.** A damaged or hand-edited snapshot (ids out of order, a missing parent, a branch head or note pointing nowhere) is refused, never half-loaded.

**Service and tools.**
- Save creates, re-save updates the same entry, and list is newest first with the count and delete hint.
- Open counts as use. Delete of one or all removes the game from the list, the history and the summary.
- The history filters by category, verdict and matchup.
- The summary is empty with no findings and at most 2,000 characters with 500.
- The index is rebuilt after it is deleted or corrupted.
- Keys refuse malformed ids, including path traversal.
- The desktop folder store passes the same service tests as the Spaces fake.
- `annotate` refuses an unknown category or verdict and names the allowed values. With valid fields it derives the `Finding (…)` text and saves the game automatically.
- With no hook, none of the five tools appears and the guide text is unchanged.

**Hosted end to end.**
- Two signed-in players cannot list, open, read the history of or delete each other's games by any id.
- Objects are private and keyed by player ID, never by email.
- The usage records carry the action, player ID and game ID only, with no log, card, note or finding text.
- The sweep deletes games unmodified for over 12 months and keeps recent ones.
- The admin page shows no saved-game content.
- The no-email logger guard covers the new package.

**Existing guards that change deliberately.** The desktop tool-name list. The destructive-tool set. The hosted tool-list size ceiling, re-measured. `TestGuidesNameRealTools` gets the hook set so the new tool names count as real. The privacy page's "memory only" assertions and retention kinds list (adding the saved-games retention, matched in the runbook's retention table). The guide anchors for the replay drill's session-only wording. The game manager's "nothing written" guard stays unchanged, because the game package itself still writes nothing.

**Success metrics.**
- *Restore fidelity (100% of corpus games restore identically, apart from the opponent's name)* — **behavioural test**: the corpus round-trip test above.
- *Saving on request (one in five hosted players who import or play without a review save on request, within four weeks)* — **Manual — captured in the implementation test plan** (read from production `game_saved` events on games with no findings).
- *Return use (a quarter of players with saved games open one or read their history in a later session, within eight weeks)* — **Manual — captured in the implementation test plan** (production `game_opened` and `history_read` events).
- *Summary used (70% of sampled review sessions refer to an applicable recurring category)* — **Manual — captured in the implementation test plan** (the developer samples real sessions).
- *No leaks (zero incidents of cross-player access or an opponent name in a saved game)* — **behavioural test** for the guarantees (the cross-player and name-removal tests above), plus **Manual — captured in the implementation test plan** for the production incident count.

**Manual reviews.**
- **Manual — captured in the implementation test plan**: a hosted smoke test on the deployed playmat with a real assistant. Review a game, see it saved automatically, start a new chat, list and open it with its branches and findings, delete it.
- **Manual — captured in the implementation test plan**: the maintainer reads the new privacy page section and the What's new entry before release.
- **Manual — captured in the implementation test plan**: refresh the tools in ChatGPT and Claude after deploy and confirm the new tools and the changed `annotate` appear (the chatgpt-tool-discovery gotcha).

**Deliberate gaps.** No load testing of the Spaces store: the expected volume is a handful of games per player. No migration: nothing is stored today.

## Milestones & Tasks

### Milestone 1: Findings are recorded as structured coaching data

**What changes**: When the assistant records a finding during a review, it gives the category, verdict, decision, outcome, better line and principle as separate fields. The playmat checks them against the review guide's lists and refuses anything else with the allowed values. Players see the same "Finding (…)" note on the timeline and in playback as before, and the board now refreshes as soon as a note is added. Nothing is saved yet. This milestone makes every new finding countable, which the saved history needs.

**Validation point**: `annotate` with valid finding fields shows the derived note on the board straight away. An invalid category or verdict is refused with the allowed values. The guide, server and game test suites pass.

#### - [x] Task: Structured findings on notes
**Id:** d9f4ee01-1610-4a72-8fcd-7939630d91fe
**Repo:** tcgreplay
**Depends on:** none
**Execution:** agent

A note on a move can carry a structured finding: category, verdict, decision, outcome, better line and principle. The game checks the category and verdict against the review guide's lists and writes the note's text from the fields in the existing "Finding (…)" form, so every place that shows notes keeps working unchanged. Adding any note now refreshes the board straight away.

*Technical detail:* [context.md#task-structured-findings-on-notes](./context.md#task-structured-findings-on-notes)

**Acceptance criteria**:
- [x] A note recorded with valid finding fields shows on the timeline, in playback captions and in the log as a "Finding (…)" line built from those fields.
- [x] A finding with an unknown category or verdict is refused with a message listing the allowed values, and no note is added.
- [x] Adding a note updates an open board without waiting for the next move.
- [x] Plain notes without a finding behave exactly as before.

#### - [x] Task: Finding fields on annotate
**Id:** 1e9d46d9-1ac0-43b0-805f-d7fa8e34a503
**Repo:** tcgreplay
**Depends on:**
- d9f4ee01-1610-4a72-8fcd-7939630d91fe — Structured findings on notes
**Execution:** agent

The assistant's note tool accepts the finding fields, with descriptions that name the allowed categories and verdicts. The review guide tells the assistant to record findings with those fields instead of typing the format by hand. A What's new entry tells players to refresh their tools.

*Technical detail:* [context.md#task-finding-fields-on-annotate](./context.md#task-finding-fields-on-annotate)

**Acceptance criteria**:
- [x] The assistant can record a finding through the note tool with each part as its own field, and gets a clear refusal for values outside the lists.
- [x] The review guide asks for findings through those fields and still shows the format the board displays.
- [x] The What's new page has an entry for the change that asks players to refresh their tools.
- [x] The tool metadata and guide tests pass.

### Milestone 2: Players can save, list, reopen and delete their games

**What changes**: A reviewed game is saved automatically the moment a finding is recorded, and any game, imported or played, can be saved on request. Players ask their assistant for their saved games and see the count, how to delete, and each game's decks, result and number of findings. They can reopen any game in a later chat, with every practice line, note and hidden card exactly as it was, or delete one game or all of them. On the hosted playmat, games are kept privately per player for 12 months after last use. On the desktop they stay on the player's own computer. The privacy page, runbook and What's new say so.

**Validation point**: the corpus round-trip test restores every game identically. Two hosted players cannot reach each other's games. A saved file never contains the opponent's name. Usage records carry no content. The privacy page tests pass with the new retention.

#### - [x] Task: Event log snapshot
**Id:** 00decfb4-034d-485d-b84c-fc8da94dae7c
**Repo:** tcgreplay
**Depends on:**
- d9f4ee01-1610-4a72-8fcd-7939630d91fe — Structured findings on notes
**Execution:** agent

A game's whole event tree can be turned into a plain snapshot and rebuilt from one: every event, action, branch, the current branch, notes with their findings, and the read audit. Rebuilding checks the tree is sound and refuses a damaged one instead of loading part of it.

*Technical detail:* [context.md#task-event-log-snapshot](./context.md#task-event-log-snapshot)

**Acceptance criteria**:
- [x] A snapshot of a log with several branches and notes rebuilds into a log with the same events, branches, current branch, actions and notes.
- [x] A snapshot with events out of order, a missing parent, or a branch or note pointing at a missing event is refused with a message saying what is wrong.

#### - [x] Task: Saved-game file and open
**Id:** e60cb559-5bb6-43b3-bcbc-2d26c69a6c58
**Repo:** tcgreplay
**Depends on:**
- 00decfb4-034d-485d-b84c-fc8da94dae7c — Event log snapshot
**Execution:** agent

The game produces one self-contained saved-game file: the event snapshot, the import record when there is one, the branches that repeat the real game's draws, the mode, and what a listing needs (deck labels, result, number of findings). It removes the opponent's name from every field that carries it. The manager can open such a file as the current game, exactly as an import makes a game current.

*Technical detail:* [context.md#task-saved-game-file-and-open](./context.md#task-saved-game-file-and-open)

**Acceptance criteria**:
- [x] Every corpus game, with and without an assumed opponent list and with practice lines and findings, opens from its saved file to the same moves and boards on every line.
- [x] A game started on the playmat opens from its saved file the same way.
- [x] After opening, the player's view still hides the opponent's unrevealed cards, and the full view still marks them as assumed.
- [x] A saved file contains the opponent's name nowhere, while the player's own name and every card name are intact.
- [x] A saved game opens even when the battle-log importer would now build that log differently.

#### - [x] Task: Listing modification times
**Id:** 14808f56-39c5-4486-b566-d14cded70fa7
**Repo:** tcgreplay
**Depends on:** none
**Execution:** agent

Listing objects in the shared store also reports when each object was last written, and the test fake reports the same. The saved games' retention sweep needs this.

*Technical detail:* [context.md#task-listing-modification-times](./context.md#task-listing-modification-times)

**Acceptance criteria**:
- [x] A listing returns each object's last-modified time alongside its key.
- [x] Existing users of listings behave as before.

#### - [x] Task: Saved games service
**Id:** dcf50995-f4ff-4d0f-a46c-b5f72b5eb981
**Repo:** tcgreplay
**Depends on:**
- e60cb559-5bb6-43b3-bcbc-2d26c69a6c58 — Saved-game file and open
- 14808f56-39c5-4486-b566-d14cded70fa7 — Listing modification times
**Execution:** agent

A new service keeps each player's saved games in a private object store: save (create or update), list newest first, read, delete one or all, and a retention sweep. It works over the shared store and over a folder on the player's computer through the same interface. A small per-player index keeps listing cheap and can always be rebuilt from the game files.

*Technical detail:* [context.md#task-saved-games-service](./context.md#task-saved-games-service)

**Acceptance criteria**:
- [x] Saving the same game twice leaves one entry that holds the later content.
- [x] The list shows each game's save time, decks, result and number of findings, newest first.
- [x] Reading a game counts as use. Deleting one or all removes them from the store and the list.
- [x] The sweep deletes games unused for more than 12 months and keeps the rest.
- [x] A malformed or path-like game id is never turned into a storage key.
- [x] The folder store and the shared store pass the same tests, and objects in the shared store are private.

#### - [x] Task: Saved-game tools
**Id:** 8b9f4f79-eec5-48b4-ba26-fb567fad9e0d
**Repo:** tcgreplay
**Depends on:**
- dcf50995-f4ff-4d0f-a46c-b5f72b5eb981 — Saved games service
- 1e9d46d9-1ac0-43b0-805f-d7fa8e34a503 — Finding fields on annotate
**Execution:** agent

The playmat offers the assistant tools to save the current game, list saved games (opening with the count and how to delete), open one, and delete one or all. Recording a finding saves the game automatically. The tools appear only when the server has a saved-games hook, so a playmat without storage is unchanged.

*Technical detail:* [context.md#task-saved-game-tools](./context.md#task-saved-game-tools)

**Acceptance criteria**:
- [x] Recording the first finding on a game makes it appear in the saved list without being asked, and later findings are in the saved copy too.
- [x] Saving on request works for imported and played games, with or without findings.
- [x] The list opens with the number of saved games and how to delete them.
- [x] Opening a saved game replaces the current game, and the board link shows it.
- [x] Opening or deleting an unknown game says it does not exist.
- [x] Without the hook, none of these tools is offered.

#### - [x] Task: Hosted saved games
**Id:** 09ef78c4-b6d1-4e26-a1af-5cf68a100e23
**Repo:** tcgreplay
**Depends on:**
- 8b9f4f79-eec5-48b4-ba26-fb567fad9e0d — Saved-game tools
**Execution:** agent

On the hosted playmat, each signed-in player's saved games live privately in the shared store under their pseudonymous player ID. Saves, opens, deletes and history reads are recorded in the usage records by player and game ID only. The retention sweep runs in the background. The idle-expiry notice points players to their saved games.

*Technical detail:* [context.md#task-hosted-saved-games](./context.md#task-hosted-saved-games)

**Acceptance criteria**:
- [x] Two signed-in players cannot list, open, read the history of or delete each other's saved games by any game id.
- [x] Saved games are private objects keyed by player ID, never by email.
- [x] Each save, open and delete adds one usage record naming only the action, player ID and game ID.
- [x] The admin page shows no saved-game content.
- [x] A playmat started without a shared store offers no saved-game tools and says so in its start-up log.

#### - [x] Task: Desktop saved games
**Id:** 1ece0922-b29c-4307-8861-b4c2f3698283
**Repo:** tcgreplay
**Depends on:**
- 8b9f4f79-eec5-48b4-ba26-fb567fad9e0d — Saved-game tools
**Execution:** agent

The desktop app saves games to a folder in its data directory on the player's computer, for its single local player, with no usage records and no expiry. It works both through the background daemon and when run in-process.

*Technical detail:* [context.md#task-desktop-saved-games](./context.md#task-desktop-saved-games)

**Acceptance criteria**:
- [x] On the desktop, saving, listing, opening and deleting work, and the files are in the app's data directory.
- [x] The desktop sends nothing to the hosted service or the shared store.
- [x] Old saved games are never deleted automatically on the desktop.

#### - [x] Task: Privacy page runbook and docs for saved games
**Id:** b6a72352-f34a-42ff-a918-b043351ccc9f
**Repo:** tcgreplay
**Depends on:**
- 09ef78c4-b6d1-4e26-a1af-5cf68a100e23 — Hosted saved games
- 1ece0922-b29c-4307-8861-b4c2f3698283 — Desktop saved games
**Execution:** agent

The privacy page says what saved games keep, that a review saves automatically, where they are stored, that only the player can read them, the 12-month retention and how to delete them, and it no longer says games are never stored. The runbook documents the new events, the retention and the player-ID key warning. The guides and docs that tell players to keep their record stop saying games last only for the session, and the What's new entry covers saved games.

*Technical detail:* [context.md#task-privacy-page-runbook-and-docs-for-saved-games](./context.md#task-privacy-page-runbook-and-docs-for-saved-games)

**Acceptance criteria**:
- [x] The privacy page has a saved-games section with the 12-month retention, matched by the runbook's retention table, and its other sections no longer promise that nothing is stored.
- [x] The runbook lists the four new events and the game field, and warns that rotating the player-ID key orphans saved games.
- [x] The import guide and the import and rewind docs say games can be saved and reopened.
- [x] The What's new entry describes saving, listing, reopening and deleting games.
- [x] The site's browser tests pass.

### Milestone 3: Coaching remembers the player's recurring mistakes

**What changes**: When a review or a drill starts, the assistant gets a short summary of the player's history: the mistake categories they make most often, with counts and the matchups they come up in, and their most recent principles. It can also read every finding across saved games, filtered by category, verdict or matchup. The replay drill builds puzzles from past games, not just the one open now, and opens them on the board. Guides and docs stop saying findings last only for the session.

**Validation point**: a player with findings sees a summary of at most 2,000 characters on the review, replay-drill and before-you-move guides; a player with none gets the unchanged guide. The history filters work. The full Go and site suites pass.

#### - [x] Task: History and summary
**Id:** f253713b-2815-44df-b1ac-013f4ffc2318
**Repo:** tcgreplay
**Depends on:**
- dcf50995-f4ff-4d0f-a46c-b5f72b5eb981 — Saved games service
**Execution:** agent

The saved games service answers two questions from its index: every structured finding across the player's games, filtered by category, verdict or matchup, each naming its game and move; and a short summary of the categories the player gets wrong most often, with counts and matchups, plus their five most recent principles. The summary is empty for a player with no findings and never longer than 2,000 characters.

*Technical detail:* [context.md#task-history-and-summary](./context.md#task-history-and-summary)

**Acceptance criteria**:
- [x] Filtering the history by one category, verdict or matchup returns only matching findings, each naming its game and move.
- [x] A player with no findings gets an empty summary, and one with 500 findings gets a summary of at most 2,000 characters.
- [x] Deleted games no longer contribute to the history or the summary.

#### - [x] Task: History tool and guide summary
**Id:** 3a4408f3-4f60-43a5-ba88-b080dba24c91
**Repo:** tcgreplay
**Depends on:**
- f253713b-2815-44df-b1ac-013f4ffc2318 — History and summary
- 8b9f4f79-eec5-48b4-ba26-fb567fad9e0d — Saved-game tools
**Execution:** agent

The assistant gets a history tool for findings across saved games. When it reads the review, replay-drill or before-you-move guide, the guide ends with the player's summary. Static prompts and players with no findings get the guide unchanged.

*Technical detail:* [context.md#task-history-tool-and-guide-summary](./context.md#task-history-tool-and-guide-summary)

**Acceptance criteria**:
- [x] Reading the review, replay-drill or before-you-move guide as a player with findings returns the guide followed by their summary.
- [x] A player with no findings, a playmat without saved games, and the static prompts all get exactly the guide text.
- [x] The history tool returns filtered findings, and a history read adds one usage record without content on the hosted playmat.

#### - [x] Task: Guides and docs for coaching history
**Id:** 4935eebc-0bfc-4a74-8d2d-baf2c95de508
**Repo:** tcgreplay
**Depends on:**
- 3a4408f3-4f60-43a5-ba88-b080dba24c91 — History tool and guide summary
- b6a72352-f34a-42ff-a918-b043351ccc9f — Privacy page runbook and docs for saved games
**Execution:** agent

The replay drill picks positions from the player's history across saved games and opens them on the board, instead of saying findings last only for the session. The review and before-you-move guides say how to use the summary. The replay-drill docs page and the What's new entry describe coaching that remembers.

*Technical detail:* [context.md#task-guides-and-docs-for-coaching-history](./context.md#task-guides-and-docs-for-coaching-history)

**Acceptance criteria**:
- [x] The replay drill guide uses the history and opens saved games, and no guide says findings last only for the session.
- [x] The review and before-you-move guides tell the assistant how to use the player's summary.
- [x] The replay-drill docs page and the What's new entry describe the history.
- [x] The guide tests and the site's browser tests pass.

## Open Questions

- **Does the real Spaces listing return `LastModified` for every key in the format the fake reports?** This depends on DigitalOcean's ListObjectsV2 response, which the test fake only imitates. When implementing, check one real listing (staging bucket, or the response captured in an existing client test). If the field is missing or differently formatted, STOP and ask the user before choosing a different retention signal.

## Out of Scope

- Spaced-repetition drill scheduling, re-test intervals and a "drills due" list. A later spec builds on these saved games (spec non-goal).
- A web page or board panel for browsing saved games or findings. Players reach them through the assistant (spec non-goal).
- Sharing saved games with other players, and any admin access to their content (spec non-goal and constraint).
- Win-rate, matchup or ladder tracking (spec non-goal).
- Downloading or exporting the saved-game file outside the assistant. The portable game record remains the way to share a game (spec non-goal).
- Adding the saved count to `get_account`. The user moved it to the saved-games list to keep ChatGPT's profile-tool contract.
- Automatic archetype detection in the server. Deck labels come from the assistant or a simple most-used-attacker default.
- Counting free-text findings written before structured fields existed. They still display but are not in the history.
- The coaching guide rework (key moments, prize map, walk back, opening review). It was done separately on 2026-11-28 and is a dependency, not part of this plan.

## Changelog

### 2026-11-28 — Task: Structured findings on notes

**What was done**: Notes can carry a structured finding (category, verdict, decision, outcome, what happened, better line, principle). `Game.Annotate` validates it against the review guide's lists, refusing unknown values with the allowed ones, and derives the note text in the `Finding (<category>, verdict: …, decision: …, outcome: …): …` form, so the timeline, playback and `get_log` are unchanged. Every added note now refreshes open boards through a new `ChangeNote` update.

**Deviations**: `store.Finding` also carries `What` (the note's "what happened"), so the history can show it later. Besides the listed files, `internal/game/game.go` (the `ChangeNote` constant), `internal/game/presence.go` (a note neither releases a hold nor wakes turn waits), `internal/game/memory_test.go` and `internal/mcpserver/server.go` (callers pass a nil finding) changed. Values are matched case-insensitively and stored in canonical spelling; the better line is optional, the principle and what happened are required.

**Files changed**:
- `internal/store/store.go`
- `internal/game/findings.go`
- `internal/game/findings_test.go`
- `internal/game/reads.go`
- `internal/game/game.go`
- `internal/game/presence.go`
- `internal/game/memory_test.go`
- `internal/mcpserver/server.go`

**Discoveries**: Presence clears any hold on every `Update` with a non-empty `Change`, so a new change kind that does not move the board must be excluded in `presence.gameUpdate`. Playback captions show note text without the author, unlike the log and timeline. A fresh worktree has no built site, so `cmd/tcgreplay` tests fail until `make site` runs in it.

### 2026-11-28 — Task: Finding fields on annotate

**What was done**: The `annotate` tool takes optional `category`, `verdict`, `decision`, `outcome`, `better` and `principle` fields whose descriptions name the allowed values; any of them makes the note a finding, validated and formatted by the game. The review guide's "Record the findings" tells the assistant to use the fields and still shows the displayed `Finding (…)` format. The unreleased 2026-11-28 What's new entry gained a line asking players to refresh.

**Deviations**: New tests went in a new `internal/mcpserver/findings_test.go` rather than `server_test.go`; `metadata_test.go` needed no change (the hosted tool list is still under its ceiling). The What's new line extends the unreleased 2026-11-28 entry instead of a new one, and the docs-whats-new screenshots were re-recorded.

**Files changed**:
- `internal/mcpserver/server.go`
- `internal/mcpserver/findings_test.go`
- `internal/guides/review-game.md`
- `site/src/data/whats-new.yaml`
- `site/e2e/__screenshots__/laptop/docs-whats-new.png`
- `site/e2e/__screenshots__/phone/docs-whats-new.png`

**Discoveries**: A finding field set without `category` is refused (missing category) rather than saved as a plain note, so a half-filled finding never slips into the history uncounted.

### 2026-11-28 — Task: Event log snapshot

**What was done**: `store.Snapshot` (JSON-tagged: header, events, actions in order, branches, current branch, notes with findings, reads) and `Log.Snapshot()` deep-copy a log; `store.FromSnapshot` rebuilds it, refusing an unsupported schema, ids out of sequence, a parent that is not an earlier event, an unnamed or duplicate action, no branches, a branch head or note on a missing event, or a missing current branch. The package comment now says a log can be saved elsewhere through its snapshot.

**Deviations**: Event action references are not validated (not every event's action is recorded with `PutAction`, so checking them would refuse sound logs).

**Files changed**:
- `internal/store/store.go`
- `internal/store/store_test.go`

**Discoveries**: None.

### 2026-11-28 — Task: Saved-game file and open

**What was done**: `game.SavedGame` (marker `tcgreplay_saved_game`, version 1) holds a game's whole event snapshot, its sealed import record, draws-like-main branches, mode, owner, players, deck labels, result and findings count; `Game.Saved` builds it under the lock with a stable `sg-<yyyymmdd>-<8 hex>` id, `JSON` refuses files over 8 MiB and `ParseSaved` refuses unknown versions. For imported games the opponent's name becomes "Opponent": exactly in the setup names and opponent profiles (setup and assume events), as whole words in action labels, notes, findings, effect texts, branch names, deck labels and the record log (re-sealed), and in its lowercased id form in the game id. `Manager.Open` rebuilds the game through `store.FromSnapshot` and `Load`, restores mode, record, likeMain, saved id and labels, and makes it current with `setCurrent`. The whole-word replacer moved to a new `internal/names` package, which `importreports.Hide` now wraps.

**Deviations**: `Saved` takes the owner seat as well as labels (`Saved(owner, labels)`), because a new_game game does not know which seat is the player's; imports always use p1. `Result` is a seat (`state.Seat`), not a string. Default labels for imported games come from the battle-log attack lines in action labels, since imports record no attack actions. The test author found three bugs, fixed: the game id kept a capital "Opponent" for an all-lowercase name; a branch-name collision rename leaked the name; and the whole-word replacer (inherited from import reports, so `Hide` had it too) lost the left word boundary after a rejected match ("JoJo" became "JoOpponent").

**Files changed**:
- `internal/game/saved.go`
- `internal/game/saved_test.go`
- `internal/game/manager.go`
- `internal/game/game.go`
- `internal/game/memory_test.go`
- `internal/names/names.go`
- `internal/names/names_test.go`
- `internal/importreports/importreports.go`

**Discoveries**: An opponent named like a card (such as "Budew") has that card name replaced in labels and the record's battle log too: the saved game still opens exactly, but re-importing that record (for example `set_opponent_deck`) would not reproduce it. `Load` sets the mode from the header's source, so anything restoring a game must set the mode afterwards. Imported games record attacks only as battle-log lines (`Kind: "log"`), never as attack actions.

### 2026-11-28 — Task: Listing modification times

**What was done**: `spaces.ListPage` gains `Modified map[string]time.Time`, parsed from each listed object's S3 `LastModified` (RFC 3339, UTC); a key with no time or an unparsable one is absent. The `spacestest` fake stamps each object's write time, reports it in listings in S3's millisecond form, and gains `SetModified`, `Modified` and `OmitModified`.

**Deviations**: `Modified` is a map keyed by object key, matching the existing `ETags` field, rather than a slice aligned with `Keys`. The plan's open question (does real Spaces return `LastModified`?) could not be settled against a real bucket: DigitalOcean's reference example omits the field and defers to AWS ListObjectsV2, which always includes it. The retention sweep will treat an object listed without a time as never expiring; the check is carried to the manual test plan.

**Files changed**:
- `internal/spaces/client.go`
- `internal/spaces/spacestest/spacestest.go`
- `internal/spaces/client_test.go`

**Discoveries**: None.

### 2026-11-28 — Task: Saved games service

**What was done**: New package `internal/savedgames`: a `Service` (store, clock, keep, logger) keeps each player's games at `saved-games/<player>/<id>.json` with a per-player `index.json` of listing entries (save time, source, owner, deck labels, result, findings). `Player` (interface) / `Games` (implementation) save (create or replace), list newest first, get (re-written to count as use), delete one or all. The index is rebuilt from the game files when missing or unreadable, and index writes are serialised per player. `Sweep`/`Run` delete games whose listed modification time is older than 12 months (kept when the listing gives no time) and rebuild the affected indexes. `DirStore` implements the store on a folder (atomic writes, refusing keys that escape the root, mtimes as modification times). The package joined the hosted no-email logger guard.

**Deviations**: `Player` is an interface implemented by `*Games` (returned by `Service.For`), so the tools can take a fake and the hosted wrapper can record uses; `History`/`Summary` come with the history task. There is no `Sweep bool` flag: only the hosted start-up runs `Run`. The first goal check found the 12-month sweep test ran on the shared store only; a sweep test now runs on both stores.

**Files changed**:
- `internal/savedgames/savedgames.go`
- `internal/savedgames/dirstore.go`
- `internal/savedgames/savedgames_test.go`
- `cmd/tcgreplay/noemail_test.go`

**Discoveries**: Both stores stamp real write times, so retention tests must age objects relative to the real clock rather than drive the service with a fake one.

### 2026-11-28 — Task: Saved-game tools

**What was done**: `mcpserver.Server` gains a nil-gated `SavedGames` hook returning the calling player's `savedgames.Player`; when set, `save_game` (optional `my_deck`/`opp_deck` labels), `saved_games` (opens with the count and how to delete), `open_saved_game` (replaces the current game, returns the board link) and `delete_saved_game` (`id` or `all`) are offered. Recording a finding with `annotate` saves the game and says so; a failed save never fails the note. The bound call now carries the request's extra so tools can resolve the player. `saved_games` is read-only; `open_saved_game` is replacing and `delete_saved_game` deleting, both destructive.

**Deviations**: A new `deletingTools` set holds `delete_saved_game` instead of putting it in `replacingTools`. The hosted tool-list ceiling was raised from 41,000 to 46,500 bytes after measuring 50 tools at 42,276 bytes. One full-suite run hit a timing flake in `internal/webui` `TestOpponentStatusPushed`; it passed five isolated reruns and a package rerun.

**Files changed**:
- `internal/mcpserver/server.go`
- `internal/mcpserver/saved.go`
- `internal/mcpserver/saved_test.go`
- `internal/mcpserver/annotations.go`
- `internal/mcpserver/annotations_test.go`
- `internal/mcpserver/metadata_test.go`
- `internal/mcpserver/guides_test.go`

**Discoveries**: Tool handlers registered through `add` only see a context; the request's `RequestExtra` (needed for per-player hooks) now travels in the bound call (`boundCall.extra`).

### 2026-11-28 — Task: Hosted saved games

**What was done**: `usergames.Config.Saved` and `Registry.SavedGames` implement the hook for a signed-in account, keyed by the pseudonymous player ID, wrapping the player's games so each successful save, open and delete records `game_saved`, `game_opened` or `game_deleted` with only the player and game IDs (`"all"` for delete-all). Telemetry gains those events plus `history_read` and a `game` field (recorder lines and the observe sink attributes). Hosted start-up builds the service on the shared store when it exists, logs whether saved games are on, sets the MCP hook only then, and runs the retention sweep. The idle-expiry notice points to `open_saved_game` when saved games are kept.

**Deviations**: Delete-all is recorded once with game `"all"`. The `history_read` event is defined here but recorded by the history task. The history part of the two-player criterion can only be checked once the history tool exists (same per-player store, so the same isolation applies).

**Files changed**:
- `internal/usergames/saved.go`
- `internal/usergames/saved_test.go`
- `internal/usergames/usergames.go`
- `internal/usergames/mcp.go`
- `internal/telemetry/recorder.go`
- `internal/observe/sink.go`
- `cmd/tcgreplay/hosted.go`
- `cmd/tcgreplay/hosted_saved_test.go`

**Discoveries**: `startHostedAdmin(t, shared, token)` is the hosted test harness that comes with a Spaces fake (`h.srv`) and the admin page; `startHosted` has no shared store.

### 2026-11-28 — Task: Desktop saved games

**What was done**: `newServer` (used by both the daemon and the in-process desktop) sets the `SavedGames` hook to a `savedgames.Service` over a `DirStore` rooted at the data directory, for the single local player, so games are files under `<data dir>/saved-games/local/`. The desktop records nothing, sends nothing to the hosted service or the shared store, and never runs the sweep. `DirStore.List` now walks only the folder its prefix names.

**Deviations**: The `DirStore` root is the data directory itself (keys already start with `saved-games/`), not `<data dir>/saved-games`, so files land at `<data dir>/saved-games/local/` as planned. The desktop tool-name guard in the server package stays at 45 names; a new `cmd/tcgreplay` test pins the real desktop list (45 plus the four saved-game tools; `get_history` joins it with the history task).

**Files changed**:
- `cmd/tcgreplay/main.go`
- `cmd/tcgreplay/desktop_saved_test.go`
- `internal/savedgames/dirstore.go`

**Discoveries**: None.

### 2026-11-28 — Task: Privacy page runbook and docs for saved games

**What was done**: The privacy page gains a "Saved games" section (what is kept, saved by a finding or on request, the opponent's name replaced, private under the player ID, no admin view, `data-retention="saved"` 12 months after last use, deleting one or all, the desktop keeps them locally) and loses the "memory only / never written to disk" and "nothing is kept beyond your sign-ins" promises; the retention list, DigitalOcean entry, removal section, On this page card and date follow. The runbook gains the `game` field, the four events, a "Saved games" section, the player-ID key orphaning warning, a "12 months" retention row and an updated "stores nothing of its own" line. The import guide, import and rewind docs explain saving and reopening, and the unreleased What's new entry gains a saved-games line.

**Deviations**: The terms page's "Your games" section also said games are held in memory only; it was updated (and its date) so it does not contradict the privacy page. The What's new entry was retitled "Reviews that ask before they tell, and saved games". Screenshots re-recorded: docs-import, docs-whats-new, privacy and terms (laptop and phone), docs-rewind (phone). One full Go run hit a timing flake in `internal/webui` `TestPublicAddress`; it passed every rerun.

**Files changed**:
- `site/src/pages/privacy.astro`
- `site/e2e/privacy.spec.js`
- `site/src/pages/terms.astro`
- `docs/observability.md`
- `internal/guides/import-game.md`
- `site/src/content/docs/import.md`
- `site/src/content/docs/rewind.md`
- `site/src/data/whats-new.yaml`
- `site/e2e/__screenshots__/` (laptop and phone images above)

**Discoveries**: The terms page also makes storage promises (`site/src/pages/terms.astro`, "Your games"); changes to what the playmat stores must update it as well as the privacy page.

### 2026-11-28 — Task: History and summary

**What was done**: Each index entry now carries its game's structured findings as `FindingRef`s (game, event, turn, seat, matchup "<player's deck> vs <opponent's deck>", the finding); the index format is version 2 and an older one is rebuilt from the game files. `History(ctx, Filter)` returns findings newest first, filtered by category or verdict (exact, ignoring case) and matchup (substring), 50 by default. `Summary(ctx)` gives "" with no findings, else the count, the categories with things to work on (poor decisions or Mistake/Worth examining, not dealt or none) with counts and their top two matchups, and the five most recent distinct principles, cut on a line boundary to 2,000 characters. `Player` gained `History` and `Summary`.

**Deviations**: The code is in `internal/savedgames/history.go` and `savedgames.go` rather than a separate `index.go`. Principles of `dealt` findings are left out of the summary. The MCP tests' fake player gained stub `History`/`Summary` methods to keep compiling.

**Files changed**:
- `internal/savedgames/history.go`
- `internal/savedgames/history_test.go`
- `internal/savedgames/savedgames.go`
- `internal/mcpserver/saved_test.go`

**Discoveries**: None.

### 2026-11-28 — Task: History tool and guide summary

**What was done**: A read-only `get_history` tool (category, verdict, matchup, limit) returns findings across saved games with each one's game id, event, turn, seat and matchup. The `guide` tool now reads the request: for review-game, replay-drill and before-you-move, when the playmat has saved games and the player has findings, the guide ends with "## This player's history" and their summary; any failure, no findings or no hook gives the guide unchanged, and the static prompts never carry player data. The hosted wrapper records `history_read` (player only) on each history read; the summary a guide reads is not recorded. The hosted tool-list ceiling is 48,000 bytes after measuring 51 tools at 43,668.

**Deviations**: Tests are in a new `internal/mcpserver/history_test.go` (with the fake player now answering `History`/`Summary`) rather than `guides_test.go`, plus `TestHostedHistoryRead` in `cmd/tcgreplay/hosted_saved_test.go` and `get_history` in the desktop tool list test.

**Files changed**:
- `internal/mcpserver/saved.go`
- `internal/mcpserver/guides.go`
- `internal/mcpserver/annotations.go`
- `internal/mcpserver/history_test.go`
- `internal/mcpserver/saved_test.go`
- `internal/mcpserver/metadata_test.go`
- `internal/usergames/saved.go`
- `cmd/tcgreplay/hosted_saved_test.go`
- `cmd/tcgreplay/desktop_saved_test.go`

**Discoveries**: None.

### 2026-11-28 — Task: Guides and docs for coaching history

**What was done**: The replay-drill guide finds puzzles first from the player's history (`get_history`, then `open_saved_game` and a rewind to the finding's event, offering `save_game` for unsaved work), then from the open game, and no longer says findings last only for the session; a "different but sound" answer is recorded as a new finding. The review guide prefers, among moments of similar weight, one in a recurring category and names the link; its closing principles can draw on the history. Before-you-move prefers positions in the player's most frequent category and relates the question missed most to the summary. The replay-drill and review docs pages and the What's new entry describe drills from past games and the remembered summary. A guide test now bans "last only for the session".

**Deviations**: None.

**Files changed**:
- `internal/guides/replay-drill.md`
- `internal/guides/review-game.md`
- `internal/guides/before-you-move.md`
- `internal/guides/guides_test.go`
- `site/src/content/docs/workflows/replay-drill.md`
- `site/src/content/docs/workflows/review-game.md`
- `site/src/data/whats-new.yaml`
- `site/e2e/__screenshots__/` (docs-workflows-replay-drill, docs-workflows-review-game, docs-whats-new; laptop and phone)

**Discoveries**: None.
