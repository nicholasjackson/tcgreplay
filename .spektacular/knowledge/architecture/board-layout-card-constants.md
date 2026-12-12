---
tags: [board, layout, webui, css, cards, phone, tablet]
---

# The board's card size per layout comes from measured constants in layout.js

Each layout by screen shape (`web/src/lib/layout.js`, design `shadcn-duo/design.md`) sizes its cards with one CSS formula. The formula sets the Bench card width `--cw` as the smaller of what the width allows and what the height allows. The height limit is `(board height − rest − --fit) / k`, where:
- `rest` is the height of everything that is not a card (counter bars, player bars, readouts, padding, the least gaps);
- `k` is how many card widths the card rows take (a card is 88/63 of its width tall).

The constants live in `layout.js`, and `App.svelte` writes them onto `.app` as custom properties:

| Layout | Constant | Properties |
|---|---|---|
| Phone upright (layout A) | `PHONE_A` | `--a-rest`, `--a-k`, `--a-wrest` |
| Its compact form | `PHONE_COMPACT` | `--c-*` |
| Phone sideways (layout B) | `PHONE_B` | `--b-*` |
| Tablet upright | `TABLET_UP` | `--t-*` |

The JS and the CSS share one source this way. The compact form is chosen in JS from `PHONE_A`'s predicted card (`phoneCard() < 44`), never from the fitted size.

**The constants are measurements of the built board, not derivations.** Each has a comment listing what its `rest` adds up to and the card sizes it gives at the design's example screens, measured on a given date. When a row's contents change, re-measure and recalibrate: a taller readout, a new control in a bar, a different gap or padding. Otherwise the target sizes the specs hold silently drift. For example, the Duo folded upright must give at least 70px, the Duo open upright at least 93px and an iPad mini upright at least 118px (`web/e2e/layouts.spec.js`'s table).

How to measure:
1. Build (`npm run build`).
2. In the tablet project, resize to each example screen and put five Pokémon on each Bench.
3. Read every row's box inside the board, and the Bench card width.
4. Sum the non-card parts against the card rows.

`--fit` (fitBoard) covers busier boards, such as tucked strips, setup buttons wrapping or banners. But the constants should leave `--fit` at 0 for the plain board at the example sizes, or the cards come out smaller than the table promises. At larger sizes `--fit` grows a little, because text sized from `--cw` (captions, readouts) grows with it.
