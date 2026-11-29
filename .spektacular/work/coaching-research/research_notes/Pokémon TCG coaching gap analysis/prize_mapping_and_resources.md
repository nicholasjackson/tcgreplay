# Prize Mapping, Prize-Trade Planning, Win Conditions and Resource Management in Competitive Pokémon TCG

> **Source-quality warning for the report writer (read first).**
> - **PokeBeach** (the most authoritative free/premium strategy source found) returned HTTP 403 to every direct fetch, and archive.org copies were blocked by the session's permission system. Everything attributed to PokeBeach below comes from **search-engine snippets/summaries of those pages**, not from reading the full article. Treat PokeBeach quotes as accurate-but-partial and unverified in context.
> - **TCG Protectors** (tcgprotectors.com, a sleeve retailer's blog) and **TCG Deck Rec** (tcgdeckrec.com) were fully readable and are the most detailed explicit "prize mapping" write-ups found, but they are **commercial, unbylined ("team") content with factual errors**: e.g. the TCG Protectors 2026 table reportedly puts Mega ex in the 2-prize column, and both lean on VMAX/VSTAR/Lumineon V/Arceus VSTAR examples that are rotated out by Nov 2026. TCG Deck Rec says "Stage 2 ex ... give up 3 Prizes", which is **wrong** (Stage 2 ex give 2; only Mega Evolution ex give 3 in the SV/ME era). Use them for concept definitions, not for card facts.
> - No sources from named World Champions (Reklev, Azul Garcia Griego, Pramawat, Brand, Pujol, Klaczynski) were retrievable; ChannelFireball's sequencing guide is 404; no Reddit r/pkmntcg threads surfaced; no TCGplayer strategy article on these topics surfaced; no 2025-26 physical-TCG "go first or second" article surfaced.
> - Concepts are evergreen; I have labelled era-specific card examples.

## Q1. What exactly are "prize mapping", "prize trade" and "prize race" planning, and how is a prize map taught and written down?

### Takeaway
A **prize map** is a planned sequence of Knock Outs (KOs) that sums to six prizes, written as hyphenated prize values in KO order (e.g. `2-2-2`, `3-3`, `1-1-2-2`); the **prize trade** is the KO-for-KO exchange (usually beginning around turn 3-4) in which each side tries to take more prizes per KO than it gives up. Coaches teach both to map your own path *and* the opponent's path, from the moment you see their opening board, and to re-plan every turn.

### Cited Findings
**Definitions**
- PokeBeach (Charizard ex prize-mapping article, author not retrievable): "Prize mapping is deciding how you will take all six Prizes to win the game. Different factors you have to consider are going to be the tempo of any given matchup" and the opponent's own map; a deck's resources and limitations are part of that decision. Charizard ex / Pidgeot ex is called "one of the best abusers of good Prize mapping", and "mapping your opponent's Prizes allows you to anticipate their actions and make solid adjustments to your strategy." — [PokeBeach, "How Prize Mapping Wins Games with Charizard ex"](https://www.pokebeach.com/?p=315308) (snippet only; 403 on fetch)
- Same article gives a `1-1-2-2` pattern as an example, noting that it means four attacking turns are needed to finish the game. — [PokeBeach](https://www.pokebeach.com/?p=315308) (snippet)
- PokeBeach "The Player with a Plan" (July 2024): "The two most important things I always ask myself are, one, what does my Prize map look like, and, two, what is my opponent going to do?" Also frames planning as asking "which Prizes you need to take, who will attack, and what resources will we need to get there?" — [PokeBeach, "The Player with a Plan — How to Approach Your Turns, with Board State Examples!" (2024-07)](https://www.pokebeach.com/2024/07/the-player-with-a-plan-how-to-approach-your-turns-with-board-state-examples) (snippet)
- PokeBeach "Finding Your Path" (Oct 2018, evergreen): the prize trade is a back-and-forth of KOs that "starts at a specific point in the game, at which point it becomes a Prize trade. In most matchups, that point is usually the mid game, roughly turn three or four." A deck that wins the trade should aim to enter it and win it; a deck that loses it should avoid it by disrupting the opponent or winning before the trade starts; don't enter a trade you can't keep pace with, stabilise first. Deciding who a trade favours means re-evaluating which player it helps, how to execute it, what will disrupt the opponent, and which Pokémon are threats. — [PokeBeach, "Finding Your Path — How To Win at the Pokemon TCG" (2018-10)](https://www.pokebeach.com/2018/10/finding-your-path) (snippet)
- TCG Protectors: prize mapping is "the act of creating a mental blueprint of exactly which of your opponent's Pokémon you plan to Knock Out to take your six prizes"; start as soon as you see the opponent's starting Pokémon. "A player who consistently makes favorable trades will almost always win the game." A favourable trade = you take more prizes per KO than you give up. — [TCG Protectors, "Winning the Prize Race - An Advanced Guide to the Pokémon TCG Prize Trade" (2026-02-02)](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- TCG Deck Rec: "the game is actually a delicate puzzle of resource management known as Prize Mapping"; "Never swing blindly. Know exactly which three Pokémon you need to defeat on Turn 1". — [TCG Deck Rec, "Prize Mapping: The Secret to Winning Pokémon TCG" (2026-04-04)](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping)

**Prize values (current era)**
- Mega Evolution Pokémon ex rule: "When your Mega Evolution Pokémon ex is Knocked Out, your opponent takes 3 Prize cards." Regular Pokémon ex give 2; non-rule-box Pokémon give 1. — [Bulbapedia, Rule Box (TCG)](https://bulbapedia.bulbagarden.net/wiki/Rule_box); [Bulbapedia, Pokémon ex (TCG)](https://bulbapedia.bulbagarden.net/wiki/Pok%C3%A9mon_ex_(TCG)); card wording mirrored at [TCGCollector, Mega Absol ex](https://www.tcgcollector.com/cards/68072/mega-absol-ex-mega-evolution-157-126)
- Conflict: TCG Protectors' 2026 mapping guide table reportedly lists Mega ex as 2-prize — [TCG Protectors 2026 mapping guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-mapping-guide-2026) — contradicted by the card rule above. TCG Deck Rec says "Stage 2 ex ... give up 3 Prizes" — [TCG Deck Rec](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping) — also incorrect for SV-era Stage 2 ex.

**Map archetypes / notation**
- `2-2-2` (three 2-prize KOs; spend gusts on high-value targets not single-prize support); `3-3` (two 3-prize KOs; "a high-risk, high-reward strategy"); `1-1-2-2` (linked to Gardevoir ex + Scream Tail, SV era). — [TCG Protectors advanced guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- Notation "2-2-2", "2-2-1", "1-2-2-…", "1-1-1-1-1-1"; in a 2-2-2 plan a forced 1-prize KO "breaks the math" and gives the opponent an extra turn ("your math is utterly broken"); 1-1-1-1-1-1 single-prize swarms force a 2-prize deck to attack six times. — [TCG Deck Rec](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping)
- TCG Protectors 2026 guide (via search summary): a 1-1-1-1-1-1 map is ideal against single-prize swarms; "if 2 remain, prioritize 1-prize snipes to force bad trades." — [TCG Protectors 2026 mapping guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-mapping-guide-2026) (search summary, not fetched)

**Worked example: Mega ex 3-prize era (official Pokémon.com strategy article)**
- Mega Lucario ex (340 HP) deck aims to "manipulate your opponents' Prize trade really well" by playing "a primarily single-Prize board" (Solrock/Lunatone, Hariyama). Open with Solrock against single-prize decks and Mega Lucario ex against two-prize decks; vs two-prize decks use Aura Jab for "an initial KO on a low-HP two-Prize Pokémon", then Hariyama for two more prizes, finish with Mega Brave. Vs Alakazam: "if you can take three Prize cards with Mega Lucario ex, you can finish off the game by attacking with Solrock and Hariyama, since they only give up a single Prize card." The opponent's winning map is KOing "two Mega Lucario ex" (3+3). — [Natalie Millar, Pokémon.com, "Pokémon TCG Deck List and Strategy: Building a Mega Lucario ex Deck" (2026-05-11)](https://www.pokemon.com/us/strategy/pokemon-tcg-deck-list-and-strategy-building-a-mega-lucario-ex-deck)

**Current-format context**
- A 2026 PokeBeach article says games increasingly centre on prize mapping, and that prize-denial cards like Scoop Up Cyclone and Wally's Compassion disrupt an opponent's map. — [PokeBeach, "A Phantom Deep Dive — Handling the BDIF" (2026-04)](https://www.pokebeach.com/2026/04/a-phantom-deep-dive-handling-the-bdif) (snippet)
- Practice tool: a dedicated "PrizeMap: TCG Puzzles" app ("chess puzzles for the Pokémon TCG") exists. — [App Store](https://apps.apple.com/us/app/-/id6756271550); [Product Hunt](https://www.producthunt.com/products/prizemap-pokemon-tcg-puzzles)

### Inferences
- **Machine-detectable definition of a prize map:** an ordered list of (target Pokémon, prize value, turn, attacker, required resources such as gust/energy) whose prize values sum to ≥ remaining prizes. For each player at each turn, a tool can enumerate the opponent's board + likely bench and compute the *minimum number of KOs (turns)* to finish; "prize race state" = (my KOs-to-win, their KOs-to-win, who acts next).
- **"Paper" prize map:** in coach notation it is simply the hyphenated sequence (`2-2-2`, `1-2-3`, `3-3`) annotated with which Pokémon fill each slot. No source showed an actual handwritten template; the notation is the representation.
- **Log evidence of poor mapping:** (a) KO choices that increase the attacker's own KOs-to-win count (e.g. KOing a 1-prizer while a 2-prizer that completes a `2-2-2` line was gust-able); (b) ending on an odd number of remaining prizes when the opponent's board is all 2-/3-prizers (the "broken math" case); (c) attacking with a 3-prize Mega into a single-prize target when a single-prize attacker could have done it (Mega Lucario plan above).

### Gaps
- Could not read the full PokeBeach Charizard prize-mapping, "Player with a Plan" and "Finding Your Path" articles (403); author names unknown for two of them.
- No source showed a literal written prize-map worksheet/template.
- No world-champion-authored primary source retrieved.

## Q2. The opponent's path to six: denial, gust exposure, "don't bench liabilities", and taking the prize they can't trade back

### Takeaway
Coaches frame defence as **shaping the opponent's map**: deny easy multi-prize targets by not benching ex/support liabilities, present single-prize attackers so a 2-/3-prize deck needs more KOs (the "seventh prize" idea), and remember any benched multi-prizer is a gust (Boss's Orders, Counter Catcher, Prime Catcher) target.

### Cited Findings
- "Do not bench a multi-prize Pokémon unless you absolutely have to or plan to use it that turn." Example: benching a 170-HP Lumineon V "just in case" lets the opponent "use Boss's Orders to target your weak, 170 HP Lumineon V for an easy two prizes" (SwSh-era example, evergreen principle). — [TCG Protectors advanced guide (2026-02-02)](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- "Forcing the 7th prize": building only single-prize attackers against a 2-2-2 deck so they need extra KOs, draining their resources and tempo. — [TCG Protectors advanced guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- Prize mapping "isn't just about your own path to victory; it's also about identifying and destroying your opponent's." — [TCG Protectors advanced guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping) (search snippet)
- Gust cards named for securing maps: Boss's Orders and Counter Catcher pull 2-prize targets active; Prime Catcher secures your own map; Iono disrupts the opponent's map; players sacrifice single-prize Pokémon early to push the opponent onto an awkward odd-prize line; in mirror-like 2-2-2 races "whoever draws the 'Boss's Orders' first wins." — [TCG Deck Rec (2026-04-04)](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping)
- Bench liability in practice: a PokeBeach forum thread calls the Pidgeot ex build "the better build in most scenarios, but a super liability as well"; a PokeBeach Charizard/Bibarel article says that variant "does not rely on two-Prize support Pokemon, so it does not have liabilities in play." — [PokeBeach forum, "The King of Post Rotation"](https://www.pokebeach.com/forums/threads/the-king-of-post-rotation-%E2%80%93-charizard-pidgeot.154738/); [PokeBeach, "The King of Post Rotation - Charizard / Pidgeot" (2024-03)](https://www.pokebeach.com/2024/03/the-king-of-post-rotation-charizard-pidgeot) (snippets)
- Prize denial: Scoop Up Cyclone and Wally's Compassion (healing/pick-up) cited as disrupting an opponent's prize map in the 2026 format. — [PokeBeach, "A Phantom Deep Dive" (2026-04)](https://www.pokebeach.com/2026/04/a-phantom-deep-dive-handling-the-bdif) (snippet)
- Mega Lucario ex plan: the deck plays mostly single-prize so the opponent's only clean map is two 3-prize KOs on Mega Lucario; Hariyama takes "easy Prize cards on support Pokémon". — [Pokémon.com, Natalie Millar (2026-05-11)](https://www.pokemon.com/us/strategy/pokemon-tcg-deck-list-and-strategy-building-a-mega-lucario-ex-deck)
- Win-condition framing in a 2025 PokeBeach article on Tord Reklev's Absol deck (title only retrieved): "Why Tord's Absol Deck is So Strong: Win Conditions in the Pokemon TCG". — [PokeBeach (2025-11)](https://www.pokebeach.com/2025/11/why-tords-absol-deck-is-so-strong-win-conditions-in-the-pokemon-tcg) (content not retrievable)

### Inferences
- **"Taking the prize they can't trade back"**: not found as a quoted phrase. Operationally: choose the KO after which the opponent has no attacker/resource combination able to answer with an equal-or-better prize count next turn (e.g. KO the only energised attacker, or the last copy of an evolution line).
- **Gust-exposure metric** (per turn, per player): sum of prizes on bench Pokémon that the opponent could KO this turn if gusted, given visible damage output. Exposure > (prizes remaining − what the active already offers) means the bench hands the opponent a shortcut.
- **Log evidence:**
  - Benching an ex / support ex (e.g. a draw-engine ex) on a turn where no ability/attack from it is used that turn or the next, followed by the opponent gusting it for 2.
  - A game lost where the final prizes came from Boss's Orders/Counter Catcher/Prime Catcher on a benched non-attacking multi-prizer = a "benched liability" flag.
  - Player promoting or attacking with a multi-prizer when a single-prizer could have absorbed the KO (they gave the "free" 2/3 instead of forcing a 1).
  - Opponent finishing on an exact `…-2` or `…-3` that the player's bench made possible.

### Gaps
- No coaching source found that names "taking the prize the opponent can't trade back" verbatim.
- Full PokeBeach win-conditions (Absol) and Charizard articles unreadable.

## Q3. Resource management: counting resources, attrition, what's left in deck, playing around cards, late-game conservation, deck-out risk

### Takeaway
Coaches treat cards (hand, energy, gusts, Supporters, recovery), the discard pile and once-per-game effects as finite resources to be counted against the prize map: know what is prized, keep the last copy of critical cards, don't dump your hand into hand-disruption (Iono/Judge), and infer the opponent's remaining gusts from their discard and typical counts.

### Cited Findings
- "Don't play a card just because you can." "Every card you play onto the board is one less option in your hand." Over-extending (all Basics + Nest Ball on T1) leaves a small hand vulnerable to Iono; hold resources when a disruptive Supporter is likely. — [TCG Protectors, "A Master's Guide to Resource Management in the Pokémon TCG" (2026-01-16)](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-resource-management-master-guide-2026)
- Energy attachment is "the primary regulator of the game's tempo"; bench attachments are long-term investments; discarding Energy to Ultra Ball is often better than discarding a unique Supporter because Energy is recoverable. — [TCG Protectors resource guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-resource-management-master-guide-2026)
- Discard pile as "a toolbox of resources waiting to be accessed": Super Rod (shuffles Pokémon/Basic Energy back, "doesn't give you immediate access"), Night Stretcher (Pokémon to hand or shuffle-back flexibility), Superior Energy Retrieval; "priming the discard" (Gardevoir ex discarding Psychic Energy early for Psychic Embrace). — [TCG Protectors resource guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-resource-management-master-guide-2026) (note: the page's Night Stretcher description doesn't match current card text exactly; verify)
- Inferring opponent gusts: if they have used two Boss's Orders and most lists play three, "there is a high probability they have one Boss's Orders left in their deck or hand." — [TCG Protectors, "Reading Your Opponent in the Pokémon TCG" (2026)](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-reading-opponent-predicting-plays-guide-2026) (search snippet)
- PokeBeach prize-mapping coverage advises saving Boss's Orders as a resource tied to your prize map rather than spending it immediately. — [PokeBeach, Charizard prize-mapping article](https://www.pokebeach.com/?p=315308) (search summary)
- Prizes as a resource: "Many people think that Prizes are not a resource to be actively used and instead prefer to think of Prizes after they draw them"; winning/losing comes down to resource management. — [PokeBeach, "Level Up – Tips for Improving Your Game This Season" (2015-08)](https://www.pokebeach.com/2015/08/level-tips-improving-game-off-season) (snippet; evergreen)
- Knowing remaining copies of frequently used cards "like Boss Orders" shows how much risk you can take and what you can discard; "can't, under any circumstances, discard the last copy from your hand" when the others are prized; in Lost Zone decks you must know every card because discarding the wrong one can lose. — [Elena (Gaia Storm), Ultimate Guard, "How to check Prize cards effectively" (2023-04-12)](https://ultimateguard.com/en/blog/pokemon-how-to-check-prize-cards-effectively)
- Copy limits matter for counting outs: Boss's Orders reprints with different named characters share the same 4-copy limit. — [Cardsrealm, "Everything about the Standard format"](https://pokemon.cardsrealm.com/sv-fi/articles/pokemon-tcg-everything-about-the-standard-format) (snippet)
- Once-per-game powers (VSTAR Powers, Forest Seal Stone) framed as the "ultimate resource"; timing Starbirth early vs saving it for a late-game Boss's Orders "depends entirely on the matchup and the state of your hand" (SwSh-era, rotated, but the principle generalises to any once-per-game effect). — [TCG Protectors resource guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-resource-management-master-guide-2026)

### Inferences
- **Resource ledger a tool can compute from a log** (both seats, per turn): copies played/discarded/prized/remaining for gusts (Boss's Orders, Counter Catcher, Prime Catcher), switching (Switch, Escape Rope, Prime Catcher), key Supporters, recovery (Night Stretcher, Super Rod), energy (in play / discard / deck), deck size. Remaining = list count − (in play + discard + lost + hand-known + prizes-taken-revealed).
- **Mistake signatures:**
  - Discarding the last known copy of a gust/switch/recovery card to Ultra Ball/Research when energy or duplicates were available.
  - Using a gust for a 1-prize KO early when the map later needs exactly one more gust for a 2-/3-prize finisher, then losing with no gust left.
  - Spending Night Stretcher/Super Rod early on non-essential Pokémon, then losing an attacker line with no recovery.
  - Large voluntary hand dumps immediately followed by opponent Iono/Judge (low post-disruption hand).
  - **Deck-out risk:** deck count ≤ (turns remaining in map × cards drawn per turn); log shows aggressive draw (Research, Bibarel/Pidgeot-style engines) late with a small deck. No retrieved source discussed deck-out explicitly.

### Gaps
- No retrieved source covered deck-out risk, attrition decks, or "playing around" specific cards in depth.
- No quantitative coaching heuristics (e.g. "keep N energy for the late game") found.

## Q4. Tempo, setup vs aggression, going first vs second, sacrifices, conceding a prize deliberately, sandbagging

### Takeaway
Sourced coaching material frames tempo around *when* to enter the prize trade (avoid it until you can keep pace) and around offering single-prize Pokémon to force awkward prize lines; current-era going-first/second guidance and explicit "sandbagging" material were not found.

### Cited Findings
- Enter the trade only if you can keep pace; stabilise first; decks that lose the trade should disrupt or win before it begins. — [PokeBeach, "Finding Your Path" (2018-10)](https://www.pokebeach.com/2018/10/finding-your-path) (snippet)
- Sacrificing single-prizers early to put the opponent on an odd-prize line. — [TCG Deck Rec](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping)
- Lead choice as a tempo/prize decision: open Solrock vs single-prize decks, Mega Lucario ex vs two-prize decks; Festival Lead is "notably difficult" without a Judge slow-down. — [Pokémon.com, Natalie Millar (2026-05-11)](https://www.pokemon.com/us/strategy/pokemon-tcg-deck-list-and-strategy-building-a-mega-lucario-ex-deck)
- Going first/second: only an old (2009, pre-current-rules) Six Prizes discussion surfaced ("most people agree it's still slightly better to go first"; going second benefits speed-built decks) — [SixPrizes, "Is It Better To Go First or Second?" (2009-07-30)](https://sixprizes.com/2009/07/30/is-it-better-to/) — legacy, rules have changed (the player going first can't attack or play a Supporter on turn 1 in the SV era).
- Stalling (Snorlax Stall) defined as deliberately slowing the game to block the opponent's plays. — [Dexerto, "What is stalling?"](https://dexerto.com/pokemon/what-is-stalling-pokemon-tcg-explained-2802893); [Pokémon.com, Snorlax Stall Deck Strategy](https://pokemon.com/us/strategy/pokemon-tcg-snorlax-stall-deck-strategy)

### Inferences
- **Deliberate prize concession detection:** player promotes/leaves a low-value single-prizer active (no attack, or a setup attack) while building a multi-prize attacker on the bench, so the opponent's KO yields 1 not 2/3. Good if it shifts the opponent onto an odd line; bad if it simply hands tempo when the player could have traded.
- **Sandbagging** (holding attackers/resources off the board to deny targets or survive Iono/Judge) can be detected as: Pokémon/energy available in hand but not deployed, followed by them being decisive later (good) or hand-disrupted away (bad).
- **Going-second tempo:** compare turn of first attack and first KO for each seat; a reviewer flags lists whose attackers aren't ready by turn 2 going second.

### Gaps
- No current (SV/ME era) physical-TCG article on going first vs second.
- "Sandbagging" and "concede a prize deliberately" not found as named coaching concepts in retrievable sources.

## Q5. Win-condition identification and matchup plans; prized-card handling; common mistakes lists

### Takeaway
Coaches want the player to know on turn 1 which Pokémon they need to KO (and in what order) and how they lose; the first deck search is the moment to check prizes, prioritising one-ofs and core-line cards, and to re-route the map if a key card (e.g. the only gust) is prized.

### Cited Findings
**Win conditions / matchup plans**
- "Know exactly which three Pokémon you need to defeat on Turn 1." — [TCG Deck Rec](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping)
- Map from the opponent's first revealed Pokémon. — [TCG Protectors advanced guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- Matchup-specific attacker sequencing (Mega Lucario ex vs single-prize, two-prize, Alakazam, Festival Lead). — [Pokémon.com (2026-05-11)](https://www.pokemon.com/us/strategy/pokemon-tcg-deck-list-and-strategy-building-a-mega-lucario-ex-deck)

**Prized-card handling**
- Check prizes on the first deck search (Ultra Ball/Nest Ball): "use that time wisely to see what is in there and what is not"; you don't need all 60 cards, prioritise one-ofs (a prized piece of a 1-1 line = unavailable), core-strategy cards ("non negotiable"), and frequently used cards (remaining Boss's Orders count). If the only Boss's Orders is prized, stop aiming for benched V and power up attackers to handle the Active; if the whole setup line is prized you may need to concede. — [Ultimate Guard, Elena (Gaia Storm) (2023-04-12)](https://ultimateguard.com/en/blog/pokemon-how-to-check-prize-cards-effectively)
- "You do not have to investigate what all six of your Prizes are because that will usually take a lot of time, but check the important stuff." — [PokeBeach, "Keep the Autopilot Switch Off"](https://www.pokebeach.com/?p=41175) (snippet)
- Practise solo prize tracking by deciding an order to remember your prizes before searching; "If you practice like this, you will be more prepared to determine your Prizes in an actual match." — [PokeBeach, "Level Up" (2015-08)](https://www.pokebeach.com/2015/08/level-tips-improving-game-off-season) (snippet)
- If your only Boss's Orders is prized, plan to take a specific KO to access it (prize card drawn on KO). — [TCG Protectors advanced guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)

**Common-mistakes lists (consolidated, with source)**
- Benching multi-prize Pokémon without a plan; unfavourable trades (multi-prizer for a single prize); failing to adapt the map once prizes are known. — [TCG Protectors advanced guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- Wasting an attack on a single-prize wall when the plan depends on 2-prize KOs; no contingency for an odd-prize line; too little search/draw so the map collapses late. — [TCG Deck Rec](https://tcgdeckrec.com/guides/pokemon-tcg-prize-mapping)
- Treating prize checking as less important than setting up; trying to check every card and running out of time; assuming every resource is still in deck; discarding a card without knowing if copies remain; not tracking prizes during the game. — [Ultimate Guard (2023-04-12)](https://ultimateguard.com/en/blog/pokemon-how-to-check-prize-cards-effectively)
- Over-extending into Iono; playing cards "just because you can". — [TCG Protectors resource guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-resource-management-master-guide-2026)

### Inferences
- **Prize-check evidence in a TCG Live log:** logs show the search but not whether the player inspected prizes. Indirect evidence of *not* checking: searching for / playing around a card that is in fact prized (revealed when taken), or discarding the "last" copy of a card when the remaining copies were prized. When a prize card is taken and revealed, a tool can retroactively flag earlier decisions that depended on that card being in deck.
- **Win-condition evidence:** consistency between turn-1/2 setup (which attackers and energy types were set up) and the eventual KO sequence; flailing (switching target types/attackers repeatedly, mismatched energy) suggests no plan.
- **Teaching hook:** at each turn, show both players' remaining prize counts, the minimum-KO paths, the gusts/switch cards each has left, and whether a bench Pokémon completes the opponent's line.

### Gaps
- No retrievable world-champion matchup-plan write-up.
- Logs (TCG Live) don't record what a player viewed in prizes; prize-check behaviour can only be inferred.
