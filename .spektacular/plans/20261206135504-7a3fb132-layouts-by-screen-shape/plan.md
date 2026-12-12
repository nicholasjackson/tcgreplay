---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Plan: 20261206135504-7a3fb132-layouts-by-screen-shape

<!-- Metadata -->
<!-- Created: 2026-12-06T14:56:24Z -->
<!-- Commit: 3c7388a -->
<!-- Branch: main -->
<!-- Repository: git@github.com:nicholasjackson/tcgreplay.git -->

## Overview

The board stops choosing its layout from the screen's width and pointer alone. It picks one from the screen's shape and size, as the design's table has it, and switches live as the screen rotates, folds, unfolds or Safari's toolbars come and go:
- the iPhone Duo folded or open, either way up, gets a board that fits without scrolling, with much larger cards;
- iPads and iPhones get the layout for their shape;
- touch tablets get a timeline that slides over the board.

Mouse layouts are unchanged. Touch players, Duo players most of all, stop getting crowded or overflowing boards and the "turn your phone upright" notice on screens tall enough for a board. With the two earlier plans of the epic, this completes the board's new look.

## Conventions

- **The board's main view never scrolls vertically** — every new layout (phone upright, compact, sideways, tablet upright, the landscape mat on touch) must fit its window. Cards size from the measured board area with `fitBoard` correcting busy boards. The no-scroll suite gains every row of the layout table, checked with Reveal all on and the game over. On phones only the hand, and a Bench past five, scroll sideways.
- **The signed-off design wins over shipped code and old tests** — the layouts are built to `shadcn-duo/design.md` and its mockups (`phone-layouts/mockups.html`, `shadcn-redesign/iphone.html`). Tests that pin these are rewritten to the design, never kept by preserving the old look:
  - the 8-row phone board, the phone header row and the 56px cap;
  - the tablet's today's mat and its timeline column;
  - "1024×560 is not a phone held sideways".
- **Every player-visible change ships with a What's new entry** — the new layouts change the board for every touch player. This spec owns the entry for the full new look and the Duo layouts (`refresh: false`). The foundation's header entry and the restyle's entry stay as they are.
- **While iterating on design, run targeted specs only** — each task builds the board and runs only the specs for its layout. The full board suite, the site suite, the Go tests and the deliberate baseline re-record happen once, in the last task.
- **Update the privacy page with any new outside resource or remembered setting** — checked and found not to apply. Nothing new loads from another site, and the timeline sheet's open state lives in the page only. Recorded so the reviewer sees it was considered.
- Not applied: **guide text and packaging** (no guide or packaging change).

## Architecture & Design Decisions

All of this work lands in the one registered repo, **tcgreplay** (root `/home/nicj/code/github.com/nicholasjackson/tcgreplay`):
- **The board (`web/`)** takes nearly all of it:
  - a new layout module, `web/src/lib/layout.js`;
  - the store's layout state (`web/src/lib/store.svelte.js`);
  - the app shell's measurement, grids and card sizes (`web/src/App.svelte`);
  - the board parts that branch by layout (`Side`, `Strip`, `Hand`, `CounterBar`, a new `PlayerBar`);
  - the timeline's place on touch screens;
  - the viewport meta tag (`web/index.html`);
  - the browser suite.
- **The website (`site/src/data/whats-new.yaml`)** gets the release note.

The shape is fixed by the binding design `design:shadcn-duo/design.md` ("Layouts by screen shape"), with `wide-board/design.md` for the landscape mat. This plan builds on the two plans that land before it and does not re-decide what they settled. From the foundation plan, `20261206125626-af9039a7-shadcn-board-and-duo-layouts`:
- `--ui-*` colour roles;
- the `data-scope="mat"` scope;
- globals in `@layer base`;
- touch sizes inside the ui components;
- CLI-added JavaScript components;
- exact-pinned dev dependencies;
- `header .dot.on` as the ready signal.

From the restyle plan, `20261206135504-8c5d0aa4-interface-restyle`:
- the card menus' three containers, with the phone Drawer's top measured from the board's first row;
- the ☰ DropdownMenu with its Timeline submenu (and Branch submenu on phones);
- the timeline as a Sidebar with `collapsible="none"` inside `<aside>`;
- the Sheet component;
- the controls-from-ui guard;
- the kept test hooks.

**The direction: one rule picks a layout, and each layout is a grid arrangement of the board's existing parts.**
- **The rule.** A new pure module, `lib/layout.js`, holds the rule. Its function takes four inputs:
  - whether the pointer is coarse;
  - the screen area's width and height;
  - with a mouse, the board area's width;
  - (it also predicts layout A's Bench card size).

  It returns one of seven layouts:
  - `phone-upright` (layout A);
  - `phone-compact`;
  - `phone-sideways` (layout B);
  - `notice` (the "turn your phone upright" notice);
  - `tablet-upright`;
  - `landscape` (the landscape mat);
  - `mat` (today's desktop mat).
- **Measuring.** The app shell measures its own box with a ResizeObserver, less the safe-area insets, and listens for the pointer media query. It writes the result to the store on every change: rotating, folding, resizing, Safari's toolbars appearing or going. With a mouse it also re-checks when the timeline moves, through today's board-area measurement against 1600px.
- **Two summaries for everything else.** The store keeps `app.layout` with its old meaning: `phone`, `tablet` or `desktop`, the kind of screen. The card-menu containers, views, timeline and playback bar keep reading it unchanged. `app.wide` becomes "the board is the landscape mat".
- **No new components per layout.** Each new layout is a CSS grid in the app shell placing the existing parts, flattened with `display: contents`, in named areas: the counters, Benches, Actives, Stadium, turn controls and hands. Each has its own card-size formula against the measured board area, and `fitBoard` corrects busy boards. The parts gain only the markup a layout needs:
  - a two-across counter grid for layout B;
  - a player bar for tablet upright (a new `PlayerBar.svelte` reusing the prize and pile pieces);
  - the landscape mat's edge hands, reused on tablet upright;
  - the landscape mat's captioned Active row, reused on tablet upright.

**Key design decisions.**
- **On touch, the rule measures the whole visible window. Nothing is subtracted for the header, banners or timeline.**
  - The design's sizes are window sizes. At 951×669 the area under the 60px header would be 609px tall, a phone-sideways height, which contradicts the spec's "Duo open, sideways".
  - The phone layouts have no header row, so the header belongs to the layout being chosen.
  - The Reveal all border is not subtracted either, so turning Reveal all on never changes the layout.
- **Compact is decided from layout A's formula, not from the fitted card size.** The constants of layout A's card size live once in `layout.js`. The CSS formula reads them as custom properties, so the prediction and the drawn board agree. `--fit` is never an input, because compact gives bigger cards and deciding from them would oscillate (gotcha `landscape-mat-fit-stall`).
- **On a touch screen the timeline never takes room from the board** (the user's decision).
  - Tablets get the shadcn Sheet sliding in from the right over the board, from the header's timeline button. It holds the restyle's Sidebar timeline with the playback bar at its head. It closes with ✕, a tap on the board (the sheet's overlay) or the button.
  - Phones keep the full-screen sheet from ☰.
  - One open state serves both sheets, so a fold or rotation keeps an open timeline open.
  - "Move timeline below/beside the board" appears in ☰ only with a mouse. Mouse layouts keep the timeline beside or below the board as today.
- **Mouse windows under 640px wide get the new phone board** (the user's decision): layout A, or its compact form when its Bench cards would be under 44px. Wider mouse windows are unchanged: the desktop mat, or the landscape mat when the board area is 1600px wide or more.
- **Phones keep a `<header>` element, placed where the design puts its controls.**
  - In layout A the header holds the connection dot and ☰ and sits as a grid area in the first row, beside the opponent's counters, which makes one bar. Warnings are counted on ☰ and listed in it.
  - In the compact form it also holds the turn tag.
  - In layout B it is the top of the right column.

  `header .dot.on` stays the suite's ready signal, as both earlier plans require.
- **Tablet upright's header stays one row.**
  - It shows the mark, the game name, the branch, Play/Review, the connection dot (its "Live" word read by screen readers only), the warnings count, the timeline button and ☰.
  - Reveal all moves into ☰ as a CheckboxItem, in review mode only, as the phone's ☰ already has it.
  - The landscape mat on touch keeps the Reveal all switch in its header.
- **Clear of the notch.** `web/index.html` gains `viewport-fit=cover`, so iOS reports safe-area insets. The app pads by `env(safe-area-inset-*)`, and the rule measures inside that padding. Layout B's columns, the phone's full-screen sheets and the Drawer keep clear of the inset on either side.
- **The board never scrolls in any layout** (convention `board-never-scrolls`). Every new layout sizes its cards from `--main-h` and `--main-w` and runs `fitBoard`. `fitBoard` learns to count side-by-side grid items once per row (grouped by vertical overlap). In the new grids the two Actives, the header and the counters, and the compact form's counters and turn controls share rows, so summing every item would count those rows twice.

**Why this beats the alternatives.** One rule in one module, fed by one measurement, is what the spec's Technical Approach asks for. It is the only way to express the compact form, whose test is a card-size formula. Separate board components per layout would duplicate the drop zones, menus and gestures the parts already wire up. Grids over the existing parts keep that behaviour by construction, which matters because the spec allows no change to what the board does. Media queries alone can't express the compact test, and they can't combine the pointer with the area. Measuring below the header fails the spec's own sizes. The rejected options and their evidence are in [research.md](research.md#alternatives-considered-and-rejected).

Conventions that drive specific choices:
- **Board never scrolls:** every layout's cards follow the measured area, `fitBoard` runs on each, and the no-scroll suite covers every row of the table with Reveal all on and the game over.
- **Signed-off design wins:**
  - the tablet project's tests move from today's mat to the landscape mat;
  - the phone project's tests move from the 8-row board to layout A;
  - specs that pin the old phone header or the 56px cap are rewritten to the design, not kept.
- **What's new entries:** this spec ships the entry for the full new look and the Duo layouts.
- **Fast design iteration:** each task runs only its own specs. The full suites and the baseline re-record run once, in the last task.
- **Privacy page:** checked; nothing applies. No outside resource is added, and the sheet's open state is not remembered.

## Component Breakdown

- **Layout rule (new, `lib/layout.js`).** The one place the layout table lives. It is a pure function of four inputs: whether the pointer is coarse, the screen area's width and height, and with a mouse the board area's width. It returns one of seven layouts:
  - phone upright;
  - phone upright, compact;
  - phone sideways;
  - the "turn your phone upright" notice;
  - tablet upright;
  - the landscape mat;
  - today's desktop mat.

  It also owns layout A's card-size constants and predicts A's Bench card size, which decides the compact form. It knows nothing about the DOM, so the same inputs always give the same layout.
- **Board state (changed, the store).** It keeps the chosen layout (`shape`) and the two summaries other parts read:
  - `layout`: phone, tablet or desktop, the kind of screen, with today's meaning;
  - `wide`: the board is the landscape mat.

  `landscapePhone` gives way to the notice layout. Its own media-query rule goes, because the app shell now feeds the layout rule.
- **App shell (changed).** This is where the layouts are realised.
  - **Measurement.** It measures its own box, inside the safe-area insets, and watches the pointer media query and, with a mouse, the board area's width. It re-runs the rule on every change and writes the result.
  - **Grids.** For each new layout it lays the board's parts out as a named grid with its own card-size formula, and runs `fitBoard` on every layout.
  - **Header.**
    - Phones: it places the header (dot, ☰, and in the compact form the turn tag) inside the board's grid: beside the opponent's counters, or at the top of layout B's right column.
    - Tablet upright: the header stays one row, with Reveal all moved into ☰.
  - **Timeline.** On touch tablets it renders the timeline in a sheet from the right. The phone's full-screen sheet stays. On touch the timeline never takes a column or a dock.
  - **Drawer edge.** It measures where the phone Drawer's top goes in each phone layout.
- **Board fit (changed, `fitBoard` in the app shell).** It still adds up the board's rows and shrinks the cards when they would overflow. It now counts grid items that sit side by side (the two Actives, the header beside the counters, the compact form's counters beside the turn controls) once per row, by the tallest.
- **Player half (changed, Side).** New branches place a player's parts for the new layouts:
  - the counters, Bench and Active for phone upright and compact;
  - the counters grid, Bench and Active for phone sideways;
  - the player bar and Bench for tablet upright, whose Actives sit in the middle row as on the landscape mat.

  Drop zones, menus, prize taking and the Bench's sideways scroll are unchanged.
- **Counters (changed, CounterBar).** Gains a two-across grid form for phone sideways's left column, holding Prizes and the piles, with the opponent's Hand as a count. The phone upright bar leaves room for the header beside it.
- **Player bar (new, PlayerBar).** Tablet upright's one-line bar per player: name, prize pips and count, Hand, Deck, Discard and Lost buttons, and the top of the discard. It reuses the prize row and pile pieces today's mat already has: one fingertip-sized pips button on touch, and piles that take dropped cards and open their views. It is new because no existing part draws these in one row at tablet card sizes.
- **Middle of the mat (changed, Strip).** Places the Stadium, turn and controls for each new layout:
  - phone upright: the turn strip, including whose turn it is;
  - compact: the Stadium between the Actives, and the controls beside your counters;
  - phone sideways: the Stadium in the middle row, with the turn, Coin, Draw and End turn at the bottom of the right column;
  - tablet upright: the captioned Active row, then a turn strip with the Stadium at 0.6 of a card's width.
- **Hands (changed, Hand).** On tablet upright both hands hang off the board's edges, as on the landscape mat: yours shows about two thirds of each card. On phones your hand stays a sideways-scrolling row with its "+n" hint. In phone sideways the opponent's hand is a count in their counters.
- **Viewport (changed, `index.html`).** `viewport-fit=cover`, so iOS reports the notch and Dynamic Island insets that layout B keeps clear of.
- **Timeline places (changed).** The restyle's timeline and playback bar are reused as they are. Only where they sit changes:
  - a right sheet on touch tablets, closed by ✕, a tap on the board or the header button;
  - the full-screen sheet on phones;
  - beside or below the board with a mouse.

  The ☰ Timeline submenu offers moving the timeline only with a mouse.
- **Browser test suite (changed).**
  - A new layouts spec covers:
    - every row of the layout table by viewport and pointer;
    - each new layout's structure and card sizes;
    - the notch insets;
    - live switching that keeps the game, the position and an open timeline;
    - the tablet sheet;
    - the phone timeline.
  - The tablet project's specs move from today's mat to the landscape mat and the sheet. The phone project's move from the 8-row board to layout A.
  - The no-scroll and touch-size suites gain the new layouts.
  - A fixture tells the landscape-mat profiles apart from the rest.
- **What's new list (changed).** One entry for the new look and the Duo layouts.

## Data Structures & Interfaces

No server, websocket, game-state or stored-data structures change, and no new browser setting is remembered. The new contracts sit between the layout rule and the board, and between the board and its tests.

**The layout rule (new module).** A pure function with no DOM access, plus layout A's card-size prediction and the constants it shares with the CSS:

```js
// lib/layout.js
export const PHONE_A = { rest, k, wrest };          // layout A's card-size constants, calibrated once
export function phoneCard(width, height) → number;  // layout A's Bench card width for this area, ignoring --fit
export function chooseLayout({ touch, width, height, boardW }) → { shape, layout, wide };

// shape:  'phone-upright' | 'phone-compact' | 'phone-sideways' | 'notice'
//       | 'tablet-upright' | 'landscape' | 'mat'
// layout: 'phone' | 'tablet' | 'desktop'   (today's meaning: the kind of screen)
// wide:   shape === 'landscape'
```

The rule, in order:
- **Mouse, under 640px wide:** phone-compact when `phoneCard < 44`, else phone-upright.
- **Mouse, otherwise:** landscape when `boardW ≥ 1600`, else mat.
- **Touch, upright** (`height ≥ width`) **and under 640px wide:** phone-compact when `phoneCard < 44`, else phone-upright.
- **Touch, upright, 640px wide or more:** tablet-upright.
- **Touch, sideways, under 400px tall:** notice.
- **Touch, sideways, 400–639px tall:** phone-sideways.
- **Touch, sideways, 640px tall or more:** landscape.

`layout` is phone for the four phone layouts, tablet for tablet-upright and landscape on touch, and desktop for a mouse 640px wide or more. Its inputs:
- `width` and `height`: the app's own box less the safe-area insets;
- `touch`: `(pointer: coarse)`;
- `boardW`: the board area's width, with a mouse.

**Board state (changed).**
- `app.shape` is new: the chosen layout.
- `app.layout` and `app.wide` keep their names, now derived from the rule.
- `app.landscapePhone` is removed: the notice is `app.shape === 'notice'`.
- The touch timeline's open state is one page-only flag shared by the phone and tablet sheets. It starts closed and is never stored.
- `app.panelOpen` and the remembered `panelAt` apply to a mouse only.

**Card-size contract (changed).** The app shell writes `PHONE_A`'s constants onto `.app` as custom properties, and layout A's `--cw` formula reads them. The compact decision and the drawn board therefore use the same numbers. Every new layout's `--cw` reads `--main-h`, `--main-w` and `--fit`, as today's layouts do.

**Test and accessibility contract (extended).** These are kept:
- the ready signal `header .dot.on`;
- the `button` "Menu";
- the `group`s "<seat> counters" and the counter `button` names ("Hand 6", "Deck 40" …);
- the `region`s "p1 Active", "p2 Active", "Stadium" and "<seat> side";
- `data-wide`;
- the `status` "Turn your phone upright to see the board.";
- the `complementary` "Timeline";
- `aside.sheet` and the `button` "Close the timeline" for the phone sheet.

New or changed:
- **`.app[data-layout]`:** the chosen layout's name, for diagnosis and for checks that a size lands in the right row of the table.
- **Phone `<header>`:** inside the board, in the opponent's counter row (phone-upright, phone-compact) or at the top of the right column (phone-sideways). It holds the dot, "Menu" and, in phone-compact, the turn tag. Warnings are counted on "Menu" (`aria-label` "N warnings" on its badge) and listed in ☰.
- **Tablet upright player bar:** a `group` "<seat> counters" (so the existing pile helpers find its buttons) holding the name, the prizes button "Open the prizes: N left", the Hand, Deck, Discard and Lost buttons, and the top of the discard.
- **Tablet timeline sheet:** the header `button` "Show timeline" / "Hide timeline" (`aria-pressed`) opens a `dialog` from the right that holds the `complementary` "Timeline" and a `button` "Close the timeline". A tap on the overlay closes it.
- **☰:**
  - With a mouse the Timeline submenu holds Hide/Show timeline and Move timeline below/beside the board.
  - On a touch tablet it holds only Show/Hide timeline.
  - On tablet upright ☰ also holds Reveal all as a `menuitemcheckbox` (review mode).

## Implementation Detail

**New pattern: a pure layout rule fed by one measurement.** Until now the layout came from three viewport media queries in the store, plus a separate board-width observer for the landscape mat. After this plan:
- **The table lives in one place.** A reader opening the layout module sees the design's table as code, top to bottom, with layout A's card-size prediction beside it.
- **The app shell feeds it.** One attachment on the app's root box measures the box inside the safe-area insets. It listens for the pointer query and, with a mouse, keeps the board-area width it already measured. It calls the rule on any change and writes the result to the store.
- **The rest of the board reads results only.** `shape` for the arrangement, `layout` for the kind of screen, `wide` for the landscape mat. Nothing else measures the screen to decide a layout.
- **No feedback.** The rule reads only sizes that the board inside them cannot change: the window, and with a mouse the board area's width, which depends on the timeline and not on the cards.

**New pattern: layouts as named grids over the existing parts.**
- **Today.** Today's mat and the phone already flatten each player's half with `display: contents` and order its rows (knowledge `board-mat-display-contents`).
- **The new layouts go one step further.** The board area becomes a CSS grid with named areas per layout, and every part of the board is a grid item placed by area: the counters, Benches, Actives, Stadium, turn controls, hands, and on phones the header. It is flattened out of `Side` and `Strip`.
- **Switching layouts** changes the grid template and the card-size formula. The parts don't move in the DOM, and their menus, drop zones and gestures keep working.
- **What a reader sees.** A block of grid-template rules per layout in the app shell, each with a comment drawing the layout. Small branches in the parts only where a layout needs different markup: the counters grid, the player bar, the edge hands, the captioned Active row.

**Changed pattern: `fitBoard` measures rows, not items.** In the grids some items share a row: the two Actives, the header beside the counters, and the compact form's counters beside its controls. `fitBoard` groups in-flow items into rows by vertical overlap and adds each row's tallest item, plus the least row gap per row. It keeps its untracked first measure and its fractional heights (gotchas `landscape-mat-fit-stall` and `board-card-size-follows-board-area`). Today's mat and the phone's flex column measure the same as before, since none of their items share a row.

**Changed pattern: the timeline's place is chosen by the kind of screen, and on touch it is always a sheet.**
- **The shared parts.** The restyle's timeline (the Sidebar panel with its playback bar) is one block reused in three places. Only the container changes: a column or dock with a mouse, the full-screen sheet on a phone, a right sheet on a touch tablet.
- **The touch flag.** The touch sheets share one page-only open flag, separate from the mouse's remembered panel settings. A layout change between touch layouts keeps the sheet open, and a touch load never opens it unasked.
- **The playback bar.** It floats over the board when no timeline is beside or below it: a mouse with the timeline hidden, or any touch screen with the sheet closed. It heads the sheet when the sheet is open.

**Followed, not invented.**
- **Card sizes.** They still come from `--cw` formulas against the measured board area (`--main-h`, `--main-w`), less `--fit`. The landscape mat's formula is reused as is on touch, because it already gives the design's 78px on the Duo open held sideways and 98px on a landscape iPad.
- **Themes.** Still only `data-theme` and `data-mat`. The new parts take colours from the foundation's roles and the mat scope.
- **Controls.** All from the `ui` folder: the PlayerBar's buttons are outline Buttons and the tablet sheet is the Sheet. So the restyle's controls-from-ui guard needs no new allowlist entry.
- **Touch targets.** 44px under a coarse pointer. Touch tests stay in Chromium's emulation (gotcha `playwright-touch-tests`), with layouts reached by `setViewportSize` and notches by CDP's safe-area override.
- **The phone Drawer's top.** It is still measured from the board, as the restyle plan set. Each phone layout marks the element whose bottom edge the Drawer's top meets: the opponent's counter row in layout A and compact, and the opponent's Bench row in layout B.

**Code-shape changes.**
- The store's media-query layout block goes, along with `landscapePhone`.
- The phone header's markup moves inside the board, and the short-phone special case (the header absolutely positioned over the counters) is retired, since every phone layout now places the header deliberately.
- Today's mat stops appearing on touch screens altogether. Its touch-only branches (the tablet's prize pips button, the tablet timeline column width and the tablet's docked-timeline bounds) are removed once nothing reaches them, or kept where tablet upright reuses them (the prize pips button).

## Dependencies

**Design documents this plan was built on:**
- **`shadcn-duo/design.md` from the `design` design source** — binding. Its "Layouts by screen shape" section fixes:
  - the layout table (pointer, shape and size → layout, with example screens);
  - phone upright (layout A) and its compact form;
  - phone sideways (layout B) and its safe-area rule;
  - tablet upright, with its one-row header and Reveal all in ☰;
  - the landscape mat on touch tablets;
  - the timeline sheet on tablets;
  - the tests the layouts need.

  Its mockups are `.spektacular/work/shadcn-redesign/iphone.html` and `.spektacular/work/phone-layouts/mockups.html`.
- **`wide-board/design.md` from the `design` design source** — the landscape mat, reused unchanged on every touch screen held sideways that is 640px or taller, with its hands along the edges and the captioned Active row. Its "When it applies" rule (1600px board area) now holds for a mouse only. On touch, shadcn-duo's table replaces it.
- **`mobile-board/design.md` from the `design` design source** — still applies for interaction: gestures, dragging, target mode, the menu model and its three containers. None of it changes. Its "Board layout" section is replaced by shadcn-duo's layout rule.
- **`studio/design.md` from the `design` design source** — still applies for colours, mats, themes and fonts. Its "Board layout" section is replaced by shadcn-duo's layout rule.

**Upstream plans (must land first):**
- **Plan `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (the foundation)** — must be merged before this plan starts. It provides:
  - Tailwind v4 and shadcn-svelte;
  - the generated `--ui-*` roles and the `data-scope="mat"` scope;
  - touch sizes inside the ui components;
  - the restyled header and its test contract (`header .dot.on`, "Menu", "branch", "Mode", "Reveal all").

  This plan changes the header's placement on phones and its contents on tablet upright only.
- **Plan `20261206135504-8c5d0aa4-interface-restyle`** — must be merged before this plan starts. It provides:
  - the ☰ DropdownMenu with its Timeline and Branch submenus, and the phone's Review mode and Reveal all CheckboxItems;
  - the card-menu containers, with the phone Drawer's measured top;
  - the Sheet component;
  - the timeline Sidebar panel and playback bar;
  - the mat controls as Buttons;
  - the controls-from-ui guard;
  - the role-based tests and kept hooks.

  This plan changes only where the timeline sits on touch, which Timeline items show by pointer, the element the Drawer's top is measured from, and Reveal all in ☰ on tablet upright.

**Internal packages:**
- **The board (`web/`)** — changes:
  - the store's layout state and a new layout module;
  - the app shell's measurement, grids, card sizes and timeline placement;
  - Side, Strip, Hand and CounterBar, plus a new PlayerBar;
  - the viewport meta tag;
  - the browser suite.
- **The board test server (`internal/webui/webtest`)** — used as is.
- **`internal/design`** — used as is. No new colour, so no token or generated-theme change, and its guards keep running over the new board code.
- **The website's What's new list (`site/src/data/whats-new.yaml`)** — one new entry, validated by the site's build and its What's new checks.

**External libraries:** none new. The Sheet, Drawer and the rest come from the earlier plans' shadcn-svelte components and bits-ui. Playwright 1.64.1's bundled Chromium (156) provides CDP `Emulation.setSafeAreaInsetsOverride` for the notch test.

**External services:** none new. Nothing new loads from another site and no setting is remembered, so the privacy page is unchanged.

**Downstream:** none. This is the last spec of the epic `20261206125626-af9039a7-shadcn-board-and-duo-layouts`.

## Testing Approach

Testing follows the project's existing layers: the Playwright board suite run against the built board, and the Go and site suites, which must keep passing. No new framework is added. The layout rule is a pure function, but the board has no JavaScript unit-test runner. The spec asks for layouts checked by viewport in Chromium's touch emulation, so the rule is tested through the browser.
- **Projects.** The four projects stay:
  - phone (390×844 touch) now runs layout A;
  - tablet (1024×768 touch) runs the landscape mat with the timeline sheet;
  - desktop and wide (mouse) are unchanged.
- **Other sizes.** Every Duo, iPad and iPhone size in the spec is reached with `setViewportSize` inside the touch projects, and a mouse window in the desktop project.
- **Notches.** Safe-area insets are set through Chromium's CDP override.

**Layout table (behavioural, the most coverage).** A new layouts spec walks every row of the table by viewport and pointer. For each size it checks `data-layout` and the structure the spec describes:
- **466×678 (Duo folded, upright), five Pokémon on each Bench:**
  - phone upright with Bench cards of 70px or more;
  - both Active Pokémon in one row, and ☰ in the opponent's counter row.
- **466×490 (Safari's toolbars):**
  - the compact form with Bench cards of 44px or more;
  - the Stadium between the Actives, and Coin and End turn in your counter row.
- **678×466 (Duo folded, sideways):**
  - phone sideways with Bench cards of 70px or more (62px at 678×410);
  - four card rows down the middle;
  - the counters in the left column;
  - ☰, Coin, Draw when it applies, and End turn in the right column.
- **Clear of the notch:** in phone sideways with a 50px inset on the left, and again on the right, no control or card intersects the inset.
- **669×951 (Duo open, upright):**
  - tablet upright with Bench cards of 93px or more (78px at 669×855);
  - a player bar per side with its name, prizes, Hand, Deck, Discard, Lost and top of the discard;
  - the turn strip between the Actives and your Bench;
  - each hand partly on screen at its edge;
  - a one-row header, with Reveal all in ☰.
- **Landscape and iPads:**
  - 951×669: the landscape mat with Bench cards of 78px or more;
  - 1180×820: 98px or more;
  - 744×1133: tablet upright with 118px or more.
- **852×340:** the "turn your phone upright" notice.
- **Mouse:**
  - 1440×900: today's desktop mat with the timeline beside it;
  - a board area of 1600px or more: the landscape mat;
  - a mouse window under 640px wide: the phone board (the user's decision).

Every check also asserts that nothing scrolls.

**Live switching (behavioural).** Each change switches the layout without a reload, keeping the game, the position shown and an open timeline:
- in a touch viewport:
  - resizing 466×678 → 669×951 (the phone sheet open becomes the tablet sheet open);
  - resizing 466×678 → 466×490;
  - rotating 669×951 → 951×669;
- with a mouse: moving the timeline below the board takes the board area past 1600px and switches to the landscape mat, then back (the user's decision).

The same page object survives each change, and the board's event head is unchanged.

**Timeline (behavioural).**
- **On a touch tablet:**
  - the header's timeline button slides the timeline in from the right over the board;
  - the board's boxes and card sizes and the layout do not change while it opens and closes;
  - ✕, a tap on the board and the button each close it;
  - ☰ offers no "Move timeline" item.
- **On a phone, in both layouts A and B:** the timeline opens from ☰ as a full-screen sheet with the same line and heading controls.
- **With a mouse:** beside, below and hidden work as today.

**Regression (behavioural, the largest share of edits).**
- **Tablet project.** Its existing specs move from today's mat to the landscape mat and the sheet (signed-off-design-wins). A fixture tells the landscape-mat profiles (wide and tablet) apart from the rest, so the today's-mat branches skip or follow.
- **Phone project.** Its specs move from the 8-row board and header row to layout A:
  - rows and gaps;
  - card sizes without the 56px cap;
  - the turn in the strip;
  - warnings on ☰.
- **Kept everywhere.** Every behaviour check (menus, drag, target mode, piles, timeline controls) keeps checking the same behaviour.
- **No-scroll suite.** It gains the new layouts' sizes, each with Reveal all on and the game over.
- **Touch-size scan.** It runs in every new layout, with the counters, player bar, header and sheet open.

**Success metrics:**
- **Duo folded, upright: Bench cards go from 56px to 70px or more — behavioural test.** At 466×678 touch with five Pokémon on each Bench, a benched card measures at least 70px wide, with nothing scrolling.
- **Duo folded, sideways: from a notice to a board with Bench cards of 70px or more — behavioural test.** At 678×466 touch, the board (not the notice) shows, and a benched card measures at least 70px wide.
- **Duo open, upright: from running past the screen with 44–53px cards to fitting with 93px or more — behavioural test.** At 669×951 touch, the window and board area don't scroll, and a benched card measures at least 93px wide.
- **Duo open, sideways: from running past the screen with 44–53px cards to fitting with 78px or more — behavioural test.** At 951×669 touch, nothing scrolls, and a benched card measures at least 78px wide.

**Manual reviews:**
- **Manual — captured in the implementation test plan:** a design review of every layout against `shadcn-duo/design.md` and its mockups (`iphone.html`, `phone-layouts/mockups.html`), in the light and dark interfaces and on each mat, at the Duo's four sizes and an iPad and an iPhone. The maintainer confirms the arrangement matches what was signed off.
- **Manual — captured in the implementation test plan:** a check in Safari on a real iPhone and iPad (and the Duo, folded and open, where available):
  - rotating, folding and Safari's toolbars appearing switch the layout live;
  - nothing sits under the notch or Dynamic Island held sideways;
  - the hand stays clear of the home indicator;
  - the tablet timeline sheet opens, scrolls and closes by ✕ and by a tap on the board.

  The suite runs only Chromium.
- **Manual — captured in the implementation test plan:** a review of the re-recorded phone and tablet screenshot baselines and the new layout captures, confirming the differences are the new layouts only.

**Deliberate gaps:**
- No Go tests, because no server or design-token code changes.
- No WebKit (gotcha `playwright-touch-tests`), which is why Safari is a manual check.
- No new Playwright projects per Duo size. The layouts spec covers the table, and the full behaviour suite runs on the phone and tablet projects' layouts. Tablet upright, the compact form and phone sideways get their behaviour checks in the layouts spec rather than across the whole suite: card menus open, a card drags from the hand to the Bench, piles open, and the turn controls work.

## Milestones & Tasks

### Milestone 1: The board picks its layout from the screen's shape, sideways tablets get the landscape mat, and the timeline slides over the board on tablets

**What changes**:
- **The rule.** The board now chooses its layout from the shape and size of the screen and whether it is used by touch or mouse. It chooses again live whenever the screen is rotated, folded, resized or Safari's toolbars come and go.
- **Sideways tablets.** Every touch screen held sideways that is 640px or taller (the Duo open, a landscape iPad) gets the landscape mat, with far larger cards than today's crowded mat.
- **The timeline on tablets.** It slides in from the right over the board from the header's timeline button, without shrinking the board. It closes with ✕, a tap on the board or the button. Moving the timeline below or beside the board is now offered only with a mouse.
- **Mouse layouts** are unchanged.
- **Until later milestones land,** upright phones keep today's phone board, upright tablets keep today's mat, and phones held sideways keep the "turn your phone upright" notice.

**Validation point**:
- In touch viewports of 951×669, 1024×768 and 1180×820 the board shows the landscape mat without scrolling. Bench cards are at least 78px wide at 951×669 and 98px at 1180×820.
- On the tablet profile the timeline opens and closes as a sheet without the board's boxes changing.
- With a mouse at 1440×900 the desktop mat sits beside the timeline. Moving the timeline below the board at a size where the board area crosses 1600px switches to the landscape mat and back.
- The tablet project's specs pass on the landscape mat and the sheet, apart from the screenshot baselines the last task re-records.

#### - [x] Task: Choose the layout from the screen shape and pointer
**Id:** fd8f54ed-763f-4f15-b590-f0b14f68bf29
**Repo:** tcgreplay
**Depends on:** none
**Execution:** agent

Replace the board's screen-width media queries with one rule that picks the layout from the screen's size, its shape and whether the pointer is touch or mouse, exactly as the design's table has it. The rule is re-run live whenever the screen rotates, folds, resizes or Safari's toolbars change, and with a mouse when the board area crosses 1600px. Touch screens held sideways that are 640px or taller get the landscape mat, and the "turn your phone upright" notice now shows only under 400px tall. Layouts that later tasks build show what those screens get today until then:
- the phone layouts show today's phone board;
- phone sideways shows the notice;
- tablet upright shows today's mat.

The tablet project's tests move to the landscape mat.

*Technical detail:* [context.md#task-choose-the-layout-from-the-screen-shape-and-pointer](./context.md#task-choose-the-layout-from-the-screen-shape-and-pointer)

**Acceptance criteria**:
- [x] In touch viewports of 951×669, 1024×768 and 1180×820 the board shows the landscape mat without scrolling, with Bench cards at least 78px wide at 951×669 and 98px at 1180×820.
- [x] A touch viewport of 852×340 shows the "turn your phone upright" notice.
- [x] With a mouse at 1440×900 the board shows today's desktop mat, and once the board area is 1600px wide or more it shows the landscape mat.
- [x] The layout changes without a reload when the touch viewport is resized or rotated, and the page names the chosen layout.
- [x] The tablet project's specs that checked today's mat now check the landscape mat and pass.

#### - [x] Task: Slide the timeline over the board on touch tablets
**Id:** 404dd9cf-9b36-4b82-8b11-714d3ac81ea9
**Repo:** tcgreplay
**Depends on:**
- fd8f54ed-763f-4f15-b590-f0b14f68bf29 — Choose the layout from the screen shape and pointer
**Execution:** agent

On touch tablets, show the timeline in a sheet that slides in from the right over the board, opened by the header's timeline button. It closes with its ✕, a tap on the board or the button again, and it never shrinks the board. Phones keep the full-screen sheet from ☰, and one open state serves both sheets, so a fold or rotation keeps an open timeline open. Moving the timeline below or beside the board is offered only with a mouse, and mouse layouts keep the timeline beside or below the board as today.

*Technical detail:* [context.md#task-slide-the-timeline-over-the-board-on-touch-tablets](./context.md#task-slide-the-timeline-over-the-board-on-touch-tablets)

**Acceptance criteria**:
- [x] On a touch tablet the header's timeline button slides the timeline in from the right over the board, and the board's cards keep their places and sizes while it is open.
- [x] ✕, a tap on the board, and the button again each close the timeline sheet.
- [x] On a touch screen ☰ offers no "Move timeline" item; with a mouse the timeline still moves below and beside the board and hides as today.
- [x] With a mouse, moving the timeline below the board at a size where the board area passes 1600px switches the board to the landscape mat, and moving it back returns today's mat.
- [x] Every timeline control in the sheet works as it does today, and the tablet project's timeline specs pass on the sheet.

### Milestone 2: Phones get boards that fit: upright, upright with Safari's toolbars, and sideways

**What changes**:
- **Upright phones** get the new phone board: both Active Pokémon share one row, the connection dot and ☰ sit in the opponent's counter bar instead of a header, and the cards grow as large as the screen allows. The Duo folded gets Bench cards of 70px or more instead of 56px.
- **The compact form.** When Safari's toolbars leave too little height, the board switches to it, with the Stadium between the Actives and Coin and End turn on your counter bar, so nothing scrolls and cards stay at a fingertip's size.
- **Sideways phones 400px tall or more**, such as the Duo folded, now get a board instead of the notice. The board has four card rows down the middle, the counters in a left column, and ☰ and the turn controls in a right column. It keeps clear of the notch or Dynamic Island.
- **The timeline.** Phones keep it as a full-screen sheet from ☰.
- **Narrow mouse windows** get the same phone board.

**Validation point**:
- At 466×678 touch, with five Pokémon on each Bench, the board shows phone upright, with Bench cards at least 70px wide and both Actives in one row.
- At 466×490 it shows the compact form at 44px or more.
- At 678×466 it shows phone sideways at 70px or more, and 62px at 678×410.
- With a 50px safe-area inset on either side, nothing sits within it.
- At 852×340 the notice shows.
- The phone project's specs pass on the new phone board, apart from the screenshot baselines the last task re-records.
- Nothing scrolls with Reveal all on or the game over.

#### - [x] Task: Build the phone upright layout with the menu in the counter bar
**Id:** c3316af7-fd1d-4186-8f5b-d99ca2b041ab
**Repo:** tcgreplay
**Depends on:**
- 404dd9cf-9b36-4b82-8b11-714d3ac81ea9 — Slide the timeline over the board on touch tablets
**Execution:** agent

Build layout A for upright phones and narrow mouse windows, from top to bottom:
1. the opponent's counter bar, which now holds the connection dot and ☰ in place of a header row;
2. the opponent's Bench;
3. both Active Pokémon in one row, yours first;
4. the turn strip with the Stadium, the turn, Coin and End turn;
5. your Bench;
6. your counter bar;
7. your sideways-scrolling hand.

Cards grow as large as the height allows, up to five Bench cards across the width, without today's 56px cap. Warnings are counted on ☰ and listed in it. The board's fit learns to count items that share a row once. The phone project's tests move to the new board.

*Technical detail:* [context.md#task-build-the-phone-upright-layout-with-the-menu-in-the-counter-bar](./context.md#task-build-the-phone-upright-layout-with-the-menu-in-the-counter-bar)

**Acceptance criteria**:
- [x] In a touch viewport of 466×678 with five Pokémon on each Bench, the board shows phone upright without scrolling, with Bench cards at least 70px wide.
- [x] Both Active Pokémon share one row, yours first, and the connection dot and ☰ sit in the opponent's counter bar; there is no separate header row.
- [x] The turn, Coin and End turn sit in the strip between the Actives and your Bench, and warnings show as a count on ☰ and a list inside it.
- [x] A mouse window narrower than 640px shows the same phone board.
- [x] The phone project's specs pass on the new board, apart from the screenshot baselines the last task re-records; every control is at least 44×44px, and only the hand and a Bench past five scroll sideways.

#### - [x] Task: Add the compact phone layout for short screens
**Id:** e7db3ef8-281c-4b95-b9d5-eeab0f0044cb
**Repo:** tcgreplay
**Depends on:**
- c3316af7-fd1d-4186-8f5b-d99ca2b041ab — Build the phone upright layout with the menu in the counter bar
**Execution:** agent

When layout A's Bench cards would fall below 44px (the Duo folded with Safari's toolbars, an iPhone SE in Safari), switch to its compact form, which saves the strip's row:
- the Stadium sits between the two Active Pokémon;
- the turn tag moves to the opponent's counter bar;
- Coin, Draw when it applies, and End turn join the right of your counter bar.

The switch is decided from the screen's size alone, so the board never flips back and forth, and it happens live as the toolbars come and go.

*Technical detail:* [context.md#task-add-the-compact-phone-layout-for-short-screens](./context.md#task-add-the-compact-phone-layout-for-short-screens)

**Acceptance criteria**:
- [x] In a touch viewport of 466×490 the board shows the compact form without scrolling, with Bench cards at least 44px wide.
- [x] In the compact form the Stadium sits between the Active Pokémon, the turn tag is in the opponent's counter bar, and Coin and End turn are on your counter bar.
- [x] Resizing from 466×678 to 466×490 and back switches between phone upright and the compact form without a reload, keeping the game, the position and an open timeline.
- [x] Every control in the compact form is at least 44×44px.

#### - [x] Task: Build the phone sideways layout clear of the notch
**Id:** 69f9e81d-2326-4777-8e8c-ed80b1413c3c
**Repo:** tcgreplay
**Depends on:**
- e7db3ef8-281c-4b95-b9d5-eeab0f0044cb — Add the compact phone layout for short screens
**Execution:** agent

Build layout B for touch screens held sideways that are 400–639px tall. The middle has four card rows:
- the opponent's Bench;
- the Stadium and both Active Pokémon;
- your Bench;
- your hand.

The left column holds each player's counters as a two-across grid with Prizes, opponent at the top and yours at the bottom. The right column holds ☰ at the top, and the turn, Coin, Draw and End turn at the bottom. The opponent's hand is a count. The board keeps clear of the notch or Dynamic Island on whichever side it is, and so do the phone's full-screen sheets.

*Technical detail:* [context.md#task-build-the-phone-sideways-layout-clear-of-the-notch](./context.md#task-build-the-phone-sideways-layout-clear-of-the-notch)

**Acceptance criteria**:
- [x] In a touch viewport of 678×466 the board shows phone sideways without scrolling, with Bench cards at least 70px wide, and at least 62px at 678×410.
- [x] The middle shows the four card rows in order, the counters are in the left column, and ☰, Coin, Draw (when it applies) and End turn are in the right column.
- [x] With a 50px safe-area inset on the left, and again on the right, no control or card sits within the inset.
- [x] Card menus open as the phone drawer, and the timeline opens from ☰ as a full-screen sheet clear of the inset.
- [x] Every control is at least 44×44px, and a touch viewport under 400px tall still shows the notice.

### Milestone 3: Upright tablets get their own layout

**What changes**: Tablets held upright, such as the Duo open and an iPad mini, get a layout made for that shape:
- a player bar per side with the name, prizes, Hand, Deck, Discard, Lost and the top of the discard;
- both Active Pokémon in one row, each captioned with whose it is;
- the turn strip;
- each player's hand partly showing along their edge of the board.

The cards are set by five Bench cards across the width: 93px or more on the Duo open instead of today's 44–53px, running past the screen. The header fits on one row, and Reveal all moves into ☰.

**Validation point**:
- At 669×951 touch the board shows tablet upright without scrolling, with Bench cards at least 93px wide (78px at 669×855 and 118px at 744×1133).
- Each structural part the spec lists is present and works: piles open, cards drag from the hand, menus open.
- The header is one row, and Reveal all is in ☰ in review mode.

#### - [x] Task: Build the tablet upright layout
**Id:** 4f814733-55c6-4b02-9187-98d9bbb3a3af
**Repo:** tcgreplay
**Depends on:**
- 404dd9cf-9b36-4b82-8b11-714d3ac81ea9 — Slide the timeline over the board on touch tablets
- 69f9e81d-2326-4777-8e8c-ed80b1413c3c — Build the phone sideways layout clear of the notch
**Execution:** agent

Build the layout for touch screens held upright that are 640px or wider, from top to bottom:
1. the opponent's hand hanging off the top edge;
2. a player bar (name, prizes, Hand, Deck, Discard, Lost, top of the discard);
3. the opponent's Bench;
4. both Active Pokémon in one row, captioned;
5. the turn strip;
6. your Bench;
7. your player bar;
8. your hand showing about two thirds of each card along the bottom edge.

Cards are set by five Bench cards across the width, or by the height when that is smaller. The header stays on one row, with Reveal all moving into ☰. Today's mat then no longer appears on any touch screen, and its touch-only leftovers go.

*Technical detail:* [context.md#task-build-the-tablet-upright-layout](./context.md#task-build-the-tablet-upright-layout)

**Acceptance criteria**:
- [x] In a touch viewport of 669×951 the board shows tablet upright without scrolling, with Bench cards at least 93px wide (78px at 669×855, 118px at 744×1133).
- [x] Each side has a player bar with its name, prizes, Hand, Deck, Discard, Lost and the top of its discard, and each pile opens its view and takes dropped cards.
- [x] Both Active Pokémon share a row, each captioned with whose it is, the turn strip sits between them and your Bench, and each hand is partly visible along its edge.
- [x] The header is one row, and in review mode Reveal all is a checkable item in ☰ that turns the reveal view on and off.
- [x] Card menus open, cards drag from the hand to the Bench, and every control is at least 44×44px.

### Milestone 4: The new layouts ship: checked across the table, announced and recorded

**What changes**:
- **Announced.** Players are told on the website's What's new page about the new look and the layouts for the iPhone Duo, iPads and phones.
- **Checked as a whole.** Every row of the layout table, every live switch (folding, toolbars, rotating, moving the timeline with a mouse), touch sizes in every layout and the no-scroll rule.
- **Recorded.** The screenshot records are updated to the new phone and tablet boards, with captures of the new layouts for the design review.
- **Run.** Every suite runs on the finished change.

**Validation point**:
- The layout-table, live-switching, touch-size and no-scroll checks pass in every layout.
- The What's new entry builds and the site's tests pass.
- The re-recorded baselines pass twice in a row.
- The Go tests, the full board suite and the site suite pass.
- The manual checks (design review, Safari on iPhone and iPad, baseline review) are ready in the test plan.

#### - [x] Task: Check every layout against the table and live
**Id:** a47f3e84-6f35-4713-a457-9882361f191e
**Repo:** tcgreplay
**Depends on:**
- e7db3ef8-281c-4b95-b9d5-eeab0f0044cb — Add the compact phone layout for short screens
- 69f9e81d-2326-4777-8e8c-ed80b1413c3c — Build the phone sideways layout clear of the notch
- 4f814733-55c6-4b02-9187-98d9bbb3a3af — Build the tablet upright layout
**Execution:** agent

Add the checks that look across every layout at once:
- every row of the design's table by viewport and pointer, with the card sizes the spec names;
- the live switches the spec lists, each keeping the game, the position and an open timeline: folding open, Safari's toolbars, rotating, and moving the timeline with a mouse;
- touch sizes in every layout with its menus and sheets open;
- the no-scroll rule at every new size with Reveal all on and the game over.

*Technical detail:* [context.md#task-check-every-layout-against-the-table-and-live](./context.md#task-check-every-layout-against-the-table-and-live)

**Acceptance criteria**:
- [x] Each example screen in the spec shows the layout its row names, with Bench cards at least the size the spec gives and nothing scrolling.
- [x] Resizing 466×678 → 669×951, resizing 466×678 → 466×490 and rotating 669×951 → 951×669 each switch the layout without a reload, keeping the game, the position shown and an open timeline; with a mouse, moving the timeline below the board switches to the landscape mat and back.
- [x] In every touch layout every button, menu item and control measures at least 44×44px.
- [x] No layout scrolls with Reveal all on or the game over.

#### - [x] Task: Announce the new look and the Duo layouts
**Id:** 2e38ca33-32f5-40cb-96b0-2424afa2c871
**Repo:** tcgreplay
**Depends on:**
- 69f9e81d-2326-4777-8e8c-ed80b1413c3c — Build the phone sideways layout clear of the notch
- 4f814733-55c6-4b02-9187-98d9bbb3a3af — Build the tablet upright layout
**Execution:** agent

Add an entry at the top of the website's What's new list, in the docs' plain voice. It tells players that the board's new look is complete and fits each screen:
- the iPhone Duo folded and open, either way up;
- iPads and iPhones;
- phones held sideways that are tall enough now get a board instead of the notice;
- the timeline slides over the board on tablets;
- Reveal all sits in ☰ on upright tablets.

No tools or guides change, so players need not refresh their assistant's connection.

*Technical detail:* [context.md#task-announce-the-new-look-and-the-duo-layouts](./context.md#task-announce-the-new-look-and-the-duo-layouts)

**Acceptance criteria**:
- [x] The What's new page's newest entry describes the new look and the Duo layouts in player terms, dated the day it ships, and says no refresh is needed.
- [x] The website builds and its What's new checks pass.

#### - [x] Task: Re-record the board baselines and run every suite
**Id:** e5445ce1-1e30-4b32-ae29-0e8e058555f9
**Repo:** tcgreplay
**Depends on:**
- a47f3e84-6f35-4713-a457-9882361f191e — Check every layout against the table and live
- 2e38ca33-32f5-40cb-96b0-2424afa2c871 — Announce the new look and the Duo layouts
**Execution:** agent

Re-record the phone and tablet screenshot baselines on purpose, now that their layouts are final: the board and menu, and the earlier specs' guards, the board below the header and the untouched cards and Energy dots, since this spec deliberately resizes the cards and moves the header on these profiles; and add captures of the compact form, phone sideways and tablet upright for the design review. Then run every suite once on the finished change: the Go tests, the full board suite in all profiles and the website suite, as the fast-iteration convention leaves for the end.

*Technical detail:* [context.md#task-re-record-the-board-baselines-and-run-every-suite](./context.md#task-re-record-the-board-baselines-and-run-every-suite)

**Acceptance criteria**:
- [x] The phone and tablet board and menu baselines, `below-header.png` and the `untouched` card and Energy captures show the new layouts and pass twice in a row, and the desktop and wide baselines are unchanged.
- [x] Captures of the compact form, phone sideways and tablet upright exist and pass twice in a row.
- [x] The Go tests, the full board suite and the website suite all pass on the finished change.

## Open Questions

**1. Can one set of layout-A constants satisfy all three size targets?**
- **Question:** The targets are:
  - Bench cards of 70px or more at 466×678;
  - a predicted Bench card under 44px at 466×490, so the compact form takes over;
  - the compact form fitting at 466×490 with 44px or more.

  Whether all three hold together depends on the real heights of the rebuilt rows: the restyled counters, the strip, the readouts beside the Actives and the hand. Those are only known once the board is built.
- **Depends on:** the rendered heights of layout A's and the compact form's fixed parts in the built board.
- **What to do:** Calibrate the constants from measurements. If no calibration meets all three, STOP and ask the user, showing the measured sizes. The thresholds are the spec's acceptance criteria. Don't move them, and don't swap the compact test for a different one.

**2. Does the compact form's counter bar fit at the narrowest phones?**
- **Question:** At 466px wide your counter bar holds five chips, Coin, Draw (when it applies) and End turn at 44px each. At about 375px (an iPhone SE in Safari, the design's other compact example) it may not fit.
- **Depends on:** the chips' and End turn's rendered widths at 375px.
- **What to do:** If it fits, carry on. If it doesn't, STOP and ask the user, showing a capture. The design places these controls there, and the 44px rule can't be loosened. Possible remedies to offer:
  - an icon-only End turn;
  - Draw taking Coin's place while it applies;
  - narrower padding.

**3. Does the header fit one row where the design needs it?**
- **Question:** Tablet upright's header must fit one 60px row at 669px wide. It holds the mark, the game name, the branch, Play/Review, the dot, the warnings count, the timeline button and ☰. The landscape mat's header on touch keeps the Reveal all switch at 951px wide. Whether both fit depends on the restyled controls' widths with real game and branch names.
- **Depends on:** the foundation's header components' rendered widths.
- **What to do:**
  - Let the game name truncate first.
  - If tablet upright's header still wraps, STOP and ask the user before dropping anything the design lists.
  - If the landscape mat's header at 951px can't fit Reveal all, STOP and ask whether Reveal all moves into ☰ there too. The design moves it only on tablet upright.

**4. Do Safari's toolbar changes reach the measurement live?**
- **Question:** The design expects the layout to change as Safari's toolbars appear or go. The app is `100dvh` tall and its box is observed, which Chromium emulates. Whether iOS Safari resizes that box (and so fires the observer) on every toolbar change, rather than only on scroll stops, is only discoverable on a device. Since the board never scrolls, the toolbars change mainly through rotation and Safari's own gestures.
- **Depends on:** iOS Safari's dynamic-viewport behaviour, which the Chromium suite can't run (gotcha `playwright-touch-tests`).
- **What to do:** Check it during the manual Safari check. If the box doesn't follow the toolbars, also listen to `visualViewport` resize and feed its height into the measurement. That changes nothing visible beyond the spec, so the implementer decides and notes it in the implementation log.

## Out of Scope

- **The website's look (`site/`).** Its only change is the What's new entry (spec Non-Goal).
- **A board for phones held sideways under 400px tall.** They keep the "turn your phone upright" notice (spec Non-Goal; design "Not part of this design"). The mockups' alternative layout C, with the hand as a drawer, is not built.
- **A native app, or installing the board as an app** (spec Non-Goal). `viewport-fit=cover` is added only so Safari reports the notch insets. No manifest or standalone mode is added.
- **Changes to the mouse layouts.** Today's desktop mat, the landscape mat from a 1600px board area, and the timeline beside, below or hidden all stay as they are with a mouse. The only mouse change is the user's decision on windows under 640px wide: they get the new phone board in place of the retired one.
- **The timeline docked below the board or in a column on a touch screen.** By the user's decision, touch screens always use a sheet. The remembered "timeline below" setting applies with a mouse only.
- **Restyling any interface part.** The header, menus, card-menu containers, panels, pile views, timeline, toasts and mat controls were rebuilt by the plans `20261206125626-af9039a7-shadcn-board-and-duo-layouts` and `20261206135504-8c5d0aa4-interface-restyle`. This plan only places them per layout. It also changes which Timeline items show by pointer, where the phone Drawer's top is measured from, and Reveal all in ☰ on tablet upright.
- **New board actions, rules, gestures or a new menu model** (spec constraint). The layouts reuse every part's existing behaviour.
- **Remembering the timeline sheet's state, or any new browser setting.** The privacy page is unchanged.
- **Automated Safari and WebKit runs.** Real iOS and iPadOS Safari is a manual check, because the suite stays on Chromium (gotcha `playwright-touch-tests`).
- **New Playwright projects for each Duo size.** The layouts spec covers the table. The existing four projects carry the full behaviour suite.
- **Naming devices in code.** The rule reads only size, shape and pointer (spec constraint). A different measurement of the Duo only changes which row it falls in.

## Changelog


### 2026-12-07 — Task: Choose the layout from the screen shape and pointer

**What was done**: A new pure module, `web/src/lib/layout.js`, holds the design's table (`chooseLayout`, `phoneCard`, `PHONE_A`, and a transitional `rendered()`). The store's media-query block and `landscapePhone` are gone: `setScreen` merges the rule's inputs, re-runs it and writes `app.shape`, `app.layout` and `app.wide` only when they change. `App.svelte` measures the app's own box less the safe-area insets (a hidden `.safe-probe` whose padding is `env(safe-area-inset-*)`), feeds `main`'s width with a mouse, and names the layout on `.app[data-layout]`. A new `layouts.spec.js` checks the rows this task can render plus a live resize/rotate walk; the tablet project's today's-mat specs moved to the landscape mat through a new `isLandscape` fixture.

**Deviations**:
- `mat.spec.js`'s touch prize-pips test (`button.pips`) was not skipped as the plan suggested: it passes on the landscape mat on touch, which shows the same pips button, so it keeps guarding real behaviour.
- `desktop.spec.js`'s "board area crosses 1600px" test is skipped on touch (the rule is mouse-only there); `layouts.spec.js` covers the touch rows.
- `sheet.spec.js`'s tablet panel test moved to 1180×820 as planned; at that size the actions fitted the panel, so it now attaches a Tool and seven Energy first to make the actions scroll.
- Transitional regression, fixed by the next task: while the touch timeline is still a 362px column, the landscape mat on a touch screen overflows sideways (main scrolls across by 165px at 951×669, 121px at 1024×768), which fails `drag.spec.js` Lost-Zone drops and `touch.spec.js` sizes on the tablet project. The layouts spec hides the timeline for its landscape rows until the sheet lands. Per the fast-iteration convention only this task's specs were run.

**Files changed**:
- `web/src/lib/layout.js` (new)
- `web/src/lib/store.svelte.js`
- `web/src/App.svelte`
- `web/e2e/layouts.spec.js` (new)
- `web/e2e/fixtures.js`
- `web/e2e/phone.spec.js`
- `web/e2e/mat.spec.js`
- `web/e2e/cards.spec.js`
- `web/e2e/rules.spec.js`
- `web/e2e/sheet.spec.js`
- `web/e2e/desktop.spec.js`

**Discoveries**:
- Measured Bench cards on the touch landscape mat with the timeline hidden and five on each Bench: 78.2px at 951×669 (0.2px over the 78px floor), 90.0px at 1024×768, 98.9px at 1180×820. Anything that takes height from the landscape mat on touch fails the 951×669 row.
- The board suite's `analytics.spec.js` hard-codes port 7789, so it fails when the suite runs from a port-shifted temporary config; it needs a remapped copy for the final run.
- `pileactions.spec.js` skips some tests on `isWide` only, so they now run on the tablet's landscape mat; check them in the full run.

### 2026-12-07 — Task: Slide the timeline over the board on touch tablets

**What was done**: On a touch tablet (`app.layout === 'tablet'`) the timeline is now a shadcn Sheet from the right, under the header, holding the restyle's Sidebar timeline with the playback bar and a "Close the timeline" button. The header's "Show/Hide timeline" button (`aria-pressed`) toggles one page-only `timelineOpen` flag shared with the phone's full-screen sheet; ✕, a tap on the scrim (the board), the button and Escape close it. The timeline's column, dock and grip, `app.panelOpen` and `panelAt` now apply with a mouse only (`mouse`, `docked`), so the board never loses room on touch. ☰'s Timeline submenu on a tablet holds only Show/Hide timeline; "Move timeline below/beside the board" shows only with a mouse. The tablet's 362px column rule and dock bounds are gone. Tests moved to the sheet (new `showTimeline`, `timelineSheet`, `settleSheet`, `isTablet` fixtures).

**Deviations**:
- `sheet-content.svelte` (owned shadcn file) takes a new `overlayProps` prop, so the scrim can start under the header like the sheet.
- The Sheet's content uses `preventBodyPointerEvents={false}`: bits-ui otherwise sets `pointer-events: none` on the body, and the header's toggle button could not be tapped while the sheet was open. The scrim still blocks the board.
- A tap on another header control (the branch Select, ☰) counts as a tap outside and closes the sheet; `onCloseAutoFocus` then leaves the focus where the tap put it, because returning it to the toggle button left the branch Select's listbox unable to close with Escape. Consequence: ☰'s "Hide timeline" item on a tablet is reachable only by keyboard, since a tap on ☰ already closes the sheet.
- `themes.spec.js` and `consistency.spec.js` now open the tablet's sheet so their colour and consistency checks still cover the timeline; `touch.spec.js`'s pile-view size test gained a `settle` (it once measured mid-zoom).
- Dock and grip tests in `timeline.spec.js` and phone.spec's "☰ moves the timeline below" skip on touch.

**Files changed**:
- `web/src/App.svelte`
- `web/src/lib/components/ui/sheet/sheet-content.svelte`
- `web/e2e/fixtures.js`
- `web/e2e/header.spec.js`
- `web/e2e/layouts.spec.js`
- `web/e2e/timeline.spec.js`
- `web/e2e/touch.spec.js`
- `web/e2e/desktop.spec.js`
- `web/e2e/phone.spec.js`
- `web/e2e/no-scroll.spec.js`
- `web/e2e/themes.spec.js`
- `web/e2e/consistency.spec.js`

**Discoveries**:
- bits-ui's Dialog (and so the shadcn Sheet) sets `pointer-events: none` on `<body>` while open unless `preventBodyPointerEvents={false}`; with it false the overlay blocks the page instead and elements outside it (a header above a scrim that starts below it, toasts) stay tappable. Pair it with `onInteractOutside` to stop the element that toggles the sheet from counting as an outside tap.
- With the transitional column gone, the tablet project is green apart from the screenshot baselines recorded on the old tablet mat (`below-header`, `screenshots`, `untouched`), re-recorded in the last task.

### 2026-12-08 — Amendment: screenshot baselines on the phone and tablet profiles

**Why**: The goal check of "Build the phone upright layout with the menu in the counter bar" (attempt 1 of round 1) judged its criterion 5 not met: the phone project still fails `below-header.spec.js:11`, `screenshots.spec.js:11` and `:30`, and `untouched.spec.js:62` and `:71`. They fail because of this spec's intended changes (the new phone board, cards without the 56px cap, the header moved into the counter bar), and the tablet project fails the same captures since sideways tablets got the landscape mat. The last task covered only `screenshots.spec.js`'s board and menu; nothing covered the earlier specs' guards, whose headers say they are never re-recorded. The user chose to amend the plan and re-check (2026-12-08).

**Changes**:
- Task "Build the phone upright layout with the menu in the counter bar", criterion 5: was "The phone project's specs pass on the new board, every control is at least 44×44px, and only the hand and a Bench past five scroll sideways."; now "The phone project's specs pass on the new board, apart from the screenshot baselines the last task re-records; every control is at least 44×44px, and only the hand and a Bench past five scroll sideways."
- Milestone 2's validation point: "The phone project's specs pass on the new phone board" gains ", apart from the screenshot baselines the last task re-records".
- Milestone 1's validation point: "The tablet project's specs pass on the landscape mat and the sheet" gains the same exception.
- Task "Re-record the board baselines and run every suite": its description and first criterion now cover the phone and tablet `below-header.png` and the `untouched` card and Energy captures as well as the board and menu baselines, re-recorded on purpose; its technical detail adds them and updates the two guard specs' headers to say this spec re-records them.

### 2026-12-08 — Task: Build the phone upright layout with the menu in the counter bar

**What was done**: Phone upright (layout A) now runs top to bottom: the opponent's counter bar with the connection dot and ☰ in a `.phone-head` cell inside `main` (no header row on a phone board), the opponent's Bench, both Actives in one row (yours first), the turn strip (Stadium, turn, Coin, End turn), your Bench, your counter bar and the sideways hand. The board's grid uses named areas (`head oppc`, `oppb`, `actm acto`, `strip`, `myb`, `myc`, `hand`). The card width comes from `PHONE_A` in `web/src/lib/layout.js` (`rest: 268, k: 5.784, wrest: 72`): `min((w - 72)/5, (h - 268)/5.784)`, clamped 40–200px, so the 56px cap is gone. Measured: 466×678 → 70.9px Bench cards with no fit shrink, 390×844 → 63.6px, 393×659 → 64.2px. ☰ carries the warnings count and lists them. `fitBoard` groups grid items into rows by vertical overlap so items sharing a row count once. A mouse window under 640px gets the same board. The phone project's tests moved to the new board.

**Deviations**:
- The ☰ menu moved from a component of its own header to a `menu` snippet rendered either in the header (mat, tablet, notice) or in `.phone-head`.
- `CounterBar`'s `inset` prop became `edge`, which sets `data-drawer-edge`; `ActionSheet` takes the drawer's top from that element (falling back to `main .counters`).
- Your hand and both Actives are 1.07× the Bench card width; the hand's 70px cap is gone.
- With ☰ at the phone's left edge, ☰'s Branch submenu opens below Branch, over the menu (`side="bottom"`, `z-60`), since there is no room beside the menu; at the right it ran off screen and under the menu.
- `header.spec.js`'s warnings-badge test and `header-height.spec.js` skip on the phone project, which has no header row.
- The phone screenshot baselines (`below-header:11`, `screenshots:11`, `screenshots:30`, `untouched:62`, `untouched:71`) still show the old phone board; they are re-recorded in the last task.

**Amendments**: The plan (not the spec or a design), on the user's decision after goal check attempt 1 judged criterion 5 not met because the phone screenshot baselines still fail: criterion 5 now excepts the screenshot baselines the last task re-records, milestones 1 and 2's validation points gain the same exception, and the last task now also re-records the phone and tablet `below-header.png` and `untouched` card and Energy captures and updates those guard specs' headers. Recorded in the plan changelog's 2026-12-08 amendment entry. Attempt 2 accepted every criterion.

**Files changed**:
- `web/src/App.svelte`
- `web/src/lib/layout.js`
- `web/src/components/Side.svelte`
- `web/src/components/CounterBar.svelte`
- `web/src/components/ActionSheet.svelte`
- `web/src/components/Stack.svelte`
- `web/src/components/Strip.svelte`
- `web/src/components/Hand.svelte`
- `web/e2e/fixtures.js`
- `web/e2e/layouts.spec.js`
- `web/e2e/phone.spec.js`
- `web/e2e/mat.spec.js`
- `web/e2e/cards.spec.js`
- `web/e2e/rules.spec.js`
- `web/e2e/sheet.spec.js`
- `web/e2e/header.spec.js`
- `web/e2e/header-height.spec.js`
- `web/e2e/no-scroll.spec.js`

**Discoveries**:
- Layout A's fixed parts (counter bars, strip, gaps, hand chrome) take 265.5px of height at the phone's 44px targets; the plan's constants are calibrated from that measurement, so changes to a counter bar or the strip need `PHONE_A.rest` re-measured.
- The board's `analytics.spec.js` hard-codes port 7789, held by a stale server here; it was verified from a copy remapped to the temp config's port.

### 2026-12-08 — Task: Add the compact phone layout for short screens

**What was done**: The compact form (`data-layout="phone-compact"`) now renders itself. It is layout A with one row fewer: the Stadium sits between the Actives (`--stad-w`, at least 44px), the turn tag moves into the header's cell beside ☰ (whose turn it is stays for screen readers), and Coin and End turn sit at the right of your counters (grid area `ctrl`). The strip becomes `display: contents` on compact so its Stadium and controls are cells of the board's grid. `--cw` uses `PHONE_COMPACT` (`rest: 203, k: 5.784`, written as `--c-rest`/`--c-k`). Measured with five Pokémon on each Bench: 466×490 gives 49.6px Bench cards, 375×500 gives 51.3px, with no fit shrink and no scroll. The choice between upright and compact is still made from layout A's predicted card size, so it switches live as the height changes. Under 420px wide the compact End turn becomes a 44px icon button (arrow-right-to-line, accessible name "End turn"), and your counters' and the controls' gaps close to 4px. Your five counters then keep 44px down to about 357px wide. During setup the wide setup buttons take a row of their own under your counters, and the cards shrink to make room.

**Deviations**:
- Draw is left out of the compact counter bar (the plan's text said "Coin, Draw when it applies, and End turn"). This follows the binding design ("the coin and End turn") and the phone, which has no Draw button. Approved by the user, 2026-12-08.
- 375×548 (an iPhone SE in Safari) is tested as phone upright, not compact. Layout A gives it 48.4px Bench cards, so the measured rule keeps it upright. The design allows this ("a different measurement only changes which row a screen falls in"). Approved by the user, 2026-12-08. A 375×500 compact row replaces it as the narrow compact check.
- Open Question 2: at 375px the counter bar did not fit (Coin covered your Hand chip). Your counters need 268px and Coin plus End turn 152px, so the compact form fitted only from 420px. The user chose option 1 (2026-12-08): under 420px wide, an icon-only End turn and 4px gaps.
- `fitBoard`'s row grouping now counts a sticky item (the phone hand) as a row of its own. On an overflowing board the hand stuck over the row above it and was merged with it, so the fit undercounted and the board scrolled (seen during compact setup). This fixes the row grouping added in the previous task.
- During setup the compact form gives the setup buttons a row of their own and shows no turn tag (there is no turn yet; "Setup" is read to screen readers). Neither is in the plan.
- On a phone board that gives up room (`--fit` > 0), the row gaps close from 4px towards 2px and the 10px foot towards 2px. Without this, 466×490 with the game-over and Reveal all banners overflowed by 7px: its cards were already at the 44px touch floor. At `--fit` 0 nothing changes.
- An empty Stadium on compact keeps its slot outline, since it sits on the mat rather than on a strip.
- The live-switch test checks "the position" by comparing every card on the board, with its region, and the timeline's lines before and after each switch. A phone's timeline sheet has no playback bar to read `[data-pos]` from.

**Files changed**:
- `web/src/lib/layout.js`
- `web/src/App.svelte`
- `web/src/components/Strip.svelte`
- `web/src/components/Side.svelte`
- `web/e2e/layouts.spec.js`
- `web/e2e/no-scroll.spec.js`

**Discoveries**:
- Svelte scopes class selectors inside `:has()`: `main:has(.strip.setup)` in App.svelte never matched Strip's element until it was written `:has(:global(.strip.setup))`.
- Fixed measurements for the narrow compact form: your counter bar is 12px + 5×44px + 4 gaps + padding, and Coin plus End turn is 44px + 84px + gaps + 12px margin. Any change to those widths moves the 420px breakpoint.

### 2026-12-08 — Task: Build the phone sideways layout clear of the notch

**What was done**: Phone sideways (layout B, `data-layout="phone-sideways"`) now renders a board instead of the notice. It covers touch screens held sideways that are 400–639px tall; under 400px tall still shows the notice. The middle column has four card rows, each one card tall: the opponent's Bench; the Stadium, your Active and the opponent's Active; your Bench; your hand. The left column holds each player's counters as a two-across grid of 44px chips, Prizes first, opponent at the top and you at the bottom. The opponent's hand is a count chip; your Hand chip is dropped because your hand is on the board. The right column holds the dot and ☰ at the top and, from the second row down, a column of the turn tag, Coin, Draw (when it applies) and End turn. The page is now `viewport-fit=cover` and `.app` is padded by the safe-area insets in every layout, which on a phone show the mat's colour. The phone card-menu Drawer and the full-screen view dialogs (and their ✕) pad by the side insets; the phone timeline sheet already did. A card menu's drawer starts under the opponent's Bench (`data-drawer-edge` moves there on sideways). `PHONE_B` in `layout.js` (`rest: 60, k: 5.588, cols: 260`, written as `--b-rest/--b-k/--b-cols`) sizes the cards. Measured: 678×466 gives 72.6px Bench cards, 678×410 gives 62.6px and 1024×560 gives 89.5px, all with no fit shrink.

**Deviations**:
- The plan's grid had a `mid` cell holding the Stadium and both Actives. The board instead uses five columns (counters | Stadium | your Active | the opponent's Active | right column) and reuses the existing `stad`/`actm`/`acto` areas, as the compact form does. `ctrl` spans rows 2–4 of the right column rather than only the last row, so the setup buttons (four, plus the turn tag) fit.
- Only one card row per row: the Actives and the hand are one Bench card wide (not 1.07), Bench zones have 2px padding above and below, and the rows are 2px apart, so 678×410 reaches 62px.
- `fitBoard` skips items marked `data-fit="span"` (layout B's counter grids and controls column), which span several card rows. Counting them merged those rows into one and made the fit shrink the cards by about 150px.
- `.app.phone` gains the mat's background, so a sideways notch's inset area matches the board rather than the page's light background.
- `rendered()` now returns every layout as itself; it stays until tablet upright lands, as the plan says.

**Files changed**:
- `web/index.html`
- `web/src/lib/layout.js`
- `web/src/App.svelte`
- `web/src/components/CounterBar.svelte`
- `web/src/components/Side.svelte`
- `web/src/components/Strip.svelte`
- `web/src/components/Hand.svelte`
- `web/src/components/Stack.svelte`
- `web/src/components/ActionSheet.svelte`
- `web/src/components/Modal.svelte`
- `web/e2e/layouts.spec.js`
- `web/e2e/phone.spec.js`
- `web/e2e/touch.spec.js`

**Tests** (written by a sub-agent): two table rows, 678×466 (≥70) and 678×410 (≥62), checked by `expectSideways` (the middle rows' order, the counters left of them and ☰, the dot, Coin, Draw and End turn right of them, touch sizes, no scroll). A notch test sets a CDP safe-area override of 50px on the left and then on the right, with a probe proving the override took. It checks every control and card clear of the inset (clipped to its scroller), and with the right inset the timeline sheet's buttons and the card-menu Drawer's. The live resize step at 678×466 and phone.spec's 1024×560 now expect the board. touch.spec gains a sideways touch-size test with ☰ and a card menu open. Not covered: a left-side notch on the timeline sheet and Drawer.

**Discoveries**:
- Chromium's CDP `Emulation.setSafeAreaInsetsOverride({ insets: { top, right, bottom, left } })` drives `env(safe-area-inset-*)` in Playwright 1.64. Send all four fields: any field left out makes that `env()` undefined.
- Grid items that span rows break a row count that groups items by vertical overlap. Mark them and leave them out, as long as they are shorter than the rows they span.

### 2026-12-08 — Task: Build the tablet upright layout

**What was done**: Touch screens held upright that are 640px or wider (`data-layout="tablet-upright"`) now draw their own board instead of today's mat, in a `div.board.portrait` grid inside `<main>` (a size container) with `fitBoard` on it. From top to bottom: the opponent's hand peeking off the top edge; the opponent's player bar (new `PlayerBar.svelte`, group "pN counters": name, one "Open the prizes: N left" button of pips and count, Hand/Deck/Discard/Lost outline buttons that open their views and take drops, and the top of the discard); the opponent's Bench; both Actives in one captioned row (Strip renders the landscape mat's `.actives` before the strip); the turn strip (today's bar, the Stadium at 0.6 of a card width); your Bench; your player bar; and your hand along the bottom edge showing about two thirds of each card. The header stays one 60px row: the mark alone, the game name truncating, the connection as its dot, no Reveal all switch, and in review mode a "Reveal all" checkbox item in ☰. `TABLET_UP` (`rest: 264, k: 6.31, wrest: 24, across: 5.6`, written as `--t-*`) sizes the cards. With five Pokémon on each Bench this gives 95.6px Bench cards at 669×951, 80.3px at 669×855 and 121.5px at 744×1133, with no scroll. `rendered()` is removed. Today's mat's touch-only CSS is removed too: the coarse `.app.panel-bottom` `--cw`, the coarse `.mat`/`.seat-row`/`.slot-box` rules in Side, the coarse `.bar` Stadium sizes in Strip and the coarse `.side.mat` Bench width in Stack. The landscape mat's touch prize rules are kept, narrowed to `.wide`.

**Deviations**:
- The prize row is not shared with Side's `prizeRow`. The player bar has its own single button holding the pips and the count. Sharing would have restyled the landscape mat's two-button row, which `mat.spec` and the baselines hold.
- The top of the discard is a 0.62-width card cropped to the bar's 44px height (its name and the top of the art). A whole thumbnail would make each bar about 0.87 of a card tall, and the 93/78/118px card sizes could not be reached.
- The board wrapper's class is `board portrait`, not `upright`. App's scoped `.upright` rule styles the "turn your phone upright" notice and would pad the board.
- The hands' tally ("9 in hand") is hidden on tablet upright. The hands fill the width, so the tally would run past the board, and each player bar already counts its hand.
- `Stack.svelte` and `e2e/header-height.spec.js` also changed. Stack lost its dead touch rule for today's mat. header-height's tablet 768×1024 row now expects 60px: the upright header no longer wraps.
- The hands' gap from the bars (`--gap-edge`) is 4px on this layout, so the height goes to the cards.

**Files changed**:
- `web/src/lib/layout.js`
- `web/src/components/PlayerBar.svelte` (new)
- `web/src/components/Side.svelte`
- `web/src/components/Strip.svelte`
- `web/src/components/Hand.svelte`
- `web/src/components/Stack.svelte`
- `web/src/App.svelte`
- `web/e2e/layouts.spec.js`
- `web/e2e/mat.spec.js`
- `web/e2e/no-scroll.spec.js`
- `web/e2e/header-height.spec.js`

**Discoveries**:
- The fixtures' `touchStart`/`touchDrag` call `scrollIntoViewIfNeeded()` on the card. On an edge hand (`overflow-y: hidden`, cards cut off at the screen's edge) that scrolls the row up about 44px, over the player bar, so drops onto the bar land on the hand. A real finger can't do this. layouts.spec's `dragFromEdge` instead touches the visible part of the card.
- The no-scroll `setReveal` helper uses ☰'s checkbox item on tablet upright, which has no header switch.
- The baseline captures failing on tablet (`untouched.spec.js:75` prize pips and `:80` mat surface, besides the card and Energy captures) are re-recorded in the last task.
- Verify: tablet 210 passed, 10 expected failures (analytics ×3 on its hard-coded port, which pass remapped; the baselines the last task re-records); phone 175 passed, 8 expected failures; desktop and wide 400 passed, analytics ×3 per project only.

### 2026-12-08 — Task: Check every layout against the table and live

**What was done**: The layout table in `layouts.spec.js` covers every example screen of the spec. Each row checks `data-layout`, the smallest Bench card with five Pokémon on each Bench where the spec gives a size, and that nothing scrolls. The mouse mat row now also checks that the timeline sits beside the board. Two live tests are new. The first unfolds the Duo (466×678 → 669×951) with the phone timeline open: it ends as the tablet's sheet, open, with the same game name, the same Pokémon, Stadium and hand, and the same timeline lines. The second rotates the Duo open (669×951 → 951×669) with the tablet sheet open: the sheet stays open, with the same game and the same playback position and board. Both run without a reload (`window.__samePage`). The toolbar switch (466×678 ↔ 466×490) and the mouse timeline-move switch from earlier tasks complete the live checks. `touch.spec.js` runs its role-aware `tooSmall` in each touch layout (466×678, 466×490, 678×466, 669×951, 951×669) on the board, with ☰ open and with a card's menu open. `no-scroll.spec.js` adds 466×678, 678×466 and 678×410 to the phone sizes and 951×669 to the tablet's, each with Reveal all and the game over.

**Deviations**:
- The task changes only tests; the app needed no change.
- The table keeps 375×548 as phone upright and adds a 375×500 compact row, by the user's decision of 2026-12-08 (task 4).
- The unfolding test compares the timeline's lines instead of the playback position, because the phone board shows no playback position (`[data-pos]`). The rotation test compares the position itself.

**Files changed**:
- `web/e2e/layouts.spec.js`
- `web/e2e/touch.spec.js`
- `web/e2e/no-scroll.spec.js`

**Discoveries**:
- The phone and tablet timelines render the same lines with different whitespace. Normalise the text before comparing.
- Verify: layouts, touch and no-scroll in all four projects gave 74 passed, 134 skipped (rows for another profile) and 0 failed.

### 2026-12-08 — Task: Announce the new look and the Duo layouts

**What was done**: The website's What's new list has a new first entry, dated 2026-12-08, titled "The board's new look fits every screen, including the iPhone Duo", with `refresh: false`. It tells players four things in plain terms. The board picks its layout from the screen's shape and changes it live. Phones held upright have both Actives in a row, and on short screens a compact form. Phones held sideways that are tall enough get a board instead of the notice. Upright tablets get player bars, much larger cards and Reveal all in ☰, and sideways tablets get the landscape mat with the timeline sliding over it. It ends by saying the new look is complete and no refresh is needed.

**Deviations**:
- `site/e2e/whats-new.spec.js` changed. Its "newest entry" test pinned the restyle's entry, so it now checks the new entry, and the restyle's entry is found by its title.
- The site's `docs-whats-new.png` baselines (laptop and phone) were re-recorded because the page grows with the entry. No other site baseline changed.

**Files changed**:
- `site/src/data/whats-new.yaml`
- `site/e2e/whats-new.spec.js`
- `site/e2e/__screenshots__/laptop/docs-whats-new.png`
- `site/e2e/__screenshots__/phone/docs-whats-new.png`

**Discoveries**:
- Each What's new entry moves the site's "newest entry" test and the What's new page screenshot along with it.
- The site's analytics.spec hard-codes port 7792. Run a copy remapped to the temp server's port.
- Verify: the site built 22 pages. whats-new.spec passed 46/46. Across the full site suite, everything passed apart from analytics.spec on its hard-coded port, which passes remapped. screenshots.spec passed twice after the re-record.

### 2026-12-08 — Task: Re-record the board baselines and run every suite

**What was done**: The phone and tablet baselines were re-recorded on purpose, now that their layouts are final:
- `board.png` and `menu.png`;
- the earlier specs' guards: `below-header.png` and the `untouched` card-active, card-bench, card-hand and energy captures;
- on the tablet, also `prize-pips.png` and `mat-surface.png`.

`screenshots.spec.js` adds `compact.png` (466×490), `sideways.png` (678×466) and `upright.png` (669×951) on the tablet profile's resized touch screen, for the design review. The headers of `below-header.spec.js` and `untouched.spec.js` now say the phone and tablet captures were re-recorded once, by this spec, and are otherwise never re-recorded. The stale note about the phone's 52px header row is gone. The three screenshot specs passed twice in a row in all four profiles, with no desktop or wide baseline changed. On the finished change, `go test ./...` passed. So did the full board suite on its own config (819 passed, 449 skipped, 0 failed) and the full site suite with its analytics server on its own port (290 passed, 2 skipped, 0 failed).

**Deviations**:
- The tablet's `untouched.spec.js` prize-pips (`:75`) and mat-surface (`:80`) captures were re-recorded too. The approved amendment named only the card and Energy captures (and the mat surface "if it moved"). Both had failed on the tablet since the first task turned its 1024×768 into the landscape mat, whose pips and surface are drawn differently.
- `internal/design/controls_test.go`'s `controlAllowed` gains a `PlayerBar.svelte` `class="discard-top"` entry, beside Side.svelte's identical one. The first `go test ./...` on the finished change found that task 6's player bar draws the discard pile's top card as `role="button"`, a picture that opens the pile and takes drops. This is a follow-up to task 6 found here; it does not loosen the test.
- The first goal check judged the suites not met. The run had used temporary ports, so the analytics specs, which hard-code their default ports, failed there. The rerun used the board's own config (ports 7790/7789 were free) and the site's analytics port 7792, and every suite passed unmodified.

**Files changed**:
- `web/e2e/screenshots.spec.js`
- `web/e2e/below-header.spec.js`
- `web/e2e/untouched.spec.js`
- `web/e2e/__screenshots__/phone/{board,menu,below-header,card-active,card-bench,card-hand,energy}.png`
- `web/e2e/__screenshots__/tablet/{board,menu,below-header,card-active,card-bench,card-hand,energy,prize-pips,mat-surface}.png`
- `web/e2e/__screenshots__/tablet/{compact,sideways,upright}.png` (new)
- `internal/design/controls_test.go`

**Discoveries**:
- The board's own Playwright config uses 7790/7789, not 7791. Only the site's main server needs moving off 7791 while the stale server holds it. Run the full suites unmodified wherever their ports are free, because the goal check counts remapped copies as not the suite.
