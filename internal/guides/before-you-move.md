---
name: before-you-move
description: Use when the player asks to practise their pre-move checklist or turn routine, or to be quizzed on a position.
---

# Before you move

Most lost games contain a turn where the player acted before checking the prize race and answering three questions. This guide practises asking them, in order, on a real board, until it is a habit. It checks answers; it does not hand them out.

## Choose a position

- Use the game open on the playmat: its current head, or ask which turn. Turns where the player was about to act with several options are best; turns with a recorded `Finding (` are good choices. When this guide ends with the player's history, prefer positions where their most frequent category was the mistake: `get_history` with that category finds them in saved games, and `open_saved_game` opens one. If no game is open and none is saved, ask the player to import one (a battle log, or a game record they saved) and stop.
- `rewind` to the start of that turn on a branch named `bym-t<N>-<seat>` (the turn and the player whose turn it is, e.g. `bym-t3-p1`). Name the turn as the timeline does, counting both players: "turn 3, your turn". Describe the position from the player's side (view `coach`): both boards with HP and damage, Tools, Energy, the player's hand, prizes each side, the Stadium.

## First, the race

Before the three questions, ask once for the position: "How many prizes does each side still need, and how many turns will each take, if both draw well?" The player names each side's remaining knockouts (a Mega Evolution Pokémon ex gives 3, any other Pokémon ex 2, most others 1), with the opponent at their best case. If the player is behind, the question for this turn is what line can still win, even an unlikely one, not just the best-looking attack.

## The three questions

Ask one at a time. Let the player answer before moving on, then check the answer against the board and `card_text`.

1. **Their turn: what dies, and for how many prizes?**
   Name the opponent's best attack next turn, apply the player's Weakness, and decide which of the player's Pokémon it knocks out and how many prizes that gives. Gust effects make every benched Pokémon reachable; a damaged multi-prize Pokémon on the Bench is one gust from a big prize turn.
2. **My kill: name the target, does the number reach?**
   Target HP: printed HP, plus HP Tools, minus Stadium or other HP effects. Damage: base, plus the attacker's boosts, then Weakness doubles, then Resistance subtracts. If it does not reach, do not swing for it and do not spend boosts trying.
3. **Can I act: is the attacker Active with its Energy?**
   Active already, or a switch effect (Switch, Air Balloon or another retreat cost reducer, already attached or in hand), and the Energy on it or going on this turn: one attachment, one retreat, one Supporter. Check attack locks ("can't use this attack next turn") and protection on the target too, as in the playable check of the `review-game` guide. If no, it is a setup turn: attach, bench, and save gusts and boosts.

Then: **spend last.** Gusts, boosts and hand-shuffling Supporters wait until all three questions have answers, and draw before committing an attachment unless the attachment enables the draw.

## Checking answers

- Verify each number against `card_text` and `get_state`. If the player's number is wrong, show the sum step by step in the damage order above.
- Count what the opponent could have from what is visible and proven; say "likely" for the rest. `sample_hidden` can show what a typical hand allows.
- When the player has answered all three, ask for the play. If it differs from what the answers imply, point at the question that disagrees.

## Session shape

Three to five positions, varied: at least one where the right answer is "setup turn", one where the opponent's reply is the deciding factor, and one where the player is losing the race and has to find an out. End with which question the player answered wrong most; that is the one to say aloud every turn in their next games. With the player's history, say how it lines up with the category their summary names most.
