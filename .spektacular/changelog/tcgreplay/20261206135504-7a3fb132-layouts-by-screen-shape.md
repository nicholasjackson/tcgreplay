---
created_date: "2026-12-08"
document_status: draft
project: tcgreplay
spec: 20261206135504-7a3fb132-layouts-by-screen-shape
plan: 20261206135504-7a3fb132-layouts-by-screen-shape
---

# Layouts by screen shape

The board now picks a layout to fit the screen it is on, and changes it live as you rotate, fold or unfold the device, or as Safari's toolbars come and go. Phones held upright get both Actives in one row and much larger cards, with a compact form for short screens. Phones held sideways get a full board clear of the notch instead of a notice, and upright tablets get a board with a player bar per side. Sideways touch tablets get the landscape mat, with the timeline sliding over it. Mouse layouts are unchanged.

> Derived from project tcgreplay, spec/plan 20261206135504-7a3fb132-layouts-by-screen-shape. See the project-level record for the full feature.

## What changed in this repo

- **Layout rule.**
  - New pure module `web/src/lib/layout.js`: `chooseLayout`, plus the measured card-size constants `PHONE_A`, `PHONE_COMPACT`, `PHONE_B` and `TABLET_UP`.
  - The store's media queries are gone. `setScreen` recomputes the layout from the board area, the safe-area insets and the pointer.
  - `.app[data-layout]` names the choice: `phone-upright`, `phone-compact`, `phone-sideways`, `notice`, `tablet-upright`, `landscape` or `mat`.
- **Phone upright and compact.**
  - The board is a named-area grid with the opponent's counter bar, the dot and ☰ (with the warnings) in a head cell, so the phone board has no header row.
  - The compact form puts the Stadium between the Actives and Coin and End turn on your counter row. Under 420px wide, End turn is an icon.
- **Phone sideways.**
  - Four card rows down the middle, a counters column on the left and a controls column on the right.
  - The page is `viewport-fit=cover` and padded by the safe-area insets.
- **Tablet upright.**
  - New `web/src/components/PlayerBar.svelte`: the name, prizes, Hand, Deck, Discard and Lost buttons, which open their views and take drops, and the top of the discard.
  - `Side`, `Strip`, `Hand` and `App` draw the portrait board: Actives captioned above the strip, and hands peeking from each edge.
  - The header stays on one row, and Reveal all is in ☰.
- **Touch-tablet timeline.**
  - The timeline is a shadcn Sheet from the right over the board, opened from the header's button and closed by ✕, the board, the button or Escape.
  - The timeline column, dock and Move timeline items now apply with a mouse only.
- **Tests.**
  - New `web/e2e/layouts.spec.js` covers the layout table and the live switches.
  - The no-scroll, touch-size, mat, header and tablet specs moved to the new layouts.
  - The phone and tablet screenshot baselines were re-recorded once, and new `compact`, `sideways` and `upright` captures were added.
  - `internal/design/controls_test.go` allows the player bar's top-of-discard picture.
- **Website.**
  - A new What's new entry, "The board's new look fits every screen, including the iPhone Duo".
  - `site/e2e/whats-new.spec.js` and the `docs-whats-new.png` baselines were updated to match.

## Why

On the iPhone Duo, iPads and iPhones, the board either ran past the screen with 44–53px cards or showed a notice. Choosing the layout from the screen's shape gives each of these devices a board that fits without scrolling. On those sizes, Bench cards now measure 70–121px, and the board keeps its size when the touch-tablet timeline opens.
