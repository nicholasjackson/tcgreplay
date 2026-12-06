---
tags: [archetype, limitless, decklist, stats]
---

# How Limitless TCG defines and assigns deck archetypes

Limitless (limitlesstcg.com, play.limitlesstcg.com) is the community
reference for Pokémon TCG archetype names. Its classification is automatic,
by rules over the cards in a decklist, documented at
https://docs.limitlesstcg.com/developer/games (`GET /games/{id}/decks`,
which needs an API key).

A deck rule has:

- `identifier` (a slug, e.g. `dragapult-ex`), `name`, `icons` (one or two
  Pokémon sprites shown beside the name), optional `generation`.
- `cards[]`: cards that must be in the list, each `name` (exact), optional
  `set` and `number` to tell same-named cards apart, and `count`, the minimum
  copies (1 when empty). All listed cards are required.
- `priority`: the order rules are checked, default 10, a higher number is
  checked later.
- `variants[]`: further rules of the same shape, checked only once the
  top-level rule matches (e.g. Dragapult ex → Dragapult Dusknoir, Dragapult
  Noctowl). The site can show decks split into variants or grouped.

Not documented: whether the first matching rule wins, what an unmatched
list becomes, whether staff can override a classification, and how rules
change across rotation. The docs warn rules "may be updated or even deleted
at any time".

Two consequences for this project:

- The rules assume a **full decklist** (tournament submissions). A battle
  log proves only part of the opponent's list (`report.Observed`, as
  floors), so applying Limitless-style "all these cards, at these counts"
  rules to observed opponent cards misses many games, early concessions
  especially. Rules for observed cards need relaxed matching.
- Using Limitless's names and identifiers keeps archetypes recognisable to
  players, but taking their rule data needs an API key and their
  permission; maintain our own catalogue in a compatible shape instead.
- Limitless shows meta share, points and placings per archetype, not win
  rates or matchup tables.
