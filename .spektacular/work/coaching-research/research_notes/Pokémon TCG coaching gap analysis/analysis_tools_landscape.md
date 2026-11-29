# Landscape of Game-Analysis and Coaching Software (Pokémon TCG and Analogues), as of November 2026

(Saved by the coordinator from the researcher's returned text; the researcher's own file write was refused by the harness.)

Scope note: researched 2026-11-28 via WebSearch/WebFetch only (no browser tools). All URLs accessed 2026-11-28; page publication dates given where the page states them. Several vendor sites (lichess.org/faq, 17lands metrics page, journals.sagepub.com) refused automated fetching; claims from those rely on secondary sources and are flagged. Note: tcgreplay.app appears in search results; it is the project this research supports and is listed only for completeness.

Summary from the researcher:
- Pokémon TCG tooling is strong on tracking and replay (Full Bench: free, open source, log replay; DeckSequence: $59.99/yr Pro; TCG DeckIQ, Trainingcourt, TCG Trainer) and meta data (Limitless, TrainerHill), but weak on coaching.
- No mainstream AI coach for Pokémon TCG exists as of Nov 2026. Move-level evaluation exists only in hobby projects: a Nov 27, 2026 GitHub PR "Battle Review" (heuristic Best/Good/Inaccuracy/Mistake labels with prize-odds and honest label caps), Pokékon (German, bring-your-own AI key), and tcgreplay itself. TPCi's 2026 AI activity is a $300k+ Kaggle bot competition, not a coach.
- Most transferable cross-game features: Chess.com expected-points-loss labels (rating-scaled, incl. "Miss"), key moments and "Retry" with hints; Lichess "find it yourself first"; Chessable spaced repetition (Lichess users request personalised mistake puzzles, unbuilt); GTO Wizard EV-loss-per-decision aggregated into ranked leaks then drills; HSReplay/17lands opening-hand and card win rates split by turn order and opponent; Replay Coach (MTGA) linking each AI claim to its replay moment.
- Evidence on what improves players is thin: one 2026 Psychological Science study (40k+ chess players) associates review/puzzles/lessons with faster rating gains than playing (observational; abstract snippet only). Common complaints: vague coach text, accuracy scores assuming perfect opponents. Badges/recaps look like engagement.
- Not covered: TCG ONE status, Legends of Runeterra, Aim Lab, Blitz.gg, op.gg, Upswing, MTGO replays, Forge AI, Reddit opinion on PTCG tools; Lichess FAQ, 17lands glossary and the study page blocked fetching.

## 1. Pokémon TCG tools (trackers, log parsers, replayers, probability, simulators, AI coaching)

### Takeaway
The Pokémon TCG ecosystem is rich in win-rate/matchup tracking (Full Bench, DeckSequence, TCG Trainer, mobile apps) and meta data (Limitless, TrainerHill), and log-to-board replay is now common (Full Bench, DeckSequence, TCG DeckIQ, Trainingcourt). Move-level evaluation or coaching is almost absent: as of Nov 2026 the only examples are hobbyist (a heuristic Best/Good/Inaccuracy/Mistake turn labeller in a GitHub PR; a German BYO-key AI analyser; tcgreplay). No official or mainstream AI coach exists; The Pokémon Company's 2026 AI activity is a bot-building competition, not a coaching product.

### Cited Findings
- Full Bench runs beside PTCG Live, detects game end, copies/parses the battle log, names both decks from played cards; mobile users paste logs; duplicates deduped — [Full Bench](https://fullbench.gg/)
- Full Bench reads only the post-match log (no client modification, memory reading or packet inspection); Windows, Mac beta; desktop app open source — [Full Bench](https://fullbench.gg/); [GitHub](https://github.com/heatfireash/FullBench)
- Full Bench personal stats: 30-day record/win rate, deck and matchup results, first vs second splits, named deck versions for comparison — [Full Bench](https://fullbench.gg/)
- Full Bench global public stats: top decks with meta share and first-turn data, full matchup chart, meta-share trends — [Full Bench](https://fullbench.gg/)
- Full Bench replays: turn-by-turn board beside the log, adjustable speed, jump to turn, hover-enlarge, own plays highlighted; share links strip player names — [Full Bench](https://fullbench.gg/)
- Full Bench also: OBS overlay; free, no paid tier, no game limits; no coaching feature — replays pitched as a way to "find the play that decided a game" — [Full Bench](https://fullbench.gg/)
- DeckSequence: paste a PTCG Live log to auto-fill result, turn order and prizes; imports PTCGL/Limitless deck exports; paper via quick form — [DeckSequence](https://decksequence.com/); [Google Play](https://play.google.com/store/apps/details?id=dev.ayax.decksequence)
- DeckSequence free tier: overall and per-deck record, opponent decks faced, ladder/locals/Regionals split — [DeckSequence](https://decksequence.com/)
- DeckSequence Pro ($59.99/yr): matchup win rate, per-opponent-deck record, win rate per deck version, head-to-head version comparison, card seen/played frequency; results unlock after 5 matches — [DeckSequence](https://decksequence.com/)
- DeckSequence Deck Consistency: mulligan rate and by-turn draw probabilities; deck-builder opening-hand checks — [DeckSequence](https://decksequence.com/)
- DeckSequence replays: turn-by-turn with both boards, your hand and discards; share links with turn-pinned comments for a testing partner — [DeckSequence](https://decksequence.com/)
- TCG Trainer (manual, free): log both decks, result, first/second, IDs/byes; Swiss vs top cut separated — [TCG Trainer](https://tcgtrainer.app/)
- TCG Trainer: tag losses with reasons ("dead draw", "prized key card", "bad matchup") and see your most common loss reasons; decklist diff; CSV export; UK events — [TCG Trainer](https://tcgtrainer.app/)
- TCG DeckIQ: Deck Analyzer (opening hand, mulligan, Prize and Turn 1 probabilities); Game Review replays PTCGL logs on a visual board; stats and tournament tools. No stated method for judging plays, no AI mention, no price — [TCG DeckIQ](https://tcgdeckiq.com/)
- Pokemon-TCG-Live-Monitor: background log capture, dashboards, Excel export, OpenAI-based deck identification; no move-level review — [GitHub](https://github.com/lavahawk/Pokemon-TCG-Live-Monitor)
- Pokékon: parses German PTCGL logs; BYO-key AI analysis flags key moments and mistakes (from search summary; unverified) — [GitHub](https://github.com/konradthiemann/Pokekon)
- PTCG Live Analyser: pairs screen recordings with the log; manual "misplay" notes — [GitHub](https://github.com/Lauraeslevanrooijen/pokemontcg_analyser)
- Trainingcourt.app: imported PTCGL logs shown as readable turns — [trainingcourt.app](https://trainingcourt.app/about)
- Mobile manual trackers: PokeDuel (matchup breakdowns, daily meta tier list, on-device storage; listings conflict on iOS-only vs Android) — [App Store](https://apps.apple.com/us/app/id6763861231); [AppGoblin](https://appgoblin.info/apps/com.aaronli.pokeduel); VS Log — [App Store](https://apps.apple.com/se/app/vs-log/id6480299526); TCG Battle Log & Rate Tracker — [App Store](https://apps.apple.com/gh/app/tcg-battle-log-rate-tracker/id6762084071)
- "Battle Review" PR on AvinDesilva/pokemon-ai-agent (Nov 27, 2026) — [GitHub PR #1](https://github.com/AvinDesilva/pokemon-ai-agent/pull/1):
  - parses current and older PTCGL log formats, infers which player is you, names decks by main attackers, replays on a mat with a scrubber;
  - infers the opponent's list from revealed cards (max copies seen at once as a minimum);
  - prize odds: paste your list for per-card prized probability; mark cards found missing during searches to update;
  - builds each candidate turn and scores the resulting board; a skipped KO makes the turn at least an Inaccuracy, a Mistake if the KO would have won;
  - Boss's Orders-style threats treated probabilistically; labels capped when you used an effect the engine can't simulate; engine's suggested line shown on the mat with a score breakdown;
  - stated limits: energy mis-tracked when Pokémon share a name; no-damage attacks and some trainers not simulated; card data source goes offline 2027-03-01.
- tcgreplay.app (this project), per search results: an AI assistant rebuilds the game from a pasted log, coaches, rewinds to try better lines, asks why you made a play first, rates decisions separately from outcomes — [tcgreplay](https://tcgreplay.app/)
- TrainerHill: Deck Profile/Breakdown/Matchups/Meta Trend; Card Usage/Trend/Matchups (outcomes by copy count); Deck Evolution/Diff; Tier List Builder; Bracket Predictor (simulates top cut from historical matchups); Battle Journal+ (Patreon only); external Prize Checker for prize-mapping practice — [TrainerHill](https://www.trainerhill.com/)
- Limitless Labs / play.limitlesstcg.com: per-event matchup tables with W/L/T and win rates; many matchups under 20 games — [Limitless Labs](https://labs.limitlesstcg.com/0065/decks/rocket-mewtwo-ex/matchups); [Limitless Labs "Other"](https://labs.limitlesstcg.com/0069/decks/other/matchups)
- PTCG Sim: free online simulator, formats back to the 2011 Worlds format, online 2-player; a reported soft-lock bug; no changelog found — [SI.com](https://www.si.com/esports/pokemon/how-to-use-ptcg-sim)
- pokemoncard.io Battle Table: manual simulator logging every move to a sidebar; solo, bot and online; replaced their old solo playtester — [pokemoncard.io](https://pokemoncard.io/article/introducing-the-battle-table-a-manual-pokemon-tcg-simulator)
- Kaggle "Pokémon TCG AI Battle Challenge": started Jun 16, 2026; separate Strategy category closed Sept 13, 2026; $300k+ prizes; Final Stage in Japan Sept 2026. A bot competition, not a coach — [PokeBeach](https://www.pokebeach.com/2026/06/the-pokemon-company-launches-ai-competition-to-build-the-strongest-pokemon-tcg-player-featuring-300000-in-prizes); [Kaggle](https://www.kaggle.com/competitions/pokemon-tcg-ai-battle); [Kaggle Strategy](https://www.kaggle.com/competitions/pokemon-tcg-ai-battle-challenge-strategy)
- A research group describes learning PTCG through pure self-play — [Agents Lab](https://agents-lab.org/blog/pokemon-ai-battle/)

### Inferences
- Tracking and replay are free and commoditised; a playmat coach should interoperate and differentiate on decision-level review.
- Proven PTCG features that transfer directly: first vs second splits, deck versions, loss-reason tags, turn-pinned comments, prize odds updated by searches, opponent-list inference, prize-mapping practice.
- The Battle Review labeller shows heuristic labels are buildable but brittle; capping a label when the engine is unsure is a good honesty pattern.

### Gaps
- TCG ONE status not found; no standalone hypergeometric calculator fetched; no Reddit opinion on PTCG tools; official PTCGL match history and Limitless tracker features not checked.

## 2. Magic: The Gathering analogues

### Takeaway
MTG tools centre on aggregate card metrics (17lands) and overlay trackers (Untapped.gg). Arena has no built-in replay. Misplay detection exists only as early AI summaries (Replay Coach) with fallibility warnings.

### Cited Findings
- 17lands metrics: GIH WR (win rate when the card was in hand at all), OH WR (in the opening seven), IWD (GIH WR minus win rate when never drawn); community doc says IWD above 4% suggests a bomb — [MTG Arena Zone](https://mtgazone.com/17lands-in-defense-of-the-data/); [MTGA_Draft_17Lands docs](https://unrealities.github.io/MTGA_Draft_17Lands/docs.html)
- 17lands team: IWD is an unweighted simple difference and may overvalue powerful late-game cards — [MTG Rocks](https://mtgrocks.com/best-and-worst-cards-to-draft-in-one-according-to-data/)
- Read card win rates against the user baseline (~56.5% in one set review) — [MTG Arena Zone](https://mtgazone.com/alchemy-horizons-baldurs-gate-limited-archetypes-overview/)
- Untapped.gg overlay: your list, remaining cards, per-card draw probability, opponent's played cards; personal stats (ladder, decks, matchups); deck database; Draftsmith — [Untapped.gg](https://mtga.untapped.gg/companion); [Inven Global](https://labs.invenglobal.com/articles/9111/untappedgg-launches-personal-statistics-profile-pages-for-mtg-arena)
- MTG Wiki tracker comparison table — [MTG Wiki](https://mtg.wiki/page/Magic:_The_Gathering_Arena/Tracker_Apps)
- Arena has no built-in replay; players request turn-by-turn replay and post-game analysis — [outof.games](https://outof.games/news/9547-card-game-clients-need-proper-replay-tools/); [Wizards feedback: replay](https://feedback.wizards.com/forums/918667-mtg-arena-bugs-product-suggestions/suggestions/50806568-add-match-history-replay-with-turn-by-turn-review); [Wizards feedback: post-game analysis](https://feedback.wizards.com/forums/918667-mtg-arena-bugs-product-suggestions/suggestions/50676428-implementing-post-game-analysis)
- Replay Coach reads Arena logs, writes an AI summary, links each claim to the Untapped replay moment, warns the AI is not infallible (from search summary; original post not fetched)
- Most published Arena log-format docs are outdated (2026 write-up) — [DEV](https://dev.to/manasightgg/everything-we-know-about-the-mtg-arena-log-file-in-2026-1k7l)

### Inferences
- Personal 17lands-style metrics transfer: win rate when a card is in the opening hand, when it is prized, impact of drawing tech cards; each needs a sample-size threshold.
- Replay Coach's "every claim links to the replay moment" maps to jumping the playmat to the turn in question.

### Gaps
- MTGO replays, Forge AI, MTGA Assistant not researched; 17lands glossary blocked; Replay Coach source not read directly.

## 3. Hearthstone, Legends of Runeterra, Marvel Snap

### Takeaway
HSReplay pioneered conditional mulligan statistics (in-game guide Premium-only). Firestone and Untapped's Marvel Snap tracker are overlays. Data tools, not coaches.

### Cited Findings
- HSReplay mulligan data: per-card mulligan win rate and keep %, filterable by who goes first and by opponent class — [HSReplay 2020-07-23](https://articles.hsreplay.net/2020/07/23/card-mulligan-data/); [The Art of the Mulligan 2019-04-15](https://articles.hsreplay.net/2019/04/15/the-art-of-mulligan/); [Player initiative filter 2019-04-08](https://articles.hsreplay.net/2019/04/08/player-initiative-filter/)
- HSReplay deck pages: popularity and win rate over time, matchups vs archetypes, popular variants to compare; tier lists — [HSReplay 2017-04-04](https://articles.hsreplay.net/2017/04/04/introducing-hsreplay-net-statistics/); [outof.games](https://outof.games/news/322-getting-better-at-hearthstone-how-to-use-hsreplay-to-improve-your-mulligans/)
- Hearthstone Deck Tracker in-game Mulligan Guide is Premium only — [HSReplay downloads](https://hsreplay.net/downloads)
- Data analysis in Hearthstone — [PC Gamer](https://pcgamer.com/how-data-analysis-is-helping-hearthstone-players-crush-their-opponents)
- Firestone: mostly free overlay (remaining deck, opponent hand, graveyard); no replay confirmed; wiki mirror last updated May 2025 — [wiki mirror](https://github-wiki-see.page/m/Zero-to-Heroes/firestone/wiki/Firestone-features); [Gameleap](https://gameleap.com/articles/unleash-your-hearthstone-potential-top-overlays-and-addons-for-hearthstone)
- outof.games (Robert Veitch): MTGA, Hearthstone and Snap rely on third-party match history; Mythgard did it well; wants event logs with card IDs and patch numbers; shared replays should hide unrevealed opponent cards and anonymise names; personal stats separate from global data — [outof.games](https://outof.games/news/9547-card-game-clients-need-proper-replay-tools/)
- Untapped Marvel Snap: desktop overlay beta (account required) tracking destroyed/discarded cards; Android app auto-detects deck and tracks opponent cards — [Shacknews](https://shacknews.com/article/133779/marvel-snap-deck-tracker-untapped); [Untapped Android](https://snap.untapped.gg/android-tracker); [HearthSim help](https://help.hearthsim.net/en/articles/12270868-marvel-snap-android-app-and-deck-tracker-overlay-for-mobile)
- Marvel Snap Zone tracker: wins, losses, win rate, cubes, decks used — [Marvel Snap Zone](https://marvelsnapzone.com/marvel-snap-tracker-companion-app-beta-available-now/)

### Inferences
- The mulligan model maps to PTCG setup: win rate by opening Active or Turn 1 Supporter access, split by first/second and opponent archetype.
- The outof.games privacy list is a checklist for shareable replays.

### Gaps
- LoR trackers/status not researched; HSReplay 2026 pricing not found (articles 2017–2020).

## 4. Chess

### Takeaway
Most mature review UX: expected-points-loss labels (rating-scaled), key moments, Retry with hints, coach commentary, accuracy and per-game rating, Lichess "Learn from your mistakes", Chessable spaced repetition. Users praise the engine and retry loop; criticise vague comments and accuracy assuming perfect opponents.

### Cited Findings
- Chess.com classifications (help article Feb 9, 2026) by expected points lost: Best 0; Excellent ≤0.02; Good 0.02–0.05; Inaccuracy 0.05–0.10; Mistake 0.10–0.20; Blunder 0.20–1.00. Special: Great (critical to outcome, more generous for newer players); Brilliant (good piece sacrifice, not if already completely winning or ending worse); Miss (failing to punish an opponent's mistake). Winning/equal/losing thresholds scale with rating — [Chess.com Help](https://support.chess.com/en/articles/8572705-how-are-moves-classified-what-is-a-blunder-or-brilliant-and-etc)
- Chess.com Game Review (help article Sept 25, 2026): key moments (first is usually the last book move; Coach names the opening, your history with it, suggests a course; "Next" jumps between key moves); Retry a key position with hints (e.g. "Show Fork"), correct retry shows what your score would have been, wrong one is explained, retries feed adjusted accuracy; Coach comments every move (switchable, read aloud or muted); Accuracy 0–100; Game Rating estimates play level in that game; optional skill points and course recommendations; free = accuracy, labels, self-analysis; unlimited review Premium; deeper analysis Diamond — [Chess.com Help](https://support.chess.com/en/articles/8584089)
- Complaints: coach comments vague ("Hm that move looks wrong to me") while engine eval useful; review assumes perfect opponent; accuracy misleading; defenders call it "fun" — [Chess.com forum](https://www.chess.com/forum/view/for-beginners/does-anyone-else-think-the-game-review-feature-is-kind-of-useless?lc=1); [Chess.com blog](https://chess.com/blog/DSTirana1/why-the-game-review-is-not-very-helpful); [Chess.com forum (beginners)](https://www.chess.com/forum/view/for-beginners/why-chess-com-is-failing-for-beginners-and-how-it-could-improve)
- Accuracy means less below ~2000 — [Lichess blog](https://lichess.org/@/TheCommandalorian/blog/why-engine-accuracy-isnt-as-useful-as-it-seems-at-least-for-sub-2000-players/keTtDKGu)
- Lichess "Learn from your mistakes": you find a better move; best move shown only on request; flip sides; works on imported games once analysed — [Lichess blog](https://lichess.org/blog/WFvLpiQAACMA8e9D/learn-from-your-mistakes). Covers only some inaccuracies — [Lichess forum](https://lichess.org/forum/lichess-feedback/how-works-learn-from-your-mistakes-because). Users request it across all games and as saved recurring puzzles; unbuilt — [all games](https://lichess.org/forum/lichess-feedback/create-learn-from-your-mistakes-across-all-games); [personalised puzzles](https://lichess.org/forum/lichess-feedback/personalized-puzzles--turning-game-analysis-into-active-growth)
- Chessable MoveTrainer: answer by playing the move; lines return at growing intervals, sooner if failed; best for discrete knowledge; authoring awkward; algorithm unpublished — [Chess.com Help](https://support.chess.com/en/articles/10319267-when-will-the-variations-be-ready-for-my-review); [Andy Matuschak](https://notes.andymatuschak.org/zDr94hP6bG3jJYrdYy8B5hx); [Zwischenzug](https://zwischenzug.substack.com/p/spaced-repetition)
- Engine lines often exceed what non-experts can follow — [arXiv 2505.03251](https://arxiv.org/pdf/2505.03251)

### Inferences
- Transfer: labels from estimated win-probability loss scaled to level; "Miss" for a missed KO/Boss's Orders/lethal; key-moment navigation; retry the turn on the same board with hints (fits rewind/branch); ask the player to find the play first; per-game estimated rating; spaced-repetition drill queue from own mistakes.
- Avoid: vague commentary, judging against perfect opponent play, long engine lines.

### Gaps
- Lichess FAQ (accuracy formula, thresholds, explorer, Insights) blocked; Chess.com puzzles from own games unconfirmed.

## 5. Poker

### Takeaway
Two review models: GTO Wizard compares decisions with a solver (EV loss and GTO score per decision, leak filters, then drills); PokerTracker benchmarks stats against winning players. Sources mostly affiliate review sites.

### Cited Findings
- GTO Wizard Analyzer 2.0 (Dec 2024): upload hand histories for mistakes and leaks; advanced stats; filters by preflop action, position, street; saved reports — [PokerNews](https://www.pokernews.com/news/promotions/2024/12/gto-wizard-unveils-upgraded-hand-history-analyzer-47632.htm)
- Analyzer table: EV, GTO score, frequency differences; aggregated reports Premium+ — [VIP-Grinders](https://www.vip-grinders.com/poker-tools/gto-wizard/)
- GTO Wizard coaching video ranks biggest leaks by EV loss, then replays those hands — [PokerStrategy (updated 21 Feb 2026)](https://www.pokerstrategy.com/news/content/How-to-spot-your-biggest-leaks_134130/)
- GTO Wizard Trainer: feedback after every action (correct?, optimal play, EV gained/lost); custom drills for any spot/street; adjustable pace, up to 4 tables; RNG mode for mixed strategies; difficulty levels; per-session stats; 46 heads-up drills over 4 levels — [PokerNews Trainer](https://www.pokernews.com/poker-tools/gto-wizard/trainer.htm); [heads-up drills](https://www.pokernews.com/strategy/level-up-your-heads-up-game-gto-wizard-drills-51320.htm); [five levels](https://www.pokernews.com/strategy/five-levels-trainer-mastery-gto-wizard-46528.htm)
- Import quality strongly affects review fidelity — [WifiTalents](https://wifitalents.com/best/poker-hand-analysis-software/)
- PokerTracker 4 Leak Tracker: compares your stats with winning-player benchmarks; auto import — [PokerListings](https://www.pokerlistings.com/poker-tools/trackers/poker-tracker-4); [VIP-Grinders](https://www.vip-grinders.com/poker-tools/pokertracker-4-review/)
- Holdem Manager 3: tracking, HUD, leak reports; method undocumented — [VIP-Grinders](https://www.vip-grinders.com/holdem-manager-3-review-new-features/)
- "Know what your mistakes actually cost" — [poker.academy](https://poker.academy/blog/post/practice-full-hand-training-guide)

### Inferences
- Strongest transfer: win-probability loss per decision rolled up across games into ranked leaks ("you lose most on Turn 2 bench decisions"); habit benchmarks vs strong players' logs; find-leak-then-drill loop fits the playmat's drills.

### Gaps
- GTO Wizard help centre not read ("GTO score" unconfirmed); Upswing not researched.

## 6. Esports

### Takeaway
Composite ratings benchmarked to the population (Leetify 0–100, 50 = average; Mobalytics GPI) and changing strengths/weaknesses lists. Evidence thin and mostly self-published.

### Cited Findings
- Leetify Aim Rating 0–100 vs average (50); inputs incl. headshot accuracy, spotted accuracy, time to damage — [Leetify profile](https://leetify.com/@leatly); [Nomiun](https://nomiun.substack.com/p/which-cs-pros-have-the-best-aim)
- Rebenchmarked to CS2 data (same raw numbers now rate lower) — [Leetify](https://leetify.com/blog/cs2-benchmarks/); overall rating recalibrated with CS2 pro data — [Leetify](https://leetify.com/blog/leetify-rating-update)
- Weak/strong areas change within weeks; tips on shooting, positioning, grenades — [Leetify guide](https://blog.leetify.com/leetify-guide-how-to-start-improving-in-csgo/); [win.gg](https://win.gg/news/8395/how-to-get-better-at-csgo-question-mark-leetify-may-be-the-answer)
- Yearly Recap pages — [Leetify Recap](https://leetify.com/2025/76561199051986758)
- Mobalytics GPI evaluates strengths and weaknesses — [Wikipedia](https://en.wikipedia.org/wiki/Mobalytics)

### Inferences
- Transfer named focus areas (setup, sequencing, resource management, prize mapping), each with a benchmarked score recomputed as games arrive and stating what it is relative to. Recaps look like engagement.

### Gaps
- Aim Lab, Blitz.gg, op.gg not researched; GPI dimensions unconfirmed from primary source.

## 7. Cross-cutting: improvement vs engagement, evidence

### Takeaway
Best evidence: a 2026 observational study of 40k+ chess players linking deliberate-practice activities (review, puzzles, lessons) with markedly greater rating gains than playing. Practitioner consensus: analyse first, check engine after; keep lines short; make the player retrieve the answer. Badges, recaps and skill points look like engagement; no research on their effect on learning found.

### Cited Findings
- Southwick et al. (2026), Psychological Science, "Not All Practice Is Created Equal: Longitudinal Evidence From Over 40,000 Chess Players": "deliberate practice-aligned activities was associated with markedly greater improvements than gameplay" (search snippet only; page 403; effect sizes unverified) — [SAGE](https://journals.sagepub.com/doi/10.1177/09567976261452568)
- Letting the engine think teaches far less than struggling first; analyse your own games first — [chesssolve](https://chesssolve.com/blog/how-to-use-engine-analysis-for-improvement); [Chess Chatter](https://chesschatter.substack.com/p/improve-chess-review-your-own-games)
- Engine lines exceed non-experts' cognitive limits — [arXiv 2505.03251](https://arxiv.org/pdf/2505.03251)
- Lichess withholds the best move until the player tries — [Lichess](https://lichess.org/blog/WFvLpiQAACMA8e9D/learn-from-your-mistakes)
- Chess.com Game Review defended as "fun"; critics say it doesn't help beginners turn reviews into lessons — [Chess.com forum](https://www.chess.com/forum/view/for-beginners/does-anyone-else-think-the-game-review-feature-is-kind-of-useless?lc=1); [Chess.com forum (beginners)](https://www.chess.com/forum/view/for-beginners/why-chess-com-is-failing-for-beginners-and-how-it-could-improve)
- Spaced repetition suits discrete knowledge over holistic judgement — [Zwischenzug](https://zwischenzug.substack.com/p/spaced-repetition)
- Focus areas shift within weeks — [Leetify](https://blog.leetify.com/leetify-guide-how-to-start-improving-in-csgo/)

### Inferences
- Likely to drive improvement: retry/find the better line on the actual board before the answer; ranked leaks by decision cost; spaced drills from own mistakes; short concrete explanations tied to a board state; separating decision quality from outcome.
- Mainly engagement: badges, recaps, streaks, overlays, global tier lists.
- In PTCG, hidden information and draw variance make "accuracy vs engine" weaker than in chess; labels need confidence caveats; capping labels when unsure is worth adopting.

### Feature transfer inventory
| Feature | Origin | How it works | Transfer to a PTCG playmat |
|---|---|---|---|
| Labels by expected points lost | Chess.com | Rating-scaled thresholds | Label each turn by estimated win-probability lost, with hidden-info caveats |
| "Miss" label | Chess.com | Failed to punish opponent's mistake | Missed KO, Boss's Orders or lethal |
| Key moments + Next | Chess.com | Jump between critical moves | Jump board to the turns that swung the game |
| Retry with hints | Chess.com | Replay key position, adjusted score | Rewind/branch the turn, replay with hints |
| Find it yourself first | Lichess | Best move hidden until asked | Ask the player's play before showing the coach's line |
| Accuracy and game rating | Chess.com | 0–100 accuracy; per-game rating | Weak signal; benchmark carefully |
| Spaced repetition of own mistakes | Chessable; requested on Lichess | Lines return at intervals; answer by playing | Drill queue from reviewed games |
| EV loss per decision → ranked leaks | GTO Wizard | Solver comparison; filter by spot | Aggregate win-prob loss by decision type or matchup |
| Drills with instant feedback | GTO Wizard Trainer | Feedback after each action | Position drills on the playmat |
| Benchmarks vs winning players | PokerTracker 4 | Winning-player stat ranges | Habit metrics vs strong players' logs |
| Mulligan/opening-hand win rates | HSReplay; 17lands OH WR | Split by turn order and opponent | Win rate by opening Active / T1 Supporter, by first/second and matchup |
| GIH WR and IWD | 17lands | Win rate when drawn vs not | Personal card impact, incl. when prized |
| Remaining cards / draw odds overlay | Untapped; Firestone | Live overlay | Live draw and prize odds on the playmat |
| Prize odds updated by searches | Battle Review PR | Updates when cards found missing | Prize-mapping helper and drill |
| Prize-mapping practice | TrainerHill Prize Checker | Simulator | Prize-check drill |
| Loss-reason tags | TCG Trainer | Manual tags; most common reasons | Coach-assigned loss reasons, outcome vs decision |
| Turn-pinned comments; shareable replays | DeckSequence; Full Bench | Comments on turns; anonymised links | Turn annotations; shared replays hiding unrevealed cards |
| Each claim linked to its replay moment | Replay Coach | AI summary with replay links | Every critique moves the board to its evidence |
| Focus areas, rebenchmarked | Leetify; Mobalytics | Strengths/weaknesses vs population | Named PTCG skill areas tracked over time |
| Deck versions | Full Bench; DeckSequence | Win rate by list version | Tie reviews to the list version played |

### Gaps
- No controlled study isolates review features (labels, retry, AI commentary); no research on engagement vs improvement for card-game trackers; 2026 study details need checking before quoting numbers; no independent evidence on esports coaching tool effectiveness.
