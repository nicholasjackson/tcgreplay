---
created_date: "2026-12-08"
document_status: final
closed_date: "2026-12-08"
---

# Test plan: layouts by screen shape

All four success metrics are covered by automated behavioural tests in `web/e2e/layouts.spec.js`'s layout table:
- 466×678 gives at least 70px;
- 678×466 gives at least 70px;
- 669×951 gives at least 93px;
- 951×669 gives at least 78px.

Each row is checked with five Pokémon on each Bench and nothing scrolling. Measured on the finished change, the cards are larger than the targets: 70.9px, 72.6px, 95.6px and about 78–80px.

The plan lists three manual reviews, set out below. The browser suite runs only Chromium's touch emulation, so these are done by a person before release.

How to open the board for every review: build it (`cd web && npm run build`). Then start the test server from the repo root (`go run ./internal/webui/webtest/cmd/boardtest -addr 127.0.0.1:7790`) and open `http://127.0.0.1:7790/`. For a real device on the same network, use `-addr 0.0.0.0:7790` and the machine's address, or a deployed preview. The page names the layout it chose on `.app` as `data-layout`: `phone-upright`, `phone-compact`, `phone-sideways`, `notice`, `tablet-upright`, `landscape` or `mat`.

## 1. Design review of every layout

- **Who / when:** the maintainer, before the change ships.
- **What to look at:** each layout against `shadcn-duo/design.md` ("Layouts by screen shape") and its mockups (`iphone.html`, `phone-layouts/mockups.html`).
- **Where:** Chrome DevTools device mode with touch emulation (or a real device), at these sizes:

  | Size | Device | Layout |
  |---|---|---|
  | 466×678 | Duo folded, upright | phone upright |
  | 466×490 | Duo folded, with Safari's toolbars | compact |
  | 678×466 | Duo folded, sideways | phone sideways |
  | 669×951 | Duo open, upright | tablet upright |
  | 951×669 | Duo open, sideways | landscape mat |
  | 1180×820 | iPad, sideways | landscape mat |
  | 744×1133 | iPad mini, upright | tablet upright |
  | 393×659 | iPhone, upright | phone upright |

  At each size, check the light and dark interface (☰ → Interface) and each mat (☰ → Mat). The new captures `web/e2e/__screenshots__/tablet/{compact,sideways,upright}.png` give a quick first look.
- **What to look for:**
  - **Phone upright:** both Actives share a row, and ☰ sits in the opponent's counter row.
  - **Compact:** the Stadium sits between the Actives, the turn tag sits beside ☰, and Coin and End turn sit on your counter row. Under 420px wide, End turn is an icon.
  - **Phone sideways:** four card rows run down the middle, the counters are in the left column, and ☰, the turn tag, Coin, Draw and End turn are in the right column.
  - **Tablet upright, from top to bottom:**
    1. the opponent's hand, peeking off the top edge;
    2. the opponent's player bar;
    3. the opponent's Bench;
    4. both Actives, captioned;
    5. the turn strip;
    6. your Bench;
    7. your player bar;
    8. your hand, about two thirds of each card showing.

    The header stays on one row, with Reveal all in ☰ in review mode.
  - **Landscape mat:** it fills the screen, and the timeline slides in over it from the header's button.
- **Pass:** the maintainer confirms each arrangement matches what was signed off, with no clipped or overlapping element, in both interfaces and on every mat.

Known deviations already approved, so don't count them as findings:
- the iPhone SE in Safari (375×548) is phone upright, not compact;
- there is no Draw on the compact counter bar;
- under 420px the compact End turn is an icon.

Deliberate choices to confirm:
- The tablet upright's top of the discard is the card cropped to the bar's 44px height.
- The hand tallies are hidden on tablet upright, because the bars count each hand.

## 2. Safari on a real iPhone and iPad (and the Duo where available)

- **Who / when:** the maintainer, on devices, before the change ships.
- **How:** open the board in Safari on an iPhone, an iPad and an iPhone Duo (folded and open).
- **What to check, and the pass conditions:**
  - **Live switching.** Rotating, folding and unfolding the Duo, and Safari's toolbars appearing or hiding (scroll the page or tap the address bar), each switch the layout with no reload. The game, the position shown and an open timeline stay as they were.
  - **The notch.** Held sideways (phone sideways on the Duo folded, the notice on a short iPhone), no control or card sits under the notch or Dynamic Island, and the inset area shows the mat's colour, not a white strip.
  - **The home indicator.** In every layout the hand stays clear of the home indicator, and its cards can be dragged without triggering the system gesture.
  - **The tablet timeline sheet.** On an iPad in either orientation, the header's timeline button slides the sheet in from the right. The sheet scrolls, and it closes by its ✕ and by a tap on the board.
  - **Targets.** Every button, counter, pile button and menu item takes a fingertip tap first time.
- **Pass:** every check holds on each device tried. Note any device that wasn't available.

## 3. Review of the re-recorded baselines and new captures

- **Who / when:** the maintainer, at code review of this change.
- **What to look at:** the changed files under `web/e2e/__screenshots__/`.
  - Phone: `board.png`, `menu.png`, `below-header.png`, `card-active.png`, `card-bench.png`, `card-hand.png`, `energy.png`.
  - Tablet: the same set, plus `prize-pips.png` and `mat-surface.png`.
  - New tablet captures: `compact.png`, `sideways.png` and `upright.png`.

  Open each next to its previous version (`git diff` with an image viewer, or the review tool's image diff).
- **What to look for:**
  - The differences come from the new layouts only: phone upright on the phone profile, and the landscape mat on the tablet's 1024×768.
  - The cards, Energy dots and prize pips are drawn the same, only resized.
  - No desktop or wide baseline is in the change.
  - The site's `docs-whats-new.png` (laptop, phone) differs only by the new What's new entry.
- **Pass:** every difference is accounted for by the new layouts or the new entry, and nothing else moved.
