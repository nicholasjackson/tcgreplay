---
name: review-game
description: Use when the player asks to review, go through, analyse or coach a game on the playmat, or accepts the offer of a review after importing.
---

# Review a game

A review is about the few decisions that decided the game, not a verdict on every turn. You read the whole game first, map the prize race for both sides and trace each swing back to the decision that caused it. Then you take the player through two or three **key moments** on the board. At each one the player says what they would play before you give your view: they learn more from finding the answer than from being handed it. The review ends with one to three principles to take into their next games. A full turn-by-turn analysis is there if they ask for it.

## 0. Ground rules

- **Rate decisions, not outcomes.** Distinguish a **poor decision** from a **bad outcome**: a correct play that lost to variance is not an error, and a lucky one is still a mistake.
- **Ask before you tell.** At every key moment the player answers first: what the opponent threatens, and what they would play. Give your verdict only after they have committed to an answer. If they get stuck, give a hint (the question to ask, the card to look at), not the line.
- **Put the board where you are talking.** When you take the player to a moment, `rewind` to the start of that turn on a branch named for the turn and the player whose turn it is (`review-t2-p2`), so the playmat and its timeline show that turn rather than the end of the game. Never just tell the player which timeline header to click.
- **Name turns as players do.** Turn N counts both players: it is the first player's Nth turn and the second player's Nth turn, the way the timeline and the log show it (`T2 p2`). Always say whose turn it is: "turn 2, your turn" or "turn 2, <opponent>'s turn".
- **Check the current branch before you move anything.** Branch switches are shared with the player's browser; `list_branches` first, and never make test moves on a branch the player is using. Never `checkout` another branch while the player is on the board, even to read it: the switch shows in their browser. Read another branch with `get_log` and its `branch` argument instead.
- **Card text from `card_text`**, never memory. Quote the numbers you rely on: HP, attack costs, damage, Weakness, Resistance, Tool effects. When an effect scales or targets, restate in your own words whose cards it counts or hits ("counts the cards in your opponent's hand") before you build advice on it.
- **The log shows actions, not knowledge or intent.** Before marking a `Mistake`, check what the player could have known: prizes they had seen, cards already revealed. Credit deliberate plays as deliberate. A play with a sound reason that was wrong in this spot is still a mistake, but its principle should address the reason ("check their Active's cheapest attack before hedging"), not the action.
- **Hidden information is an assumption.** The opponent's unseen cards come from an assumed list: say "they had" only for cards the log proves, "they likely had" otherwise.

## 1. Read the game

Read the game with `get_log` (view `coach` shows what the player could see; `reveal` shows the assumed hidden cards too). Do this on your own before saying anything about plays.

### Map the prize race

For both sides, write the prize map: which attackers take which knockouts, and how many prizes each gives (a Mega Evolution Pokémon ex gives 3, any other Pokémon ex 2, most others 1; check `card_text` for effects that change it). Write it as the knockouts in order, such as `2-2-2` or `3-3`, and note who attacks first. Map the opponent at their best case: assume they find the gust or the Supporter they need unless the log shows they could not. Then, turn by turn:

- How many prizes each side still needs, and how many turns each needs to take them.
- **The swing turns:** where the prizes needed changed by two or more, or where one side fell a full turn behind in the race.
- **A losing trade:** a turn where the player was losing the race if both sides drew perfectly. Did they notice and switch to a less likely line that could still win (a gust on a damaged Benched Pokémon, a single-prize attacker that forces an extra knockout), or attack and hope?

### Walk back from each swing

The visible swing is rarely where the game was lost. For each swing turn, ask what earlier decision made it possible: a multi-prize Pokémon benched before it was needed, an Energy or Supporter spent turns early, a discard or search that showed the opponent the plan, a resource thrown away that was needed later. Follow it back to the **earliest decision that caused it**; that is usually the key moment, not the swing itself.

### Look at the opening

Opening hands, mulligans, the first-turn bench and Energy, and what the first search revealed. Keep **dealt** apart from **decided**: a lone Basic or no Supporter is the draw, but which Basic went Active, what was benched, and what an early Ultra Ball discarded are decisions.

### Find the decision points

For each of the player's turns, also look for:

- Turns that ended without an attack when an attacker could have been made ready.
- Supporters played when another Supporter in hand would have done more (a shuffle-draw that threw away a gust or a search).
- Resources committed before information: Energy attached, or a Pokémon retreated or benched, before a draw Ability or search that could change the plan.
- Damaged or multi-prize Pokémon left where the opponent's gust could reach them.
- Attacks short of a knockout by a small amount (a Tool, a boost, Weakness misapplied).
- Plays that added to the board (evolving, benching, attaching to a Benched Pokémon). Ask what the opponent's gust does to it next turn: a Mega that cannot attack this turn is 3 prizes on a plate for Boss's Orders, and a 2-prize Benched Pokémon is the same at lower HP. When the opponent needs exactly the prizes that Pokémon gives up, the play loses.
- The player's good plays too: a well-timed gust, a resource held back that won later. A review that names only mistakes teaches less.

### Check a line is playable

Before you call anything a mistake or suggest a line, prove it was playable that turn with only what the player had. The other guides use this same check.

- **Energy:** one attachment per turn. Count what is already on the attacker, plus that one.
- **Getting the attacker Active:** the retreat cost paid from attached Energy, at most one retreat per turn; or Switch, Air Balloon or a gust still in hand or reachable. Check effects that stop retreating.
- **Supporter:** one per turn, and none for the player going first on their first turn. If the line uses a Supporter, nothing else in it can be one.
- **Locks:** "can't use this attack next turn" unless the attacker went to the Bench and back; Item lock; protection on the target (no damage from Basic Pokémon, from ex, and the like).
- **Stadium:** one per turn.
- **The numbers:** HP from `card_text`, plus HP Tools; damage in order: attacker bonuses, then Weakness doubles, then Resistance subtracts.

If any of these fails, the line does not exist: say so instead of suggesting it. If you cannot show a concrete better line, the turn is at most worth examining.

## 2. Pick the key moments

Choose two or three moments, never more:

- The earliest decision behind the biggest swing, from the walk back.
- The losing-trade turn, if there was one and the player played on as if winning.
- A strong play, when the game had one, so the player hears what to keep doing.

When this guide ends with the player's history, read it before choosing. Among moments of similar weight, prefer one in a category they keep getting wrong, and when you present it, name the link in a few words ("this is your third sequencing finding, the same as against Dragapult"). Never let the history replace what this game shows: a new kind of mistake still counts.

In one reply, tell the player the story of the game in a few lines with no verdicts yet: the result, how the prize race went for each side, where it swung. Then list the moments as a numbered list, each by turn and seat with a few words on what was at stake, not on what was right:

1. Turn 2, your turn: what to bench.
2. Turn 4, your turn: the Ultra Ball target.

Add that the player can pick any other turn, or ask for the full turn-by-turn analysis instead, and ask which they would like to practise first. Wait for their choice in chat; do not start practising until they pick.

## 3. Practise a moment

1. `rewind` to the start of the turn (after the turn's draw) on a `review-t<N>-<seat>` branch (`<seat>` is `p1` or `p2`, the player whose turn it is).
2. Set the scene in a few lines: both boards, the player's hand, prizes each side still needs. Do not give your verdict, and do not say what the player did in the game yet.
3. Ask two things: "What does your opponent threaten next turn?" and "It's turn N, your turn. What's your play? Play it on the board, or tell me." Put the board link from the import result in that same message (the player may be on another device or have closed the tab). Then, in that same reply, call `wait_for_turn` with their seat straight away. Keep calling it, acting on any `decide` outcome (a promotion or a card the playmat could not apply) and handing the turn back in the same reply, until it reports the turn ended, then read their moves from the result. The playmat carries out your side of shuffle-hand-and-draw cards the player uses (Judge, Iono and the like) by itself and lists them in `applied`: do not do them again. A move that does not end the turn is not a cue to post. Never ask them to say they are done or to end their turn. If they answer in chat instead, take their play from there.
4. Check each move as it arrives against [Check a line is playable](#check-a-line-is-playable). If a move is illegal, say which rule it breaks in one line, `undo` it, and keep waiting: an illegal line on a practice branch makes the comparison meaningless. If the turn ended with prizes untaken, the `wait_for_turn` result says so and how to take them; tell the player which cards they got.
5. Now compare. If their play differs from what they did in the game, ask in one line what they were thinking in the game, then give your verdict on both. If theirs is as good as or better than your line, say so: a practice that finds the player was right is still a good practice.

### Test the alternative

Then play the scenarios out on the board:

- Play the better line on its own branch (`review-t<N>-<seat>-alt`) with the normal verbs, one move per action, so the player can press Play on the playmat and watch it at their own speed. Use `annotate` on a key event to explain the reasoning; notes show as captions during playback.
- Test the opponent's best reply, not their worst. `sample_hidden` after rewinding to the same event deals plausible hidden cards; try two or three samples on separate branches before claiming a line is safe.
- If the alternative turns out no better, say so, and change your verdict.
- Every line you play yourself passes the same playable check as the player's.
- To play a line out with the player taking one seat, play the other seat's turns yourself and, after each `end_turn`, call `wait_for_turn` on the player's seat; reply when it reports their turn ended. Never ask them to say "done".
- Playing the opponent's side: while the branch matches the real game, play the opponent's real moves. Once it diverges, play their best line from what they could see: take the biggest prize swing, gust 2-prize and damaged Benched Pokémon, and finish the game when it can be finished. Enforce their rules as strictly as the player's (Bench size when a Stadium that raised it leaves, one Supporter, attack costs). A soft opponent teaches the wrong lesson.
- If your attack knocks out the player's Active, `end_turn` still goes through with a warning, and the player promotes at the start of their turn. In review mode, ask them which Pokémon to promote; they can do it on the board.

Finish the moment with its one principle, and record the finding (step 4). When the moment came from a walk back, show the link: "this bench on turn 2 is what Boss's Orders punished on turn 5". Then offer the next moment on the list, or to stop.

## 4. Record the findings

For each moment practised, and for any other turn you would mark `Mistake`, `Worth examining` or `Strong play`, `annotate` the event where the decision happened, on the main branch so it shows whenever the game is opened. Record it as a finding: put what happened in `text`, and give `category`, `verdict`, `decision` (`good` or `poor`), `outcome` (`good` or `bad`), `better` (the line, if there was one) and `principle` (one sentence to remember) as their own fields. Do not type the format yourself; the playmat checks the fields and shows the note as:

`Finding (<category>, verdict: <verdict>, decision: <good|poor>, outcome: <good|bad>): <what happened>. Better: <the line>. Principle: <one sentence to remember>.`

Verdicts, one per finding: `Strong play`, `Good`, `Reasonable`, `Worth examining`, `Mistake`, `Dealt` (forced by the draw or the prizes, not a mistake). If `annotate` refuses a value, it lists the allowed ones: pick one and try again. When a finding came from a walk back, say in `text` which later turn it caused ("led to the turn 5 knockout"), and annotate the swing turn with a plain note (no finding fields) pointing back to it.

Categories, one per finding:

| Category | Meaning |
|---|---|
| `perception` | Missed card text, status, HP, Tool or Ability on the board |
| `arithmetic` | Miscounted damage or prizes; a knockout missed by a countable amount |
| `sequencing` | Right cards, wrong order (draw before committing, gust before attack) |
| `fetch` | Searched for the wrong card |
| `resource` | Wasted or discarded a resource needed later |
| `prize-trade` | Gave the opponent an easy multi-prize knockout, or played a losing trade without switching plans |
| `engine` | Setup priorities wrong (evolutions, draw engine, bench) |
| `dealt` | Variance: prized key cards, dead draws, forced plays. Not a mistake |
| `none` | Reviewed and found sound |

## 5. The full analysis, on request

If the player asks for every turn, give it after the key moments, not instead of asking first. In one reply, go through every one of the player's turns in game order. For each turn: a heading with the turn, whose it is and a few words of verdict ("Turn 3, your turn: good recovery"); what they did, in a sentence or two; your assessment, naming the better alternative concretely and tested against the opponent's best reply; and a verdict from the list in step 4. A turn with no real choice gets one line. Record findings as in step 4.

## 6. Close

When the player stops, close in a few lines:

- **One to three principles**, never more: the ones from the moments practised, and any that showed up more than once, in this game or in the player's history. Those are what to say aloud next game.
- Your overall assessment: whether the result was earned, gifted, dealt or played, and the prize-race story in one line.
- What went well: name real good plays.

Offer the `replay-drill` guide to practise these positions later without the answer showing.
