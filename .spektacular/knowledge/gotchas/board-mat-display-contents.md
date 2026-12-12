---
tags: [board, webui, css, layout, playwright, testing, fit]
---


# The board's halves are `display: contents`; fitBoard measures rows flattened and grouped

**A player's half usually has no box of its own.** Each half's parts are cells or rows of the board itself, so the half's section is `display: contents`:
- On today's mat (mouse only now), `.side.mat` and its `.field` are rows of `main`, ordered 1–6 so the six rows spread evenly.
- On the phone layouts (upright, compact and sideways), `.side.phone` is `display: contents`, and its counters, Bench and Active are named grid areas of `main`'s grid (`App.svelte`). The Strip and its controls are areas too (`display: contents` on the compact and sideways forms).
- On the tablet held upright, `.side.upright` holds the player bar and the Bench as areas of `div.board.portrait`'s grid, and the Strip draws both Actives as an `act` row.

Anything that measures the board's rows must flatten `display: contents` children, because those report 0 for `offsetHeight` and `getBoundingClientRect`. That covers `fitBoard` in `web/src/App.svelte` and any test that sums row heights. Region locators and `toBeVisible` on the half's section still work in Playwright.

**How `fitBoard` counts rows** (it decides `--fit`, the pixels the cards give up so the board never scrolls):
- Items that overlap from top to bottom share a row, which counts once, by its tallest item. Two Actives side by side are one row.
- A `position: sticky` item (the phone's hand) is a row of its own. On a board that runs past the screen it sticks over the row above, and merging the two would undercount.
- An item marked `data-fit="span"` counts in no row. Phone sideways' counter column and control column span several card rows, and counting them would merge those rows into one.
- `position: absolute` items count in no row either, such as the landscape mat's and the tablet upright's hand strips in the board's margins.
- The least `row-gap` counts between rows, and once more where `main` has a `::before` row. So a new gap must be a `row-gap`, not a margin, or the fit stops adding up.

**The phone's fit is tight.** On short phones (375×667, or under the Reveal all banner) the Bench cards sit at their 44px touch floor, and the phone's gaps and foot close once `--fit` is above 0. Take any new space from inside the rows.

**Where the timeline's actions live:**
- Beside the board, "Move timeline below the board" is in ☰'s Timeline submenu.
- In the docked and touch timelines, lines carry no buttons. Tapping or keying a line (`role=button`, `aria-expanded`) reveals Play and Rewind under it, keeping the aria-labels "Play from #N" and "Rewind to just after #N", 44px on touch. Tests reach these through the `lineButton` helper in `web/e2e/timeline.spec.js`.
