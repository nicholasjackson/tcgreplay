---
created_date: "2026-11-28"
document_status: final
closed_date: "2026-11-28"
---

# Context: 20261128111900-f6bcdee8-saved-games-and-findings

## Current State Analysis

- Games are memory-only by an earlier deliberate decision (spec 20261017112555-30c99ab1-memory-store-record): `internal/store/store.go:1-5` "Nothing is persisted"; the Log has no serialization (`store.go:59-71`); the file-backed log and Manager.List/Resume/Load were removed in commit b92d4bc. `internal/game/memory_test.go:76-150` guards that the game package writes nothing.
- The only lasting copy of a game is the portable record (`internal/game/record.go:16-50`): battle log, decklists, owner name and seed; it excludes branches, notes and findings, and new_game games have none.
- Findings are free text in notes by guide convention (`internal/guides/review-game.md` § 4); `store.Annotation{Event, Author, Text, Time}` (`store.go:41-46`); `Game.Annotate` does not notify listeners (`internal/game/reads.go:836-840`).
- Every game is built by `game.Load` (`internal/game/game.go:110-122`); replay needs no RNG state (shuffle orders, coin results and assumptions are in event payloads, `internal/state/events.go:121-125`, `internal/game/infer.go:94-143`); outside the log a game holds `record`, `likeMain` and mode (`game.go:61-92`).
- Hosted storage already exists for import reports in the private Spaces bucket (`internal/importreports/importreports.go`, wired at `cmd/tcgreplay/hosted.go:345-383,618-621`); players are identified by `Recorder.ID(acct.PlayerKey())` (`internal/usergames/mcp.go:79-99`).
- The desktop has one manager and no player identity; its data dir defaults to `$XDG_DATA_HOME/tcgreplay` (`internal/game/manager.go:118-128`) and is passed to the daemon (`cmd/tcgreplay/main.go:115-130`).
- Guards that this plan changes deliberately: hosted tool-list ceiling (`internal/mcpserver/metadata_test.go:155-175`, 38,450 bytes of 41,000 today), destructive tool set (`internal/mcpserver/annotations_test.go:170`), privacy page "memory only" assertions and retention kinds (`site/e2e/privacy.spec.js:43-46,141-151`). Names `list_games`/`load_game` are banned (`internal/mcpserver/server_test.go:433-437`, `internal/guides/guides_test.go:68`). `get_account` is pinned to `{id}` (`cmd/tcgreplay/hosted_account_test.go:17-50`).

## Per-Task Technical Notes

### Task: Structured findings on notes

Requirement coverage: Structured findings, Findings show as notes. Repo: tcgreplay.

- `internal/store/store.go:41-46` — add `Finding` struct (Category, Verdict, Decision, Outcome, Better, Principle; json tags `category`, `verdict`, `decision`, `outcome`, `better`, `principle`) and `Finding *Finding json:"finding,omitempty"` on `Annotation`.
- `internal/store/store.go:141` — `Annotate` takes the full `Annotation` (or an extra `*Finding` arg); keep the event-exists check.
- `internal/game/reads.go:836-840` — `Game.Annotate(eventID int, author, text string, f *store.Finding) error`: validate `f` (nine categories from internal/guides/review-game.md § 4 table: perception, arithmetic, sequencing, fetch, resource, prize-trade, engine, dealt, none; six verdicts: Strong play, Good, Reasonable, Worth examining, Mistake, Dealt; decision good|poor; outcome good|bad; principle required), error text lists allowed values; derive `Text` as `Finding (<category>, verdict: <verdict>, decision: <d>, outcome: <o>): <text>. Better: <better>. Principle: <principle>.` (the guide's documented format with the verdict added inside the parenthesis; the replay drill's `Finding (` prefix match still works); then notify listeners with a Change so the hub pushes a state message. Use the existing `notify` path (internal/game/game.go) — listeners run under the lock (gotcha game-listeners-under-lock), so only signal.
- New file `internal/game/findings.go` — the category/verdict lists and `FormatFinding`, exported for the MCP layer's descriptions and for savedgames.
- Every other caller of `Game.Annotate` (grep) passes nil.
- Tests: `internal/game/findings_test.go` — valid finding text, invalid category/verdict refusal with allowed values, nil finding unchanged text, listener notified once.
- Complexity: Low. Token estimate: ~15k. Agent strategy: single agent, sequential.

### Task: Finding fields on annotate

Requirement coverage: Structured findings. Repo: tcgreplay.

- `internal/mcpserver/server.go:492-495` — `Annotate` input gains optional `Category`, `Verdict`, `Decision`, `Outcome`, `Better`, `Principle` (json snake_case, jsonschema descriptions naming the allowed values from internal/game/findings.go).
- `internal/mcpserver/server.go:940-951` — build `*store.Finding` when `category` is set; pass to `g.Annotate`; description: "Use this when … a review finding: give category, verdict, decision, outcome, better and principle; text is what happened."
- `internal/guides/review-game.md` § 4 Record the findings — tell the assistant to call `annotate` with the fields and show the displayed format `Finding (<category>, verdict: <verdict>, decision: …, outcome: …): …` (keep the `Finding (` line; internal/guides/guides_test.go:204 requires "Finding (").
- `internal/mcpserver/metadata_test.go` — new inputs need descriptions (toolGaps :21); re-measure `toolListCeiling` (:162) if exceeded.
- `site/src/data/whats-new.yaml` — new top entry (date of release, `refresh: true`), or extend the 2026-11-28 review entry if not yet shipped.
- Tests: `internal/mcpserver/server_test.go` style round trip over both transports: annotate with fields → get_log shows the derived line; invalid verdict → IsError naming allowed values.
- Complexity: Low. Token estimate: ~12k. Agent strategy: single agent.

### Task: Event log snapshot

Requirement coverage: Complete game saved (event tree part). Repo: tcgreplay.

- `internal/store/store.go:59-71` — add `type Snapshot struct{ Header Header; Events []state.Event; Actions []Action; Branches map[string]int; Current string; Annotations []Annotation; Reads []Read }` with json tags; `func (l *Log) Snapshot() Snapshot` (deep copies, actions in `actionOrder`).
- Same file — `func FromSnapshot(s Snapshot) (*Log, error)`: ids 1..n in order; `Parent` 0 or < id; branch heads 0 or existing; `Current` is a branch; annotations reference existing events; action ids unique; schema supported. Model the checks on the removed `replay()` (`git show b92d4bc -- internal/store/store.go`).
- New `internal/store/store_test.go` (package has no tests today): round trip with branches/annotations/findings; one refusal test per rule.
- Complexity: Low. Token estimate: ~10k. Agent strategy: single agent.

### Task: Saved-game file and open

Requirement coverage: Complete game saved, Exact restore, Restore does not depend on the importer, Hidden cards stay hidden, Opponent names hidden. Repo: tcgreplay.

- New `internal/game/saved.go`:
  - `SavedGame` (see plan Data Structures); marker `tcgreplay_saved_game`, version 1; `ParseSaved([]byte) (SavedGame, error)` refusing unknown versions.
  - `func (g *Game) Saved(labels map[state.Seat]string) (SavedGame, error)` under `g.mu`: `g.log.Snapshot()`, `g.record`, `g.likeMain` (internal/game/reads.go:789-803), mode, owner seat (imports: seat whose name is `Record.Me`; new_game: the human seat), result from `State.Winner()` on main's head (internal/state/state.go:126-155), default labels = each seat's most-used attacking Pokémon (count attack actions by seat from events), findings count from annotations with `Finding != nil`. Stable `ID`: generate once per game (store on the Game, e.g. `savedID` field set on first save; `sg-<yyyymmdd>-<8 hex>`), so re-saves update.
  - `scrub(sg *SavedGame, opp string)`: replace exact value in setup `SetupPayload.Names` (internal/state/events.go:88-95; importer sets it at internal/importer/importer.go:310) and `Profile.Opponent` in setup and every `EvAssume` payload (internal/game/infer.go:94-143, internal/infer/infer.go:17-23) by decoding/re-encoding those payloads; whole-word replace in `Action.Label` (importer.go:337,445-458), `Header.Game`, annotation `Text` and finding `Better`/`Principle`, `Record.Log`; set `Record.Me` unchanged (owner) and re-`Seal()` the record (internal/game/record.go:81-88). Opponent = the other seat's name; none for Source=="play". Whole-word helper: move `replaceWord`/`wordRune` from internal/importreports/importreports.go:296-321 to a small neutral package (e.g. `internal/names`) and use it from both.
  - Size cap: refuse to save a file over 8 MiB with a clear message.
- `internal/game/manager.go:278-303` — add `func (m *Manager) Open(sg SavedGame) (*Game, error)`: `store.FromSnapshot`, `Load(id, log, m.snapshot(), m.rng())` (internal/game/game.go:110-122), set mode from `sg.Mode`, `g.record`, `g.likeMain`, `g.savedID = sg.ID`, `m.setCurrent(g)` (manager.go:210-221).
- `internal/game/game.go:61-92` — add `savedID string` field; `func (g *Game) SavedID() string`.
- Tests `internal/game/saved_test.go`: reuse `sameGame` and corpus helpers (internal/game/record_roundtrip_test.go:13-101,189); for each corpus log × {with, without} opp list: import, rewind to make two branches (one with `draws_like_main`), annotate findings, `Saved`, marshal, `ParseSaved`, `Open` in a fresh manager, `sameGame` per branch (checkout each), coach view hides / reveal marks `Basis`; new_game round trip; importer-independence (open without ever calling the importer, using a manager whose card source differs only in catalog timing); name-removal tests per field plus `bytes.Contains(file, opp)==false`, owner and card names present; a player named like a card ("Iono") round-trips.
- Keep `internal/game/memory_test.go:76-150` `TestNothingWritten` passing (the game package writes nothing).
- Complexity: High. Token estimate: ~45k. Agent strategy: parallel analysis (scrub fields vs round-trip harness), sequential integration in one agent.

### Task: Listing modification times

Requirement coverage: Retention (enabler). Repo: tcgreplay.

- `internal/spaces/client.go:153-213` — `ListPage` gains `Modified []time.Time` parsed from `LastModified` in the ListObjectsV2 XML, aligned with `Keys`.
- `internal/spaces/spacestest/spacestest.go` — record a modification time per object on put (`SetObject` :351 gains an optional time or a `SetModified(key, t)` helper) and return it in list responses.
- Tests: `internal/spaces/client_test.go` — listing returns times; existing list tests unchanged.
- Complexity: Low. Token estimate: ~8k. Agent strategy: single agent.

### Task: Saved games service

Requirement coverage: Save on request (storage), One file per game, List saved games, Load (read), Delete saved games, Private to the player (storage keys), Retention, Desktop and hosted (stores). Repo: tcgreplay.

- New package `internal/savedgames`:
  - `savedgames.go` — `Prefix = "saved-games/"`, `DefaultKeep = 365*24h`, `Store` interface (same as internal/importreports/importreports.go:47-52 plus `ListPage.Modified`), `Service{Store, Now, Keep, Sweep bool, Logf}`, `ErrNotFound`, key validation: player `^[a-z0-9_]{1,64}$` (hosted `p_<16hex>`, desktop `local`), game id `^sg-\d{8}-[0-9a-f]{8}$`; keys `saved-games/<player>/<id>.json`, index `saved-games/<player>/index.json`.
  - `For(player) (Player, error)`; methods Save (Put game JSON private `ContentType: application/json`, then rewrite index under a per-player `sync.Mutex` map), List (index entries newest first; rebuild from game files when index missing/unreadable), Get (read, `ParseSaved`, then re-Put to bump last-modified = "use"), Delete, DeleteAll (List prefix + batch Delete).
  - `Sweep(ctx)` — list `saved-games/` with `Modified`; delete game files older than Keep; rewrite affected indexes; `Run(ctx)` timer loop like importreports.go:251-269. Only run when `Sweep` is enabled (hosted).
  - `dirstore.go` — `DirStore{Root}` implementing Store on the filesystem (`Put` atomic write via temp+rename, `List` walks with mtime as Modified, `Delete` ignores missing), refusing keys that escape Root.
- Tests `internal/savedgames/savedgames_test.go`: table run against both `spacestest.New(t).Client(t)` and `DirStore{t.TempDir()}`: create/update one entry, list order and fields, Get bumps modified, delete one/all, index rebuild after delete/corrupt, malformed ids refused (incl. `../x`), private objects (`spacestest.Public`), sweep with fake clock.
- Add `internal/savedgames` to `cmd/tcgreplay/noemail_test.go:14-23` `hostedPackages`.
- Complexity: Medium. Token estimate: ~30k. Agent strategy: 2 agents (service+index, dirstore) then integrate.

### Task: Saved-game tools

Requirement coverage: Automatic save on a finding, Save on request, One file per game, List saved games (incl. count and how to delete), Load a saved game, Delete saved games. Repo: tcgreplay.

- `internal/mcpserver/server.go:17-49` — `SavedGames func(ctx context.Context, extra *mcp.RequestExtra) (savedgames.Player, error)`.
- `internal/mcpserver/server.go:54-84` — `if s.SavedGames != nil { registerSaved(srv) }`.
- New `internal/mcpserver/saved.go` — tools via `addWith`/`s.tool` (server.go:218-256): `save_game` (`my_deck`, `opp_deck`; uses `g.Saved(labels)`, then `Player.Save`; result: id, list line), `saved_games` (opens with "N saved games. Delete one with delete_saved_game {id} or all with all:true."), `open_saved_game` (`id`; `Player.Get` then `s.m(ctx).Open(sg)`; result mirrors import: board link, summary, warnings), `delete_saved_game` (`id` or `all`). Unknown id → IsError "no saved game has that id; saved_games lists them".
- `internal/mcpserver/server.go:940-951` — after a successful annotate with a finding and a non-nil hook: `g.Saved(nil)` + `Player.Save`; on failure append a warning to the result, never fail the annotate.
- `internal/mcpserver/annotations.go:14-37` — `saved_games` read-only; `open_saved_game`, `delete_saved_game` in `replacingTools`/destructive (update `annotations_test.go:170` hardcoded set).
- `internal/mcpserver/annotations_test.go:233-264` — unchanged: it builds `&Server{}` with no hook, so the 45 names stay; the real desktop server's list (with the four tools) is pinned by a new test in the desktop task.
- `internal/mcpserver/metadata_test.go:162` — re-measure hosted list (set hook in `hostedServer` :158-167) and raise `toolListCeiling` to measurement +10% with a dated comment.
- `internal/mcpserver/guides_test.go:223-243` — `TestGuidesNameRealTools` server sets a stub `SavedGames`.
- Avoid names `list_games`/`load_game` (server_test.go:433-437; internal/guides/guides_test.go:68).
- Tests `internal/mcpserver/saved_test.go` with a fake Player: auto-save on finding (first and later), save on request for import and new_game, list text, open replaces and board shows, unknown id errors, no tools when hook nil.
- Complexity: Medium. Token estimate: ~30k. Agent strategy: single agent.

### Task: Hosted saved games

Requirement coverage: Private to the player, Use recorded without content, Retention (sweep running), Desktop and hosted (hosted). Repo: tcgreplay.

- `internal/usergames/usergames.go:28-55` — `Config.Saved *savedgames.Service`.
- `internal/usergames/mcp.go` — `func (r *Registry) SavedGames(ctx, extra) (savedgames.Player, error)`: account via `hostauth.AccountFromToken(extra.TokenInfo)` (as `ReportImport` :79-99), refuse without recorder/ID; player = `r.cfg.Recorder.ID(acct.PlayerKey())`; return a wrapper Player that records `telemetry.Event{Name: GameSaved|GameOpened|GameDeleted|HistoryRead, Email: acct.PlayerKey(), Game: id}` after each successful call. Not activity, takes no place.
- `internal/telemetry/recorder.go:12-53,58-196` — constants `GameSaved="game_saved"`, `GameOpened="game_opened"`, `GameDeleted="game_deleted"`, `HistoryRead="history_read"`; `Game string` on Event, `line`, `Line`, RecordContext mapping.
- `internal/observe/sink.go:49-56` — add `{"game", l.Game}` attribute.
- `cmd/tcgreplay/hosted.go:334-383` — build `saved := &savedgames.Service{Store: images.Spaces, Now: c.now, Sweep: true}` when the shared store exists; log "saved games: kept privately per player in the shared store for 12 months after last use" or "saved games: off (no shared store)"; `Config.Saved`; `ms.SavedGames = reg.SavedGames` only when set. `runHosted` :618-621 — `go saved.Run(ctx)`.
- `internal/usergames/usergames.go:229-230` — expiry notice adds "If it was saved, open it again with open_saved_game."
- Tests: `internal/usergames/saved_test.go` (model internal/usergames/report_test.go:18-63): keys under `saved-games/<rec.ID(alice)>`, private, no email in body/keys, records carry only action/player/game; `cmd/tcgreplay/hosted_saved_test.go`: two accounts via `h.g.SetAccount` (hosted_account_test.go:103-106) cannot list/open/delete/history each other's ids; admin page has no saved-game content; no store → tools absent.
- Complexity: Medium. Token estimate: ~30k. Agent strategy: single agent.

### Task: Desktop saved games

Requirement coverage: Desktop and hosted (desktop), Retention (desktop never sweeps). Repo: tcgreplay.

- `cmd/tcgreplay/main.go:325-330` `newServer` — when not hosted, `svc := &savedgames.Service{Store: savedgames.DirStore{Root: filepath.Join(c.dataDir, "saved-games")}}`; `s.SavedGames = func(context.Context, *mcp.RequestExtra) (savedgames.Player, error) { return svc.For("local") }`. Both runDaemon (daemon.go:165-198) and runInProcess (main.go:356-363) use newServer; `config.args()` (main.go:115-130) already passes `-data`.
- `cmd/tcgreplay/desktop_telemetry_test.go:37,74` and `hosted_cache_test.go:135` must keep passing (no shared store, no telemetry).
- `internal/mcpserver/annotations_test.go:233-264` / `cmd/tcgreplay/guides_test.go:78` `TestHostedGuidesMatchDesktop` — keep equal for players with no findings.
- Tests: `cmd/tcgreplay/desktop_saved_test.go` — the desktop server's tool list is the 45 names plus `save_game`, `saved_games`, `open_saved_game`, `delete_saved_game` (and `get_history` once the history task lands); in-process session: save, list, open, delete; files under `<dataDir>/saved-games/local/`; old files (mtime > 12 months) still listed.
- Complexity: Low. Token estimate: ~12k. Agent strategy: single agent.

### Task: Privacy page runbook and docs for saved games

Requirement coverage: Privacy page, Use recorded without content (docs), Retention (docs). Repo: tcgreplay.

- `site/src/pages/privacy.astro:111-123` while-playing — replace "held in memory only… never written to disk" with: in memory while playing; saved games are the exception (link to the new section) alongside import reports.
- Same file — new `saved-games` section after `import-reports` (:125-142): what is kept (complete game, both hands, practice lines, notes, findings; opponent's name replaced), saved automatically when a review records a finding or on request, stored privately in DigitalOcean Spaces under the player ID (desktop: on your computer only), only you can read it (not the developer), `<span data-retention="saved">12 months</span>` after last use, delete by asking the assistant. Update `how-long` (:210-239), `outside-services` DigitalOcean bullet (:241), `removing` (:291-299), header comment kinds (:1-27), `toc` (:36-46), `updated` (:33).
- `site/e2e/privacy.spec.js:43-46,103-151,226-240` — while-playing assertions, new saved-games region test, kinds list add `saved`, TOC list.
- `docs/observability.md` — field table (:37-50) `game`; event table (:64-81) four events; new "## Saved games" runbook section modelled on Import reports (:304-326) incl. player-ID key rotation warning (:176-178); retention table (:496-506) row "Saved games | 12 months after last use"; closing bullet (:536-540).
- `internal/guides/import-game.md:56-62` — triage: the game is saved automatically once a review records a finding, or on request with `save_game`; the record stays for sharing; drop "last only for this session".
- `site/src/content/docs/import.md:39-48`, `site/src/content/docs/rewind.md:35` — saving and reopening.
- `site/src/data/whats-new.yaml` — entry lines for saving/listing/reopening/deleting (refresh: true).
- Re-record site screenshots (`npx playwright test e2e/screenshots.spec.js --update-snapshots`, twice) and run the site suite.
- Complexity: Medium. Token estimate: ~20k. Agent strategy: single agent.

### Task: History and summary

Requirement coverage: History of findings, History summary for reviews and drills, Summary stays short. Repo: tcgreplay.

- `internal/savedgames/index.go` — index entries carry `[]FindingRef` (game id, event, turn, seat, matchup = owner label + " vs " + opponent label, finding); written on Save, dropped on Delete, rebuilt with the index.
- `History(ctx, Filter)` — filter by category, verdict, matchup (case-insensitive substring), newest first, `Limit` default 50.
- `Summary(ctx)` — "" when no findings; else top categories among findings with decision poor or verdict Mistake/Worth examining (counts, top two matchups each), then up to five most recent principles; hard-truncate to 2,000 characters on a line boundary.
- Tests: filters, empty summary, 500-finding cap ≤ 2,000 chars, deletion removes contributions.
- Complexity: Low. Token estimate: ~12k. Agent strategy: single agent.

### Task: History tool and guide summary

Requirement coverage: History of findings (tool), History summary for reviews and drills, Use recorded without content (history read). Repo: tcgreplay.

- `internal/mcpserver/saved.go` — `get_history` tool (`category`, `verdict`, `matchup`, `limit`), read-only (annotations.go:14-28).
- `internal/mcpserver/guides.go:29-43` — handler uses `req`: when `s.SavedGames != nil` and name ∈ {review-game, replay-drill, before-you-move}, resolve the player (quietly; on error return the plain guide) and append "\n\n## This player's history\n\n" + summary when non-empty. Prompts loop (:46-52) unchanged.
- Hosted wrapper (internal/usergames/mcp.go) records `history_read` on History (not on Summary).
- `internal/mcpserver/guides_test.go:52-67,307-342` — keep equality for the no-hook and no-findings cases; add a test with a fake Player returning a summary.
- Re-measure `toolListCeiling` if needed.
- Complexity: Low. Token estimate: ~12k. Agent strategy: single agent.

### Task: Guides and docs for coaching history

Requirement coverage: History of findings (use), History summary (use). Repo: tcgreplay.

- `internal/guides/replay-drill.md:12-15,34-36` — choose puzzles from `get_history` (prefer decision poor, mix categories), open the game with `open_saved_game`, rewind to the event; remove "Findings last only for the session"; update a finding with `annotate` fields.
- `internal/guides/review-game.md` — in "Pick the key moments", when the guide ends with the player's history, prefer moments in their recurring categories and name the link ("this is the third sequencing finding").
- `internal/guides/before-you-move.md` — pick positions from the history when available; end by naming the recurring category.
- `internal/guides/guides_test.go:68,225-263` — anchors for the new replay-drill wording; keep bans.
- `site/src/content/docs/workflows/replay-drill.md:15`, `site/src/content/docs/workflows/review-game.md` — describe drills from past games and the summary.
- `site/src/data/whats-new.yaml` — entry line for coaching that remembers (refresh: true).
- Re-record site screenshots and run guide + site suites.
- Complexity: Low. Token estimate: ~12k. Agent strategy: single agent.

## Testing Strategy

- Structured findings on notes / Finding fields on annotate: game-package unit tests for validation and derived text; MCP round trip over in-memory and HTTP transports; metadata and guide tests.
- Event log snapshot: new store-package tests, round trip plus one refusal per validation rule.
- Saved-game file and open: corpus round trip with `sameGame` per branch, coach/reveal views, new_game round trip, importer independence, per-field name-removal tests and whole-file absence check, a card-named player. (Success metric: restore fidelity — behavioural.)
- Listing modification times: Spaces client and fake tests.
- Saved games service: one table-driven suite run against the Spaces fake and the folder store; sweep with a fake clock; key validation incl. traversal.
- Saved-game tools: MCP tests with a fake Player for auto-save, save on request, list text, open, delete, unknown ids, no hook.
- Hosted saved games: usergames tests for keys, privacy and records; command-level two-account isolation, admin page, no-store start-up. (Success metric: no leaks — behavioural part.)
- Desktop saved games: command-level desktop session; desktop telemetry and shared-store guards unchanged.
- Privacy page runbook and docs: privacy spec (sections, retention kind `saved` matched in runbook), site suite, re-recorded screenshots.
- History and summary / History tool and guide summary / Guides and docs for coaching history: filters, empty and capped summary, guide equality for no-findings and no-hook, summary appended for players with findings, guide anchors.
- Manual — captured in the implementation test plan: saving-on-request adoption, return use, summary use (production events and sampled sessions); hosted smoke test with a real assistant; maintainer reads privacy section and What's new; refresh tools in ChatGPT and Claude after deploy.

## Project References

- Spec: `20261128111900-f6bcdee8-saved-games-and-findings`.
- Prior spec: `20261017112555-30c99ab1-memory-store-record` (memory-only decision this plan reverses for saved games).
- Knowledge (repo tier, store tcgreplay): `architecture/importer-determinism.md`, `architecture/games-read-cards-through-their-db.md`, `gotchas/game-listeners-under-lock.md`, `gotchas/board-browser-test-blind-spots.md`, `gotchas/chatgpt-tool-discovery.md`, `gotchas/handoff-in-tool-results.md`, `gotchas/test-card-swaps-revert.md`; conventions `whats-new-entries`, `privacy-page-tracks-outside-services`, `skills-text-and-packaging`, `fast-design-iteration`.
- Design documents: none.
- Repo root: `/home/nicj/code/github.com/nicholasjackson/tcgreplay` (repo `tcgreplay`).
- Motivation: `.spektacular/work/coaching-research/reports/Pokémon TCG coaching gap analysis.md`.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

## Migration Notes

- No data migration: nothing is stored today. Saved-game files carry their own version marker (`tcgreplay_saved_game: 1`); a later format change must keep reading version 1.
- Never rotate `TCGREPLAY_PLAYER_ID_KEY` without migrating `saved-games/<player>/` prefixes; rotation orphans every player's games.

## Performance Considerations

- Listing, history and summary read only the per-player index, never every game file; a guide read costs one small GET on hosted.
- Saved files are capped at 8 MiB (Spaces GET reads at most 32 MiB, `internal/spaces/client.go:19`); typical imported games with a few branches are well under 1 MiB.
- The sweep lists the prefix once per hour with modification times; no per-object GET.
