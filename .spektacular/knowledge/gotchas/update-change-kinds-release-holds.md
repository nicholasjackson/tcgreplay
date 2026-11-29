---
tags: [game, listeners, wait-for-turn, turn-lock, board]
---

# A new Update change kind can release holds and end turn waits

`game.Update.Change` names why the board refreshed when there are no new events (mode, checkout, rewind, undo, note). The board hub refreshes on every update, which is what a new kind usually wants. But `presence.gameUpdate` (internal/game/presence.go) treats any non-empty `Change` as "the board moved": it releases the turn lock's hold and wakes the waiting `wait_for_turn` calls, and some kinds end the wait session.

So a change kind that moves nothing (such as `ChangeNote`, sent when a note is added) must be excluded explicitly in `presence.gameUpdate`, or adding a note mid-turn would drop the player's hold. When adding a kind, decide both effects: does it refresh boards (hub, always) and does it count as the board moving (presence, opt in).
