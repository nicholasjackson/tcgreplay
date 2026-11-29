# TCG Replay: current coaching and analysis capabilities (code audit)

Scope: read-only audit of the repo at `/home/nicj/code/github.com/nicholasjackson/tcgreplay` (state on `main`, commit 82619a8, audited 2026-11-28). All sources are file:line references relative to that root. "Server" = Go MCP/playmat code; "assistant" = the connected LLM (Claude, ChatGPT, etc.) following guide text.

Headline framing, stated by the product itself: "It is a playmat, not a rules engine: you police legality, and the server only checks that cards are where you say they are" — [internal/mcpserver/server.go:104](internal/mcpserver/server.go). All coaching judgement (verdicts, damage maths, legality, probability, matchup reasoning) lives in guide text the assistant reads; the server supplies state, card text, hidden-information control, branching, sampling and a handful of advisory warnings.

## 1. MCP tools: inventory, inputs, and what analysis each enables

### Takeaway
There are 46 game tools plus `guide`, and 2 hosted-only tools (`get_account`, `report_import`). None of them computes analysis such as damage, legal lines, probabilities or evaluations. The analysis-relevant ones are state/log reads with three information views (`seat`/`coach`/`reveal`), branching (`rewind`/`checkout`/`list_branches`/`undo`), `annotate`, `sample_hidden`, `get_profile` (a deck-inference read, not a player profile), `card_text`, and `wait_for_turn`. The attack damage figure is supplied by the assistant, not computed.

### Cited Findings

**Registration and modes**
- All game tools register through `add`/`addQuiet` in `register()` — [internal/mcpserver/server.go:218-252](internal/mcpserver/server.go), [server.go:498-950](internal/mcpserver/server.go). `guide` (plus one MCP *prompt* per guide) is registered separately — [internal/mcpserver/guides.go:29-55](internal/mcpserver/guides.go).
- Hosted-only: `report_import` is added only when `ReportImport` is set (hosted with shared store) — [server.go:43-48, 76-78](internal/mcpserver/server.go); `get_account` only when `Account` is set (hosted) — [server.go:38-42, 79-81](internal/mcpserver/server.go), [internal/mcpserver/account.go:17-45](internal/mcpserver/account.go). In hosted mode, `import_log`, `new_game`, `set_opponent_deck` results also carry a board link — [server.go:106-126](internal/mcpserver/server.go).
- Read-only tool set (marked so clients do not prompt): ping, get_record, get_state, get_log, get_warnings, card_text, wait_for_turn, search_deck, look_top, list_branches, get_profile, guide, get_account — [internal/mcpserver/annotations.go:15-29](internal/mcpserver/annotations.go). "Replacing" (destructive) tools: new_game, import_log, set_opponent_deck — [annotations.go:34-38](internal/mcpserver/annotations.go).
- Play mode: the assistant acts only as its seat (default p2) and only on its turn; review mode: either seat may act — [server.go:92-93, 266-285](internal/mcpserver/server.go). Write results in play mode are redacted so they never name cards the assistant's seat cannot see — [server.go:1008-1022](internal/mcpserver/server.go).

**Game management / reading tools (analysis-relevant)**
| Tool | Purpose and inputs | Analysis it enables | Source |
|---|---|---|---|
| `import_log` | Import a TCG Live battle log (`log`, `deck` required, `opp_deck` optional, `me`, `id`) or restore a saved record. Owner at p1, opponent p2, review mode. Returns `report` (summary, `observed` floor counts, `problems`), `warnings`, `record` | Reconstructs the full game as an event tree to review | [server.go:329-335, 515-523](internal/mcpserver/server.go) |
| `set_opponent_deck` | Rebuild imported game with an assumed opponent 60 (`deck`, `discard_branches`) | Hidden cards dealt from assumed list; reconciled with log-proven floors | [server.go:341-344, 524-532](internal/mcpserver/server.go) |
| `get_record` | Portable JSON record (log, both lists, name, seed) | Re-import identical game later | [server.go:533-539](internal/mcpserver/server.go) |
| `new_game` / `start_game` / `mulligan` / `place_active` | Fresh game from two decklists; auto-mulligans no-Basic hands | Play-a-game workflow | [server.go:504-514, 632-648](internal/mcpserver/server.go) |
| `set_mode` | play vs review | Gate for `reveal` view and `sample_hidden` | [server.go:540-549](internal/mcpserver/server.go) |
| `get_state` | Board through a view: `seat`, `coach` (player's hand + public board), `reveal` (everything, review only) | Position description with HP, HP left, damage, damage this turn, conditions, entered-turn, prizes left, hand/deck counts | [server.go:354-357, 552-569](internal/mcpserver/server.go); [internal/state/view.go:14-60](internal/state/view.go) |
| `get_log` | Branch events as text lines (`since`, `view`, `branch`), default `reveal` in review mode; annotations print under their line with "✎" | Turn-by-turn reading; read another branch without moving the player's board | [server.go:358-362, 570-596](internal/mcpserver/server.go); [internal/game/reads.go:128-165, 212](internal/game/reads.go) |
| `get_warnings` | Invariant violations + soft rule warnings for current turn | Advisory legality check (see section 3) | [server.go:597-607](internal/mcpserver/server.go); [internal/game/reads.go:449-453](internal/game/reads.go) |
| `card_text` | Card text by TCGdex id or iid (refuses hidden cards) from the game's pinned card snapshot | Quote HP, attacks, cost, damage, weakness, resistance, retreat, effects | [server.go:367-369, 608-629](internal/mcpserver/server.go); [internal/cards/cards.go:144-184](internal/cards/cards.go) |
| `list_branches` | Branches with head, turn, turn seat, last action label, draws_like_main flag | Navigate alternative lines | [server.go:855](internal/mcpserver/server.go); [internal/game/reads.go:626-656](internal/game/reads.go) |
| `rewind` | New branch at `event_id` (`name`, `draws_like_main` to repeat main's draws) | Replay a position / test alternatives; nothing deleted | [server.go:482-487, 862-878](internal/mcpserver/server.go) |
| `undo` | Step current branch back n moves (playmat moves only, not imported events) | Retract illegal practice moves | [server.go:879](internal/mcpserver/server.go) |
| `checkout` | Switch to existing branch | Compare lines (guides warn this moves the player's browser) | [server.go:488-491, 890-904](internal/mcpserver/server.go) |
| `get_profile` | For a seat (default opponent): stored assumed list with log-proven minimums, plus `seen_so_far` (most copies seen at once by current head) | Opponent-deck inference evidence; NOT a player/history profile | [server.go:907-917](internal/mcpserver/server.go); [internal/game/infer.go:14-24, 74-86](internal/game/infer.go) |
| `sample_hidden` | Redeal the opponent's hidden cards (hand, deck order, prizes) at the branch head from an assumed list (`deck`, `seat`, `seed`); review mode only | Test a line against several plausible opponent hands (Monte-Carlo-style by hand, one sample per call) | [server.go:336-340, 918-937](internal/mcpserver/server.go); [internal/game/infer.go:88-143](internal/game/infer.go) |
| `annotate` | Attach a free-text note to an event (`event_id`, `text`) | Records review findings on the timeline; shown as captions in playback | [server.go:492-495, 939-949](internal/mcpserver/server.go) |
| `wait_for_turn` | Long-poll (~15 s) for the player's moves after handing them a turn; returns their log, `cards` the player used with text, `applied` effects (Judge/Iono-type auto-applied to assistant side), `decide` outcomes (promote / answer card), untaken-prize notice | Drives practice turns, drills, play mode | [server.go:363-366, 776](internal/mcpserver/server.go); [internal/mcpserver/wait.go:13-69, 84-120, 225-241](internal/mcpserver/wait.go) |
| `guide` | List guides or return one guide's text | Loads coaching workflow | [internal/mcpserver/guides.go:29-43](internal/mcpserver/guides.go) |
| `ping` | Liveness | — | [server.go:499](internal/mcpserver/server.go) |

**Board verbs (state changes; no analysis):** draw, bench, evolve, attach, play_trainer, use_ability, retreat, switch, attack, knock_out, take_prize, set_condition, place_damage, end_turn, end_action, search_deck, look_top, shuffle, coin_flip, move, reveal, add_effect, remove_effect — [server.go:649-854](internal/mcpserver/server.go).
- `attack` takes `damage`: "damage to put on the target after Weakness and Resistance" — i.e. the assistant computes the number; the server only places it — [server.go:416-421, 705-717](internal/mcpserver/server.go); [internal/game/verbs.go:712-746](internal/game/verbs.go).
- `add_effect` records a free-text lingering effect ("Items locked") with optional expiry turn/seat; the server does not enforce it — [server.go:470-477, 841](internal/mcpserver/server.go).

**Hosted-only tools**
- `report_import`: after a failed battle-log import and the player's consent, saves log/decklists/error for the developer (names replaced, deleted after 14 days) — [internal/mcpserver/report.go:27-70](internal/mcpserver/report.go).
- `get_account`: returns an opaque account ID (OpenAI profile tool) — [internal/mcpserver/account.go:15-45](internal/mcpserver/account.go).

### Inferences
- The server's analysis primitives are "information plumbing" (views, branches, samples, card text), not evaluators. Every coaching judgement in the tool layer is delegated to the LLM.
- `get_profile` is named like a player profile but is a deck-inference read about one seat in the open game; there is no tool that reads player history.
- `sample_hidden` gives one random realisation per call; any "how often does this line work" estimate must be built by the assistant from a handful of manual samples (the guide suggests "two or three") — no counting or frequency output.

### Gaps
- I did not verify the claim in the `annotate` description that a note shows "as a toast" in the browser: no annotation-driven toast was found in `web/src/lib/ws.js` or `store.svelte.js`; notes are rendered in the timeline and playback captions (see section 5).

## 2. Guides: workflows, taxonomy, verdicts, finding format, and coverage of coaching topics

### Takeaway
Seven guides (embedded markdown, 397 lines total) define all coaching behaviour: import-game, opponent-deck, review-game, replay-drill, before-you-move, numbers-drill, play-game. Review-game supplies a 6-level verdict scale, a 9-category mistake taxonomy, a structured `Finding (...)` annotation format, a "check a line is playable" legality checklist and a damage order. Prize-trade/gust exposure, sequencing ("spend last", draw before commit), damage maths and hidden-information hygiene are covered explicitly; probability/outs counting, resource counting (deck/discard thinning, Energy/Supporter counts left), prize mapping as a planned sequence, and matchup/game-plan planning are covered only lightly or not at all.

### Cited Findings

**Guide set and loading**
- Order: play-game, import-game, opponent-deck, review-game, replay-drill, before-you-move, numbers-drill; embedded via `go:embed` — [internal/guides/guides.go:12-17](internal/guides/guides.go). Line counts: review-game 109, opponent-deck 67, import-game 64, play-game 46, replay-drill 42, before-you-move 36, numbers-drill 33 (wc -l).
- Server instructions list each guide's trigger and tell the assistant to read the guide first — [server.go:86-117](internal/mcpserver/server.go). A plugin skill `tcgreplay-coach` repeats core rules (judge on what the player knew, name good decisions, keep known vs assumed cards apart, annotate) — [plugin/skills/tcgreplay-coach/SKILL.md:16-29](plugin/skills/tcgreplay-coach/SKILL.md).

**review-game** ([internal/guides/review-game.md](internal/guides/review-game.md))
- Two parts: a turn-by-turn analysis of every player turn, then player-chosen practice by replaying positions — [review-game.md:8](internal/guides/review-game.md).
- Ground rules: "Rate decisions, not outcomes" (poor decision vs bad outcome) — [:12]; put the board at the turn on a `review-tN-pX` branch — [:13]; name turns as "turn 2, your turn" — [:14]; check branch before moving, never checkout while player is on board — [:15]; card numbers from `card_text`, restate whose cards a scaling effect counts — [:16]; "The log shows actions, not knowledge or intent": check what the player could have known (seen prizes, revealed cards), ask why in one line if a play looks odd, credit deliberate plays — [:17]; hidden info is an assumption: "they had" only for log-proven cards — [:18].
- Decision-point checklist when reading the game (get_log `coach` or `reveal`) — [:22-30]:
  - turns ending with no attack when an attacker could have been readied;
  - wrong Supporter choice (shuffle-draw threw away a gust/search);
  - resources committed before information (Energy/retreat/bench before a draw Ability or search) — sequencing;
  - damaged or multi-prize Pokémon left in gust range — gust exposure;
  - prize-race swings of two or more — prize trade;
  - attacks short of a KO by a small amount (Tool, boost, Weakness misapplied) — damage math;
  - board additions evaluated against the opponent's gust next turn ("a Mega that cannot attack this turn is 3 prizes on a plate for Boss's Orders"; "When the opponent needs exactly the prizes that Pokémon gives up, the play loses") — prize mapping/gust exposure.
- "Check a line is playable" (shared by other guides) — [:32-43]: one Energy attachment per turn; getting the attacker Active (retreat cost from attached Energy, one retreat, Switch/Air Balloon/gust); one Supporter, none for first player turn 1; locks (attack "can't use next turn", Item lock, protection effects); one Stadium; numbers: HP + HP Tools, damage = attacker bonuses → Weakness doubles → Resistance subtracts. "If you cannot show a concrete better line, the turn is at most worth examining" — [:43].
- Per-turn output: heading with verdict words, what they did, assessment naming the concrete alternative "Test the alternative against the opponent's best reply before you recommend it" — [:47-51].
- **Verdict scale** (6): `Strong play`, `Good`, `Reasonable`, `Worth examining`, `Mistake`, `Dealt` — [:52]. Closing summary: whether the result was "earned, gifted, dealt or played", what went well, any principle repeated more than once — [:54].
- **Finding annotation format** for each `Mistake`, `Worth examining` and `Strong play`, on the main branch — [:58-60]:
  `Finding (<category>, decision: <good|poor>, outcome: <good|bad>): <what happened>. Better: <the line>. Principle: <one sentence to remember>.`
- **Mistake taxonomy** (9 categories, one per finding) — [:62-74]: `perception` (missed card text, status, HP, Tool or Ability), `arithmetic` (miscounted damage or prizes; KO missed by a countable amount), `sequencing` (right cards, wrong order), `fetch` (searched wrong card), `resource` (wasted/discarded a resource needed later), `prize-trade` (gave an easy multi-prize KO), `engine` (setup priorities: evolutions, draw engine, bench), `dealt` (variance; not a mistake), `none` (sound).
- Practice: numbered list of turns to practise; wait for the player's pick — [:76-83]. Practise a turn: rewind after the turn's draw, set the scene incl. "what the opponent threatens next turn", ask for their play, `wait_for_turn`, check each move against the playable check, `undo` illegal moves — [:85-91]. Compare with the analysis line; "a practice that finds the player was right is still a good practice" — [:91].
- Test the alternative: play the better line on `-alt` branch one move per action for playback; `annotate` reasoning; "Test the opponent's best reply, not their worst. `sample_hidden` … try two or three samples on separate branches before claiming a line is safe"; change the verdict if the alternative is no better — [:93-100]. Opponent policy once the branch diverges: "take the biggest prize swing, gust 2-prize and damaged Benched Pokémon, and finish the game when it can be finished… A soft opponent teaches the wrong lesson" — [:102].
- Close: sum up turns practised and principles; offer replay-drill — [:105-109].

**replay-drill** ([internal/guides/replay-drill.md](internal/guides/replay-drill.md))
- Puzzles come from `Finding (` annotations in the open game; "Findings last only for the session: a game just restored from its record has none until it is reviewed again" — [:13]. Prefer `decision: poor`; filter by category if the player names one; avoid repeats in a session — [:14].
- Rewind to the turn start on `drill-<game>-tN-pX` so the annotation is not visible; never quote the finding; describe with `coach` view, never `reveal` — [:19-21].
- Compare: legality, numbers, gust exposure; then vs the finding's better line: Found it / Different but sound (offer to update the finding) / Missed it (play better line on fresh branch) — [:31-37]; `sample_hidden` if the answer depends on hidden cards — [:38].
- Keep score: puzzles tried/found/missed and the most-missed category, which "is what to drill next" — [:40-42]. Tally is in chat only; not persisted.

**before-you-move** ([internal/guides/before-you-move.md](internal/guides/before-you-move.md))
- Practises a three-question pre-move routine on real positions (`bym-tN-pX` branch, coach view) — [:12-13].
- Q1 "Their turn: what dies, and for how many prizes?" incl. Weakness and gust reach to damaged multi-prize benchers — [:19-20]. Q2 "My kill: name the target, does the number reach?" with HP = printed + HP Tools − Stadium effects and damage order — [:21-22]. Q3 "Can I act: is the attacker Active with its Energy?" incl. one attachment/retreat/Supporter, locks; if no, it is a setup turn — [:23-24]. Then "spend last": gusts, boosts and hand-shuffling Supporters wait; "draw before committing an attachment unless the attachment enables the draw" — [:26].
- Opponent resources: "Count what the opponent could have from what is visible and proven; say 'likely' for the rest. `sample_hidden` can show what a typical hand allows" — [:31].
- Session: 3–5 positions, at least one "setup turn" answer and one where the opponent's reply decides; end with the question answered wrong most — [:34-36].

**numbers-drill** ([internal/guides/numbers-drill.md](internal/guides/numbers-drill.md))
- Questions from the open game's two decks via `get_profile` and `card_text`; prefer cards that decided the game — [:12-13]. Note: the guide says use `get_profile` for "the player's deck" — get_profile returns the stored assumed list for a seat (see section 1).
- Three types: Recall (one number), Threshold (least damage that KOs X with a Tool), Swing (scenario with modifiers, Weakness, Resistance: KO yes/no) — [:14-17].
- Damage order: base (incl. scaling) → attacker boosts → Weakness doubles (or adds) → Resistance subtracts, then damage-reduction effects → compare with remaining HP (printed + HP Tools − Stadium effects − existing damage) — [:21-27]. Traps to ask about: effects ignoring W/R, ex-only, Active-only — [:29].
- 5–10 questions; score and most-missed card/rule — [:31-33].

**play-game** ([internal/guides/play-game.md](internal/guides/play-game.md))
- Separates coach and opponent roles; the opponent plays only on its own seat view — [:8]. If sub-agents are available, each opponent turn is played by a fresh sub-agent given only the opponent decklist, a play-style brief (archetype, game plan, aggressiveness), `get_state` view `seat` only — [:18-25].
- Police legality on both sides (one Energy, one retreat, one Supporter, one Stadium, locks, protection) — [:36]; Item/Ability discard costs warn when unpaid — [:37]. Coaching during the game only when asked — [:44-46]. Offers review-game at game over — [:42].

**import-game** ([internal/guides/import-game.md](internal/guides/import-game.md))
- Read the log first: seat, opponent, who went first, result and how it ended, opponent archetype, mulligans/opening hands — [:18-22]. Build the opponent list via opponent-deck before importing — [:24-26]. Check `report.problems`, "opponent list:" warnings, turns/prizes/winner — [:41-46].
- **Triage**: result, archetype, turns, prizes each way; "Worth reviewing?" — games lost to the opening hand (lone Basic, no Supporter, dead draw) "belong in the deck-building bucket, not the review queue"; otherwise name 2–3 decision points (e.g. the turn a prize race swung) — [:48-54]. Give the record and say branches/notes last only for the session — [:56]. Offer analyse / practise one decision / stop — [:58-64].
- If something else records results (a game ledger, a notes vault), "let it do its part as usual" — [:14]. i.e. result logging is explicitly out of scope for the playmat.

**opponent-deck** ([internal/guides/opponent-deck.md](internal/guides/opponent-deck.md))
- "Code handles the constraints and the dealing; you supply the judgement" — [:8]. Evidence: `report.observed`/`profile.observed` hard floors, log actions, mulligan reveals, opponent name/date for format — [:12-14]. Name archetype from signature cards with a confidence — [:18]. Write a 60 from a typical list: floors, ≤4 copies except basic Energy, one ACE SPEC, viable evolution lines, exactly 60 — [:22-27]; deck-building heuristics (staples at 3–4, true one-ofs, ~10–14 Supporters, 6–12 Energy, 12–20 Pokémon, 4-3-2/3-2-2 Stage 2 lines) — [:29-35]. Report list as proven / typical / guessed — [:63].

**Coverage of specific coaching topics (by guide text, all assistant-judged)**
- Sequencing: category `sequencing` [review-game.md:68]; "resources committed before information" [review-game.md:26]; "spend last … draw before committing an attachment" [before-you-move.md:26].
- Prize mapping / prize trade: category `prize-trade` [review-game.md:71]; prize-race swings ≥2 [review-game.md:28]; gust next turn against what the board adds, "When the opponent needs exactly the prizes that Pokémon gives up, the play loses" [review-game.md:30]; Q1 "what dies, and for how many prizes" [before-you-move.md:19-20]. No guide asks for an explicit whole-game prize map (planned sequence of KOs to take 6) for either side.
- Resource counting: category `resource` (wasted a resource needed later) [review-game.md:70]; Energy/Supporter/retreat-per-turn limits [review-game.md:36-40]. No guide asks the assistant to count remaining deck contents (e.g. Energy/Supporters/gusts left in deck, discard-recovery available) or deck-out risk.
- Damage math: playable-check numbers [review-game.md:41]; before-you-move Q2 [:21-22]; numbers-drill damage order [:21-27]; category `arithmetic` [review-game.md:67].
- Probability / outs: only qualitative — `sample_hidden` "two or three samples" [review-game.md:98]; "`sample_hidden` can show what a typical hand allows" [before-you-move.md:31]. No guide mentions outs counting, draw odds, hypergeometric reasoning, or prize-card odds (search of `internal/` and `web/src/` for "probabilit", "hypergeom", "odds", "outs" found no such content; "Outs" hits were only "Knock Outs").
- Hidden information: "they had" vs "they likely had" [review-game.md:18], [opponent-deck.md:63]; check what the player could have known incl. prizes seen [review-game.md:17]; drills use `coach` view only [replay-drill.md:21]; opponent sub-agent sees only seat view [play-game.md:18-27].
- Gust exposure: [review-game.md:29-30], [before-you-move.md:20], [replay-drill.md:32], opponent policy "gust 2-prize and damaged Benched Pokémon" [review-game.md:102].
- Matchup planning: only archetype identification for list-building [opponent-deck.md:16-18], "the archetype, its game plan" in the opponent sub-agent's brief [play-game.md:21], and triage of opening-hand losses into a deck-building bucket [import-game.md:54]. No guide asks the assistant to state a matchup game plan (who is favoured, key threats, which attacker to lead with, prize-map plan) at the start of a review, or to evaluate the player's game plan against the matchup.
- Not covered by any guide: mulligan/opening-hand decisions as review items (beyond triage), deck-building review, time/tempo management, tournament/best-of-three considerations, emotional/tilt coaching, setup turn-1 bench planning as a named category beyond `engine`.

### Inferences
- The taxonomy and verdict system are a structured coaching rubric, but compliance is entirely up to the LLM: the server does not parse or validate the `Finding (` format (annotate takes free text — [server.go:492-495](internal/mcpserver/server.go)).
- The guides focus heavily on single-turn tactics (KO numbers, gust reach, sequencing within a turn) and less on multi-turn strategy (prize map across the game, resource budgeting, matchup plan).

### Gaps
- No usage data exists in the repo to say how consistently assistants follow the rubric.

## 3. Game engine: tracked facts, automatic analysis, warnings, legality

### Takeaway
The engine tracks the full board (all 120 cards, zones, ordered decks, prizes, damage, conditions, Tools/Energy, lingering effects, who knows which hidden card) and enforces card-location integrity. Automatic computations are limited to: max HP incl. HP Tools (regex), HP left, damage taken this turn, a "knock it out" hint when damage ≥ HP, a name-based prize-value reminder (1/2/3), prizes owed vs taken per turn (blocks end_turn), game-over detection (all prizes / no Pokémon in play), and a short list of soft rule warnings. It does not compute attack damage, Weakness/Resistance, legal moves, KO availability, outs, or any evaluation; legality checks are advisory.

### Cited Findings

**State tracked**
- Per side: ordered deck (index 0 top), prize slots, hand, discard, Lost Zone, Active stack, Bench stacks — [internal/state/state.go:21-33](internal/state/state.go). Stack view: Pokémon, Energy, Tools, damage, damage this turn, HP, HP left, conditions, entered turn — [internal/state/view.go:26-39](internal/state/view.go).
- Hidden-information tracking: per-card known-to-seat bitmask; `KnownTo`/`KnownBy` — [state/state.go:157-173](internal/state/state.go). Face-down card known from a reveal shows a `known` name; "knowledge lapses when the card leaves the hand" — [state/view.go:20-23](internal/state/view.go). Card `basis` tags (`observed` from the log vs `reference` from the assumed list) — [state/view.go:19](internal/state/view.go); [internal/importer/importer.go:25-27, 613, 660](internal/importer/importer.go).
- Hidden-information audit: reads such as search_deck/look_top "add to the hidden-information audit" — [internal/mcpserver/annotations.go:10-12](internal/mcpserver/annotations.go); `g.audit(...)` on log reads — [internal/game/reads.go:215](internal/game/reads.go).
- Lingering effects are free text with optional expiry — [server.go:470-477](internal/mcpserver/server.go).

**Automatic computations (server-side)**
- Max HP = printed HP + Tool HP via regex on Tool text ("gets +N HP"), unknown conditions treated as unmet — [internal/game/game.go:517-545](internal/game/game.go); HP left = HP − damage in views — [state/view.go:163-171](internal/state/view.go).
- KO hint: when damage ≥ HP after `attack`/`place_damage`, warning "... has X damage and Y HP: knock it out" (the KO itself is a separate `knock_out` call) — [internal/game/verbs.go:748-764](internal/game/verbs.go).
- Prize value by name: 3 for "Mega … ex", VMAX, V-UNION; 2 for ex/EX/GX/V/VSTAR; else 1 — "A reminder, not a rule" — [verbs.go:803-823](internal/game/verbs.go).
- Prizes owed: per turn, each KO owes its prize value to the other side; prizes taken pay it; `end_turn` refuses while owed (unless `force`) — [verbs.go:249-253, 292-396](internal/game/verbs.go); untaken prizes after the player's turn are surfaced by `wait_for_turn` — [internal/mcpserver/wait.go:225-241](internal/mcpserver/wait.go).
- Empty Active with Bench: `end_turn` refuses (except opponent's empty Active after the assistant's attack, which warns) — [verbs.go:236-248](internal/game/verbs.go).
- Game over: a side with all prizes taken, or a side with no Pokémon in play — [internal/state/state.go:130-155](internal/state/state.go); "Game over: X wins (...)" warning on the write that causes it — [internal/game/game.go:436-438](internal/game/game.go). Deck-out at turn-start draw only warns "deck is empty (they lose)" — [verbs.go:272](internal/game/verbs.go); it is not in `Winner()`.
- Auto-applied opponent effects: the playmat parses effect text by grammar (no card names) and applies the shuffle-hand-and-draw family (Judge, Iono, Marnie, Red Card, Reset Stamp, Unfair Stamp, Roxanne, Special Red Card) to the assistant's side, recognising two use conditions (KO last turn; opponent prizes ≤ N) — [internal/game/effects.go:11-58, 83-113](internal/game/effects.go); [internal/game/applied.go:25-100](internal/game/applied.go).
- Unpaid hand-discard costs (Ultra Ball-style) warn on close — [internal/game/game.go:643-649](internal/game/game.go).

**Warnings (advisory, never blocking) — complete list found**
- Invariants: unknown card, card on wrong side, card missing/duplicated, seat not holding 60, attachments without a Pokémon, Stadium spot > 2 cards — [internal/state/invariants.go:47-97](internal/state/invariants.go).
- Per-turn: >1 Energy attached from hand, >1 Supporter, Supporter on turn 1 by first player, >1 Stadium, >1 retreat, Bench over limit (5, or 8 with an expanding Stadium detected by regex) — [internal/game/reads.go:457-521, 597-624](internal/game/reads.go).
- Setup: Trainer/attach/evolve/Ability/retreat/attack during setup — [reads.go:523-564](internal/game/reads.go). Stadium pair warnings — [reads.go:580-595](internal/game/reads.go).
- Verb-time: placing non-Basic — [verbs.go:159-162]; mulligan counts and extra-draw entitlement — [verbs.go:65-70]; evolving a Pokémon that came into play/evolved this turn, evolving on a player's first turn, wrong evolves-from — [verbs.go:425-431]; second Tool — [verbs.go:468]; same-name Stadium already in play — [verbs.go:595]; using opponent's Ability / unknown Ability name — [verbs.go:630-635]; retreat Energy ≠ Retreat Cost, Asleep/Paralyzed retreat — [verbs.go:668-671]; attack on first player's turn 1, unknown attack name — [verbs.go:725-731]; Special Condition on a non-Active — [verbs.go:781]; KO prize reminder — [verbs.go:805]; empty deck draw — [game.go:252]; draws_like_main mismatch — [game.go:306-309] (all [internal/game/verbs.go](internal/game/verbs.go) / [internal/game/game.go](internal/game/game.go)).

**Not checked by the server (left to the assistant)**
- Attack Energy cost, attack damage, Weakness/Resistance, damage modifiers, protection effects, Item lock / ability lock enforcement, "can't attack next turn" locks, Special Condition checkups, legal targets, gust legality. Evidence: `attack` takes the final damage figure from the caller [server.go:420](internal/mcpserver/server.go) and only warns on an unknown attack name [verbs.go:728-735](internal/game/verbs.go); effects are free-text records [server.go:841](internal/mcpserver/server.go); product statement "you police legality" [server.go:104](internal/mcpserver/server.go).

**Importer**
- Parses TCG Live log lines (coin toss, opening hands, mulligan reveals, plays, attaches, evolves, retreats, switches, attacks with damage, damage counters, healing, conditions, KOs, prizes, discards, shuffles, reveals, coin flips, win reasons) — [internal/importer/handlers.go:25-700](internal/importer/handlers.go).
- Report: me, opponent, coin toss winner, went first, turns per seat, total turns, prizes taken per seat, winner, end reason, mulligans, `observed` opponent floors, problems, warnings — [internal/importer/replay.go:25-41](internal/importer/replay.go).
- The log's "Damage breakdown:" block is a no-op for display; it is read only to check which Pokémon held a credited Tool — [handlers.go:686, 905-913](internal/importer/handlers.go). The breakdown is not surfaced as analysis.
- Opponent inference: `infer.Gather` folds events to get the most copies of each card seen at once (floors); `Reconcile` raises counts/adds cards; `Sample` assigns identities to hidden cards uniformly from the list minus visible cards, with prize-card constraints from evidence — [internal/infer/infer.go:1-3, 45-60, 94-98, 142-147](internal/infer/infer.go).

### Inferences
- "Is there any automatic analysis?" — only bookkeeping-level: HP left, KO-threshold hint, prize value/debt and game-over. There is no damage calculator, no KO-availability search, no prize-map projection, no probability engine and no position evaluation.
- The prize-value rule is name-suffix based, so cards with prize-altering effects (or newer mechanics) produce a wrong reminder; the code comments acknowledge this ("effects can change how many are taken").

### Gaps
- Not audited: exact accuracy/coverage of the importer on real logs (test corpus exists under `testdata/` and `internal/game/corpus_test.go` but was not run).

## 4. Profiles / history / persistence across games

### Takeaway
There is no cross-game persistence of findings, no player profile, no recurring-mistake tracking, no records/stats/win rates. Games, branches and annotations live in memory for the session (hosted: dropped after 60 min idle by default). The only portable artefact is the game record (log, decklists, name, seed), which deliberately excludes branches, notes and findings. `get_profile` returns an assumed deck list and seen-card counts for one seat in the open game.

### Cited Findings
- "Nothing is persisted; a game lasts only as long as the process" — [internal/store/store.go:1-4](internal/store/store.go). Hosted: "one game manager and board server per signed-in Google account … Everything is in memory" — [internal/usergames/usergames.go:1-3](internal/usergames/usergames.go); idle drop default 60 minutes (`TCGREPLAY_IDLE_TIMEOUT`) — [cmd/tcgreplay/main.go:207-208](cmd/tcgreplay/main.go).
- Record format: version, me, seed, deck, opp_deck, log, check; "Branches, notes and findings are deliberately not part of it" — [internal/game/record.go:21-50](internal/game/record.go).
- Guides confirm session-only findings: "Findings last only for the session: a game just restored from its record has none until it is reviewed again" — [internal/guides/replay-drill.md:13](internal/guides/replay-drill.md); "Branches and notes made during the review are not in it and last only for this session" — [internal/guides/import-game.md:56](internal/guides/import-game.md).
- `get_profile` returns `{seat, profile (assumed list incl. observed minimums, archetype, opponent), seen_so_far}` — [internal/game/infer.go:14-24, 74-86](internal/game/infer.go); [internal/infer/infer.go:15-34](internal/infer/infer.go).
- Results logging is delegated outside the playmat: "If something else records results (a game ledger, a notes vault), let it do its part as usual" — [internal/guides/import-game.md:14](internal/guides/import-game.md). The playmat "keeps no list between imports" — [import-game.md:36](internal/guides/import-game.md).
- Drill tallies (found/missed, most-missed category) and before-you-move "question answered wrong most" are reported in chat only — [replay-drill.md:40-42](internal/guides/replay-drill.md), [before-you-move.md:34-36](internal/guides/before-you-move.md).
- Search of `internal/` and `web/src/` for win rate / recurring / matchup found no implementation.

### Inferences
- Any longitudinal coaching (recurring mistake categories, progress over time, matchup win rates) currently depends on the assistant's own memory or an external tool; the server provides nothing across games.

### Gaps
- None material.

## 5. Web board: what the player sees

### Takeaway
The board is a live playmat (Svelte) with a turn-grouped timeline (annotations inline), per-turn prizes-left rail, rewind/play-from on any line or half-turn, animated playback with captions that include notes, a branch picker, play/review mode and "Reveal all" toggles, a warnings pill, prize reminders toggle, game-over banner, card text zoom, and an attack panel with manual ×2 Weakness / −30 Resistance toggles and a "enough to Knock Out" note. There is no findings list, prize map, stats view, or analysis panel; players cannot add annotations from the board.

### Cited Findings
- Timeline: every event on the current branch grouped by turn and half-turn with annotations; each half/line can be rewound to (new branch) or played from; rail shows prizes left after each turn — [web/src/components/Timeline.svelte:1-12, 172-176](web/src/components/Timeline.svelte); prize counts computed client-side from prizes taken — [web/src/lib/timeline.js:44-61](web/src/lib/timeline.js).
- Playback: highlights and captions; notes appended to the caption and shown 2.5× longer — [web/src/lib/playback.svelte.js:7-14, 253, 279-280](web/src/lib/playback.svelte.js); caption displayed in App — [web/src/App.svelte:529-536](web/src/App.svelte).
- Header controls: play/review mode switch, Reveal all toggle, branch selector (checkout), warnings pill with list, Prize reminders toggle, game-over banner — [App.svelte:207-216, 283-300, 330-345, 416, 448](web/src/App.svelte).
- Attack panel: printed damage stepper, ×2 Weakness and −30 Resistance toggles chosen by the player, KO note when damage ≥ HP left — [web/src/components/AttackPanel.svelte:2-23, 71-98](web/src/components/AttackPanel.svelte). Weakness is not auto-detected; Resistance is fixed at −30.
- Board readouts "HP left, damage, Energy and prizes show without opening a card"; card in hand offers Card text — [site/src/data/whats-new.yaml:36-39](site/src/data/whats-new.yaml).
- Board actions the player can take mirror the verbs (attach, bench, evolve, move, play_trainer, retreat, switch, knock_out, place_damage, search_deck, use_ability, end_turn, etc.) — [web/src/lib/actions.js](web/src/lib/actions.js) (act() calls).
- Annotations are assistant-only: board request `annotate` returns "annotations come from the assistant" — [internal/webui/actions.go:348-349](internal/webui/actions.go).
- Warnings from writes appear as toasts — [web/src/lib/ws.js:99-104](web/src/lib/ws.js).

### Inferences
- The UI surfaces review content only as free-text notes on timeline lines and captions; there is no structured view of findings (by category/verdict), no per-game summary, and no prize-trade or damage visualisation beyond HP-left readouts and the timeline prize rail.

### Gaps
- The `annotate` tool description says notes show "as a toast" ([server.go:940](internal/mcpserver/server.go)); I found no code path that toasts annotations in `web/src` — unverified.

## 6. Site docs: what the product claims

### Takeaway
The site positions TCG Replay as "Replay your Pokémon TCG Live games with an AI coach", emphasising import, turn-by-turn review that rates decisions apart from outcomes, rewinding to try lines, drills, and play. It is candid that it is not a rules engine and that branches/notes last only for the session. One landing claim ("asks why you made a play before giving its view") is stronger than the guide text.

### Cited Findings
- Hero: "Replay your Pokémon TCG Live games with an AI coach"; "rebuilds the game on a live board, coaches you through it, and rewinds to try better lines" — [site/src/pages/index.astro:48-56](site/src/pages/index.astro).
- Feature claims: imports with opponent unseen cards filled from a likely list; "The assistant asks why you made a play before giving its view, rates decisions apart from how they turned out, and notes what you did well as well as your mistakes"; rewinds, drills, plays — [index.astro:90-115](site/src/pages/index.astro). Guide text says only "If a play looks odd, ask why in one line rather than assume" — [internal/guides/review-game.md:17](internal/guides/review-game.md).
- How it works: the playmat holds the game; reads real card text; "isn't a rules engine … flags likely mistakes as warnings but never blocks a move. The assistant decides what's legal"; "It can still misread a ruling now and then"; hidden cards enforced by the playmat in play; "Improving the coaching means editing a guide, not training a model" — [site/src/content/docs/how-it-works.md:7-39](site/src/content/docs/how-it-works.md).
- Rewind doc: branches, test against different hands, "The branches last for the session" — [site/src/content/docs/rewind.md:7-35](site/src/content/docs/rewind.md).
- Review workflow doc: two-part review, verdict "from strong play to mistake", findings recorded on the timeline, mistakes become replay-drill puzzles — [site/src/content/docs/workflows/review-game.md:11-19](site/src/content/docs/workflows/review-game.md). Workflow pages exist for all seven guides — `site/src/content/docs/workflows/*.md`.
- What's new (latest entries 2026-11-19 to 2026-11-24): public launch, ChatGPT connection, new look with HP-left readouts, attack panel KO note, workflows grouped as After a game / Practice / Play, How it works page — [site/src/data/whats-new.yaml:18-51](site/src/data/whats-new.yaml). No entry mentions stats, history or analysis tooling.

### Inferences
- Marketing claims are broadly consistent with the guides; the product sells the LLM-as-coach model with the playmat as truth-keeper.

### Gaps
- I did not read `site/src/content/docs/import.md`, `desktop.md`, `developers.md`, `sign-in.md` in full; they are setup/how-to pages rather than capability claims.

## 7. Card data and documented limitations

### Takeaway
Card text comes from 206 pre-built English set files (TCGdex plus corrections, published to a bucket), spanning Base Set to the current Mega Evolution era sets (me01–me06). `card_text` returns name, stage, evolves-from, HP, type, Abilities, attacks with cost/damage/effect, Weakness, Resistance, Retreat, Trainer/Energy text. Limitations are documented: not a rules engine, advisory warnings, session-only branches/notes, assumed opponent lists, unknown cards when a set ID is not recognised.

### Cited Findings
- 206 files in `cardsets/sets/` (ls count), e.g. base1…, sv01–sv10, me01–me06, promos — [cardsets/sets/](cardsets/sets). Four sets are intentionally empty (wp, sp, rc, jumbo) and some old-set gaps are acknowledged as unverified — [cardsets/README.md:20-29](cardsets/README.md). "every playmat reads its card definitions only from the published sets, never from TCGdex or malie.io" — [cardsets/README.md:4-9](cardsets/README.md).
- `card_text` format — [internal/cards/cards.go:144-184](internal/cards/cards.go); uses the open game's pinned snapshot so text never changes mid-game — [server.go:618-620](internal/mcpserver/server.go).
- Unrecognised log card IDs: "say its text was not available … never state its HP or attacks from memory" — [internal/guides/opponent-deck.md:36](internal/guides/opponent-deck.md).
- Documented limitations: "playmat, not a rules engine" [server.go:104](internal/mcpserver/server.go); "Warnings are advisory, never blocking" [server.go:96](internal/mcpserver/server.go); `get_warnings` "Do not use it as a rules engine" [server.go:597](internal/mcpserver/server.go); prize value "A reminder, not a rule" [verbs.go:803](internal/game/verbs.go); import `report.problems` lines that could not be replayed [import-game.md:43](internal/guides/import-game.md); session-only branches/notes [import-game.md:56](internal/guides/import-game.md); assistant "can still misread a ruling" [how-it-works.md:21](site/src/content/docs/how-it-works.md).

### Inferences
- Card text coverage is broad (whole English history), so numbers-based coaching is grounded in printed text; but rulings, errata interpretation and interaction resolution are entirely the LLM's job.

### Gaps
- Not checked: whether card data carries rulings/errata or regulation marks (format legality); no field for these was seen in `card_text` output.
