---
tags: [importer, battle-log, game, record, stats]
---

# A saved game's result misses concessions; the import report is not kept

`game.Saved` takes a saved game's `Result` from the board's
`state.Winner()`, which only knows two ways to win: the last prize taken, or
the other side with no Pokémon in play. A battle log that ends "Opponent
conceded. X wins." (or "You conceded.") leaves the board mid-game, so the
saved game's result is "" (unfinished), and listings and any win/loss count
built on it are wrong for every conceded game. Deck-outs are the same:
`Winner()` leaves running out of cards to the players.

The importer already knows the truth: its `Report`
(`internal/importer/replay.go`) carries `Winner`, `EndReason`
(`all_prizes_taken`, `opponent_conceded`, `self_conceded`, `bench_out`),
`WentFirst`, `CoinTossWinner`, `Turns`, `PrizesTaken` and `Mulligans`. But
`import_log` returns that report once and nothing persists it, and a saved
game never runs the importer again.

What to do: anything that records a game's outcome or per-game stats for an
imported game must keep the import report's end-of-game facts on the game
at import time, and prefer them over `Winner()`, falling back to the board
only for games without a log (played on the playmat).
