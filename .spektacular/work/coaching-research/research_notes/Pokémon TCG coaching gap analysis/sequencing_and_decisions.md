# Turn Sequencing, In-Turn Decisions, Probability and Hidden Information in Competitive Pokémon TCG

Research date: 2026-11-28. Scope: the micro level, meaning decisions made within a single turn. Era: Scarlet & Violet into Mega Evolution, on Pokémon TCG Live and in paper. Concepts that hold in any format are tagged **[evergreen]**. Concepts tied to particular cards are tagged **[era]**.

Source-access note for the report writer:
- PokeBeach (pokebeach.com, www.pokebeach.com) returned HTTP 403 to every fetch. develop.pokebeach.com does not resolve.
- The ChannelFireball sequencing guide returns 404, and web.archive.org could not be fetched.
- Claims attributed to those sites come only from search-result snippets and are marked "(snippet only)".
- The most complete primary texts actually read were:
  - the TCG Protectors guides (a retailer blog, Jan–Feb 2026, author named only as "TCG Protectors team");
  - the official rulebook PDF (©2023);
  - a Pokémon.com strategy piece (2023);
  - an Ultimate Guard blog post (2023);
  - Erik Nance on SixPrizes (2014);
  - lastlegume's probability blog (2024).
- Some probability figures in these notes are my own hypergeometric calculations. They are labelled "computed".

---

## Q1. Sequencing: canonical ordering principles within a turn

### Takeaway
Coaches reduce in-turn sequencing to three rules, all **[evergreen]**:
1. Gain information first. Draw before you search, and do both before any choice-based Ability.
2. Commit as late as possible. Attach Energy and bench Pokémon last.
3. Make the opponent decide before you reveal your plan. Play gust and disruption before power-ups.

There are known exceptions to each rule. Deck-thinning order also matters: play deck-reducing searches so that they raise the odds of later random draws or searches, not lower them.

### Cited Findings
**Definition**
- Sequencing is "the art of playing your cards in the most optimal order during your turn." — [TCG Protectors, "The Grandmaster's Playbook", 4 Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)

**Principle 1: maximise information before acting [evergreen]**
- The rule: "Before you make any irreversible play, you should take every available action that gives you more information." — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- Draw Supporters go before search Items. Example: Professor's Research before Ultra Ball. Searching first risks discarding, to Ultra Ball's cost, a card you later need, and risks fetching a card the draw would have given you anyway. — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- Draw Supporters go before choice-based on-board Abilities. Example: with Drakloak (Recon Directive) in play and Iono in hand, play Iono first, then use Recon Directive. The article's words: "Generally, you want to use your draw Supporters before using on-board abilities that require you to make a choice." — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- PokeBeach's sequencing article frames sequencing around goals: "before we even think about playing cards, we need to know what we are working toward." It also suggests a backup goal, such as Boss's Orders on an easier target, in case the primary KO fails. (snippet only) — [PokeBeach, ?p=282748](https://www.pokebeach.com/?p=282748)
- ChannelFireball's two-part "Definitive Guide to Sequencing" (snippet only) says three things:
  - learning the guidelines of sequencing is more useful than memorising each situation;
  - certain decks have their own sequencing guidelines, for example Mewtwo & Mew-GX and Welder decks;
  - some cards matter more than others. Its example is that Energy is more important than Boss's Orders because you need Energy to attack at all.
  - Source: [ChannelFireball (now 404)](https://strategy.channelfireball.com/all-strategy/channelpokemon/the-definitive-guide-to-sequencing-in-pokemon-tcg-applying-mathematics-more/)

**Principle 2: minimise commitment until necessary [evergreen]**
- Energy: "attaching your Energy for the turn should often be one of the very last actions you take before attacking." The worked example is Raging Bolt ex and Teal Mask Ogerpon ex. Drawing first with Professor's Research shows that Ogerpon ex is the better recipient, and the Energy has not yet been locked onto the wrong Pokémon. — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- Benching: every benched Pokémon is a Boss's Orders target. Do not bench a Pokémon whose Ability you don't need this turn and that you don't plan to attack with soon. This applies especially to multi-Prize support Pokémon (the article's examples are Crobat V and Lumineon V). — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)

**Principle 3: deny the opponent information [evergreen]**
- Play cards that force the opponent to choose before revealing your full plan: "You should always play these cards before revealing your full plan." Example: Sabrina is played before attaching the Energy or Tool that makes Ninetales' KO possible. The opponent then picks their new Active without knowing the damage output, and a greedy pick can be punished. — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)

**Exceptions coaches name**
- Search before drawing when Basics are critical. Early in the game, with Artazon and Iono in hand, play Iono first but keep Artazon as a backup search if Iono misses Basics. — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- Attach early when an Ability needs it. Radiant Greninja's Concealed Cards discards Energy to draw 2, so the information it gives outweighs holding the Energy. — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)

**Deck-composition ("thinning") order [evergreen principle, era examples]**
- Play PokéStop before Level Ball, because Level Ball removes a Tatsugiri candidate from the deck. Play Nest Ball (fetching Dondozo) before PokéStop, because it removes a non-target card and so raises the Tatsugiri hit rate. Article quotes: "It is correct to use PokéStop before Level Ball, since playing Level Ball reduces the number of Tatsugiri in the deck." and "you should use Nest Ball to grab Dondozo before using PokéStop, as doing so increases your odds of hitting Tatsugiri off PokéStop." — [Pokémon.com, Cawthon/Millar/Pero, 21 Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)
- Shape the discard pile before an effect that shuffles from it. Discard Dondozo or Articuno before Miriam, so that Miriam's mandatory Pokémon shuffle-back does not take Tatsugiri. — [Pokémon.com, Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)
- Abilities and attachment acceleration that only work on the Bench (Magma Basin) mean you charge on the Bench and then pivot the Pokémon Active. A zero-Retreat pivot (Altaria) is the enabler. — [Pokémon.com, Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)
- Re-attach after a self-discard. After Bright Flame discards Energy, attach again next turn and use Raging Claws. After Cheryl discards Energy, re-attach to keep attacking. — [Pokémon.com, Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)

**Hard rule constraints that bound sequencing [evergreen rules, current rulebook]**
- Unlimited Items and Tools; one Supporter per turn; the player going first cannot play a Supporter on their first turn; one Stadium per turn; you cannot play a Stadium with the same name as the one in play; retreat once per turn. — [Official Pokémon TCG Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- Neither player can evolve a Pokémon on its first turn in play, or on that player's first turn, unless a card says so. — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- During an attack, "apply any effects that happen before damage, then place damage counters, and then do all other effects." — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- Mega Evolution Pokémon ex (Mega Evolution set, released 26 Sep 2025): evolving into one does **not** end your turn, unlike the old M Pokémon-EX. Sequencing around a Mega Evolution is therefore free, whereas the old rule forced you to do everything else first. — [Bulbapedia, Mega Evolution (TCG)](https://bulbapedia.bulbagarden.net/wiki/Mega_Evolution_(TCG)). The 2023 rulebook's old Mega-EX appendix says evolving ends the turn, so play your other actions first: [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)

**Stadium timing**
- No fetched source gives a general Stadium-timing rule beyond the Artazon-as-backup example. The TCG Protectors sequencing guide does not cover Stadiums or Rare Candy. — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)

### Inferences
Concepts a tool could detect from the ordered list of plays in a turn ("log evidence" is my proposal, not a source claim).

1. **Search-before-draw (S1).**
   - Definition: a deck-search Item (Ultra Ball, Nest Ball, Poké Ball and similar) is played before a draw Supporter (Research, Iono, Lillie's Determination and similar) in the same turn.
   - Log evidence: an Item-search event precedes a draw Supporter in the turn. It is flagged harder if the searched card or the Ultra Ball discards were things the later draw would have supplied, or if the search fetched a card left unused.
   - Exceptions (suppress the flag when):
     - the search found a Basic and the player had no Benched Basics, meaning a bench-out or donk risk;
     - the search enabled the draw itself, for example fetching a Pokémon with a draw Ability;
     - the Supporter was hand-reset disruption whose value depends on hand size.
2. **Choice-Ability-before-draw (S2).**
   - Log evidence: a "look at top N / choose" Ability (Recon Directive, Pidgeot ex Quick Search, Bibarel Industrious Incisors) is used before a draw Supporter in the same turn, when that Supporter was in hand at the start of the turn (it was not drawn by the Ability).
   - Note: the Bibarel case is subtle. Draw-to-5 after a shuffle-draw Supporter is the common correct order. Before Research it is wasted, because Research discards the hand.
3. **Early Energy commitment (S3).**
   - Log evidence: a manual Energy attachment happens before any draw or search card that turn, and a later-revealed card would have changed the best recipient. Proxy for the second condition: Energy went to Pokémon A, the attack came from Pokémon B, and A did not need it.
   - Exception: an Ability or attack needs the Energy attached first (Concealed Cards, Energy-count-based draws).
4. **Unnecessary benching / over-extension (S4).**
   - Log evidence: a multi-Prize Pokémon is benched whose Ability was not used that turn and that did not attack within the next turn or two. Weight it heavily if the opponent later Boss'd it.
   - Also flag: benching Pokémon that raise bench-damage exposure (spread decks) or that hand the opponent a prize map.
5. **Reveal-before-gust (S5).**
   - Log evidence: in the same turn, the player attached a Tool or Energy, or evolved, onto the attacker before playing an opponent-choice effect.
   - Opponent-choice effects: the opponent chooses their new Active (Sabrina, Prime Catcher's opponent switch, Escape Rope, Counter Gain-style cards), or the opponent chooses cards (Judge-like).
6. **Thinning order (S6).**
   - Log evidence: a deterministic search that removes **target** cards is played before a random "reveal top N" effect looking for the same class (PokéStop, Dondozo/Tatsugiri), or a non-target search is played after it.
7. **Supporter wasted / unused (S7).**
   - Log evidence: the turn ends with no Supporter played while a playable Supporter was in hand, and the hand was not "perfect".
   - Also: the Supporter played was strictly dominated by one held, for example Research while holding Iono with a large opponent hand and few opponent Prizes left.
8. **Bibarel / draw-to-N after Research.** Log evidence: a draw-to-N Ability is used, then Professor's Research is played. The draw is wasted because Research discards the hand.
9. **Stadium as backup search.** Log evidence: Artazon or another search Stadium is played before a draw Supporter while Basics were not urgently needed. This is low severity.
10. **Mega Evolution sequencing.** Because Mega Evolution ex no longer ends the turn, a tool should **not** flag "evolved Mega mid-turn" as an error. Only the old M-EX rule required it to be the last action.

### Gaps
- I could not read the full ChannelFireball two-part guide (404, archive blocked) or the PokeBeach sequencing article (403). They likely contain more worked examples, including the probability-based ordering ("applying mathematics") the ChannelFireball title promises.
- No source fetched addresses Stadium timing systematically (Stadium wars, playing a Stadium to bump an opponent's before attacking, holding a Stadium to avoid it being bumped).
- No source fetched covers the order of on-board Abilities generally, for example draw Abilities before search Abilities, or using Abilities before a hand-shuffle Supporter.
- I found no published "turn routine" from a named World Champion. See Q2.

---

## Q2. Pre-move checklists and turn routines coaches teach

### Takeaway
Published checklists are thin and mostly come from blogs, not top-player transcripts. The repeated elements are:
- set a goal and a backup goal;
- identify what information you still need;
- find the last moment to commit;
- count every damage modifier;
- ask what the opponent can do to you next turn;
- check your Prizes on the first deck search.

### Cited Findings
- Three questions to ask at the start of every turn: "What do I want to achieve? What information do I need to make the best decision? What is the last possible moment I can commit my resources?" — [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- Know the goal before playing any card, and have a backup goal if the primary KO plan fails. (snippet only) — [PokeBeach, ?p=282748](https://www.pokebeach.com/?p=282748)
- Consider what happens when the opponent KOs your Active next turn. Most weak "draw-pass" turns trace back to a worse decision one or two turns earlier. (snippet only) — [PokeBeach, "The Most Common Mistakes in Competitive Pokémon and How to Avoid Them", Feb 2024](https://www.pokebeach.com/?p=282321)
- Count everything on the field before totalling damage. "Overlooking something like Hard Charm or forgetting about Strong Energy can cost games." — [Erik Nance, "No False Move", SixPrizes, 7 Nov 2014](https://sixprizes.com/2014/11/07/no-false-move/)
- Nance sees turns as "optimal plays that build upon each other to represent a pre-planned strategy". He regards Pokémon as needing less deep lookahead than chess or Magic, because decks "often play themselves out fairly simply". — [SixPrizes, 2014](https://sixprizes.com/2014/11/07/no-false-move/)
- Map Prizes from the start of the game: build the map from the moment you see the opponent's starting Pokémon. — [TCG Protectors, Prize Mapping Guide 2026, 26 Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-mapping-guide-2026); [TCG Protectors, Prize Trade guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- The first deck search (Ultra Ball, Nest Ball) is the critical moment to check Prizes. — [TCG Protectors, Prize Trade guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping)
- Prize-check advice (Ultimate Guard):
  - a quick glance usually suffices to rule out extremes, such as all copies of a key line being prized;
  - prioritise one-ofs and Pokémon lines;
  - one suggested search order: Pokémon, key non-draw Supporters and tech Items, Energy, draw Supporters, remaining Trainers;
  - count copies, for example "2-2-1" means one copy is prized;
  - all-four-of lists are harder to read.
  - Source: [Ultimate Guard, "How to check prize cards effectively"](https://ultimateguard.com/fr/blog/pokemon-how-to-check-prize-cards-effectively) (search summary; English page not fetched)
- The official turn structure is: draw; then actions in any order (bench Basics, evolve, attach 1 Energy, play Trainers, retreat once, use Abilities); then attack and end the turn; then Pokémon Checkup between turns. — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)

### Inferences
- A synthesised routine a tool could teach. It is assembled from the sources above, not quoted from any single coach:
  1. **Goal.** Can I take a KO? On what? How many Prizes does it take? Which KO best fits my prize map?
  2. **Backup goal.** If I miss, what is my next-best line: a gust onto an easier target, or setting up a two-hit KO?
  3. **Resources.** What is in hand, what Abilities are on board, and which Supporter (only one) do I want?
  4. **Information order.** Draw, then search, then choice Abilities, then forcing plays (gust).
  5. **Commit last.** Energy, Tools, evolutions and bench drops go last, once the line is clear.
  6. **Damage count.** Base damage, then own modifiers, then Weakness, then Resistance, then defender modifiers. Use the rulebook order.
  7. **Opponent's reply.** What KOs could they take next turn? Which gust targets am I giving them? What is their hand size after Iono?
  8. **Prize check** on the first search.
- Log evidence that a routine was skipped:
  - an attack that fell short of a KO when an available modifier (Tool, Stadium, Ability) would have completed it;
  - a Boss's Orders KO on a Pokémon the player had just benched;
  - a missed lethal, where the tool can compute that a gust plus attack reached the last Prizes;
  - no Prize-relevant play after the first search. In paper this is invisible; in a TCG Live log it is also invisible, because a Prize check leaves no trace.

### Gaps
- I found no named World Champion's or top coach's published per-turn checklist. Candidates not reachable: PokeBeach premium articles, Metafy course content (paywalled, e.g. ["Sequencing 101"](https://metafy.gg/@aneiltcg/sessions/sequencing-101-sKFyXpHGZqg) and ["Order of Operations"](https://metafy.gg/@chasi/sessions/order-of-operations-SoY6M6paa5F)), and YouTube or Discord coaching.
- No source quantifies how often players skip each step.

---

## Q3. Probability and outs

### Takeaway
Pokémon-specific probability writing is sparse and mostly limited to opening-hand and prize odds (SixPrizes 2013–2014, lastlegume 2024). The clearest published "playing to your outs" framework comes from Magic and transfers directly to Pokémon:
- count the outs;
- compute the hypergeometric probability of hitting at least one;
- compare it with the opponent's chance of having their answer.

Thinning-order effects (Q1) are the main in-turn probability lever coaches teach explicitly.

### Cited Findings
- The hypergeometric distribution gives the probability of k successes in n draws without replacement from a population of N cards. Playing to your outs means computing P(hit at least one out) and acting accordingly. The worked example is 2 outs in 22 cards over 3 draws, about 26.0%; wait only if the opponent is more likely than that to have interaction. — [Allen Wu, Hareruya (MTG), "Using Hypergeometric Distribution to Improve Your Decisions"](https://article.hareruyamtg.com/article/18357/?lang=en) (search summary; Magic article)
- Prize probability:
  - a 1-of is prized about 10% of the time, roughly 6/60. The exact figure depends on the deck's Basic count, because the opening hand must contain a Basic;
  - the corrected (multivariate hypergeometric, mulligan-conditioned) chance of prizing both copies of a 2-of was about 0.78%;
  - prizing 3 or more of a line was about 1 in 500;
  - the deck's Basic count measurably shifts prize odds.
  - Source: [lastlegume, "Prize Card Probability in the Pokémon TCG", 11 Jul 2024](https://lastlegume.github.io/blog/prize_probability)
- Opening-hand odds articles: [SixPrizes, "TheMathTCG: The Probabilities Behind the Opening Hand", 13 Jan 2013](https://sixprizes.com/2013/01/13/themathtcg-the-probabilities-behind/); [SixPrizes, "Stats on Starts", 12 Nov 2014](https://sixprizes.com/2014/11/12/stats-on-starts/) (not fetched; titles and topics from search results)
- Mulligan rule:
  - a player with no Basic reveals, shuffles back and redraws until they have a Basic;
  - the opponent may draw one card for each extra mulligan, and may bench any Basics drawn that way;
  - if both players mulligan, they both just start over.
  - Source: [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- Thinning order to raise later random hits (PokéStop / Level Ball / Nest Ball) — [Pokémon.com, Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)
- Iono's draw scales with each player's remaining Prizes, so a player who is behind draws more. It punishes players holding big hands late in the game. — [Ultimate Guard (Elena "Gaia Storm"), 28 Jun 2023](https://ultimateguard.com/en/blog/enter-iono-hand-disruption-to-another-level-pokemon)
- A generic calculator example: a 3-of in 60 cards hit by turn 2 is about 42.5%, with extra draws from Supporters counted as extra cards seen. — [EveryCalculators](https://everycalculators.com/pokemon-tcg-luck-calculator.html) (search summary)
- The Pokémon TCG Pocket "Iono vs Research" probability article exists, but it covers Pocket's different card text and 20-card decks, so it does not transfer. — [Pokémon Zone](https://www.pokemon-zone.com/articles/iono-vs-research-card-you-need/)

### Inferences
Computed with the hypergeometric formula; worked numbers a tool could display.
- P(at least one copy in the opening 7 from 60): 4-of 39.9%; 3-of 31.5%; 2-of 22.1%; 1-of 11.7%. With 8 cards seen (opening plus first draw), a 4-of is 44.5%.
- P(no Basic in the opening 7), i.e. the mulligan rate: 8 Basics 34.6%; 10 Basics 25.9%; 12 Basics 19.1%; 14 Basics 13.9%.
- P(hit at least one out) from a 30-card deck:

  | Outs | Draw 1 | Draw 2 | Draw 3 | Draw 4 | Draw 6 |
  |---|---|---|---|---|---|
  | 1 | 3.3% | 6.7% | 10% | 13.3% | 20% |
  | 2 | 6.7% | 13.1% | 19.3% | 25.3% | 36.6% |
  | 4 | 13.3% | 25.3% | 36% | 45.4% | 61.2% |
  | 8 | 26.7% | 46.9% | 62.1% | 73.3% | 87.4% |

  For a single out, P is simply n/N.
- Late Iono to 2 Prizes, drawing 2 from a 20-card deck with 3 outs: 28.4%. Professor's Research drawing 7 from 40: 1 out 17.5%, 2 outs 32.3%.
- Concepts to teach:
  - **Outs counting.** Every card, including search cards that can fetch the needed piece, that converts the turn into the goal counts as an out. Searchers count as outs for what they find. This is **[evergreen]**.
  - **Playing to your outs.** When behind, choose the line that maximises P(win) even if it is risky. Examples: Iono yourself into a fresh hand, or attack for a two-hit KO hoping for the follow-up.
  - **Draw-maximising order.** Play every search and thinning effect before a random draw when the search removes non-outs. Play random reveals before searches that remove outs.
  - **Hand-size awareness under Iono.** Your own hand size does not affect your Iono draw count, since Prizes do. Hand size does matter for Research, which discards it.
- Log evidence for probability mistakes:
  - a random-reveal effect (PokéStop, Recon Directive, a Pidgeot Quick Search alternative) is played after deterministic searches that pulled out the cards it was hunting;
  - a player discards outs to Ultra Ball or Research before searching for them, when another line kept them;
  - after a losing game, compute the P(hit) of the line chosen against the alternatives for decision review.

### Gaps
- I found no Pokémon-specific coach article (2023–2026) that teaches at-the-table outs counting with worked in-game examples. The ChannelFireball "Applying Mathematics" guide probably did, but it is now 404.
- "Deck thinning" as a general concept: no fetched source addresses the popular myth that thinning increases average draw quality, beyond specific ordering effects. I recommend the report treat thinning only as conditional ordering, as Pokémon.com does.

---

## Q4. Hidden information and inference

### Takeaway
Coaches teach a layered read:
1. **Board.** The deck archetype from the first Pokémon, the next attack from visible Energy, gust targets from bench size.
2. **List.** Meta skeleton counts compared with the discard pile give the copies left.
3. **Unplayed cards.** No Supporter played suggests no Supporter in hand. A search for a card that was then not played reveals a card held.

The defensive answer is to "make them prove it": play around the single card that wins for the opponent, especially Boss's Orders on a benched multi-Prize Pokémon. Bluffing has little role. Older writers call Pokémon low on psychology.

### Cited Findings
- Reading an opponent rests on "observation, deduction, and a deep knowledge of the competitive metagame". The read moves from board, to list and discard, to intent. — [TCG Protectors, "Reading Your Opponent… (2026 Edition)", 28 Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-reading-opponent-predicting-plays-guide-2026)
- Board reads:
  - a Charmander opener suggests Charizard ex and Rare Candy, so apply early pressure or Boss to stop evolution;
  - three Psychic Energy on Gardevoir ex with a 2-cost attack means the attack is coming and a retreat is affordable;
  - bench count predicts gust targets.
  - Source: [TCG Protectors, Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-reading-opponent-predicting-plays-guide-2026)
- List reads:
  - meta skeletons, e.g. Charizard ex / Pidgeot ex running 3–4 Arven and 2–3 Boss's Orders;
  - with 4 Switch in the list and 3 discarded, the opponent has "at most, one" left, so Paralysis is likelier to stick;
  - with 2 Boss's Orders in the discard and a third possible, protect the vulnerable bench.
  - Source: [TCG Protectors, Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-reading-opponent-predicting-plays-guide-2026)
- Unplayed-card read: if the opponent plays an Item and attacks without a Supporter, they probably lack one, because a player with a draw Supporter would usually play it. — [TCG Protectors, Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-reading-opponent-predicting-plays-guide-2026)
- Playing around outs: identify the opponent's one winning card, for example Boss's Orders on your benched two-Prize Pokémon, and take the slightly worse defensive line. "Make the defensive play. Force them to prove they have the one specific card they need to win." — [TCG Protectors, Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-reading-opponent-predicting-plays-guide-2026)
- Track what the opponent draws and keeps at the end of their turn. An Ultra Ball whose fetched Pokémon is not then played signals a setup piece held in hand, which Iono can punish. Keep Iono and Boss's Orders for the late game. (Reddit r/pkmntcg "How do I use Iono properly", c. Dec 2024; page could not be fetched, search summary only) — [r/pkmntcg thread (mirror)](https://lr.in.psf.lt/r/pkmntcg/comments/1hd5y7q/how_do_i_use_iono_properly)
- Psychology: "there isn't a lot of psychology in the game currently". Nance judged bluffing largely obsolete in 2014. — [Erik Nance, SixPrizes, Nov 2014](https://sixprizes.com/2014/11/07/no-false-move/). Contrasting older view: you can often gauge an opponent's hand from body language (snippet only) — [PokeBeach, "Psych Up! — 14 Ways to Up Your Game", Nov 2017](https://www.pokebeach.com/2017/11/psych-up). A follow-up lists signals such as the opponent's actions on their previous turn indicating a poor hand (snippet only) — [PokeBeach, "Optimization", Nov 2017](https://www.pokebeach.com/2017/11/optimization)
- Hand disruption denies the opponent their plan: Marnie (and by extension Iono and Judge) "messing with our opponent's hand" is a bonus. — [Pokémon.com Blissey V Triple Play](https://www.pokemon.com/us/strategy/pokemon-tcg-triple-play-powerful-decks-featuring-blissey-v-from-sword-shield-chilling-reign) (search summary)

### Inferences
Concepts and the log evidence for each.
- **Gust exposure.**
  - Definition: the set of benched Pokémon the opponent can KO next turn with Boss's Orders, Counter Catcher or Prime Catcher plus their visible attack, weighted by Prize value.
  - Log evidence of the mistake: the opponent gusts and KOs a Pokémon the player benched in their previous turn that was not required.
  - Also: the player had a line that removed or protected the target and did not take it, for example not benching, retreating, or using a Tool such as Bravery Charm or a "can't be gusted" effect.
- **Copies-remaining tracking.** Visible copies (discard, played, prized once revealed) are compared with the expected list count to infer the maximum remaining. A tool can compute this from the log plus an inferred list, and from that the "opponent's outs" count.
- **No-Supporter tell.** In an opponent turn with no Supporter played (while the opponent was not Supporter-locked), raise the posterior that their hand lacks a draw or gust Supporter. This is useful for "was it safe to bench X?" reviews.
- **Search-not-played tell.** A Pokémon fetched by a search card but not benched or evolved that turn reveals a known card in hand: an evolution held for next turn, or a counter-attacker.
- **"Make them prove it."** When the opponent has exactly one out (a specific card), choose the line that loses only to that card. Review this by comparing the line chosen with the line whose loss condition required fewer opponent cards.
- **Bluffing is minimal.** For a software tool, treat bluffing as out of scope. Focus on inference from public information, which is the bulk of what coaches teach.

### Gaps
- No source fetched gives a Bayesian or quantitative framework for hand reading in Pokémon. All are qualitative.
- No 2025–2026 source specifically covers inference on TCG Live. For example, on Live the opponent's hand count is displayed and the log records searches, which may make tracking easier than in paper. This is unverified; see Q7.

---

## Q5. Damage math: KOs, Weakness and Resistance, modifiers, two-hit KOs, spread

### Takeaway
The rulebook defines a strict damage order: base damage, then attacker-side modifiers, then Weakness, then Resistance, then defender-side modifiers. Damage *counters* placed directly skip all of it. Coaches add Prize-value accounting and prize mapping:
- ex = 2 Prizes, Mega Evolution ex = 3;
- the standard 2-2-2 map;
- picking single-Prize KOs to force bad trades.

Missing a modifier is the classic damage error.

### Cited Findings
- Damage order:
  1. base damage (if the attack places damage *counters*, stop: they ignore Weakness, Resistance and effects);
  2. effects on your Active, such as "does 40 more damage (before applying Weakness and Resistance)" (stop if damage is 0);
  3. add Weakness;
  4. subtract Resistance;
  5. effects on the opponent's Active, such as "takes 20 less damage (after applying W/R)";
  6. one counter per 10 damage; damage of 0 or less places nothing.
  - Source: [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- Don't apply Weakness or Resistance to Benched Pokémon. Dual types apply Weakness, then Resistance. — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- Pokémon Checkup between turns: Poison places 1 counter; Burn places 2 counters, then a flip; Asleep flips; Paralysis wears off. Effects that happen "during Pokémon Checkup" also resolve here. — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)
- Prize values: Pokémon ex 2 Prizes (rulebook); Mega Evolution Pokémon ex 3 Prizes ("When your Mega Evolution Pokémon ex is Knocked Out, your opponent takes 3 Prize cards"). — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf); [Bulbapedia, Pokémon ex (TCG)](https://bulbapedia.bulbagarden.net/wiki/Pok%C3%A9mon_ex_(TCG)); [TCGCollector, Mega Mawile ex](https://www.tcgcollector.com/cards/68011/mega-mawile-ex-mega-evolution-094-126). Note that the TCG Protectors 2026 prize guide wrongly lists "Pokémon ex / VSTAR / Mega ex" as 2 Prizes, which conflicts with the card text: [TCG Protectors, Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-mapping-guide-2026)
- Prize modifiers exist on cards. Example: Mega Gengar ex makes Darkness Pokémon KO'd by damage from an opponent's ex give up 1 fewer Prize. — [Bulbapedia search summary / TCGCollector, Mega Gengar ex](https://www.tcgcollector.com/cards/67762/mega-gengar-ex-mega-dream-ex-240-193)
- Prize mapping:
  - "A prize map is your planned KO sequence";
  - 2-2-2 means three ex KOs; 1-1-2-2 chips single-Prize Pokémon first;
  - count the opponent's remaining Prizes so you can force bad trades;
  - "fall behind on purpose" to turn on Counter Catcher (an Item gust, playable alongside a Supporter), with the risk "only if you survive the KO".
  - Worked example against Charizard ex: a Boss's Orders gust line for 1 Prize was preferred over a direct 2-Prize hit because it "conserves energy for later ex KOs".
  - Source: [TCG Protectors, Prize Mapping Guide 2026, 26 Jan 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-mapping-guide-2026)
- Against bulky multi-Prize decks, a 3-3 map (KO two VMAX) is high risk, high reward. "Forcing the 7th prize" means making the opponent need an extra KO beyond six Prizes' worth, which breaks their map. — [TCG Protectors, Prize Trade guide](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-prize-trade-guide-advanced-prize-mapping) (search summary)
- Bulky attackers the opponent cannot one-hit KO swing the prize trade. A missed attack means it is "no longer considered a Prize trade". (snippet only) — [PokeBeach, "Finding Your Path — How To Win at the Pokemon TCG"](https://pokebeach.com/?p=216586)
- Miscounting damage is common and "not a math problem"; it comes from forgotten modifiers (Hard Charm, Strong Energy). — [Erik Nance, SixPrizes, 2014](https://sixprizes.com/2014/11/07/no-false-move/)
- Healing timing to waste the opponent's damage: let the opponent hit a Benched Oinkologne ex, then Cheryl heals all of it and you re-attach. — [Pokémon.com, Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)

### Inferences
- **KO calculator concept.** For each attacker-target pair reachable this turn (Active, or gustable Bench), compute damage after all modifiers in rulebook order. Mark KO, two-hit-KO (2HKO) or neither.
  - Log evidence of a **missed KO**: the attack left the target with HP of 30 or less (a typical modifier size), or with HP the player's unused hand or board modifier would have covered.
  - Log evidence of **missed lethal**: the player had a gust plus an attack that reached the last Prizes and took another line.
- **Two-hit-KO setup.** A non-KO attack is fine if it leaves the target in range of next turn's attack or of spread damage. The mistake is spreading damage that sets up nothing, or attacking a Pokémon the opponent can heal or retreat to waste the damage.
- **Prize-value targeting.** Choosing between a 1-Prize, 2-Prize (ex) or 3-Prize (Mega ex) KO should follow the map. Log evidence: taking a KO that leaves the player on an odd Prize count the opponent's deck cannot easily finish versus one it can, against what the map recommends. This is advanced and needs a full prize-map model.
- **Counter-damage (bench placement).** Damage counters placed directly (spread, Abilities) skip Weakness and Resistance. A tool should never apply W/R to counter placement or to Bench damage.
- **Prize-value bug risk.** The tool must encode Mega ex = 3 Prizes. At least one 2026 strategy blog has it wrong.

### Gaps
- No fetched source offers worked two-hit-KO or spread-damage maths (for example Dusknoir- or Munkidori-style counter placement).
- I found no published list of common modifier sizes in the current Standard format; that needs a card database.

---

## Q6. Misplays commonly identified in reviews

### Takeaway
Across the sources the recurring misplays are:
- wrong order: search before draw, Energy before draw, reveal before gust;
- over-benching multi-Prize support Pokémon;
- miscounted damage and forgotten modifiers;
- not considering the opponent's next-turn KO;
- spending Iono or Boss's Orders early;
- holding dead cards into a late Iono;
- discarding needed cards to Ultra Ball or Research;
- failing to execute the deck's plan consistently.

Pure interface errors (misclicks, forgotten Abilities) are widely discussed in the community but I found no authoritative source cataloguing them.

### Cited Findings
- Wrong-sequence mistakes:
  - Ultra Ball before Professor's Research, then discarding the searched card;
  - attaching Energy before drawing;
  - Tool and Energy before Sabrina;
  - benching multi-Prize Pokémon before you need them.
  - Source: [TCG Protectors, Feb 2026](https://tcgprotectors.com/blogs/pokemon-blog/pokemon-tcg-advanced-sequencing-guide-grandmaster-playbook)
- Not considering the opponent's KO next turn. Weak turns are often caused by a decision one or two turns earlier. (snippet only) — [PokeBeach, Feb 2024](https://www.pokebeach.com/?p=282321)
- Miscounting damage by forgetting modifiers. "Very few players execute a deck's strategy flawlessly every time." — [Erik Nance, SixPrizes, 2014](https://sixprizes.com/2014/11/07/no-false-move/)
- Keeping unusable cards in hand late makes Iono more damaging; "get rid of non-usable cards to minimize the damage." — [Ultimate Guard, Jun 2023](https://ultimateguard.com/en/blog/enter-iono-hand-disruption-to-another-level-pokemon)
- Spending Iono or Boss's Orders early instead of saving them for the late game (Reddit community advice; search summary only) — [r/pkmntcg (mirror)](https://lr.in.psf.lt/r/pkmntcg/comments/1hd5y7q/how_do_i_use_iono_properly)
- Miriam shuffling back the wrong Pokémon (Tatsugiri) because the discard pile was not prepared first. — [Pokémon.com, Apr 2023](https://www.pokemon.com/us/strategy/scarlet-violet-triple-play-dondozo-arcanine-ex-and-oinkologne-ex)

### Inferences
Misplay taxonomy with log signatures (proposed):

| Misplay | Detectable signature in an ordered turn log |
|---|---|
| Search before draw | Search Item, then draw Supporter, in the same turn (see Q1 S1 exceptions) |
| Energy before info | Manual attach before any draw or search; attach target ≠ attacker and target unused |
| Over-benching | Multi-Prize Pokémon benched with no Ability use or attack within 2 turns; later gusted |
| Bench-out / donk risk | Turn ends with 0 Benched Pokémon while a Basic was in hand or searchable |
| Missed attack | Turn ends without attacking when an attack was affordable and non-detrimental |
| Missed KO / lethal | Computed KO or lethal line available (gust + modifiers + attack); different line chosen |
| Forgotten Ability | Once-per-turn Ability on board, not used, with a beneficial use available (e.g. a draw Ability with deck > 0 and no downside) |
| Wasted Supporter | No Supporter played with one in hand; or Research discarding key resources when Iono or another option was better |
| Draw-to-N then Research | Draw-to-N Ability used, then Research played |
| Wrong attach target | Energy attached to a Pokémon that never used it, while the attacker was one Energy short |
| Over-extension into a wipe | Many low-HP Pokémon benched against a known spread deck |
| Late-game Iono exposure | Large hand held of cards that could have been played (bench, attach, Tools) at turn end while opponent Iono was likely |
| Reveal before gust | Tool, Energy or evolve on the attacker before Sabrina, Prime Catcher or similar in the same turn |
| Thinning misorder | Deterministic search for target cards before a random reveal for the same target |
| Retreat waste | Manual retreat paying Energy when a free switch (Switch, a pivot) was in hand or used later the same turn |

- "Misclick" in TCG Live is the digital analogue of an illegal or unintended play. In a log it shows only indirectly, for example attaching to an obviously wrong Pokémon or conceding the turn early. No reliable detector exists without intent data.

### Gaps
- I found no authoritative review-based statistics on misplay frequency.
- I found no published catalogue of TCG Live misclick patterns. The Pokémon Community forum shows only interface issues: missing reveal art and incorrect log entries, for example Parasect's Panic Spores damage source logged wrongly. — [Pokémon Community, "missing information during battles"](https://community.pokemon.com/en-us/discussion/1100/missing-information-during-battles); [TCG Live known issues tracker, 24 Apr 2026](https://community.pokemon.com/en-us/discussion/23664/pokemon-tcg-live-known-issues-tracker-updated-04-24-26)

---

## Q7. TCG Live versus paper

### Takeaway
Sources are thin. The fetched material shows that Live's log can carry display errors, and that Live has its own match timing (25 minutes per player per one guide, unverified). It does not document how Live's rule automation changes in-turn decisions. Most "Live versus paper" articles compare Live with TCG Pocket.

### Cited Findings
- Live has categories of missing in-battle information. For example, card art sometimes fails to load when the opponent reveals a card searched from their deck. — [Pokémon Community forum](https://community.pokemon.com/en-us/discussion/1100/missing-information-during-battles)
- Some Battle Log entries show incorrect information, for example the damage source for Parasect's Panic Spores. — [TCG Live known issues tracker, updated 24 Apr 2026](https://community.pokemon.com/en-us/discussion/23664/pokemon-tcg-live-known-issues-tracker-updated-04-24-26)
- Each player reportedly has 25 minutes of thinking time per match, and matches last 20–50 minutes. (Russian BlueStacks guide; low authority) — [BlueStacks guide](https://www.bluestacks.com/ru/blog/game-guides/pokemon-tcg-live/ptcg-tips-tricks-ru.html)
- Early ladder opponents are weak; competitive matches start around Great League, so ladder results are not tournament testing. — [Robin Schulz, Limitless, "Pokémon TCG Live Tips", 2 Nov 2022](https://limitlesstcg.com/pokemon-tcg-live-tips)
- A third-party Live mod, "PTCGL Prize Tracker", works out which cards are prized when you search your deck. It is in development, does not track the Lost Zone, and resets after updates. This shows players offload Prize checking to tools on Live. — [itch.io, PTCGL Prize Tracker](https://inevitable2002.itch.io/ptcgl-prize-tracker)
- Paper requires players to perform mulligans, shuffles and damage counting manually. — [Official Rulebook, ©2023](https://www.pokemon.com/static-assets/content-assets/cms2/pdf/trading-card-game/rulebook/par_rulebook_en.pdf)

### Inferences
These are reasoned, not sourced, and should be verified before going in the report.
- Live enforces legality: one Supporter, one Energy, no evolving on the first turn. Illegal-play errors therefore mostly vanish, and errors shift to *choice* errors and misclicks.
- Live applies damage arithmetic automatically, so "miscounted damage" on Live becomes "failed to foresee the KO" (planning), not arithmetic.
- Live does not forget triggered or mandatory effects, but optional once-per-turn Abilities can still be forgotten.
- Live's battle log gives an ordered list of plays per turn. That is the evidence base for every detector proposed in Q1 and Q6. Paper has no log unless one is recorded manually.
- Hidden-information tracking (discard counts, opponent hand size) is easier on Live because the client displays zones. Physical tells (body language, the PokeBeach 2017 "Psych Up" ideas) are absent on Live.

### Gaps
- I found no authoritative source (official, Limitless or a top player) describing which rules TCG Live automates, how its chess clock or timer works in current ladder and tournament modes, or how log fidelity affects review. The official TCG Live help pages and patch notes were not fetched. This is a key gap for the report.
- I found no source comparing misplay rates between paper and Live.
