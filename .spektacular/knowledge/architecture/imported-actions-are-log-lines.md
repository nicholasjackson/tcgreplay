---
tags: [importer, battle-log, game]
---

# Imported games record battle-log lines, not playmat actions

An imported game's actions are not the playmat's verbs. The importer records each battle-log headline as one `store.Action` with `Kind: "log"`, the line itself (cut at 140 bytes) as its `Label`, and `Seat` set when the line starts with a player's name; turns are `Kind: "turn"` with the label `"<player>'s Turn"`. There are no `Kind: "attack"` actions with a `Source` attacker iid and no `EvDeclare` events, which only playmat verbs emit.

So anything that asks "what attacked" or "what was played" must handle both shapes: playmat games through action `Kind`/`Source` (or `EvDeclare`), imported games by reading the battle-log text in the labels (for example the attack line `"<player>'s <Pokémon> used <attack> on <player>'s <target> for N damage."`). Labels also carry the players' real names, which matters for anything that stores or shares them.

`game.Load` also picks the mode from the log header's `Source` (import gives review), so code that rebuilds a game from saved events must set the saved mode afterwards.
