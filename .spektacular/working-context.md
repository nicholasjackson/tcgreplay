# Working context: saved-games-and-findings

## Problem and motivation
- A deep-research gap report (.spektacular/work/coaching-research/reports/Pokémon TCG coaching gap analysis.md, 2026-11-28) found TCG Replay matches a coach's single session but "forgets everything": findings, branches and annotations are in memory only (internal/store/store.go:1-4), hosted games drop after 60 idle minutes, and the game record deliberately excludes "branches, notes and findings" (internal/game/record.go:29). replay-drill.md says "Findings last only for the session". So no recurring-mistake tracking, no spaced drills, no ranked leaks. Persisting findings was the report's #2 addition (and prerequisite for #5 spaced drills).

## What the user asked for (their words)
- User proposed: "should we store findings in a file? We could put this into storage and then just load it into the guide prompt".
- User: "ok, I like the idea of saving games and findings. When we save a game, let's make sure it saves the complete game and both hands in the same file."
- User: "ok, create a spec and we can get to building it". Epic: none. Name: saved-games-and-findings.

## Design agreed in discussion (my proposals the user accepted)
- Store structured findings, not prose: typed fields on `annotate` (optional `finding`: category, verdict, decision good/poor, outcome good/bad, better line, principle; turn/seat from the event) instead of parsing "Finding (...)" free text. Same data can later drive a board findings panel.
- One file per saved game holding: the full event tree (store.Log: header, every event incl. the setup event whose SetupPayload.Cards places every card of both decks = both hands, decks in order, prizes), every branch + branch pointers, annotations and typed findings, and the import Record (log, decklists, seed) when the game was imported.
- Opponent cards the log never showed are the assumed deal; the file keeps them marked as assumed so the coach view and "they had" vs "they likely had" still hold.
- Restore by replaying saved events directly (state.Apply), not re-importing: immune to importer changes (e.g. the turnRe fix) and works for new_game games, which have no record today.
- Drills: load a saved game, jump to a finding's event, start the player at that exact position.
- Storage: hosted = private objects in the existing Spaces bucket keyed by the pseudonymous player ID (Recorder.ID(acct.PlayerKey()), same pattern as import reports internal/importreports); desktop = local file(s) in the user's config folder. One small store interface for both.
- Guide loading: append a short computed per-account digest (few hundred tokens max: top recurring categories with counts and matchups, last 3-5 principles, drills due) to the review/drill guide text returned by the guide tool (internal/mcpserver/guides.go:38). Not the raw findings (unbounded growth). MCP prompts (guides.go:46-52) have no account context, so they stay static text. A `get_history` tool for detail/drill selection.
- Tool to list, load and delete saved games.
- Privacy: new personal data (today everything vanishes). Privacy page section, retention, player can see and delete history (tool + line in get_account), hide names as import reports do (findings mention opponents).
- Defaults proposed and not objected to: auto-save when a review records findings; keep 12 months; both hosted and desktop.

## Alternatives rejected
- Prose findings file loaded into the prompt: rejected for structured data + computed digest (unbounded growth, brittle parsing).
- Saving findings alone: rejected because drills need the position and sessions expire.
- Saving only the Record and re-importing: rejected; importer changes could alter restores and new_game games have no record.

## Codebase facts learned
- store.Log has Header{Schema, Game, Created, Source(play|import|scenario)}, events []state.Event (ID, Parent, Action, Turn, Actor, Seat, Type, Payload), actions, branches map, current, annotations []Annotation{Event, Author, Text, Time}, reads []Read (hidden-info audit).
- Game.record *Record is nil for new_game games. Record v1 has a SHA-256 check over field values.
- Guides served via guide tool and as MCP prompts.
- Hosted per-account managers in internal/usergames; Spaces client internal/spaces (private unless PutOptions.Public); import reports already use a 14-day sweep pattern and admin page.

## Interview answers (2026-11-28)
- Save: auto when a review records a finding + on request for any game (incl. new_game). Re-save updates the file.
- Spaced drills: later spec.
- Visibility: assistant tools only; no web page.
- Admin: no access to content.
- User (after overview draft): "ok, just finish I will review the whole things" — draft all remaining sections without per-section confirmation; user reviews the assembled spec at the end.
- Spec approved by user ("This looks good") and written to the store.

## Plan workflow (started 2026-11-28)
- get_account is ChatGPT's profile tool (output pinned to {id}); user chose: saved count + delete instructions go in the saved-games list result instead. Spec requirement and AC updated accordingly ("List shows the count and how to delete").
- User chose to do the coaching-report guide edits (ask-first key moments, prize map both sides, walk back from swing turn, opening/setup review) NOW as a separate change without a spec; the saved-games plan builds on the new review flow.
- Prior spec 20261017112555-30c99ab1-memory-store-record made the playmat memory-only; this spec reverses that for saved games by user decision.
