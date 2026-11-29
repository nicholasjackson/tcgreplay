---
created_date: "2026-11-28"
document_status: final
closed_date: "2026-11-28"
---

# Research: 20261128111900-f6bcdee8-saved-games-and-findings

## Alternatives considered and rejected

- **Rebuild the Log through the public store API from outside** (`NewMemory`, then per event `Branch(tmp, parent)`+`Checkout`+`Append`). Rejected: leaves a temp branch (no delete API, internal/store/store.go:185-205), relies on `Append` reassigning ID/Parent (store.go:118) and the fixed `a-N` action-id format (store.go:138). Fragile.
- **Revive the removed JSONL record-stream** from commit b92d4bc (`record{Kind,Header,Event,Branch,Head,Action,Annotation,Read}`, `Create`/`Open`/`replay()`). Rejected as the on-disk format: one-file-per-game JSON is simpler to sanitise and version; the old `replay()` validation checks (sequential ids, known kinds) are worth reusing in spirit. `git show b92d4bc -- internal/store/store.go internal/game/manager.go`.
- **Save only the portable Record and re-import on load**. Rejected by the spec's constraint (restore must not depend on the importer) and because new_game games have no record (internal/game/game.go:137-146).
- **Add the saved count to `get_account`'s structured output**. Blocked: get_account is the OpenAI profile tool, its output schema allows only a required `id` with additionalProperties:false (internal/mcpserver/account.go:10-45) and cmd/tcgreplay/hosted_account_test.go:17-50,97-99 asserts the content is exactly `{id}`. Needs a user decision (spec requirement "Account shows history").
- **Name tools `list_games`/`load_game`**. Rejected: those names belonged to removed tools; server_test.go:433-437 asserts they are not offered and internal/guides/guides_test.go:68 bans them in guide text.
- **Reuse `importreports.Hide` directly**: it maps names[i] to "Player i+1" and would hide the owner too; importing `importreports` into `game` drags in `spaces`. Prefer `importer.Names` + a small shared whole-word replacer (move `Hide`/`replaceWord` to a neutral package or pass only the opponent).

## Chosen approach — evidence

- Replay needs no RNG state: shuffles record the resulting order (`ShufflePayload.Order`, internal/state/events.go:121-125), coins record results (`CoinPayload.Results`), sampling/assumptions are `EvAssume` events (internal/game/infer.go:94-143). Fresh randomness is only for future actions.
- A Log folds to a state with `state.Fold` over `PathTo(Head)` (internal/game/game.go:124-135; internal/state/apply.go:9-60); `game.Load(id, log, db, rng)` (game.go:110-122) is the single constructor every path uses (Manager.New manager.go:278-303, Manager.Import import.go:59-167).
- Hidden-card marking lives in events: `Card.Basis` set in the setup event and by `EvAssume` (internal/state/types.go:39-48, internal/importer/importer.go:599-673, apply.go:452); knowledge bitmask derived from events (internal/state/state.go:87, apply.go:257-280,324,407). So replaying restores the coach/reveal views exactly.
- State outside the Log that a save must carry: `record *Record` (import.go:162), `likeMain map[string]bool` (internal/game/reads.go:789-803; used by `mainDraw` game.go:272-311), and the mode (Load picks review for Source=="import", game.go:114-117).
- Existing round-trip harness to reuse: `sameGame(t, want, got)` compares event paths, head and states at three points (internal/game/record_roundtrip_test.go:51-90); `TestRecordRestoresCorpus` iterates every corpus log (record_roundtrip_test.go:189).
- Hosted private-store pattern to copy: `importreports.Service{Store,Now,Keep,Logf}` with `Store` interface satisfied by `*spaces.Client`, key validation by regex as path-traversal guard, paged `List`, batch `Delete`, `Sweep`/`Run` (internal/importreports/importreports.go:32-269); wired in cmd/tcgreplay/hosted.go:345-383,618-621; spaces objects private unless `PutOptions.Public` (internal/spaces/client.go:25-31,107-109), 32 MiB Get cap (client.go:19), 1,000-key List/Delete pages (client.go:168-280); fake `spacestest` (internal/spaces/spacestest/spacestest.go).
- Hosted hook pattern: nil-gated `Server` func fields taking `(ctx, *mcp.RequestExtra, ...)` (internal/mcpserver/server.go:17-84; report.go:52-70; usergames/mcp.go:79-99 derives player ID `Recorder.ID(acct.PlayerKey())`).
- Annotations: `store.Annotation{Event,Author,Text,Time}` (store.go:41-46); rendered as `Author+": "+Text` in three places (internal/game/ui.go:96-102,240-242; reads.go:243-249) and shown by web/src/components/Timeline.svelte:172-176 and playback captions (web/src/lib/playback.svelte.js:253). `Game.Annotate` does not notify listeners (reads.go:836-840).
- Guide tool handler ignores ctx/req today (internal/mcpserver/guides.go:29-53); per-player summary needs a hook reading `req.Extra` (hosted) or the desktop store.
- Telemetry: closed event catalogue + docs row rule (internal/telemetry/recorder.go:12-53); no game-ID field, add one in Event/line/Line/RecordContext (recorder.go:58-196) and observe sink attributes (internal/observe/sink.go:49-56).

## Files examined

- internal/store/store.go:1-205 — memory-only Log, unexported fields, json-tagged Header/Action/Annotation/Read; no serialization; no tests in package.
- internal/game/game.go:61-146,272-311,329,436 — Game fields, Load, refold, Record(), mainDraw/likeMain, shuffle rng.
- internal/game/manager.go:21-131,160,198-303 — dir only holds assistant.txt; DefaultDataDir; setCurrent/OnLoad/OnClear/Expire; New.
- internal/game/import.go:54-239 — Import/record restore/SetOpponentDeck; game ID `import-<ts>-<opp>` embeds opponent name (import.go:135-140).
- internal/game/record.go:16-174 — Record v1, check over values, ParseRecord, excludes branches/notes/findings.
- internal/game/reads.go:130-163,243-249,300-312,645,789-840 — LogLine, get_log notes, view gating, Branches incl. likeMain, checkoutLocked, Annotate.
- internal/game/ui.go:96-102,177,240-286 — UISnapshot annotations, HandOff text with names, ReplayStep.Notes.
- internal/game/infer.go:14-143 — Profile, latestProfile, SampleHidden emits EvAssume with Profile copy.
- internal/game/memory_test.go:76-153 — TestNothingWritten / TestRestartForgets guard memory-only behaviour (must be adjusted to "only saved games").
- internal/game/record_roundtrip_test.go:13-101,189,253,355 — sameGame, corpus restore tests.
- internal/state/{events.go,apply.go,state.go,types.go,view.go} — payloads, Fold/Apply, Known bitmask, Basis, Winner() (state.go:126-155, playing phase only; concede/deck-out not detected), Project views.
- internal/importer/importer.go:83-86,310,337,445-673 — seed, setup Names, action labels contain names, Basis marking, opp-list assume.
- internal/importer/parse.go:252-275 — `Names(text, me)` owner first.
- internal/importer/replay.go:26-41 — Report Winner/EndReason only in ImportResult, not on Game.
- internal/infer/infer.go:17-23 — Profile{Opponent, Archetype (never set), Observed, Cards}.
- internal/importreports/importreports.go:29-321 — Service pattern, Hide/replaceWord.
- internal/spaces/client.go, spacestest/spacestest.go — store API and fake.
- internal/usergames/{usergames.go,mcp.go,telemetry.go} — Registry keyed by account ID, ResolveMCP, ReportImport hook, MCPMiddleware tool_call/import events.
- internal/hostauth/hostauth.go:84-137, oauth.go:469 — Account, PlayerKey, AccountFromToken.
- internal/telemetry/{recorder.go,ids.go} — events, player ID = HMAC(key, email); rotating key orphans ID-keyed storage.
- internal/observe/sink.go:35-60, metrics.go:53-77 — attributes; usage.count events list.
- internal/mcpserver/{server.go,annotations.go,account.go,report.go,guides.go} — tool helpers (add/addWith/s.tool/out), Annotate input (server.go:492-495,940-951), readOnly/replacing maps, get_account schema, guide handler.
- internal/mcpserver tests: annotations_test.go:158-264 (hostedServer, destructive set hardcoded, TestDesktopToolNamesUnchanged pins 45 names), metadata_test.go:21,70,162-167 (metadata completeness, 41000-byte hosted tools/list ceiling), server_test.go:31-79,417-459, report_test.go:17-51, guides_test.go:52-67,223-243,307-342 (desktop guide text == g.Text and == prompt text).
- internal/guides/{guides.go,guides_test.go,review-game.md,replay-drill.md,import-game.md} — embed, bans, "Finding (" required, session-only wording at replay-drill.md:13 and import-game.md:56-62.
- cmd/tcgreplay/{main.go,hosted.go,daemon.go,shim.go} — modes (-hosted, -daemon, -no-daemon, shim), newServer, config.args passes dirs to daemon (main.go:115-130), -data default XDG data dir, no UserConfigDir use.
- cmd/tcgreplay tests: hosted_test.go:703-813 (startHosted, connect, events), hosted_account_test.go:17-106, guides_test.go:78 (TestHostedGuidesMatchDesktop), desktop_telemetry_test.go:37,74, hosted_cache_test.go:135, noemail_test.go:14-23,94.
- internal/cacheadmin/{cacheadmin.go,page.go,handler.go} — only import reports exposed.
- site/src/pages/privacy.astro:1-299 — "held in memory only… never written to disk" (:111-123), import-reports model section, how-long, removing ("nothing is kept beyond your sign-ins").
- site/e2e/privacy.spec.js:43-46,103-151,226-240 — memory-only text asserted, retention kinds list pinned to runbook, TOC pinned.
- site/src/data/whats-new.yaml:1-16 — entry format.
- site/src/content/docs/{import.md:39-48,rewind.md:35,workflows/review-game.md:13,workflows/replay-drill.md:15} — prose saying games/branches/findings last only for the session.
- docs/observability.md:32-81,130,155-178,304-326,490-540 — field/event tables, import reports runbook, retention table, "stores nothing of its own but import reports".

## External references

- None needed beyond the coaching gap report that motivated the spec: .spektacular/work/coaching-research/reports/Pokémon TCG coaching gap analysis.md (findings session-only; rank #2 addition).

## Prior plans / specs consulted

- 20261017112555-30c99ab1-memory-store-record (spec, final, 2026-10-17, epic hosted-playmat) — deliberately made the playmat memory-only ("No lasting game storage", "No reopening earlier games") so the hosted playmat stores nothing; portable records replaced saved games. This spec intentionally reverses that for saved games by the user's decision (2026-11-28); the portable record stays unchanged.

## Open assumptions

- Saved files stay well under the 32 MiB Spaces Get cap (an imported game is a few hundred events; branches multiply that modestly). If a save exceeds a sane cap, refuse with a message rather than truncate.
- `TCGREPLAY_PLAYER_ID_KEY` is never rotated; rotating it would orphan every saved game keyed by player ID (docs/observability.md:176-178). The plan documents this in the runbook.
- The opponent's name can be found for every saved game from `SetupPayload.Names` (seat other than the owner); for new_game games the "opponent" is the assistant's seat name, which is not a real person and need not be hidden.
- Game result for the listing comes from `State.Winner()` on the main branch head; concessions/deck-out show as no result.
- Archetype for the listing: no archetype is stored (`Profile.Archetype` never set); the listing shows the owner's deck's main Pokémon and the opponent's most-seen Pokémon instead, unless the assistant supplies a label when saving.

## Drafting assumptions

### Chosen direction (architecture)
- **Decision**: Store snapshot + versioned saved-game file in `internal/game`, restored through `game.Load`; new `internal/savedgames` service (Spaces or local dir) with a per-player index; one nil-gated `Server` hook resolving the caller's saved games; five new tools plus structured finding fields on `annotate`; per-player summary appended by the `guide` tool.
- **Rationale**: reuses the single game constructor and the proven import-reports store pattern; keeps the portable record unchanged; index keeps list/history/summary cheap.
- **Rejected**: public-API log rebuild (stray branches); reviving the JSONL stream; re-importing records (spec forbids importer dependence); reading every game file per summary (slow on Spaces).

### Desktop saved games live in the data dir, not the config dir (architecture)
- **Decision**: `<data dir>/saved-games/` (default `$XDG_DATA_HOME/tcgreplay`, internal/game/manager.go:118-128).
- **Rationale**: saved games are user data; the data dir already exists, is passed to the daemon (cmd/tcgreplay/main.go:115-130) and nothing uses the config dir. The spec's Technical Approach mentioned the config dir only as non-binding direction.
- **Rejected**: `os.UserConfigDir()` — config is for settings, and it would need a new flag passed to the daemon.

### Retention by object last-modified, bumped on open (architecture)
- **Decision**: extend `spaces.ListPage` with modification times; opening a saved game re-puts it; the hosted sweep deletes games not modified in 12 months; desktop never sweeps.
- **Rationale**: a sweep needs no per-object GET; matches "12 months since last saved or loaded".
- **Rejected**: date in the key (needs rename on each open); reading every file's timestamp.

### Opponent-name removal by targeted fields, placeholder "Opponent" (architecture)
- **Decision**: replace the opponent's name in the setup names, profile opponent (setup and assume events), action labels, game id/header, record log (then re-seal) and annotation text, using whole-word replacement where the field is free text.
- **Rationale**: a blind replace over the whole JSON could corrupt card names that equal a player name and break exact restore.
- **Rejected**: `importreports.Hide` as-is (hides the owner too, "Player N" labels, drags in spaces).

### new_game games keep both names (architecture)
- **Decision**: games started with `new_game` have no real opponent (the assistant's seat), so no name is hidden.
- **Rationale**: the spec's privacy aim is a third party's name; the assistant is not one.
- **Rejected**: hiding both seat names (loses the player's chosen names for no privacy gain).

### Summary goes on review-game, replay-drill and before-you-move (architecture)
- **Decision**: those three guides get the summary; numbers-drill, play-game, import-game and opponent-deck do not.
- **Rationale**: the spec says "review or drill"; numbers-drill is card arithmetic, not past mistakes.
- **Rejected**: every guide (wastes context).

### Deck labels for listing and matchups (architecture)
- **Decision**: `save_game` takes optional `my_deck` and `opp_deck` labels; when absent (automatic save), the label is each seat's most-used attacking Pokémon from the events, kept once set.
- **Rationale**: no archetype is stored anywhere (`Profile.Archetype` is never set, internal/infer/infer.go:19); the assistant names the archetype in the opponent-deck guide anyway.
- **Rejected**: inferring archetypes in the server (rules-engine creep).

### Raise the hosted tool-list ceiling with a new measurement (architecture)
- **Decision**: re-measure after adding the tools and raise `toolListCeiling` to the measurement plus ~10%.
- **Rationale**: the test's own comment says to raise it deliberately with a new measurement (internal/mcpserver/metadata_test.go:155-162); five tools are needed.
- **Rejected**: one multi-action tool (worse tool discovery, per the chatgpt-tool-discovery gotcha).

### Finding note text includes the verdict (tasks)
- **Decision**: derived text is `Finding (<category>, verdict: <verdict>, decision: <d>, outcome: <o>): <what>. Better: <line>. Principle: <one sentence>.`
- **Rationale**: the verdict is a required field; putting it inside the parenthesis keeps the `Finding (` prefix the replay drill matches.
- **Rejected**: dropping the verdict from the text (players lose it on the board).

### Desktop tool-name guard stays at 45 in the server package (tasks)
- **Decision**: `TestDesktopToolNamesUnchanged` keeps testing `&Server{}` (no hook); a new desktop command test pins the real desktop list with the saved-game tools.
- **Rationale**: the hook is set by the desktop start-up, not the bare server.
- **Rejected**: stubbing the hook in the server-package test (tests the stub, not the desktop).

### One What's new entry grown across milestones (tasks)
- **Decision**: the first shipped task adds a `refresh: true` entry and later tasks add lines to it while unreleased; a milestone shipped separately gets its own dated entry.
- **Rationale**: the whats-new convention requires an entry in the same change as each player-visible change.
- **Rejected**: a single final docs task (violates the convention if milestones ship separately).

## Rehydration cues

- `spektacular spec file read 20261128111900-f6bcdee8-saved-games-and-findings`
- `spektacular knowledge read` for architecture/importer-determinism.md, architecture/games-read-cards-through-their-db.md, gotchas/game-listeners-under-lock.md, gotchas/board-browser-test-blind-spots.md, gotchas/chatgpt-tool-discovery.md, gotchas/handoff-in-tool-results.md (tier repo, store tcgreplay).
- Re-read: internal/store/store.go, internal/game/{game.go,manager.go,import.go,record.go}, internal/game/record_roundtrip_test.go, internal/importreports/importreports.go, internal/usergames/mcp.go, internal/mcpserver/{server.go,guides.go,account.go,annotations.go}, cmd/tcgreplay/hosted.go.
- `git show b92d4bc -- internal/store/store.go internal/game/manager.go` for the old file-backed log and its replay validation.