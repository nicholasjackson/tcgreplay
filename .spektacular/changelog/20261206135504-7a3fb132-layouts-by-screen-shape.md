---
created_date: "2026-12-08"
document_status: final
closed_date: "2026-12-08"
---

# Layouts by screen shape

## What was built

The board now chooses its layout from the board area's shape and size and the kind of pointer, using the design's table. It chooses again live, without a reload, whenever the screen is rotated, folded or unfolded, resized, or Safari's toolbars come or go. With a mouse, it also chooses again when the timeline moves.

The page names its choice on `.app[data-layout]`:
- **Phone upright** (`phone-upright`), on touch screens held upright that are under 640px wide.
  - From the top: the opponent's counter bar, which also holds the connection dot and ☰ (☰ carries the warnings count and lists the warnings); the opponent's Bench; both Actives in one row; the turn strip; your Bench; your counters; your hand.
  - Cards are as large as fit, with no 56px cap. On the Duo folded upright (466×678), Bench cards measure 70.9px, up from 56px.
- **Compact** (`phone-compact`), when phone upright's Bench cards would drop below 44px, as when Safari's toolbars show.
  - It is phone upright with one row fewer. The Stadium sits between the Actives, the turn tag sits beside ☰, and Coin and End turn sit on your counter row.
  - Under 420px wide, End turn becomes an icon and the gaps shrink to 4px. At 466×490 Bench cards measure 49.6px.
- **Phone sideways** (`phone-sideways`), on touch screens held sideways that are 400–639px tall. It replaces the "turn your phone upright" notice.
  - The middle column holds four card rows. The counters sit in a left column. ☰, the turn tag, Coin, Draw and End turn sit in a right column.
  - The page is now `viewport-fit=cover` and is padded by the safe-area insets, so nothing sits under a notch or the Dynamic Island. On the Duo folded sideways (678×466), Bench cards measure 72.6px.
- **The notice** (`notice`) stays for touch screens held sideways that are under 400px tall.
- **Tablet upright** (`tablet-upright`), on touch screens held upright that are 640px wide or more.
  - Each side gets a player bar with the name, a prizes button, Hand, Deck, Discard and Lost buttons, and the top of the discard.
  - Both Actives share a captioned row above the turn strip. Each hand peeks in from its own edge of the board.
  - The header stays on one row, and Reveal all moves into ☰.
  - On the Duo open upright (669×951), Bench cards measure 95.6px, up from 44–53px on a board that ran past the screen. At 744×1133 they measure 121.5px.
- **Landscape mat** (`landscape`), on touch screens held sideways that are 640px tall or more, and with a mouse when the board area is at least 1600px wide.
  - On a touch tablet the timeline is now a sheet that slides in from the right over the board, from the header's timeline button. ✕, a tap on the board, the button or Escape closes it.
  - The board's size never changes while the sheet opens or closes.
  - On the Duo open sideways (951×669), Bench cards measure about 78–80px, up from 44–53px.
- **Mouse layouts** are unchanged (`mat`). A mouse window under 640px wide gets the phone board.

The layout rule is a pure module, `web/src/lib/layout.js`. It also holds the measured card-size constants `PHONE_A`, `PHONE_COMPACT`, `PHONE_B` and `TABLET_UP`. A new `layouts.spec.js` walks every row of the table, checking card sizes and that nothing scrolls, and tests the live switches: unfolding, rotating, toolbars, and moving the mouse timeline. The no-scroll, touch-size and mat suites gained the new sizes. The phone and tablet screenshot baselines were re-recorded once, deliberately, and new compact, sideways and upright captures were added. The website's What's new page has a new entry, "The board's new look fits every screen, including the iPhone Duo".

## Why it matters

The board used one layout for every screen.
- On the iPhone Duo it either ran past the screen with 44–53px cards, or showed a notice instead of a board.
- iPads and iPhones never used their shape well.

Now every one of the Duo's four positions, and iPads and iPhones, get a board that fits without scrolling, with cards as large as the screen allows. Touch tablets get a timeline that no longer takes room from the board. Players on a mouse see no change.

## Deviations from the plan

- **Plan amendment (user decision, 2026-12-08).** Earlier tasks' "specs pass" criteria exclude the screenshot baselines that the last task re-records. The last task re-records the phone and tablet `below-header` and `untouched` captures, and their guard specs' headers say so.
- **Compact form (user decisions, 2026-12-08):**
  - there is no Draw in the compact counter bar;
  - under 420px wide End turn is an icon, with 4px gaps;
  - 375×548 (the iPhone SE in Safari) is tested as phone upright, and a 375×500 compact row was added.
- **Timeline sheet:**
  - The owned shadcn `sheet-content.svelte` gained an `overlayProps` prop.
  - The sheet keeps the body's pointer events, so the header's button still works.
  - A tap on another header control closes the sheet.
  - The touch prize-pips test was kept, because it still passes on the landscape mat.
- **Phone layouts:**
  - The ☰ menu became a snippet rendered either in the header or in the phone's head cell.
  - The Actives and the hand are 1.07× the Bench card width on phone upright, and 1× on phone sideways.
  - Phone sideways uses five grid columns instead of a single middle cell.
  - `fitBoard` groups rows by overlap, and skips items that span rows.
- **Tablet upright:**
  - The player bar has its own prizes button rather than sharing the landscape mat's.
  - The top of the discard is cropped to the bar's 44px height.
  - The hands' tallies are hidden.
  - The wrapper class is `portrait`, which avoids clashing with the notice's `.upright` rule.
  - The `--gap-edge` is 4px.
- **Tests and checks:**
  - The tablet's `prize-pips` and `mat-surface` baselines were also re-recorded, because 1024×768 is now the landscape mat.
  - `internal/design/controls_test.go` allows the player bar's top-of-discard picture, as it already did Side's.
  - The site's What's new spec and its page screenshots moved with the new entry.
