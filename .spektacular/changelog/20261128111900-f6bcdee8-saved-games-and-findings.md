---
created_date: "2026-11-28"
document_status: final
closed_date: "2026-11-28"
---

# Saved games and findings

## What was built

Players can now keep their games and their coaching between sessions.

- **Structured findings.** When the assistant records a review finding with `annotate`, it gives the category, verdict, decision, outcome, better line and principle as separate fields. The playmat checks them against the review guide's lists and shows the note in the same `Finding (…)` form as before; the board refreshes as soon as a note is added.
- **A complete saved game.** The playmat can export a game's whole event tree (every move, practice branch and note, the hidden-card read audit) as a validated snapshot and wrap it in a versioned saved-game file with the import record, the branches that repeat the real game's draws, the mode and listing details. Opening it rebuilds the game through the same loading path an import uses, without running the importer, with hidden cards still hidden. For imported games the opponent's name is replaced with "Opponent" in every field that holds it.
- **Saving, listing, opening and deleting.** A new saved-games service keeps each player's games, one file per game plus a small rebuildable index. Tools `save_game`, `saved_games` (opening with the count and how to delete), `open_saved_game` and `delete_saved_game` are offered whenever the playmat has saved games, and recording a finding saves the game automatically.
- **Hosted and desktop.** On the hosted playmat games are private objects in the shared Spaces bucket under each player's pseudonymous ID, kept for 12 months after last use by an hourly sweep, with content-free usage records (`game_saved`, `game_opened`, `game_deleted`, `history_read`). On the desktop they are files in the app's data folder, never sent anywhere and never expired.
- **Coaching that remembers.** `get_history` returns a player's findings across saved games, filtered by category, verdict or matchup, and the review, replay-drill and before-you-move guides end with a short summary (at most 2,000 characters) of the player's recurring mistakes and recent principles. The guides use it: replay drills pick puzzles from past games and open them on the board.
- **Policy and docs.** The privacy page has a saved-games section with its retention, the runbook documents the events, retention and the player-ID key warning, the terms page no longer says games are memory-only, and the import, rewind, review and replay-drill docs and What's new describe the change.

The coaching-guide rework (key moments, prize race, walk-back, opening review) was committed separately beforehand as "Reviews ask before they tell" and is not part of this record.

## Why it matters

Games, practice lines and findings used to vanish when a session ended, so coaching could not build on past games. Coaching that knows a player's recurring mistakes, and drills built from their own past positions, were the second-largest gap in the coaching research that motivated this work.

## Deviations from the plan

- `store.Finding` also carries `What` (what happened), and a finding field without a category is refused rather than saved as a plain note.
- `Game.Saved` takes the owner seat as well as deck labels (a played game does not know the player's seat); `SavedGame.Result` is a seat. Default deck labels for imported games come from the battle-log attack lines.
- `savedgames.Player` is an interface implemented by `Games`; there is no `Sweep` flag (only hosted start-up runs the sweep). The index carries findings (format version 2).
- `spaces.ListPage.Modified` is a map keyed by object key, like `ETags`. Whether real Spaces listings include `LastModified` was not verified against a bucket; objects listed without a time are never swept, and the check is in the test plan.
- The hosted tool-list ceiling went from 41,000 to 48,000 bytes (51 tools, 43,668 bytes). `delete_saved_game` sits in a new `deletingTools` set.
- The terms page was updated as well as the privacy page. A "dealt" finding's principle is left out of the summary.
- The test author found and fixed three bugs: a capitalised "Opponent" in the saved game id for an all-lowercase name, a branch-rename collision that leaked the name, and a whole-word replacer flaw inherited from import reports ("JoJo" became "JoOpponent"), which the shared `internal/names` package now fixes for both.
- An opponent named like a card has that card name replaced in action labels and the record's battle log too; the saved game still opens exactly, but re-importing that record would not reproduce it.
- Two timing tests in `internal/webui` failed once each under full-suite load and passed every rerun.
