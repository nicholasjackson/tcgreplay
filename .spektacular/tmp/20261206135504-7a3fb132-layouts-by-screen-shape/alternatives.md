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
