---
created_date: "2026-11-28"
document_status: draft
project: tcgreplay
spec: 20261128111900-f6bcdee8-saved-games-and-findings
plan: 20261128111900-f6bcdee8-saved-games-and-findings
---

# Saved games and findings

Games can now be saved and reopened in a later chat, exactly as they were: both hands, every move, the lines you practised and the review's notes. A game saves itself as soon as a review records a finding, or whenever you ask; you can list, open and delete your saved games (one or all) through your assistant. Reviews and drills now start from a short summary of the mistakes you make most often, and replay drills pick puzzles from all your saved games. On the hosted playmat saved games are private to you and kept for 12 months after you last opened them; in the desktop app they stay on your computer.

> Derived from project tcgreplay (github.com/nicholasjackson/tcgreplay), spec/plan 20261128111900-f6bcdee8-saved-games-and-findings. See the project-level record for the full feature.

## What changed in this repo

- **Findings:** `internal/store` (`Finding` on notes, `Snapshot`/`FromSnapshot`), `internal/game/findings.go` (validation and the `Finding (…)` text), `Game.Annotate` with a finding and a `ChangeNote` board refresh (`internal/game/presence.go` ignores it).
- **Saved-game file:** `internal/game/saved.go` (`SavedGame`, `Game.Saved`, `ParseSaved`, opponent-name removal) and `Manager.Open`; the whole-word replacer moved to `internal/names`, used by `internal/importreports` too.
- **Storage:** new `internal/savedgames` (service, per-player index with findings, history, summary, sweep, `DirStore`); `spaces.ListPage.Modified` and the `spacestest` fake's modification times.
- **Tools:** `internal/mcpserver` gains the `SavedGames` hook, `save_game`, `saved_games`, `open_saved_game`, `delete_saved_game`, `get_history`, finding fields on `annotate`, automatic save on a finding, and the player's summary on three guides.
- **Hosted and desktop wiring:** `internal/usergames` (hook, usage records, expiry notice), `internal/telemetry` and `internal/observe` (`game` field and four events), `cmd/tcgreplay/hosted.go` (service, sweep, start-up log), `cmd/tcgreplay/main.go` (desktop folder store).
- **Guides, site and runbook:** `internal/guides` (review, replay-drill, before-you-move, import-game), `site/src/pages/privacy.astro` and `terms.astro`, the import, rewind, review and replay-drill docs, `site/src/data/whats-new.yaml`, `docs/observability.md`, and re-recorded screenshots.

## Why

Coaching could not build on past games because every game, practice line and finding was lost when a session ended. This repo holds the playmat, its tools, the guides and the website, so all of the change lands here.
