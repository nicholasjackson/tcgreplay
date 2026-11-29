---
created_date: "2026-11-28"
document_status: final
closed_date: "2026-11-28"
---

# Feature: 20261128111900-f6bcdee8-saved-games-and-findings

## Overview

TCG Replay forgets every game when the session ends, so a player's coaching findings can't build up into a picture of their recurring mistakes. Players can now keep their games. Each saved game is one private file holding the complete game: both players' hands, decks and prizes as dealt, every move, every practice line, and the coaching findings recorded along the way. A game is saved automatically when a review records a finding, and any game can be saved on request. A later session can reopen any saved game at any position. When the player starts a review or drill, the assistant gets a short summary of the mistakes they make most often, so coaching builds on what came before instead of starting from scratch.

## Requirements

- [x] **Complete game saved**
  A saved game must hold everything needed to restore it exactly: the starting deal of both players (both hands, both decks in their order, both sets of prizes), every move on the main game and on every practice line, which line is which, the notes and findings recorded on it, and, for an imported game, the original battle log and decklists.
- [x] **Exact restore**
  Users can reopen a saved game and see the same board, the same moves and the same practice lines at every point as when it was saved, including both players' hands.
- [x] **Restore does not depend on the importer**
  A saved game must restore to the same board even after the battle-log importer has changed, and games started on the playmat (not imported) must restore the same way as imported ones.
- [x] **Hidden cards stay hidden**
  Cards the battle log never revealed must remain marked as the assumed deal after a restore, so the player's view still hides what the player could not have known and the assistant can still tell cards the log proves from cards it assumed.
- [x] **Structured findings**
  The assistant can record a finding on a move with its parts as separate fields: the mistake category, the verdict, whether the decision was good or poor, whether the outcome was good or bad, the better line and the one-sentence principle. The categories and verdicts are the ones the review guide already uses, and a finding with a category or verdict outside them is refused with a message naming the allowed values.
- [x] **Findings show as notes**
  A structured finding must show on the timeline and in playback captions as notes do today, so players see no difference on the board.
- [x] **Automatic save on a finding**
  The system must save the game to the player's history whenever a finding is recorded on it, so a review's findings are kept without the player asking.
- [x] **Save on request**
  Users can ask the assistant to save the current game at any time, whether it was imported or played on the playmat, with or without findings.
- [x] **One file per game, kept up to date**
  Saving a game that is already saved must update that saved game rather than create a second entry, so practice lines and findings added later are kept with the game.
- [x] **List saved games**
  Users can ask the assistant for their saved games and get, for each, when it was saved, the two decks or archetypes, the result if the game ended, and how many findings it has.
- [x] **Load a saved game**
  Users can ask the assistant to open a saved game; it replaces the current game on the board, as importing does today, and the board link works as usual.
- [x] **Delete saved games**
  Users can delete one saved game, or their whole history, through the assistant. Deleted games are gone from the store and no longer appear in the list, the history or the summary.
- [x] **History of findings**
  The assistant can read the player's findings across all saved games, filtered by category, verdict or matchup, each with the game and move it was recorded on, so it can pick positions from past games for a drill.
- [x] **History summary for reviews and drills**
  When the assistant starts a review or a drill for a player, it receives a short summary of that player's history: the mistake categories they make most often with counts and the matchups they come up in, and up to their five most recent principles. A player with no saved findings gets no summary.
- [x] **Summary stays short**
  The summary must be no longer than 2,000 characters however many games and findings the player has saved.
- [x] **Private to the player**
  A player can only list, load, read or delete their own saved games; no other player can reach them.
- [x] **Opponent names hidden**
  A saved game must not contain the opponent's player name; it is replaced by a neutral placeholder everywhere it appears, including in the stored battle log and in notes and findings. A restored game shows the placeholder where the opponent's name was; exact restore covers everything else. The player's own name is kept.
- [x] **Retention**
  In the hosted playmat, the system must delete a saved game within 7 days of 12 months passing since it was last saved or loaded. In the desktop app, saved games stay on the player's computer until the player deletes them.
- [x] **Desktop and hosted**
  Saving, listing, loading, deleting, the history and the summary must work in both the hosted playmat (stored privately per player) and the desktop app (stored on the player's own computer).
- [x] **List shows the count and how to delete**
  The list of saved games must open with how many games the player has saved and how to delete one or all of them.
- [x] **Privacy page**
  The privacy page must describe saved games: what is kept, that it is saved automatically when a review records a finding, where it is stored, that only the player can read it, how long it is kept, and how to delete it.
- [x] **Use recorded without content**
  In the hosted playmat, each save, load, delete and history read must be recorded in the service's usage records naming only the action, the player ID and the game ID (none for a history read), never with any of the game's content.

## Constraints

- A saved game must be one file per game that holds the complete game and both players' hands together; it must not be split across several stored objects or rely on re-importing the battle log to rebuild the deal (product decision: one self-contained file per game, and restores that cannot drift when the importer changes).
- In the hosted playmat, saved games must be kept in the service's existing private object store, as private objects, and players must be identified there only by their pseudonymous player ID, never by email address (existing storage and privacy practice).
- In the desktop app, saved games must be stored only on the player's own computer and must not be sent to the hosted service.
- The admin must not be able to read saved-game content, from the admin page or any admin tool (product decision: saved games are the player's own coaching history).
- Portable game records players already hold (pasted or kept outside the service) must still import, and the record format and its integrity check must stay unchanged (existing format players rely on).
- The server stores, restores and summarises games and findings; it must not judge plays itself. Verdicts and findings come only from the assistant (the product's standing "a playmat, not a rules engine" principle).
- Coaching guides are also offered to clients as static prompts with no account attached; those prompts must keep working and carry no player data (existing client contract).

## Acceptance Criteria

- [x] **Saved game is complete**
  After a game with two practice lines and three findings is saved, its saved file contains both players' starting hands, decks and prizes, every move on the main game and both practice lines, the three findings, and, for an imported game, the battle log and both decklists.
- [x] **Restore matches at every point**
  After saving a game and loading it in a new session, the board shown at each move of the main game and of each practice line, including both players' hands and prizes, is identical to the board shown at that move before saving.
- [x] **Restore survives an importer change**
  A game saved before a change to the battle-log importer that alters how that log would import still loads with the same moves and board as when it was saved.
- [x] **Played games restore**
  A game started on the playmat (not imported), saved and loaded in a new session, shows the same moves and board as before saving.
- [x] **Hidden cards stay hidden after restore**
  After loading a saved imported game, the player's view does not show the opponent's cards the log never revealed, and the assistant's full view marks those cards as assumed, exactly as before saving.
- [x] **Finding fields recorded and validated**
  Recording a finding with a category and verdict from the review guide's lists succeeds and the finding's category, verdict, decision, outcome, better line and principle are returned by the history; recording one with a category or verdict outside those lists fails with a message listing the allowed values, and nothing is recorded.
- [x] **Finding shows on the board**
  After a finding is recorded on a move, the board's timeline shows its text on that move and playback shows it as a caption.
- [x] **Finding triggers a save**
  After the assistant records the first finding on an unsaved game, that game appears in the player's saved games without the player asking; after a further finding on an already-saved game, loading it in a new session shows that finding with no explicit save.
- [x] **Save on request works for any game**
  Asking to save an imported game with no findings, and a played game with no findings, each makes the game appear in the saved list.
- [x] **No duplicates on re-save**
  Saving the same game twice, with a practice line added in between, leaves one entry in the saved list, and loading it shows the added practice line.
- [x] **List shows the details**
  The saved list shows, for each game, the save time, both decks or archetypes, the result if the game ended, and the number of findings.
- [x] **Load opens on the board**
  Loading a saved game replaces the current game, and the board link opened afterwards shows the loaded game.
- [x] **Delete removes games**
  After deleting one saved game it no longer appears in the list, the history or the guide summary, and loading it fails with a message that it does not exist. After deleting the whole history, the list is empty and the guide carries no summary.
- [x] **History filters**
  Asking the history for one category returns only findings of that category, each naming its game and move; the same holds for a verdict and for a matchup.
- [x] **Summary appears for players with findings**
  For a player with saved findings, the assistant starting a review or drill receives a summary listing their most frequent categories with counts and matchups and up to five most recent principles; for a player with none, it receives no summary and the guide text is the same as the static guide.
- [x] **Summary size is bounded**
  For a player with 500 saved findings, the summary the assistant receives is no longer than 2,000 characters.
- [x] **Players cannot reach each other's games**
  A second signed-in player cannot list, load, read the history of or delete the first player's saved games, by any game ID, and no admin page or admin tool shows or returns saved-game content.
- [x] **No opponent name in the file**
  A saved imported game's file does not contain the opponent's player name anywhere; the placeholder appears in its place in the log, notes and findings, and on the board after loading. The player's own name still appears.
- [x] **Old games expire**
  In the hosted playmat, a saved game last saved or loaded more than 12 months ago no longer appears in the list and cannot be loaded within 7 days of reaching 12 months, and one used within 12 months is kept. In the desktop app, an old saved game is still listed.
- [x] **Works on desktop**
  In the desktop app, saving, listing, loading, deleting, the history and the guide summary all behave as in the criteria above, with the saved files on the player's own computer.
- [x] **List shows the count**
  The saved-games list opens with the number of saved games and says how to delete one or all of them.
- [x] **Privacy page updated**
  The privacy page has a saved-games section stating what is kept, that it is saved automatically when a review records a finding, where it is stored, that only the player can read it, the 12-month retention and how to delete it.
- [x] **Usage records carry no content**
  In the hosted playmat, after a save, a load, a delete and a history read, the usage records hold four entries naming only the action, the player ID and (except the history read) the game ID, and none of them contains log text, card names, notes or findings.

## Technical Approach

- Save the playmat's own event history (the starting deal and every later event, all branches and notes) and restore by replaying those events; the import record travels alongside for portability.
- Give the saved-game file its own versioned format, separate from the portable game record, so the record stays a small text players can paste.
- Capture findings as optional structured fields on the existing note-adding tool rather than parsing the free-text "Finding (…)" convention; the note text shown on the board is derived from the fields.
- Put saving behind one small storage interface, with the hosted implementation following the pattern the import reports already use (including a periodic sweep for retention) and a local folder in the user's config directory for the desktop app.
- Deliver the history summary by appending it, per player, to the review and drill guide text when the assistant reads the guide, computed from saved findings rather than stored as prose; expose the full findings through a separate history tool.
- Reuse the name replacement the import reports already use to remove the opponent's name.
- Update the review, replay-drill and import guides so the assistant records findings with the structured fields, knows games are saved automatically, and can draw drill positions from saved games.

## Success Metrics

- Restore fidelity: 100% of saved games in the test corpus (every corpus battle log imported, played on with branches and findings, saved and reloaded) restore to identical boards at every event, apart from the opponent's name.
- Saving on request: within four weeks of release, at least one in five hosted players who import or play a game without a review saves one on request, measured from save events on games with no findings.
- Return use: within eight weeks, at least a quarter of hosted players with saved games load a saved game or read their history in a later session, measured from load and history-read events.
- Summary used: in at least 70% of sampled hosted review sessions where the player's summary names a recurring category that applies to the game, the assistant's review refers to it, judged by the developer reading the sampled sessions.
- No leaks: zero reported incidents of a player reaching another player's saved game or of an opponent's name in a saved game.

## Non-Goals

- Spaced-repetition drill scheduling, re-test intervals and a "drills due" list; that is a later spec built on these saved games.
- A web page or board panel for browsing saved games or findings; players reach them through the assistant.
- Sharing saved games with other players.
- Win-rate, matchup or ladder tracking; other tools already do this.
- Downloading or exporting the saved-game file outside the assistant.

