---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Context: 20261206135504-7a3fb132-layouts-by-screen-shape

## Current State Analysis

The plan starts from the board as it will stand once the foundation plan (`20261206125626-af9039a7-shadcn-board-and-duo-layouts`) and the restyle plan (`20261206135504-8c5d0aa4-interface-restyle`) have landed. Both are planned but not built at commit `3c7388a`, so line numbers below are from `3c7388a`. Re-locate by the quoted markup where those plans moved code (especially in `web/src/App.svelte`).

**How the layout is chosen today:**
- `web/src/lib/store.svelte.js:101-111` sets `app.layout` with matchMedia:
  - `phone` when the viewport is under 640px wide, whatever the pointer;
  - `tablet` with a coarse pointer;
  - `desktop` otherwise.
- `app.landscapePhone` (coarse, landscape, under 500px tall) shows the notice (`App.svelte:454-460`).
- `app.wide` (the landscape mat) comes from `measureBoard` (`App.svelte:66-74`, `main.clientWidth ≥ 1600`) on every layout but the phone.

**Readers of `app.layout`:**
- `ActionSheet.svelte:16` (container mode);
- `Timeline.svelte:19` (bare lines on a tablet);
- `PlaybackBar.svelte:23`;
- `Modal.svelte:16-17`;
- `Side.svelte:24,126,139`;
- `Stack.svelte:40`;
- `Hand.svelte:65`;
- `Strip.svelte:29,61`;
- `App.svelte:22`.

**Card sizes:**
- Every layout's `--cw` follows the measured board area (`--main-h`, `--main-w`) less `--fit` (`fitBoard`, `App.svelte:30-64`).
- The phone's formula caps cards at 56px (`App.svelte:660-667`).
- The landscape mat's `.board` formula (`App.svelte:631`) already gives 78px at 951×669 and 98px at 1180×820 under the 60px touch header, the design's numbers.

**What each kind of screen shows today:**
- **Phone board.** Eight rows in a flex column, each player's half `display: contents` with `order` (`Side.svelte:498-504`), under a 52px header with the dot, the turn tag, whose turn, warnings and ☰ (`App.svelte:308-322`). Below 740px tall the header lies over the opponent's counters (`App.svelte:705-728`, `CounterBar.svelte` `inset`).
- **Touch tablet.** Today's mat with the timeline in a 362px column (`App.svelte:594`) or docked below.
- **Phone timeline.** A full-screen `aside.sheet` (`App.svelte:740-748`).
- **Viewport.** `web/index.html:5` has no `viewport-fit=cover`, so iOS reports no safe-area insets.

**What the suite pins:**
- The Playwright projects (`web/playwright.config.js`) are phone 390×844 touch, tablet 1024×768 touch, desktop 1440×900 and wide 2560×1440, all Chromium.
- Many tablet tests assume today's mat and the timeline column.
- Many phone tests assume the header row and the 8-row order.
- 22 places wait on `header .dot.on`.
- `web/e2e/wide.spec.js:398-415` pins a mouse window at 390×844 showing the phone board.

## Per-Task Technical Notes

### Task: Choose the layout from the screen shape and pointer

**File changes:**
- `web/src/lib/layout.js` (new):
  - `PHONE_A` constants, initial values calibrated in task "Build the phone upright layout…". Until then use today's phone values: rest 290, k 7.79, wrest 72.
  - `phoneCard(width, height)`: `min((width - wrest) / 5, (height - rest) / k)` with no `--fit` and no cap.
  - `chooseLayout({ touch, width, height, boardW })`, implementing the table in plan § Data Structures:
    - mouse under 640px wide: phone shapes (the user's decision);
    - touch upright (`height ≥ width`), under 640px wide: phone shapes;
    - touch upright, 640px wide or more: tablet-upright;
    - touch sideways under 400px tall: notice;
    - touch sideways 400–639px tall: phone-sideways;
    - touch sideways 640px tall or more: landscape;
    - mouse otherwise: `boardW ≥ 1600` gives landscape, else mat.

    It returns `{ shape, layout, wide }`. Comment each row with the design's example screens.
- `web/src/lib/store.svelte.js:51-58` — add `shape: 'mat'` and a comment. Keep `layout` and `wide`. Delete `landscapePhone`.
- `web/src/lib/store.svelte.js:101-111` — delete the matchMedia block (`narrow`, `sideways`). Keep `coarse` exported as a function `isCoarse()` (or move it into the App measurement). Add `export function setScreen({ touch, width, height, boardW })`, which calls `chooseLayout` and writes `app.shape`, `app.layout` and `app.wide`, but only when a value changes, to avoid re-render churn.
- **Transitional rendering in this task:** map the shapes later tasks build to today's boards:
  - phone-upright, phone-compact → `app.layout = 'phone'` with today's phone board;
  - phone-sideways → render the notice;
  - tablet-upright → today's mat (`app.layout = 'tablet'`, `wide = false`).

  Put this in one small `rendered(shape)` helper in `layout.js`, marked to be removed as each layout lands, so App reads one value.
- `web/src/App.svelte:66-74` (`measureBoard`) — becomes the mouse half of the measurement: it keeps observing `main`'s width and passes `boardW` to `setScreen`. It is attached for every layout (not just `!phone`), so a mouse window crossing 640px is seen too.
- `web/src/App.svelte` (new attachment `measureScreen` on `.app`):
  - A ResizeObserver on the app's border box. `width` and `height` are that box less the safe-area insets, read from a hidden probe with `padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left)`. The Reveal border is not subtracted: use `borderBoxSize`.
  - Plus a `matchMedia('(pointer: coarse)')` change listener.
  - Before the first observation, seed from `innerWidth` and `innerHeight` so the first paint uses the right layout.
  - Watch for the loop gotcha (`landscape-mat-fit-stall`): the first measure runs in `untrack`.
- `web/src/App.svelte:306` (`.app`) — add `data-layout={app.shape}`. `class:landscape={app.wide}` stays. `app.landscapePhone` → `app.shape === 'notice'` at `:142` (`showTimeline`) and `:455`.
- `web/src/App.svelte:454-460` — the notice markup is unchanged (role status, same text).
- `web/e2e/fixtures.js:214-224` — add `isLandscape(testInfo)` (the wide or tablet project: the projects whose default size gives the landscape mat). Keep `isWide` for the mouse-only checks.
- `web/e2e/layouts.spec.js` (new) — a `table` of `{ size, touch, layout }` rows from the spec's example screens. This task asserts only the rows it can (landscape at 951×669, 1024×768 and 1180×820; notice at 852×340; mouse mat at 1440×900; mouse landscape at 2560×1440). The touch rows run in the tablet project and the mouse rows in the desktop project. Each row checks:
  - `setViewportSize`, then `expect.poll` of `.app[data-layout]`;
  - for landscape, the Bench card width (`[aria-label="p1 bench 1"] .card` width ≥ 78 or 98) with five Pokémon on each Bench, set up with `act(page,'bench',…)` / `move` to `bench:N`, then `page.reload()` (gotcha `board-browser-test-blind-spots`: held moves);
  - no scroll (the `overflow` helper as in `no-scroll.spec.js:15-26`).

  Later tasks add their rows.
- **Tablet project specs that assumed today's mat** (signed-off-design-wins). Move each to the landscape mat via `isLandscape`:
  - `web/e2e/phone.spec.js:310-345` ("tablets and desktops keep the mat") — skip on `isLandscape`.
  - `web/e2e/phone.spec.js:374-420` — the `isWide` branches → `isLandscape`. The `0.88·--cw` card check runs on desktop only. The 1024×560 "not a phone held sideways" check (`:422-425`) becomes "1024×560 touch is phone sideways": for now, while layout B doesn't exist, the notice. Assert `data-layout="phone-sideways"`.
  - `web/e2e/mat.spec.js:92-138` — the tablet takes the landscape branch. `:145-152` stadium-name: skip on landscape. `:207-296` `want()` uses `isLandscape`. `:324` (today's mat on a touch screen, `button.pips`) moves to the tablet-upright task: skip it for now with a comment.
  - `web/e2e/cards.spec.js:63` and `web/e2e/rules.spec.js:25` — the `!isWide` "Hand 6" chip → `!isLandscape`.
  - `web/e2e/sheet.spec.js:155-186` (1024×560 tablet panel) — that size is now phone-sideways. Move the check to 1180×820 touch (landscape, tablet mode). The side-by-side panel assertion is unchanged.
  - `web/e2e/desktop.spec.js:120-135,155` — `data-wide` on the tablet at its default size is now `true`. Adjust the tablet expectations, and keep the mouse ones.
  - `web/e2e/about.spec.js:124-130` — 820×1180 touch is tablet-upright (today's mat for now). It asserts no `.phone`, which still holds.
  - `web/e2e/no-scroll.spec.js:11` — tablet sizes stay (now the landscape mat).

**Complexity:** High
**Token estimate:** ~60k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent writes `layout.js`, the store and App measurement. One moves the tablet specs listed above. Integrate, then build (`cd web && npm run build`, gotcha `board-test-server-serves-built-board`) and run `layouts`, `phone`, `mat`, `cards`, `rules`, `sheet`, `desktop`, `wide` and `no-scroll` in the tablet, desktop and wide projects.

### Task: Slide the timeline over the board on touch tablets

**File changes:**
- `web/src/App.svelte:23` (`timelineOpen`) — becomes the touch timeline's open state for phones and tablets alike. It stays page-only and starts false.
- `web/src/App.svelte:142-146`:
  - `showTimeline = app.layout === 'desktop' ? app.panelOpen : timelineOpen`;
  - `bottom` and `docked` only when `app.layout === 'desktop'`;
  - `.body.panel` only on desktop.

  The landscape mat on touch then never loses width to a column.
- `web/src/App.svelte:482-526` (the `<aside>`, as the restyle left it with the Sidebar inside):
  - **`app.layout === 'tablet'`:** wrap the aside in `Sheet.Root bind:open={timelineOpen}` with `Sheet.Content side="right"`. Its width is `clamp(362px, 18vw, var(--timeline-width-max))`, capped at `90vw`. The overlay is the restyled scrim, and a tap on it closes the sheet. Inside:
    - `aria-label="Timeline"` on the aside;
    - a header row with `PlaybackBar where="side"` and a ghost icon `Button` "Close the timeline" (Lucide `x`);
    - `Timeline` (bare, as `Timeline.svelte:19` already does on a tablet).
  - **The overlay:** non-modal focus is not needed. Keep the Sheet's default focus trap, so Escape closes it.
  - **Phone:** the `aside.sheet` is unchanged.
  - **Desktop:** unchanged.
- `web/src/App.svelte` header, the tablet timeline button (the foundation's ghost icon Button, today `:356-362`) — toggles `timelineOpen` instead of `app.panelOpen`. Its `aria-label` is "{Hide|Show} timeline", `aria-pressed={timelineOpen}`, with Lucide `panel-right`.
- `web/src/App.svelte` ☰ Timeline submenu (the restyle's `DropdownMenu.Sub`):
  - mouse (`app.layout === 'desktop'`): Hide/Show timeline and Move timeline below/beside the board, as the restyle has them;
  - tablet: only "{Hide|Show} timeline", toggling `timelineOpen`;
  - phone: "Show timeline", as today.
- `web/src/App.svelte` (`.overlay`, `:530-535`) — the playback bar floats when `!docked && !(touch sheet open)`.
- `web/src/App.svelte:594` (`.app.tablet --panel-col`) and the touch dock bounds (`:162`, `boardMin` for tablet) — delete. A touch screen no longer has a column or dock.
- **Tests (tablet project):**
  - `web/e2e/header.spec.js:21-44` — the tablet button opens a `dialog` holding `complementary` "Timeline". It is `aria-pressed` true while open. "Close the timeline", a tap at a point on the board outside the sheet (`page.touchscreen.tap`) and the button each close it. The button is ≥44px.
  - `web/e2e/timeline.spec.js:34` (`openTimeline`) — opens the sheet on the tablet as well as the phone (header button on the tablet, ☰ on the phone). `:141` (`goLive`) closes the sheet on the tablet too. `:349`, `:416` (dock and grip) skip on touch.
  - `web/e2e/touch.spec.js:89-130` — open the tablet sheet first.
  - `web/e2e/desktop.spec.js:27-60,78-118` — the tablet branches open the sheet. The aside width checks stay with the 362px base inside the sheet. Docking and hiding through ☰ run with a mouse only.
  - `web/e2e/phone.spec.js:428-440` (☰ moves the timeline below) — skip on touch.
  - `web/e2e/no-scroll.spec.js:48-56` — `layout()` hides the timeline only with a mouse.
  - `web/e2e/layouts.spec.js` adds:
    - **The tablet sheet** (1024×768 and 669×951 touch): every card box before and after opening is equal; the layout and `--cw` are unchanged; ✕, a board tap and the button close it; there is no `menuitem` "Move timeline below the board".
    - **The mouse timeline move** (desktop project at 1800×1000): today's mat beside the timeline. ☰ → Timeline → Move timeline below the board gives `data-layout="landscape"`, and moving it back gives `mat` (the user's decision).

**Complexity:** High
**Token estimate:** ~50k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent does the App sheet, header and ☰ changes. One moves the timeline-related specs. Integrate in `App.svelte` (one agent at a time), then run `header`, `timeline`, `touch`, `desktop`, `phone`, `no-scroll` and `layouts` in the tablet and desktop projects.

### Task: Build the phone upright layout with the menu in the counter bar

**File changes:**
- `web/src/lib/layout.js` (`PHONE_A`) — calibrate `rest`, `k` and `wrest` to the built rows. Measure the fixed parts (counter bars, strip, readouts, least gaps) and the card-height multiples (two Benches with their 14px readouts, the Active row at A's Active size, the hand) at 466×678 and 390×844. All of these must hold:
  - Bench ≥70 at 466×678;
  - `phoneCard(466, 490) < 44`;
  - the compact form fits at 466×490 at ≥44 (checked in the next task).

  Comment the derivation.
- `web/src/lib/layout.js` (`rendered`) — phone-upright now renders itself. phone-compact still renders as phone-upright until the next task.
- `web/src/App.svelte:306` — write `--a-rest`, `--a-k` and `--a-wrest` from `PHONE_A` as `style:` custom properties.
- `web/src/App.svelte:652-667` (`.app.phone` card size) — replace it with `.app[data-layout='phone-upright']`:
  `--cw: clamp(40px, min((var(--main-w) - var(--a-wrest)) / 5, (var(--main-h) - var(--a-rest) - var(--fit)) / var(--a-k)), 200px)`.
  The 56px cap goes. Active cards are about 1.07× the Bench, as the design says ("a little larger").
- `web/src/App.svelte` (styles) — `main` for phone-upright is a grid:
  ```
  "head    oppc  " auto      /* opponent's counter bar: header (dot, ☰) + chips */
  "oppb    oppb  " auto      /* opponent's Bench */
  "act-me  act-op" auto      /* both Actives, yours first */
  "strip   strip " auto      /* Stadium, turn, Coin, End turn */
  "myb     myb   " auto
  "myc     myc   " auto
  "hand    hand  " auto
  / auto 1fr
  ```
  The two Active columns are `1fr 1fr` in their row (use a nested subgrid or a separate column template: implementer's choice). Use `row-gap` for the least gaps (gotcha `board-mat-display-contents`: gaps must be `row-gap` for fitBoard). `justify-content: space-between` spreads spare height.
- `web/src/components/Side.svelte:139-155` — the phone branch stays `display: contents`. Its children get `grid-area` per seat (the opponent's or your counters, Bench and Active) instead of `order` (`:498-504`). The Active slot's readout stays beside the card, narrower.
- `web/src/components/Strip.svelte:87-100` — the phone strip shows the turn tag and whose turn (`.phone-turn`) always, not just on short phones, beside the Stadium. Coin and End turn stay at its right.
- `web/src/App.svelte:308-322` (phone header) — on phone shapes, render `<header class="phone-head">` inside `main` as a grid item (`grid-area: head`). It holds the `.dot` (with `class:on`) and the restyle's ☰ DropdownMenu trigger "Menu", with the warnings count badge (the restyle's `.badge`, shown whenever there are warnings, `aria-label="N warnings"`). Drop `.turn-tag`, `.whose` and the warnings button from the phone header: whose turn is in the strip, and warnings are in ☰ (the restyle's phone rows). The top-level header row is not rendered on phone shapes.
- `web/src/App.svelte:699-728` (short-phone `@media (max-height: 739px)` rules and `.counters.inset`) and `web/src/components/CounterBar.svelte:12,51` (`inset`) — delete. The header now has its own grid cell.
- `web/src/App.svelte:30-64` (`fitBoard`) — group in-flow, flattened children into rows: sort by `top` and merge items whose vertical ranges overlap. `used` = Σ row max heights + padding + `rowGap × (rows - 1 + before)`. Keep `untrack(watch)` and fractional heights. Today's mat and the landscape `.board` keep their numbers because none of their items overlap vertically.
- `web/src/App.svelte` (restyle's `--drawer-top` measure) — measure the element marked `data-drawer-edge`. In phone-upright that is the `head`/`oppc` row: set `data-drawer-edge` on the opponent's CounterBar.
- `web/src/App.svelte:740-748` (`aside.sheet`) — add `padding: env(safe-area-inset-*)` so the close button clears insets.
- **Tests (phone project):**
  - `web/e2e/phone.spec.js:82-135` (PhoneBoard design: rows, gaps and pinned sizes) — rewrite to layout A. The rows in order are:
    1. the opponent's counters with the header in them;
    2. the opponent's Bench;
    3. the Actives in one row (equal `y` within 2px; p1 left of p2);
    4. the strip;
    5. your Bench;
    6. your counters;
    7. the hand.

    Least gaps ≥4px. Bench card = `--cw` (no 56 cap) at 390×844. Coin is 44px.
  - `web/e2e/phone.spec.js:23-60` (fit at 390×844, 390×664, 375×812, 375×667) — keep, with `overflow()` summing rows grouped as fitBoard does. The counter bars hold one row each. The opponent's bar holds `header` + 5 chips.
  - `web/e2e/phone.spec.js:168-186` (header warnings button) — the warnings count badge on "Menu" and the list in ☰ (the restyle's rows), ≥44.
  - `web/e2e/phone.spec.js:258-292` — `header .dot` is inside the `p2 counters` row (boxes intersect vertically). There is no top-level header row above `main`.
  - `web/e2e/mat.spec.js:94-111,219-221` — the phone turn reads `.strip .turn` at every phone size (no `header .turn-tag`).
  - `web/e2e/header.spec.js:45`, `web/e2e/account.spec.js:12-32` — `header` still holds "Menu" (inside the board). Unchanged locators should pass. Fix any that assume the header is the first row.
  - `web/e2e/drag.spec.js:294-305` — the phone path already reads ☰.
  - `web/e2e/layouts.spec.js` adds:
    - 466×678 touch with five Pokémon on each Bench: phone-upright, Bench ≥70, Actives share a row, ☰ in the opponent's counter row, no scroll;
    - 393×659: phone-upright, no scroll.
  - `web/e2e/wide.spec.js:398-415` — the mouse 390×844 "phone board" check passes as written (`layoutShown` reads `.app.phone`; keep that class on phone shapes).

**Complexity:** High
**Token estimate:** ~60k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent builds the grid, Side/Strip placement and header move. One rewrites fitBoard row grouping and calibrates `PHONE_A` with a measuring script at 466×678, 466×490 and 390×844. One moves the phone specs. Integrate sequentially (App.svelte one at a time), then run `phone`, `mat`, `header`, `account`, `drag`, `sheet`, `touch`, `no-scroll`, `wide` (the 390×844 check) and `layouts`.

### Task: Add the compact phone layout for short screens

**File changes:**
- `web/src/lib/layout.js` (`rendered`) — phone-compact renders itself.
- `web/src/App.svelte` (styles) — `.app[data-layout='phone-compact']` grid:
  ```
  "head    oppc   oppc  "      /* header holds dot, turn tag, ☰ */
  "oppb    oppb   oppb  "
  "act-me  stad   act-op"      /* Stadium between the Actives */
  "myb     myb    myb   "
  "myc     myc    ctrl  "      /* Coin, Draw (when it applies), End turn at the right of your counters */
  "hand    hand   hand  "
  ```
  `--cw` uses compact constants (its own `rest`/`k` in `PHONE_COMPACT` in `layout.js`, written as `--c-rest`/`--c-k`).
- `web/src/components/Strip.svelte` — on phone-compact the strip is `display: contents`. `.stadium` takes `grid-area: stad`, `.controls` takes `ctrl`, and the turn tag renders in the header instead (pass via `app.shape`; the header snippet shows `T{turn}` in `font-mono`).
- `web/src/components/CounterBar.svelte` — no change. The chips flex to share the row left beside `ctrl`, each ≥44px wide.
- **Tests:**
  - `web/e2e/layouts.spec.js` adds:
    - 466×490 touch: phone-compact, Bench ≥44, the Stadium region horizontally between the p1 and p2 Active regions on the same row, "Flip coin" and "End turn" on the `p1 counters` row, no scroll, all controls ≥44.
    - 375×548: phone-compact, no scroll.
    - The live switch 466×678 ↔ 466×490: `window.__samePage` survives (as `wide.spec.js:399`), the event head (`app.viewHead` via a `[data-pos]` read or the board's state) is unchanged, and an open phone timeline sheet stays open.
  - `web/e2e/no-scroll.spec.js:7-12` — phone sizes add 466×490.

**Complexity:** Medium
**Token estimate:** ~30k tokens
**Agent strategy:** Single agent, sequential execution (one grid and the Strip branch). Run `layouts`, `phone`, `no-scroll` and `touch` in the phone project.

### Task: Build the phone sideways layout clear of the notch

**File changes:**
- `web/index.html:5` — `<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover" />`.
- `web/src/App.svelte` (`.app`) — `padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left)` (zero where no inset). The measurement already subtracts the insets.
- `web/src/lib/layout.js` (`rendered`) — phone-sideways renders itself (the notice now only for `notice`). Remove `rendered` once tablet-upright lands.
- `web/src/App.svelte` (styles) — `.app[data-layout='phone-sideways']` grid:
  ```
  "oppc  oppb   head "
  "oppc  mid    .    "
  "myc   myb    .    "
  "myc   hand   ctrl "
  / minmax(0, auto) 1fr minmax(0, auto)
  ```
  - The left column holds the opponent's counters at the top and yours at the bottom.
  - `mid` holds the Stadium, your Active, then the opponent's.
  - The right column holds `head` (dot, ☰) at the top and `ctrl` (turn tag, Coin, Draw when it applies, End turn) at the bottom.

  `--cw: clamp(40px, min((var(--main-h) - var(--b-rest) - var(--fit)) / var(--b-k), (var(--main-w) - var(--b-cols)) / 5.3), 200px)`, with constants in `layout.js` `PHONE_B`, calibrated to Bench ≥70 at 678×466 and ≥62 at 678×410.
- `web/src/components/CounterBar.svelte` — a `grid` form when `app.shape === 'phone-sideways'`: two columns. Prizes first (with the player tint), then Hand (the opponent's only, as the count: "the opponent's hand is a count"), Deck, Discard and Lost. Each chip ≥44×44.
- `web/src/components/Side.svelte:139-155` — on phone-sideways, the Active goes to `mid` through Strip's middle row (or `grid-area: act-*` within `mid` as a nested flex). The Bench row stays a sideways scroller past five.
- `web/src/components/Hand.svelte:65` — `phone` covers phone-sideways: your hand is the 4th middle row with the "+n" hint. The opponent's hand isn't drawn (CounterBar's Hand chip counts it).
- `web/src/components/Strip.svelte` — on phone-sideways `display: contents`: `.stadium` in `mid` (first), `.controls` and the turn in `ctrl`.
- `web/src/App.svelte` (`data-drawer-edge`) — on phone-sideways, the opponent's Bench row.
- Restyle's Drawer content and phone Dialogs (`web/src/components/ActionSheet.svelte` phone container, `web/src/components/Modal.svelte` phone mode) — add `padding-inline: env(safe-area-inset-left) env(safe-area-inset-right)` so their controls clear a sideways notch.
- **Tests:**
  - `web/e2e/layouts.spec.js` (tablet project, touch; or phone project with `setViewportSize`) adds:
    - 678×466 with five Pokémon on each Bench: phone-sideways, Bench ≥70, no scroll, the four middle rows in order by `y`, the `p1 counters` and `p2 counters` groups left of every middle row, "Menu" and "Flip coin"/"End turn" right of every middle row;
    - 678×410: Bench ≥62;
    - the notch: a CDP session `Emulation.setSafeAreaInsetsOverride({ insets: { left: 50 } })`, then `{ right: 50 }`. In each case, every `button`, `[role=button]` and `.card` box has `x ≥ 50` (or `right ≤ width - 50`), polled after the override;
    - card menus open as `[data-mode=phone]` (the Drawer);
    - the timeline from ☰ is `aside.sheet` filling the screen with its close button clear of the inset;
    - 852×340: notice.
  - `web/e2e/phone.spec.js:295-305` (notice at 844×390) — still the notice (390 < 400). Keep.
  - `web/e2e/phone.spec.js:422-425` and `web/e2e/layouts.spec.js` — 1024×560 touch now asserts the phone-sideways board, not the notice.
  - `web/e2e/touch.spec.js` — `tooSmall` in phone-sideways with the ☰ menu and a card menu open.

**Complexity:** High
**Token estimate:** ~50k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent does the grid, CounterBar grid form, Strip and Hand. One does the safe-area padding in App, index.html, the Drawer and Dialogs, and the CDP notch test. Integrate, then run `layouts`, `phone`, `touch`, `sheet` and `no-scroll`.

### Task: Build the tablet upright layout

**File changes:**
- `web/src/lib/layout.js` — remove `rendered`. tablet-upright renders itself.
- `web/src/components/PlayerBar.svelte` (new) — `<div role="group" aria-label="{seat} counters" class="player-bar">` holding:
  - the name (the opponent's with the seat dot and status, as `Side.svelte:177-179`);
  - the prize row (move `prizeRow` from `Side.svelte:115-136` into a shared snippet or small `Prizes.svelte`; on touch one "Open the prizes: N left" button plus the count);
  - outline `Button`s "Hand N", "Deck N", "Discard N" and "Lost N" (names as `CounterBar.svelte`), each a drop zone (`dropZone` as `Side.svelte:26`), Deck opening `deckMenu`;
  - the top of the discard (thumbnail at 0.62 `--cw`, a drop zone that opens the pile, as `Side.svelte:211-229`).

  All on one line. The name truncates.
- `web/src/components/Side.svelte` — a `tablet-upright` branch: `section.side.upright` with `display: contents`, holding `PlayerBar` and the Bench row (`reserve={tucks}`, tucked strips drawn as off the phone). No Active (the Strip draws both, as on the landscape mat).
- `web/src/components/Strip.svelte:102-112` (`.actives`) — also render on tablet-upright as its own grid area (`act`), with captions (`spotName`). Then the turn strip area `strip` holds the Stadium at `0.6 × --cw` (`Card size="sm"` with an override `--w`), its name, the turn, Coin, Draw and End turn.
- `web/src/components/Hand.svelte:66-68` — `edge = app.wide || app.shape === 'tablet-upright'`. `peek` applies to the opponent's hand on tablet-upright too. On tablet-upright, your strip shows about two thirds of each card: `--strip-h: calc(var(--card-h) * 0.67)`, at least `--touch-target`.
- `web/src/App.svelte` (styles) — `.app[data-layout='tablet-upright']`: `main` takes `container-type: size`, and a `.board`-like wrapper declares `--cw` (gotcha `css-container-units-card-size`: declare it inside the container):
  `--cw: max(48px, min((100cqw - var(--t-wrest)) / 5.6, (100cqh - var(--t-rest) - var(--fit)) / var(--t-k)))`, with `PHONE`-style constants `TABLET_UP` in `layout.js`, calibrated to ≥93 at 669×951, ≥78 at 669×855 and ≥118 at 744×1133.

  Rows:
  1. the opponent's peek hand (absolute, top margin);
  2. the opponent's bar;
  3. the opponent's Bench;
  4. `act`;
  5. `strip`;
  6. your Bench;
  7. your bar;
  8. your edge hand (absolute, bottom margin).

  `fitBoard` on the wrapper.
- `web/src/App.svelte` header (`app.shape === 'tablet-upright'`):
  - the Reveal all Switch is not rendered;
  - `.conn`'s "Live" word becomes `sr-only` (the dot only);
  - the warnings Badge shows its count (the foundation's tablet `.warn-word` rule);
  - one row at 60px.
- `web/src/App.svelte` ☰ — on tablet-upright in review mode, add `DropdownMenu.CheckboxItem` "Reveal all" (`checked={app.reveal}`, `onCheckedChange={setReveal}`), as the restyle's phone item.
- Today's touch-only leftovers once nothing reaches them:
  - `Side.svelte:126` (`app.layout === 'tablet'` pips button on today's mat) — keep only via PlayerBar;
  - `Strip.svelte:61` (`compact` coin for tablet) — keep for touch layouts generally;
  - the `@media (pointer: coarse)` `.app.panel-bottom` `--cw` (`App.svelte:609-611`).
- **Tests:**
  - `web/e2e/layouts.spec.js` adds:
    - 669×951 touch with five Pokémon on each Bench: tablet-upright, Bench ≥93, no scroll;
    - each `pN counters` group contains the name, "Open the prizes", Hand, Deck, Discard and Lost buttons and the top of the discard;
    - the p1 and p2 Active regions share a row with captions "…'s Active";
    - the Stadium region's row lies between the Actives and the `p1 bench` row;
    - the `p2 hand` and `p1 hand` lists are partly in the viewport and partly out;
    - the header height ≤ 61px with a single line (every header child's `top` within the header box);
    - in review mode `getByRole('switch', {name: 'Reveal all'})` has count 0 and ☰ has `menuitemcheckbox` "Reveal all" that toggles the reveal banner;
    - 669×855 ≥78, 744×1133 ≥118;
    - a card menu opens (`data-mode="tablet"`), a hand card drags to the Bench (`touchStart` from fixtures), Discard opens its pile view, and `tooSmall` is empty.
  - `web/e2e/mat.spec.js:324` (today's mat on a touch screen) — retarget to the tablet-upright player bar's prizes button at 669×951.
  - `web/e2e/about.spec.js:124-130` — still passes (no `.phone`).
  - `web/e2e/no-scroll.spec.js` — tablet sizes add 669×951 and 744×1133.

**Complexity:** High
**Token estimate:** ~60k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent builds PlayerBar and the Side branch. One does the Strip actives/strip and Hand edges. One does the header and ☰ changes. Integrate the App grid sequentially, then run `layouts`, `mat`, `about`, `touch`, `header` and `no-scroll` in the tablet project.

### Task: Check every layout against the table and live

**File changes:**
- `web/e2e/layouts.spec.js` — consolidate into one data-driven `table` covering every row and example screen of the spec. Touch rows:
  - 466×678 phone-upright ≥70;
  - 393×659 phone-upright;
  - 466×490 phone-compact ≥44;
  - 375×548 phone-compact;
  - 678×466 phone-sideways ≥70;
  - 678×410 phone-sideways ≥62;
  - 852×340 notice;
  - 669×951 tablet-upright ≥93;
  - 669×855 tablet-upright ≥78;
  - 744×1133 tablet-upright ≥118;
  - 951×669 landscape ≥78;
  - 1180×820 landscape ≥98.

  Mouse rows:
  - 1440×900 mat with the aside beside `main`;
  - board area ≥1600 landscape;
  - 500×800 phone-upright.

  Each row checks `data-layout`, the Bench card width (five Pokémon on each Bench) and no scroll.
- `web/e2e/layouts.spec.js` (live) — touch:
  - 466×678 → 669×951 with the phone timeline open: the tablet sheet is open after;
  - 466×678 → 466×490;
  - 669×951 → 951×669 with the tablet sheet open: still open.

  Each asserts `window.__samePage`, the same game name and the same position (`[data-pos]` text or the board's `viewHead`). Mouse: the timeline-move switch (from the sheet task) is kept here as part of the table.
- `web/e2e/touch.spec.js` — a new test runs `tooSmall` (the restyle's role-aware version) in each touch layout (setViewportSize to each touch row) with nothing open, then with ☰ open and a card menu open. It must be empty.
- `web/e2e/no-scroll.spec.js:7-12` — sizes per profile gain every new size (phone: 466×678, 466×490, 678×466, 678×410; tablet: 669×951, 744×1133, 951×669). Each is checked with Reveal all on (via ☰ on phones and tablet upright: extend `setReveal`) and with the game over.

**Complexity:** Medium
**Token estimate:** ~35k tokens
**Agent strategy:** 2-3 parallel agents for independent changes: one on the layouts table and live checks, one on touch sizes, one on no-scroll. Then one run of those specs in all four projects.

### Task: Announce the new look and the Duo layouts

**File changes:**
- `site/src/data/whats-new.yaml:18` — insert a new first entry: `date:` the ship day (`YYYY-MM-DD`), `title: The board's new look fits every screen, including the iPhone Duo`, `refresh: false`. The `changes:` are plain player lines, quoting any line containing `: ` (convention `whats-new-entries`):
  - the board picks its layout from your screen's shape and size, and changes it as you rotate, fold or unfold it, or as Safari's toolbars come and go;
  - on a phone held upright (the Duo folded included), both Active Pokémon share a row and ☰ sits in the opponent's counters, so the cards are larger; when Safari's toolbars leave less room, the Stadium moves between the Actives and the turn buttons join your counters;
  - phones held sideways that are tall enough, such as the Duo folded, get a board instead of the "turn your phone upright" notice, clear of the notch;
  - tablets held upright, such as the Duo open and an iPad mini, get a layout with a bar for each player and much larger cards, and Reveal all is in ☰;
  - tablets held sideways get the landscape mat, and the timeline slides in over the board from the header's timeline button;
  - with this, the board's new look is complete on phones, tablets and computers.

  The foundation's header entry and the restyle's entry stay as they are. This entry is for the full look and the layouts. Don't name old addresses or the ChatGPT directory.

**Complexity:** Low
**Token estimate:** ~5k tokens
**Agent strategy:** Single agent, sequential execution. Run `site/e2e/whats-new.spec.js` or build the site (`make site`).

### Task: Re-record the board baselines and run every suite

**File changes:**
- `web/e2e/__screenshots__/{phone,tablet}/board.png` and `web/e2e/__screenshots__/{phone,tablet}/menu.png` — re-record with `cd web && npm run build && npx playwright test e2e/screenshots.spec.js --update-snapshots --project=phone --project=tablet`, then run twice without the flag. The desktop and wide baselines (`board.png`, `board-docked.png`, `menu.png`) must not change: run them without updating.
- `web/e2e/__screenshots__/{phone,tablet}/below-header.png` and the `untouched.spec.js` captures there (`card-active.png`, `card-bench.png`, `card-hand.png`, `energy.png`, and `mat-surface.png` if it moved) — re-record them on purpose as well (`npx playwright test e2e/below-header.spec.js e2e/untouched.spec.js --update-snapshots --project=phone --project=tablet`), then run twice without the flag. They are the earlier specs' guards; this spec deliberately resizes the cards and moves the header on the phone and tablet profiles (plan amendment, 2026-12-08). The desktop and wide captures must not change.
- `web/e2e/below-header.spec.js` and `web/e2e/untouched.spec.js` — update the header comments: the phone and tablet baselines were re-recorded on purpose by spec `20261206135504-7a3fb132-layouts-by-screen-shape`, whose layouts resize the cards and move the header; outside a deliberate layout change they are still never re-recorded. On a phone `below-header` clips from the first `header`, the counter bar's cell.
- `web/e2e/screenshots.spec.js` — add captures at 466×490 (`compact.png`), 678×466 (`sideways.png`) and 669×951 (`upright.png`) in the tablet or phone touch project, using the same `settle` (gotcha `board-boxes-settle-before-comparing`). These go to the maintainer's design review.
- No source changes expected. If a suite fails, fix the cause in the task that owns it instead of loosening a test.
- Run once, at the end (convention `fast-design-iteration`): `go test ./...` and `make test` (the board suite in all profiles plus the site suite).

**Complexity:** Low
**Token estimate:** ~15k tokens
**Agent strategy:** Single agent, sequential execution.

## Testing Strategy

- **Choose the layout from the screen shape and pointer:**
  - `layouts.spec.js` (new) checks the rows this task can render: landscape at 951×669, 1024×768 and 1180×820 with Bench sizes; the notice at 852×340; the mouse mat at 1440×900; the mouse landscape mat from 1600px. Each row checks `data-layout` and no scroll.
  - The tablet project's today's-mat specs move to `isLandscape` (phone, mat, cards, rules, sheet, desktop).
- **Slide the timeline over the board on touch tablets:**
  - header.spec's tablet button opens and closes the sheet. timeline, touch, desktop and no-scroll open the sheet on the tablet. The dock and grip tests skip on touch.
  - `layouts.spec.js` adds two checks:
    - the sheet keeps every card box, `--cw` and the layout, and ✕, a board tap and the button close it, with no Move item on touch;
    - the mouse move below the board flips mat ↔ landscape (the user's decision).
- **Build the phone upright layout with the menu in the counter bar:**
  - phone.spec's PhoneBoard, fit, warnings and header tests are rewritten to layout A. mat.spec reads the turn from the strip. header and account specs keep "Menu" inside `header`. wide.spec's mouse 390×844 check passes unchanged.
  - `layouts.spec.js` checks 466×678 (≥70, Actives in one row, ☰ in the counters) and 393×659.
  - Success metric: Duo folded upright ≥70px (behavioural).
- **Add the compact phone layout for short screens:**
  - `layouts.spec.js` checks 466×490 (≥44, Stadium between the Actives, Coin and End turn on your counters), 375×548, and the live switch 466×678 ↔ 466×490 keeping the page, the position and an open timeline.
  - no-scroll gains 466×490.
- **Build the phone sideways layout clear of the notch:**
  - `layouts.spec.js` checks 678×466 (≥70, rows and columns) and 678×410 (≥62).
  - A CDP safe-area override of 50px left, then right: no control or card within the inset.
  - The phone Drawer opens, the full-screen timeline clears the inset, 852×340 shows the notice, and touch-size checks run.
  - Success metric: Duo folded sideways from a notice to a board ≥70px (behavioural).
- **Build the tablet upright layout:**
  - `layouts.spec.js` checks 669×951 (≥93), 669×855 (≥78) and 744×1133 (≥118).
  - It checks the player bars' contents, the captioned Actives row, the turn strip's place, both hands partly on screen, a one-row header, Reveal all in ☰, a card menu, a drag from hand to Bench, a pile view and touch sizes.
  - mat.spec's touch prizes button moves to tablet upright.
  - Success metric: Duo open upright ≥93px and fitting (behavioural).
- **Check every layout against the table and live:**
  - `layouts.spec.js` becomes one data-driven table of every example screen, plus the live switches (fold open, toolbars, rotate, mouse timeline move), each keeping the page, the game, the position and an open timeline.
  - touch.spec's `tooSmall` runs in every touch layout with ☰ and a card menu open. no-scroll gains every new size with Reveal all on and the game over.
  - Success metric: Duo open sideways ≥78px and fitting (behavioural, in the table).
- **Announce the new look and the Duo layouts:** the site's What's new checks.
- **Re-record the board baselines and run every suite:** phone and tablet board and menu baselines re-recorded, plus new compact, sideways and upright captures. `go test ./...` and `make test` run once.
- **Manual — captured in the implementation test plan:**
  - a design review of every layout against `shadcn-duo/design.md` and the mockups;
  - Safari on an iPhone and an iPad (and the Duo where available): live switching, the notch, the home indicator, the tablet sheet;
  - a review of the re-recorded and new baselines.
- **Iterate with targeted specs per round** (convention `fast-design-iteration`). Build first every time (`cd web && npm run build`).

## Project References

- **Spec:** `20261206135504-7a3fb132-layouts-by-screen-shape` (`spektacular spec file read …`). Epic: `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (the last spec of the epic).
- **Upstream plans (must be merged first):** `20261206125626-af9039a7-shadcn-board-and-duo-layouts` and `20261206135504-8c5d0aa4-interface-restyle`.
- **Designs (source `design`):** `shadcn-duo/design.md` (binding), `wide-board/design.md`, `mobile-board/design.md`, `studio/design.md`. Mockups: `.spektacular/work/shadcn-redesign/iphone.html` and `.spektacular/work/phone-layouts/mockups.html` (with screenshots of today's board in `phone-layouts/today/`).
- **User decisions (2026-12-06):**
  - touch screens never dock or column the timeline: the tablet sheet or the phone sheet, with Move items shown only with a mouse;
  - mouse windows under 640px wide get the new phone board.
- **Knowledge (repo `tcgreplay`):**
  - conventions: `board-never-scrolls`, `signed-off-design-wins`, `whats-new-entries`, `fast-design-iteration`, `privacy-page-tracks-outside-services`;
  - gotchas: `board-card-size-follows-board-area`, `css-container-units-card-size`, `landscape-mat-fit-stall`, `board-mat-display-contents`, `board-area-safe-center`, `playwright-touch-tests`, `board-browser-test-blind-spots`, `board-boxes-settle-before-comparing`, `board-test-server-serves-built-board`, `svelte-css-sharp-edges`, `tucked-attachments`, `shadcn-names-and-css-layers`, `shadcn-svelte-component-traps`.
- **Repo root:** tcgreplay at `/home/nicj/code/github.com/nicholasjackson/tcgreplay` (the only registered repo). Every requirement is carried out there: the board in `web/`, the release note in `site/src/data/whats-new.yaml`.

**Requirement to repo and files:**
- **Layout chosen by screen shape:** tcgreplay, in `web/src/lib/layout.js`, `web/src/lib/store.svelte.js` and `web/src/App.svelte`.
- **Phone, upright** (with the compact form): tcgreplay, in `web/src/App.svelte`, `web/src/components/{Side,Strip,CounterBar}.svelte` and `web/src/lib/layout.js`.
- **Phone, sideways:** tcgreplay, in `web/src/App.svelte`, `web/index.html`, `web/src/components/{CounterBar,Side,Strip,Hand,ActionSheet,Modal}.svelte`.
- **Tablet, upright:** tcgreplay, in `web/src/components/PlayerBar.svelte` (new), `web/src/components/{Side,Strip,Hand}.svelte` and `web/src/App.svelte` (header, ☰).
- **Timeline sheet on touch tablets:** tcgreplay, in `web/src/App.svelte`.
- **What's new:** tcgreplay, in `site/src/data/whats-new.yaml`.
- **Tests:** tcgreplay, in `web/e2e/*`.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

Per task:
- **Rule and tablet moves:** ~60k (High).
- **Tablet sheet:** ~50k (High).
- **Phone upright:** ~60k (High).
- **Compact:** ~30k (Medium).
- **Phone sideways:** ~50k (High).
- **Tablet upright:** ~60k (High).
- **Table and live checks:** ~35k (Medium).
- **What's new:** ~5k (Low).
- **Baselines and full suites:** ~15k (Low).

The total is about 365k tokens. The layout tasks form a chain because each edits `App.svelte`'s grids and card sizes, `Side.svelte` and `Strip.svelte`. Keep each of those files to one agent at a time.

## Migration Notes

- **No stored data, server or protocol change.**
- **A remembered `panelAt = 'bottom'` stays.** It now applies with a mouse only. A touch browser holding it ignores it, and the timeline is a sheet there.
- **The two earlier plans must be merged first.** Line numbers in `App.svelte`, `ActionSheet.svelte` and `Timeline.svelte` will have moved, so locate code by its markup.
- **Worktrees:** run `npm ci` in `web/` and build before running the suite (gotcha `board-test-server-serves-built-board`).

## Performance Considerations

- **One ResizeObserver on the app's box** replaces three media queries. The rule is a few comparisons, and the store is written only when a value changes, so a resize doesn't re-render the board unless the layout or card inputs change.
- **No feedback loops.** The rule never reads the card size or `--fit`. Every first measure runs untracked (gotcha `landscape-mat-fit-stall`). Watch the landscape mat at 951×669 and 1180×820, where the height and width limits come close (78.2 against about 83px). If the resize specs slow down, move the frame a few pixels so one limit clearly wins, rather than loosening tests.
- **fitBoard's row grouping** sorts at most about twenty flattened items per measure, which is negligible.
- **The tablet sheet** mounts the timeline only while open, so a closed sheet costs nothing on the board's hot paths.
