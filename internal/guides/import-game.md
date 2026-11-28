---
name: import-game
description: Use when the player pastes a TCG Live battle log or a saved game record, or asks to import, load or replay a game.
---

# Import a game

The goal is a game on the playmat that is ready to review: the player's side exact, the opponent's side a complete, plausible 60, and a short triage so the player knows whether it is worth a full review.

## 0. Check the tools

This needs the tcgreplay MCP tools (`import_log`, `set_opponent_deck`, `get_profile`). If they are not available, say the playmat is not connected and stop. Do not reconstruct the game by hand.

If something else records results (a game ledger, a notes vault), let it do its part as usual. This guide only adds the playmat game.

## 1. Read the log first

Before importing, read the log yourself:

- **Who and what:** which seat is the player, the opponent's name, who went first, the result and how it ended (prizes, concession, deck-out, bench-out).
- **The opponent's archetype**, from the Pokémon they evolved and attacked with.
- **Mulligans and opening hands:** the player's is itemised; an opponent's mulligans reveal whole hands.

## 2. Build the opponent's list

Follow the `opponent-deck` guide to write a likely 60-card list for the opponent from what the log shows. Doing it before the import means the game is built complete in one step.

## 3. Import

If the player pastes a game record (JSON starting with `{` and containing `tcgreplay_record`) instead of a battle log, pass it to `import_log` as `log` exactly as pasted, with no other arguments, and skip step 2 and the list fixing in step 4: the record already holds both lists, the player's name and the seed, so the import rebuilds the identical game. If the import says the record was damaged, ask the player to copy it again unchanged from where they saved it, or to paste the original battle log.

Otherwise call `import_log` with:

- `log`: the battle log exactly as pasted.
- `opp_deck`: the list from step 2.
- `deck`: the player's list for this game, always. The playmat keeps no list between imports. Take it from wherever you keep the player's records, and confirm with them which list they played if you are not sure; otherwise ask for their TCG Live export.
- `id`: omit to get one from the date and opponent.

If `import_log` fails, fix what the error names (a missing decklist, the wrong player, text pasted before `Setup`) and try again. If it still fails and its error offers `report_import`, ask the player in one line whether to send the log to the developer, exactly as the error says, and call `report_import` only if they agree. Do not rebuild the game by hand either way.

## 4. Check the result

- **`report.problems`** lists log lines that could not be replayed. A few are tolerable; say which and what they affect (e.g. "Itchy Pollen's item lock is not shown"). Many mean the import is unreliable: tell the player rather than reviewing on top of it.
- **`warnings` starting "opponent list:"** mean your list disagreed with the log and was corrected. If they show a misread archetype, fix the list and call `set_opponent_deck` now, before anyone makes branches. Its result carries the updated record: offer that one in step 5, not the first.
- **"the assumed list conflicts with the log"** means the list could not be held to its counts. Fix the list the same way.
- Check the turns, prizes taken and winner against what you read in step 1.

## 5. Triage

Give the player a short summary:

- Result, opponent, archetype, turns, prizes taken each way.
- The opponent list you assumed: archetype and confidence, and that unseen cards are dealt from it.
- **Worth reviewing?** A loss that traces only to the draw (a lone Basic, no Supporter, a dead draw) is a deck-building question, not a review: say so and why. But opening decisions still count: which Basic went Active, what was benched, what an early search discarded. Otherwise name the two or three decision points that look most worth a rewind (for example the turn a prize race swung, or the earlier play that set it up).
- The game id, and that it is on the playmat with its timeline.
- How the game is kept. When the playmat offers `save_game`, say in one line that the game is saved by itself as soon as a review records a finding, or whenever they ask, and that a saved game reopens in a later chat with its branches and notes (`saved_games`, `open_saved_game`).
- The game record from the result (`record`), in a code block, exactly as returned (after a `set_opponent_deck` fix, the updated one). It is the way to share the game or keep it outside the playmat: if something keeps the player's records (step 0), save the record there with the game; otherwise the player can keep it in their notes. Pasted back later, it brings this exact game back, without the review's branches and notes (those are in a saved game). Without `save_game`, the record is the only way to keep the game. `get_record` returns it again at any time.

End with a short numbered choice of what to do next, and wait for the player to pick:

1. **Review the key decisions**: follow the `review-game` guide from the start. It takes the player through the two or three moments that decided the game, asking for their play before giving a verdict; a full turn-by-turn analysis is there on request.
2. **Practise a critical decision**: name the decision point you would start with ("turn 4, your turn: the Ultra Ball target"). If they pick it, or another turn, follow the `review-game` guide's "Practise a turn" step for that turn, without the full analysis first.
3. **Stop here**: offer to save the game (`save_game`, when the playmat has it); the record above also brings it back later.

Do not start judging plays until the player asks.
