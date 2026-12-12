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
