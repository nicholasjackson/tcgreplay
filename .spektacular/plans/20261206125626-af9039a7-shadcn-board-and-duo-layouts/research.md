---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Research: 20261206125626-af9039a7-shadcn-board-and-duo-layouts

## Alternatives considered and rejected

- **Declare shadcn's theme variables under their stock names (`--background`, `--muted`, `--accent`, `--primary` …) in tokens.css.** Rejected: `internal/design/tokens.css:1-110` already defines `--muted` (text colour `#5B6370`), `--accent` (`#38BDF8`) and `--primary` on `:root`, used throughout `web/src` and `site/src`. shadcn's `--muted` is a background (design maps it to `panel-sunk`) and `--accent` is hover. Stock names would repaint the board and the website. See knowledge `gotchas/shadcn-names-and-css-layers.md`.
- **Hand-write the shadcn theme block in `web/src/app.css` (what `shadcn-svelte init` does, with oklch values).** Rejected: breaks the constraint that the tokens are the single source of colour, and the spec's Technical Approach ("generate shadcn's theme variables from the design tokens, in the step that already generates the board's token stylesheet").
- **Put the generated shadcn variables and the Tailwind `@theme inline` block into tokens.css itself.** Rejected: tokens.css is also imported by the website (`site/src/layouts/Base.astro`, checked by `internal/design/design_test.go:124`) and inlined into the server's pages (`internal/design/design.go` `TokensCSS`). `@theme`/`@custom-variant` are Tailwind-only at-rules the website does not process. The spec's non-goal keeps the website's look as it is.
- **Run `npx shadcn-svelte init`.** Rejected as the way in: init overwrites the global CSS file it is pointed at ("this file will be overwritten", https://shadcn-svelte.com/docs/installation/vite) and writes neutral oklch theme values. `web/src/app.css` holds the board's own globals. Write `components.json`, `jsconfig.json`, `src/lib/utils.js` by hand and use the CLI's `add` for components.
- **TypeScript components (the CLI default).** Rejected: `web/` is plain JS (`web/package.json`, no tsconfig). shadcn-svelte supports `"typescript": false` in components.json and emits JS from the CLI (https://shadcn-svelte.com/docs/javascript).
- **Skip Tailwind's preflight to protect the rest of the board.** Rejected: shadcn components assume preflight's `border: 0 solid` reset and the like. Kept preflight, moved the board's global element rules into `@layer base`, and added a below-the-header screenshot guard so any preflight side effect on the rest of the board shows up.
- **Use `mode-watcher` for dark mode (shadcn-svelte's documented way).** Rejected: the board already switches themes with `data-theme` on `<html>` (`web/index.html`, `lib/store.svelte.js`), and themes change token values only. A Tailwind `@custom-variant dark` on `[data-theme=dark]` (and the mat scope) is enough.

## Chosen approach — evidence

- Token pipeline: `internal/design/gen.go:5` (`//go:generate go run ./cmd/gen`), `internal/design/cmd/gen/main.go` writes `tokens.css` from `design.Generate()`, `internal/design/design.go:258-334` `Tokens.CSS()`. `TestGeneratedCurrent` (`design_test.go:13`) fails when a generated file is stale. The generator can write a second file the same way.
- Token values the design's mapping table needs all exist: `bg`, `panel`, `panel-raised`, `ink`, `muted`, `primary`, `on-primary`, `panel-sunk`, `hover`, `line`, `control-line`, `danger`, `brand-cyan`, `accent`, `on-accent`, `radius-s`, `mat-zone`, `mat-chip`, `mat-ink`, `mat-muted`, `mat-surface`, `mat-slot-line` (`tokens.css`). Mat aliases switch with `[data-mat]`, themes with `[data-theme]`.
- The board imports tokens first: `web/src/main.js:3` then `app.css`. Vite already allows `../internal/design` (`web/vite.config.js` `fs.allow`).
- The header today: `web/src/App.svelte:305-445` (markup), `:752-880` (styles), plus the phone header at `:681-727`. Controls: brand (`.brand img` mark), breadcrumb `nav.game[aria-label=Breadcrumb]`, branch native `<select aria-label="branch">`, Play/Review radiogroup "Mode", Reveal all checkbox (review mode only), `.conn` with `.dot.on` + "Live", tablet timeline button (`aria-pressed`, "Hide/Show timeline"), desktop theme button (≥1200px), warnings pill (`button.warn`, `aria-label="N warnings"`, opens `role=dialog` "Warnings" list), ☰ (`button.burger` "Menu", phone count badge).
- Header heights today: desktop `min-height: var(--header-height)` = 56px; touch non-phone `min-height: 60px`; phone `calc(var(--space-12) + var(--space-1))` = 52px; short phone (max-height 739px) absolute and transparent over the mat. Header text `--fs-grow-13` (13px up to 1920px), pinned by `web/e2e/desktop.spec.js:78`.
- Global element rules that would beat Tailwind utilities: `web/src/app.css` (`button`, `button:hover`, `button.primary`, `select`, coarse-pointer `min-height/min-width: 44px`).
- Stray-value scanner (`internal/design/scan.go`, `scan_test.go:14`) checks only CSS in `.css` files, `<style>` blocks and style attributes/directives in web/src and site/src, not `class=` attributes. So a Tailwind palette class such as `text-white` would slip through. Resetting Tailwind's colour namespace (`--color-*: initial`) makes palette classes produce nothing.
- `TestBoardVarsResolve` (`refs_test.go:51`) resolves `var(--x)` in `app.css`, `App.svelte` and `components/*.svelte` against tokens.css plus properties assigned in web/src. It must also learn the generated shadcn file if App.svelte references its variables.
- Test hooks other specs rely on: `header .dot.on` is the ready signal in `fixtures.js:39` and ~12 specs. `getByRole('combobox', { name: 'branch' })` with `selectOption` in `analytics.spec.js:101-118` (header on a mat) and `touch.spec.js:123` (phone ☰, unchanged). `getByLabel('Reveal all').setChecked` in `mat.spec.js:384`, `no-scroll.spec.js:42`. `header .warn` `title` in `drag.spec.js:291-305`. Phone warnings dialog in `phone.spec.js:168-186`. `header .turn-tag`/`.whose` in `mat.spec.js:95-104,221`.
- Warnings can be produced in a test by playing half of the pair Stadium Twin Peak alone (`act(page,'move',{iid:'p1-59',to:'hand'})`, `act(page,'play_trainer',{iid:'p1-59'})`, `phone.spec.js:171-173`).
- Screenshot baselines (`web/e2e/screenshots.spec.js`, `__screenshots__/{phone,tablet,desktop,wide}`) include the header, so they are re-recorded on purpose. A clipped below-the-header capture recorded before the change guards the rest of the board.
- shadcn-svelte facts (https://shadcn-svelte.com/docs/*): Vite install uses a `$lib` alias in vite.config and `paths` in jsconfig; `components.json` fields `tailwind.css`, `typescript`, `aliases.{lib,utils,components,ui,hooks}`, `registry`; components come from `npx shadcn-svelte@latest add <name>` into `$lib/components/ui/<name>/`; Select, Tabs, Switch, Tooltip, Popover are bits-ui based; `Tooltip.Provider` goes once at the root; Button sizes stop at `lg` h-10 / `icon-lg` size-10 (40px); icons come from `@lucide/svelte/icons/<name>`; Button variants are built with `tailwind-variants` `tv()` and the `cn` helper in `$lib/utils`. Since 2025-12 Tooltip content is `bg-foreground text-background`.

## Files examined

- tcgreplay:internal/design/design.go:1-334 — token model, Parse checks, `CSS()` generator, mat alias repointing, `Resolve`.
- tcgreplay:internal/design/gen.go:5 — the `go generate` hook.
- tcgreplay:internal/design/cmd/gen/main.go — writes tokens.css. It will also write the shadcn theme file.
- tcgreplay:internal/design/tokens.css — generated values, the names that collide (`--muted`, `--accent`, `--primary`, `--font-sans`, `--font-mono`, `--radius-xs`, `--radius-xl`), `--header-height: 56px`, `--touch-target: 44px`.
- tcgreplay:internal/design/design_test.go:13,50,124 — generated-current check, theme CSS check, both apps load tokens.
- tcgreplay:internal/design/scan.go, scan_test.go — the stray colour and size scanner over web/src and site/src.
- tcgreplay:internal/design/refs_test.go:51-110 — every board var() resolves.
- tcgreplay:internal/design/legacy_test.go:101-150 — no legacy token names in the apps.
- tcgreplay:web/package.json — Svelte 5.57, Vite 8.3, exact-pinned devDependencies, no Tailwind.
- tcgreplay:web/vite.config.js — build into `internal/webui/dist/app`, `fs.allow` for internal/design.
- tcgreplay:web/index.html — `data-theme`/`data-mat` on `<html>`, Google Fonts IBM Plex link, theme applied before first paint.
- tcgreplay:web/src/main.js — import order: tokens.css, app.css.
- tcgreplay:web/src/app.css — global element rules (unlayered), `--cw`/`--fs`, coarse-pointer 44px minimum.
- tcgreplay:web/src/App.svelte:1-30,190-450,540-1068 — header markup and styles, warnings snippet, ☰ dropdown (stays for spec 2), toasts.
- tcgreplay:web/src/components/Icon.svelte — hand-drawn menu icons (menus are spec 2's).
- tcgreplay:web/playwright.config.js — projects phone 390×844, tablet 1024×768, desktop 1440×900, wide 2560×1440; screenshot settings.
- tcgreplay:web/e2e/header.spec.js — current header tests (radiogroup Mode, `.brand img`, `.conn`).
- tcgreplay:web/e2e/themes.spec.js — theme/mat switching, colours-only box check, Plex loaded.
- tcgreplay:web/e2e/screenshots.spec.js — baselines.
- tcgreplay:web/e2e/fixtures.js — `serveFonts`, ready signal `header .dot.on`.
- tcgreplay:web/e2e/analytics.spec.js:95-125 — header branch picker with `selectOption`.
- tcgreplay:web/e2e/drag.spec.js:291-305 — `standingWarnings` reads `header .warn` title.
- tcgreplay:web/e2e/phone.spec.js:168-186 — phone warnings dialog.
- tcgreplay:web/e2e/mat.spec.js:95-104,200-300 — phone header turn tag, painted colours per theme and mat.
- tcgreplay:web/e2e/desktop.spec.js:70-86 — header font size 13px up to 1920px.
- tcgreplay:Makefile:24-57 — `make web` (npm ci + build), `make test`.
- tcgreplay:Dockerfile:31-40 — web build with `npm ci`.
- tcgreplay:site/src/data/whats-new.yaml — entry format.
- tcgreplay:.spektacular/work/shadcn-redesign/before-after.html:169-190 — the header mockup: Breadcrumb, Select with git-branch icon, Tabs, Switch + label, Separator, outline Live badge with dot, ghost panel and contrast icon buttons, outline ☰.

## External references

- https://shadcn-svelte.com/docs/installation/vite — Vite install steps, `$lib` alias, init overwrites the CSS file.
- https://shadcn-svelte.com/docs/javascript and /docs/components-json — `"typescript": false`, jsconfig paths, components.json fields.
- https://shadcn-svelte.com/docs/theming — the variable set (background … sidebar-ring, chart-1..5, radius).
- https://shadcn-svelte.com/docs/components/button — sizes default h-9 to icon-lg size-10, variants, `tv()`.
- https://shadcn-svelte.com/docs/components/tooltip — `Tooltip.Provider` once at the root.
- https://shadcn-svelte.com/docs/components/select, /tabs, /switch — bits-ui based. Roles are not stated in the docs (see Open assumptions).
- Tailwind CSS v4 docs (`@import "tailwindcss"`, `@theme inline`, `@custom-variant`, `@tailwindcss/vite`, `pointer-coarse` variant, cascade layers theme/base/components/utilities) — how the theme maps to utilities and why unlayered CSS wins.

## Prior plans / specs consulted

- Design `design:shadcn-duo/design.md` (binding) — the foundation, the mapping table, mat scope, touch sizes, header components.
- Design `design:studio/design.md` — fonts (Plex Mono for step numbers and branch names), the header's content.
- Specs `20261206135504-8c5d0aa4-interface-restyle` and `20261206135504-7a3fb132-layouts-by-screen-shape` — read only for scope edges: ☰ menu, toasts, mat controls and menus are spec 2's. Layouts, the tablet timeline sheet and Reveal all moving into ☰ are spec 3's. The final What's new for the full look is spec 3's.
- Knowledge read: conventions (board never scrolls, fast design iteration, privacy page, signed-off design wins, What's new entries), gotchas `site-dark-surfaces-and-font-routing`, `svelte-css-sharp-edges`, `board-test-server-serves-built-board`, `playwright-touch-tests`, `board-browser-test-blind-spots`, `board-mat-display-contents`.

## Open assumptions

- bits-ui's Select trigger renders `role="combobox"` and accepts `aria-label`, and its options are `role="option"` in a `role="listbox"`. If not, the header's accessible names and the analytics test's picker need adjusting. STOP if the trigger cannot carry the name "branch".
- bits-ui Switch renders `role="switch"` with `aria-checked`, so Playwright's `getByLabel('Reveal all').setChecked()` keeps working.
- bits-ui Tabs render `role="tablist"`/`role="tab"` with `aria-selected`, and work with no `Tabs.Content`.
- Tailwind v4 with `@tailwindcss/vite` processes an `@import` of a CSS file outside `web/` (`../../internal/design/shadcn.css`) and honours `@theme`/`@custom-variant` inside it. If not, the generator writes the file under `web/src/` instead, and TestGeneratedCurrent checks it there.
- `@theme inline` variables that reference `--ui-*` raw variables let a `[data-scope='mat']` block re-point colours, because utilities then read `var(--ui-…)`.
- Tailwind's default `--font-sans`/`--font-mono` (in `@layer theme`) lose to tokens.css's unlayered values, so `font-sans`/`font-mono` resolve to IBM Plex with no extra config.
- Preflight changes nothing visible outside the header once the board's globals sit in `@layer base`. The below-header screenshot guard proves or disproves this.
- No new outside resource: Tailwind, bits-ui and Lucide are bundled, so the privacy page needs no change.

## Drafting assumptions

### shadcn colour roles carried under Tailwind's --color-* names, raw variables prefixed --ui- (discovery)
- **Decision**: Keep the design's mapping table role for role (background ← bg, muted ← panel-sunk, accent ← hover, …), but generate the raw variables as `--ui-<name>` and map Tailwind's `--color-<name>` to them in a generated `@theme inline` block. Studio's own `--muted`, `--accent` and `--primary` are left untouched.
- **Rationale**: shadcn components read colours only through Tailwind's `--color-*` utilities. Stock raw names would overwrite Studio tokens with other meanings (`--muted` is a text colour, `--accent` is End turn's cyan) on the board and the website.
- **Rejected**: stock names (repaints everything); hand-written theme (breaks single source).

### The shadcn theme goes in a second generated file, internal/design/shadcn.css (discovery)
- **Decision**: `go generate ./internal/design` writes `tokens.css` as today, plus `shadcn.css` (the `--ui-*` variables, the mat scope, the `@theme inline` mapping and the `dark` custom variant), from a new `shadcn` section of tokens.json. Only the board imports it, from `web/src/app.css`.
- **Rationale**: the same step, the same source, the same stale-file test. tokens.css stays plain CSS for the website and the server pages.
- **Rejected**: appending to tokens.css (Tailwind-only at-rules would reach the website).

### JS components, no shadcn-svelte init (discovery)
- **Decision**: `components.json` with `"typescript": false`, `jsconfig.json` paths and `src/lib/utils.js` are written by hand. Dependencies are installed with npm, exact-pinned like the existing ones. Components are added with `npx shadcn-svelte@latest add`.
- **Rationale**: web/ is JS. init overwrites the global CSS file.
- **Rejected**: TypeScript components; running init.

### Preflight kept, board globals moved to @layer base, guarded by a below-header screenshot (discovery)
- **Decision**: Import all of Tailwind, move app.css's element rules into `@layer base`, and record clipped below-the-header baselines before any change. Those baselines must still match afterwards.
- **Rationale**: shadcn needs preflight. Unlayered globals would override every utility. The screenshot guard turns any preflight side effect into a failing test.
- **Rejected**: no preflight plus a hand-made partial reset (fragile, and spec 2 would need preflight anyway).

### Tailwind's default colour palette reset (discovery)
- **Decision**: The generated theme resets `--color-*` before defining the shadcn roles, so palette classes (`text-white`, `bg-black/50`, `bg-red-500`) generate nothing. Any such class in a CLI-added component is replaced with a role class.
- **Rationale**: enforces "nothing copies a colour by hand" in `class=` attributes, which the Go stray-value scanner doesn't read.
- **Rejected**: a new Go scanner for Tailwind classes (more code for the same guarantee).

### Chosen direction: generated shadcn.css + Tailwind v4 + owned JS components + header rebuilt in App.svelte (architecture)
- **Decision**: Three layers. (1) A `shadcn` mapping section in tokens.json, generated into `internal/design/shadcn.css` (`--ui-*` raw variables, the `[data-scope='mat']` block, `@theme inline` with the palette reset, the `dark` variant). (2) Tailwind v4 via `@tailwindcss/vite`, shadcn-svelte JS components added by the CLI into `web/src/lib/components/ui/`, and the board's globals moved into `@layer base`. (3) The header rebuilt in place in App.svelte from Breadcrumb, Select, Tabs, Switch, Badge, Button, Tooltip, Popover and Separator.
- **Rationale**: Follows the design's foundation exactly, keeps the tokens the single source, leaves the website untouched, and keeps the board on JS.
- **Rejected**: a separate Header.svelte component extraction (useful, but it moves the phone/tablet branching and the ☰ dropdown spec 2 will rewrite; kept in App.svelte to keep the diff reviewable). Options in research.md.

### Header stays in App.svelte (architecture)
- **Decision**: Rebuild the header markup in place in `web/src/App.svelte`, not in a new component file.
- **Rationale**: the ☰ dropdown, the phone/tablet branches and the timeline state live there, and spec 2 rewrites the dropdown and spec 3 the layouts. Moving it now would grow both later diffs.
- **Rejected**: extracting `Header.svelte` now.

### Mat scope selector and its unspecified roles (architecture)
- **Decision**: The mat scope is the attribute `data-scope="mat"`. Roles the design leaves out on the mat: background ← mat-surface, popover ← mat-zone, accent ← mat-chip, border and input ← mat-slot-line, ring ← brand-cyan, card-foreground and popover-foreground ← mat-ink, secondary-foreground ← mat-ink, primary-foreground ← on-accent, destructive ← damage-ink.
- **Rationale**: the design fixes card, secondary, foreground, muted-foreground and primary. The rest follow the mat's own colour set so nothing light shows on the dark mat.
- **Rejected**: a class name (attributes match the existing `data-theme`/`data-mat` pattern).

### Header text size and exact heights (architecture)
- **Decision**: Header controls take the header's own font size (`--fs-grow-13`) instead of shadcn's `text-sm`, and the header keeps today's heights exactly (56px desktop, 60px touch, 52px phone), not merely within the spec's 4px.
- **Rationale**: desktop.spec pins 13px up to 1920px. Exact heights keep the board's card sizes identical, which lets the below-header screenshot guard prove nothing else changed.
- **Rejected**: shadcn's 14px text-sm.

### Test hooks kept (architecture)
- **Decision**: The Live badge keeps the `conn` class and the inner `.dot.on`. The branch Select trigger keeps the accessible name "branch", ☰ keeps "Menu", warnings keep "N warning(s)" and their list the dialog name "Warnings". The phone's `.turn-tag`/`.whose` are unchanged.
- **Rationale**: `header .dot.on` is the suite-wide ready signal (fixtures.js:39 and ~12 specs). Renaming it would touch every spec for no player benefit.
- **Rejected**: a full move to new hooks in this spec.

### Roles on the mat for muted (data_structures)
- **Decision**: muted ← mat-chip in the mat scope (the design names only card, secondary, foreground, muted-foreground and primary there).
- **Rationale**: a sunk background on the mat should be the mat's chip, matching secondary.
- **Rejected**: mat-track (darker than the surface, reads as a hole).

### Tabs named "Play"/"Review" instead of "Play mode"/"Review mode" (data_structures)
- **Decision**: The tab triggers' accessible names are their visible words "Play" and "Review", inside a tablist named "Mode".
- **Rationale**: tabs take their name from their text. The tablist's name supplies "Mode". The phone's ☰ keeps its "Review mode" checkbox unchanged.
- **Rejected**: aria-labels "Play mode"/"Review mode" (extra hidden names that differ from the visible text).

## Rehydration cues

- `spektacular spec file read 20261206125626-af9039a7-shadcn-board-and-duo-layouts`
- `spektacular design read --data '{"source":"design","path":"shadcn-duo/design.md"}'`
- `spektacular knowledge read --data '{"tier":"repo","name":"tcgreplay","path":"gotchas/shadcn-names-and-css-layers.md"}'`
- Re-read `web/src/App.svelte` lines 300-450 (header markup) and 750-880 (header styles), `web/src/app.css`, `internal/design/design.go` `CSS()`.
- Re-read `web/e2e/header.spec.js`, `themes.spec.js`, `screenshots.spec.js`, `fixtures.js`.
- `.spektacular/work/shadcn-redesign/before-after.html` section 1 (header mockup).
