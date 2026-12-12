---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Research: 20261206135504-7a3fb132-layouts-by-screen-shape

## Alternatives considered and rejected

### Option A: Measure the board area below the header for the touch rule

Apply the table's thresholds to `main`, the area under the header and banners.

**Rejected**: At 951×669 (Duo open sideways) the area under the 60px touch header is about 609px tall. That falls in the 400–639px phone-sideways band, while the spec's acceptance criterion and the design's table make 951×669 the landscape mat. The design's example sizes are whole visible-window sizes, and the phone layouts have no header row. Evidence: `web/src/App.svelte` touch header `min-height: 60px` (`:1058`); design `shadcn-duo/design.md` §Layouts by screen shape.

### Option B: Keep viewport media queries for the rule

Extend `web/src/lib/store.svelte.js:101-111` with more matchMedia queries.

**Rejected**: A media query can't express "compact when layout A's Bench cards would be under 44px", a formula over width and height. The rule would also be split across CSS and JS. The spec's Technical Approach asks to extend the board-area measurement into one rule.

### Option C: Decide the compact form from the fitted card size

Switch to compact when the drawn Bench cards (after `--fit`) are under 44px.

**Rejected**: Compact gives bigger cards, so the board would flip back to layout A and oscillate. Gotcha `landscape-mat-fit-stall` records the cost of measurement loops.

### Option D: Separate board components per layout

Write PhoneUprightBoard, PhoneSidewaysBoard and TabletUprightBoard components.

**Rejected**: Each would duplicate the drop zones, menus, prize taking and gestures that Side, Strip, Stack and CounterBar already wire up (`Side.svelte:1-260`), against the spec's "no change to what the board does". Grids over the existing parts keep that behaviour by construction.

### Option E: Drop the phone `<header>` and move the ready signal

Put the dot and ☰ in the counter bar without a header element, and change the ready signal.

**Rejected**: 22 test sites wait on `header .dot.on` (`web/e2e/fixtures.js:39` and 21 specs), and both earlier plans fixed it as the ready signal.

### Option F: A docked-below timeline on touch tablets

Keep "Move timeline below the board" on touch, docking it under the board and choosing the layout from what's left.

**Rejected by the user (2026-12-06, Q1)**: On touch the timeline is always a sheet, and moving it is offered with a mouse only. A dock would also feed back: the docked area could choose a phone layout, which uses the full-screen sheet, which removes the dock.

### Option G: Mouse windows under 640px wide get the desktop mat (or keep the retired phone board)

**Rejected by the user (2026-12-06, Q2)**: Narrow mouse windows get the new phone board (layout A or compact), keeping today's narrow-window behaviour. Pinned by `web/e2e/wide.spec.js:398-415`.

### Option H: New Playwright projects per Duo size, or a JS unit-test runner

**Rejected**: Extra projects would roughly double the touch suite's runtime. `web/package.json` has no unit runner, and the spec asks for viewport tests in touch emulation. A layouts spec walks the table instead.

### Option I: Fake safe-area insets with CSS variables only

**Rejected**: The bundled Chromium 156 supports CDP `Emulation.setSafeAreaInsetsOverride` (`web/node_modules/playwright-core/types/protocol.d.ts:7311`), which sets the real `env()` values and so tests the wiring.

## Chosen approach — evidence

- **Today's layout choice:** `web/src/lib/store.svelte.js:101-111`. `app.layout` is phone (<640 wide), tablet (coarse) or desktop. `landscapePhone` is coarse, landscape and <500 tall. `app.wide` comes from `measureBoard` (`App.svelte:66-74`, `main.clientWidth >= 1600`). Consumers of `app.layout`:
  - ActionSheet mode: `ActionSheet.svelte:16`
  - Timeline `bare`: `Timeline.svelte:19`
  - PlaybackBar touch: `PlaybackBar.svelte:23`
  - Modal touch/phone: `Modal.svelte:16-17`
  - Side: `Side.svelte:24,126,139`
  - Stack: `Stack.svelte:40`
  - Hand: `Hand.svelte:65`
  - Strip: `Strip.svelte:29,61`
  - App's phone flag: `App.svelte:22`
- **Card sizing:**
  - Phone: `--cw` against `--main-h`, `--phone-rest`, `/7.79` and the 56px cap (`App.svelte:660-667`).
  - Landscape mat: `.board` `--cw = min((100cqh-30-fit)/7.3, (100cqw-80)/(4.6+1.16·benchN))` (`App.svelte:631`). At 951×669 that gives ≈78px and at 1180×820 ≈98px, with the 60px touch header. These match the design's numbers, so the landscape mat formula stays as is on touch.
  - `fitBoard` (`App.svelte:30-64`) flattens `display: contents` and counts `row-gap` and `::before`.
- **Phone rows:** `Side.svelte:139-155` and `:498-518` (order 1–7). Strip phone branch: `Strip.svelte:87-100`. CounterBar: `CounterBar.svelte` (five chips, 44px min). Phone header: `App.svelte:308-322`, short-phone header absolute over the counters at `:705-728`.
- **Landscape mat pieces reused by tablet upright:** `Strip.svelte:102-112` (the `.actives`, yours first, with captions) and `Hand.svelte` edge/peek strips (`:65-68`).
- **Timeline today:** `<aside>` at `App.svelte:482-526`; the phone sheet is `aside.sheet` with fixed inset 0 (`:740-748`). The tablet column is 362px (`:594`). The tablet header timeline toggle (`:356-362`) uses `app.panelOpen`. The restyle plan puts the timeline in a Sidebar `collapsible="none"` inside the `<aside>` and adds the shadcn Sheet component (restyle context, timeline task).
- **Safe area:** `web/index.html:5` has no `viewport-fit=cover`, so iOS reports zero insets. Adding it is needed for `env()`. CDP `Emulation.setSafeAreaInsetsOverride` exists in the bundled Chromium.
- **Duo sizes and toolbars:** `.spektacular/work/phone-layouts/mockups.html`. Safari's toolbars are about 95pt unfolded and 190pt folded. Card sizes there come from the landscape formula. The mockup notes the compact form is needed at about 490pt.

## Files examined

- tcgreplay:web/src/lib/store.svelte.js:36-111 — app state (layout, landscapePhone, wide, panelOpen, panelAt); matchMedia rule
- tcgreplay:web/src/App.svelte:1-305 — fitBoard, measureBoard, measureMain, measureBlocks, dock maths, header snippets
- tcgreplay:web/src/App.svelte:305-545 — header (phone, tablet, desktop), ☰ dropdown, banners, the upright notice, main attachments, aside
- tcgreplay:web/src/App.svelte:545-760 — card-size formulas per layout, phone rows, short-phone header, aside.sheet, .upright
- tcgreplay:web/src/components/Side.svelte:1-260,498-534 — phone, wide and mat branches; prize row (touch pips button)
- tcgreplay:web/src/components/CounterBar.svelte — phone counters, `inset` for a header over them
- tcgreplay:web/src/components/Strip.svelte:1-120 — phone, wide and bar branches; actives row; compact coin
- tcgreplay:web/src/components/Hand.svelte:1-80 — phone row, landscape edge/peek strips
- tcgreplay:web/src/components/ActionSheet.svelte:16 — container mode from pointer and app.layout
- tcgreplay:web/src/components/Timeline.svelte:15-19 — bare mode on tablet
- tcgreplay:web/index.html:5 — viewport meta without viewport-fit
- tcgreplay:web/playwright.config.js — four projects: phone 390×844 touch, tablet 1024×768 touch, desktop 1440×900, wide 2560×1440
- tcgreplay:web/e2e/no-scroll.spec.js — sizes per profile, Reveal all and game-over banners
- tcgreplay:web/e2e/phone.spec.js:82-110,258-305,310-440 — PhoneBoard rows pinned, sheet geometry, notice at 844×390, tablet keeps today's mat, 1024×560 not a sideways phone
- tcgreplay:web/e2e/wide.spec.js:398-415 — a mouse window at 390×844 shows "the phone board" today (pins narrow mouse → phone)
- tcgreplay:web/e2e/fixtures.js:39,215-227 — ready signal, isPhone and isWide meanings
- Survey of all e2e specs by layout dependency (sub-agent): the tablet project's today's-mat assumptions are in phone, desktop, header, timeline, touch, mat, cards, rules, sheet, menus and screenshots specs. The phone header's are in phone, mat, header, account, drag and timeline specs. There are 22 `header .dot.on` waits. Baselines to re-record: `{phone,tablet}/{board,menu}.png`.

## External references

- Chrome DevTools Protocol, `Emulation.setSafeAreaInsetsOverride` (in `playwright-core/types/protocol.d.ts:7311`): sets `env(safe-area-inset-*)` in Chromium, for the notch test.
- WebKit `viewport-fit=cover` and `env(safe-area-inset-*)`: iOS Safari reports insets only with `viewport-fit=cover`. In landscape the left and right insets cover the notch or Dynamic Island, and the bottom covers the home indicator.
- shadcn-svelte Sheet (`side="right"`), from the restyle plan's component set: the tablet timeline sheet.

## Prior plans / specs consulted

- Plan `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (the foundation) settled:
  - `--ui-*` roles in the generated `shadcn.css`;
  - the `data-scope="mat"` scope;
  - globals in `@layer base`;
  - touch sizes inside the ui components;
  - CLI JS components;
  - exact-pinned dev dependencies;
  - `header .dot.on` as the ready signal;
  - header heights 56/60/52 (the 52 phone header goes away here).

  It left this spec the tablet sheet, Reveal all into ☰ and the phone header controls into the counter bar. Its What's new entry covers the header only.
- Plan `20261206135504-8c5d0aa4-interface-restyle` settled:
  - the card menus' three containers (the phone Drawer top measured from the first board row's bottom, `--drawer-top`);
  - the ☰ DropdownMenu with a Timeline submenu (and Branch on phones; phone-only Review mode and Reveal all CheckboxItems);
  - the timeline Sidebar `collapsible="none"` in `<aside>`;
  - the Sheet component added;
  - `controls_test.go`;
  - `tooSmall` covering more roles;
  - test hooks kept (`data-mode`, `.line`, `.line .text`, `.timeline`, `target-banner`, `header .dot.on`).

  Its What's new entry covers the restyle. It left this spec the layouts, the tablet sheet and Reveal all into ☰.
- Spec `20261206135504-7a3fb132-layouts-by-screen-shape` and design `shadcn-duo/design.md` §Layouts by screen shape: binding.

## Open assumptions

- The earlier plans are merged first. App.svelte, ActionSheet, Timeline and the header will have moved: re-locate by markup.
- The touch rule measures the app's own box (the visible window, 100dvh). On touch, nothing (no timeline column, dock or header) is subtracted before choosing.
- The layout-A card formula's constants can be calibrated so that:
  - 466×678 gives Bench cards of 70px or more;
  - 466×490 falls under 44px (so compact applies);
  - the compact form fits 466×490 at 44px or more.

  If no single set of constants satisfies all three, STOP and ask.
- The compact form's counter bar (five chips, Coin, Draw when it applies, End turn) fits 44px targets at 466px wide. Below about 420px wide it may not: STOP and ask if it can't.
- The tablet upright header (mark, name, branch, Play/Review, dot, warnings count, timeline button, ☰) fits one 60px row at 669px wide. The landscape mat's header with Reveal all fits one row at 951px wide.
- vaul Drawer and the Sheet behave in Chromium touch emulation at the new sizes (the restyle plan's own risk check covers the Drawer).

## Drafting assumptions

### User decisions (answered 2026-12-06, not assumptions)
- **Timeline on touch (Q1 = A):** on a touch screen the timeline never takes room from the board. Tablets get a sheet from the right, and phones the full-screen sheet. "Move timeline below/beside the board" appears in ☰ only with a mouse. The live-layout criterion's "moving the timeline below the board" is tested with a mouse: moving the timeline below takes the board area past 1600px, giving the landscape mat. A touch test checks that opening and closing the sheet keeps the layout and card sizes.
- **Narrow mouse windows (Q2 = A):** mouse windows under 640px wide get the new phone board: layout A, or compact when A's Bench cards would be under 44px. Wider mouse windows are unchanged. wide.spec's 390×844 "phone board" check stays as written.

### Chosen direction: one pure rule, grids over the existing parts (architecture)
- **Decision**: `web/src/lib/layout.js` holds the rule, a pure function of four inputs (coarse pointer, screen area, mouse board width, layout A's predicted card size). It returns one of seven layouts: phone-upright, phone-compact, phone-sideways, notice, tablet-upright, landscape or mat. App measures and writes `app.shape`. `app.layout` keeps its old phone/tablet/desktop meaning for the containers, and `app.wide` means "the landscape mat". Each new layout is a CSS grid in App over the existing Side, Strip, Hand and CounterBar parts, plus a new PlayerBar for tablet upright. Each has its own `--cw` formula, and `fitBoard` groups side-by-side items into rows.
- **Rationale**: One rule, as the spec's Technical Approach asks. The existing parts keep their drop zones, menus and gestures, so behaviour cannot drift. The containers don't change.
- **Rejected**: Separate board components per layout, which would duplicate the wiring. Media queries only, which can't express compact. Renaming `app.layout`'s values, which would ripple through every consumer.

### One open state for both touch sheets (architecture)
- **Decision**: `timelineOpen` serves both the phone's full-screen sheet and the tablet's right sheet. It starts closed. `app.panelOpen` and `panelAt` apply to a mouse only.
- **Rationale**: A fold or rotation between touch layouts keeps an open timeline open (the live-layout criterion). The design has the tablet sheet "slide in" from the button.
- **Rejected**: Reusing `app.panelOpen` (true by default) on touch, which would open the sheet over the board on every load.

### Tablet upright header contents (architecture)
- **Decision**: The header shows the mark, the game name only, the branch, the Play/Review tabs, the `.conn` dot (its "Live" word read by screen readers only), the warnings count without its word, the timeline button and ☰. Reveal all becomes a ☰ CheckboxItem in review mode.
- **Rationale**: The design lists the header's contents for one row at 669px. It doesn't list warnings, but warnings must stay reachable, so they keep the foundation's tablet rule of a count only.
- **Rejected**: Dropping the warnings badge on tablet upright, which would hide warnings.

### Conventions selected (architecture)
- **Decision**: Applied: board-never-scrolls, signed-off-design-wins, whats-new-entries, fast-design-iteration. Privacy page checked, not applicable. Guide text and packaging not applicable.
- **Rationale**: These are the surfaces the layouts touch.
- **Rejected**: n/a.

### The touch rule measures the visible window, not the area under the header (discovery)
- **Decision**: On touch, the layout is chosen from the app's own box: the visible window at 100dvh, which follows Safari's toolbars, rotation and folding. Nothing is subtracted before choosing: no header, banner or timeline. With a mouse the rule is unchanged: `main`'s width against 1600px.
- **Rationale**: The design's example sizes are whole-window sizes. At 951×669 the area under the 60px touch header is 609px tall, which would give phone sideways and fail the AC "Duo open, sideways". The phone layouts have no header row, so the header belongs to the layout being chosen. Not subtracting the Reveal all border or banners stops the layout flipping when Reveal all is turned on.
- **Rejected**: Measuring `main` below the header, which fails the AC at 951×669. Viewport matchMedia queries, which can't express the compact test.

### Compact is decided from layout A's formula, not the fitted size (discovery)
- **Decision**: One pure function computes layout A's predicted Bench card size from the area, using constants shared with the CSS `--cw` formula. The board is compact when that size is under 44px. `--fit` is never an input.
- **Rationale**: Compact gives bigger cards, so deciding from the fitted size would oscillate.
- **Rejected**: Deciding from the measured size after fitBoard.

### Phones keep a `<header>` element, placed in the counter bar or the right column (discovery)
- **Decision**: The phone layouts draw the dot and ☰ (and, in compact, the turn tag) inside a `<header>` element. It sits in the opponent's counter bar (A, compact) or at the top of the right column (B), so `header .dot.on` and the "Menu" button keep working.
- **Rationale**: Both earlier plans fixed `header .dot.on` as the suite's ready signal (22 uses).
- **Rejected**: A ready-signal migration across 22 sites.

### No new Playwright projects; a layouts spec covers each row (discovery)
- **Decision**: The four projects stay. The phone project (390×844) runs layout A. The tablet project (1024×768 touch) runs the landscape mat with the timeline sheet. A new `layouts.spec.js` covers every row of the table by viewport size, plus tablet upright, compact and phone sideways behaviour.
- **Rationale**: Suite runtime, and the spec asks for viewport-sized tests in touch emulation.
- **Rejected**: Extra projects per Duo size, which would roughly double the touch runtime.

### Safe-area insets through viewport-fit=cover and CDP (discovery)
- **Decision**: Add `viewport-fit=cover` to `web/index.html`. The phone layouts pad by `env(safe-area-inset-*)`. The notch test sets the insets with CDP `Emulation.setSafeAreaInsetsOverride`.
- **Rationale**: iOS reports insets only with viewport-fit=cover, and the bundled Chromium 156 supports the override.
- **Rejected**: Faking the insets with CSS variables only.

### Tablet upright's player bar is named "<seat> counters" (data_structures)
- **Decision**: PlayerBar is a group named "<seat> counters", like the phone's counters.
- **Rationale**: The fixtures' `pile()`, `pileLabel()` and the drag specs find pile buttons through "<seat> counters" groups, so they work on the new layout unchanged.
- **Rejected**: A new name ("<seat> player bar"), which would need another branch in every helper.

### `.app[data-layout]` names the chosen layout (data_structures)
- **Decision**: The app shell exposes the layout's name as `data-layout`. Tests assert it and the structure the spec describes (Actives in one row, ☰ in the counters and so on) together.
- **Rationale**: Like the existing `data-wide` and `data-mode`, it makes a wrong row of the table obvious in a failure. Structural checks still use roles and labels, as the spec asks.
- **Rejected**: Inferring the layout from geometry alone, which gives opaque failures.

### Interim rendering while layouts land (tasks)
- **Decision**: Task 1 brings in the rule. Until each layout is built, its screens render what they get today: phone shapes show today's phone board, phone-sideways the notice, and tablet-upright today's mat. A `rendered()` helper does this and is removed in the tablet upright task.
- **Rationale**: Keeps the suite green between tasks (fast-iteration) and keeps each task reviewable.
- **Rejected**: Building all layouts in one task, which would be too large to verify.

### Tasks run one after another on the shared files (tasks)
- **Decision**: The layout tasks form a chain: rule → sheet → phone upright → compact → sideways → tablet upright.
- **Rationale**: All of them edit `App.svelte` grids, `Side` and `Strip`, so parallel tasks would conflict.
- **Rejected**: Building tablet upright in parallel with the phone tasks.

### The What's new entry covers the full look and the layouts (tasks)
- **Decision**: One entry, `refresh: false`. It describes the layouts by screen shape and ends by saying the new look is complete. It does not repeat the header and restyle details, which have their own entries from the earlier plans.
- **Rationale**: The orchestrator's brief and the foundation plan's Out of Scope name this spec as owning the entry for the full look and the Duo layouts.
- **Rejected**: Merging the three entries into one, which would edit the other plans' entries.

### The tablet project stays at 1024×768 (tasks)
- **Decision**: The tablet project keeps its iPad landscape size and so now runs the landscape mat on touch. Tablet upright is covered in the layouts spec.
- **Rationale**: Most tablet tests target this size, and landscape is the common iPad use.
- **Rejected**: Switching the project to portrait, which would move the whole tablet suite onto the newest layout and drop landscape coverage.

## Rehydration cues

- `spektacular spec file read 20261206135504-7a3fb132-layouts-by-screen-shape`
- `spektacular design read --data '{"source":"design","path":"shadcn-duo/design.md"}'`, plus `wide-board/design.md` and `mobile-board/design.md`
- `spektacular plan file read 20261206125626-af9039a7-shadcn-board-and-duo-layouts plan|context` and `… 20261206135504-8c5d0aa4-interface-restyle plan|context`
- Knowledge (repo tcgreplay):
  - conventions: board-never-scrolls, fast-design-iteration, signed-off-design-wins, whats-new-entries, privacy-page-tracks-outside-services;
  - gotchas: board-card-size-follows-board-area, css-container-units-card-size, landscape-mat-fit-stall, board-mat-display-contents, playwright-touch-tests, shadcn-names-and-css-layers, shadcn-svelte-component-traps, board-browser-test-blind-spots, board-test-server-serves-built-board, svelte-css-sharp-edges, tucked-attachments, board-area-safe-center.
- Re-read `web/src/lib/store.svelte.js:101-111`, `web/src/App.svelte` (fitBoard, measureBoard, the `.app` card-size rules, phone rows), `Side.svelte`, `Strip.svelte`, `CounterBar.svelte`, `Hand.svelte`, `web/playwright.config.js` and `web/e2e/fixtures.js`.
