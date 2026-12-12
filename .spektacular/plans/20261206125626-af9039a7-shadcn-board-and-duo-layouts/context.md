---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Context: 20261206125626-af9039a7-shadcn-board-and-duo-layouts

## Current State Analysis

The board (`web/`, Svelte 5.57 on Vite 8, plain JavaScript) has no CSS framework. Its styles are an unlayered global stylesheet (`web/src/app.css`) plus scoped `<style>` blocks per component, all colours and sizes from `internal/design/tokens.css` (generated from `internal/design/tokens.json` by `go generate ./internal/design`, `internal/design/design.go:258-334`), imported first by `web/src/main.js:3`. Themes switch with `data-theme` and mats with `data-mat` on `<html>` (`web/index.html`), applied before first paint. IBM Plex Sans and Mono load from Google Fonts (`web/index.html`), served locally in tests (`web/e2e/fixtures.js` `serveFonts`).

The header lives in `web/src/App.svelte` (markup `:305-445`, styles `:679-727` phone, `:752-880` header, `:1056-1067` coarse pointer). It holds the mark, a hand-built breadcrumb, a native branch `<select aria-label="branch">`, a Play/Review radiogroup "Mode", a Reveal all checkbox (review mode only), the `.conn` "Live" label with `.dot.on`, a tablet timeline toggle, a desktop theme button (≥1200px), a warnings pill opening a hand-built "Warnings" dialog, and ☰ opening the menu dropdown. Heights: 56px desktop (`--header-height`), 60px touch tablet, 52px phone, and absolute and transparent over the mat on phones under 740px tall. Header text is `--fs-grow-13` (13px up to 1920px, pinned by `web/e2e/desktop.spec.js:78`).

Guards already in place: `internal/design` tests check the generated stylesheet is current (`design_test.go:13`), that no stray colour or px font size sits in web/src or site/src CSS (`scan.go`, `scan_test.go:14`), that every board `var()` resolves (`refs_test.go:51`) and that no legacy token names are used (`legacy_test.go:123`). The Playwright suite (`web/e2e`, four profiles, touch in Chromium emulation) runs against the built board. Its screenshot baselines (`web/e2e/__screenshots__`) include the header.

Name collisions to respect: Studio's `--muted`, `--accent`, `--primary`, `--font-sans`, `--font-mono`, `--radius-xs` and `--radius-xl` share names with shadcn's or Tailwind's theme variables (knowledge gotcha `shadcn-names-and-css-layers`).

## Per-Task Technical Notes

### Task: Guard the board below the header and pin the header heights

**File changes:**
- `web/e2e/below-header.spec.js` (new) — for each profile (phone, tablet, desktop, wide): wait for `header .dot.on`, run the same `settle()` as `screenshots.spec.js:16-46` (move it to `fixtures.js` and import it in both), measure `header.getBoundingClientRect().bottom`, then `expect(page).toHaveScreenshot('below-header.png', { clip: { x: 0, y: bottom, width: viewport.width, height: viewport.height - bottom } })`. On the short phone (max-height 739px) the header is absolutely positioned over the mat (`App.svelte:707-712`), so the phone capture uses the 390×844 profile, where the header takes its own 52px row. Record with `--update-snapshots` on the unchanged board, then run twice without it.
- `web/e2e/screenshots.spec.js:16-46` — import `settle` from fixtures instead of defining it. No behaviour change.
- `web/e2e/fixtures.js` — export `settle(page)` (moved verbatim).
- `web/e2e/header-height.spec.js` (new) — a table of today's heights: desktop 56 (`--header-height`, `tokens.css`), wide 56, tablet 60 (`App.svelte:1058` coarse `min-height: 60px`), phone 52 (`App.svelte:683` `calc(var(--space-12) + var(--space-1))`). Plus a narrow desktop window (e.g. 1000×800 in the desktop project, where `@media (max-width: 1199px)` hides the crumb, `App.svelte:864`) and a tablet-portrait-like size in the tablet project, recording whatever today's board measures. Measure the values on the unchanged board first and write them in as constants with a comment that they are the pre-shadcn heights. Assert `Math.abs(actual - want) <= 4`.
- `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/below-header.png` (new baselines).

**Complexity:** Low
**Token estimate:** ~15k tokens
**Agent strategy:** Single agent, sequential execution. Build first (`cd web && npm run build`), because the suite serves the last built board (gotcha `board-test-server-serves-built-board`).

### Task: Generate the shadcn theme from the design tokens

**File changes:**
- `internal/design/tokens.json:1044` — add a top-level `"shadcn"` object before `"pairs"`: `{"scope": "mat", "roles": [...]}`. Each role is `{"name", "value", "mat"?}`. Interface values follow the design's table:
  - `background` = `{bg}`
  - `foreground`, `card-foreground`, `popover-foreground`, `secondary-foreground`, `accent-foreground` = `{ink}`
  - `card` = `{panel}`, `popover` = `{panel-raised}`
  - `primary` = `{primary}`, `primary-foreground` = `{on-primary}`
  - `secondary` and `muted` = `{panel-sunk}`
  - `muted-foreground` = `{muted}`
  - `accent` = `{hover}`
  - `destructive` = `{danger}`
  - `border` = `{line}`, `input` = `{control-line}`
  - `ring` = `{brand-cyan}`
  - `radius` = `calc(var(--radius-s) + 2px)`

  Mat values:
  - `background` = `{mat-surface}`
  - `card` and `popover` = `{mat-zone}`
  - `secondary`, `muted` and `accent` = `{mat-chip}`
  - every `-foreground` text role = `{mat-ink}`, except `muted-foreground` = `{mat-muted}` and `primary-foreground` = `{on-accent}`
  - `primary` = `{accent}`
  - `border` and `input` = `{mat-slot-line}`
  - `destructive` = `{damage-ink}`
  - `ring` = `{brand-cyan}`
- `internal/design/design.go:48-57` — add `Shadcn Shadcn \`json:"shadcn"\`` to `Tokens`. Add types `Shadcn{Scope string; Roles []Role}` and `Role{Name, Value, Mat string}`.
- `internal/design/design.go:117-169` (`Parse`) — validate roles: non-empty, unique names; each `{ref}` value or mat names a known token (reuse `names`); a non-ref value (only `radius`) may contain only `var(--<known token>)` references, no hex or colour function (reuse `hexColour`/`colourFn` from `scan.go`).
- `internal/design/design.go:258-334` — add `func GenerateShadcn() ([]byte, error)` and `func (t Tokens) ShadcnCSS() []byte`. They write:
  - a header comment (generated, do not edit);
  - `:root, [data-theme], [data-mat] { --ui-<name>: <css(value)>; … }`;
  - `[data-scope='<scope>'] { --ui-<name>: <css(mat)>; … }` for roles with a mat value;
  - `@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *, [data-scope=<scope>], [data-scope=<scope>] *));`;
  - `@theme inline { --color-*: initial; --color-<name>: var(--ui-<name>); … (every role except radius); --radius-sm: calc(var(--ui-radius) - 4px); --radius-md: calc(var(--ui-radius) - 2px); --radius-lg: var(--ui-radius); --radius-xl: calc(var(--ui-radius) + 4px); }`.

  Reuse `css()` (`design.go:236-242`) for the `{ref}` → `var(--ref)` conversion.
- `internal/design/cmd/gen/main.go:12-20` — also write `shadcn.css` from `design.GenerateShadcn()`.
- `internal/design/gen.go` — update the comment: both files are generated and committed.
- `internal/design/shadcn.css` (new, generated, committed).
- `internal/design/design_test.go:13-48` — add `TestShadcnGeneratedCurrent` (mirrors `TestGeneratedCurrent`) and `TestShadcnCatchesEdits`.
- `internal/design/shadcn_test.go` (new):
  - `TestShadcnMatchesDesign`: a table of the design's roles to tokens, interface and mat.
  - `TestShadcnReferencesOnly`: no hex, colour function or named colour in the generated file, using `strayInStyle`-style regexes over the whole file, and every `--ui-*` declaration is a `var(--…)` or a calc over one.
  - `TestShadcnFollowsTokens`: Parse a copy of the source with `--panel` changed and check `Resolve`-style lookup of the `card` role gives the new value, by following the ref through `Tokens.Resolve` (`design.go:226-256`).
  - `TestParseRejectsRoles`: repeated, unnamed, unknown-token.
- `internal/design/refs_test.go:51-110` — also read `shadcn.css` into `defined`, in case board CSS references `--ui-*`/`--color-*`.

**Complexity:** Medium
**Token estimate:** ~35k tokens
**Agent strategy:** Single agent, sequential execution (Go only, one package). Run `go generate ./internal/design && go test ./internal/design/...`.

### Task: Add Tailwind CSS v4 and shadcn-svelte to the board

**File changes:**
- `web/package.json` — add exact-pinned devDependencies: `tailwindcss`, `@tailwindcss/vite` (4.3.x; peer range includes Vite 8), `tw-animate-css`, `clsx`, `tailwind-merge`, `tailwind-variants`, `bits-ui` (2.x), `@internationalized/date` (bits-ui peer), `@lucide/svelte`. Install with `npm install -E -D …` so `web/package-lock.json` updates. The Dockerfile's `npm ci` (`Dockerfile:35-36`) and `make web` (`Makefile:24-29`) pick them up unchanged.
- `web/vite.config.js:14-15` — `import tailwindcss from '@tailwindcss/vite'` and `import path from 'node:path'`; `plugins: [tailwindcss(), svelte()]`; `resolve: { alias: { $lib: path.resolve('./src/lib') } }`. `fs.allow` already includes `../internal/design`.
- `web/jsconfig.json` (new) — `{ "compilerOptions": { "baseUrl": ".", "paths": { "$lib": ["./src/lib"], "$lib/*": ["./src/lib/*"] } } }`.
- `web/components.json` (new) — `{ "$schema": "https://shadcn-svelte.com/schema.json", "tailwind": { "css": "src/app.css", "baseColor": "slate" }, "typescript": false, "aliases": { "lib": "$lib", "utils": "$lib/utils", "components": "$lib/components", "ui": "$lib/components/ui", "hooks": "$lib/hooks" }, "registry": "https://shadcn-svelte.com/registry" }`. baseColor is required by the schema, but its values are never used because init is not run.
- `web/src/lib/utils.js` (new) — `export function cn(...inputs) { return twMerge(clsx(inputs)); }`, plus any helper exports the CLI-added components import from `$lib/utils` (check after the first `add` in the next task, e.g. `WithElementRef`-style types are TS-only and vanish in JS).
- `web/src/app.css:1-82`:
  - At the top: `@import 'tailwindcss';`, `@import 'tw-animate-css';`, `@import '../../internal/design/shadcn.css';`, with a comment explaining the layer order (unlayered beats every Tailwind layer, see gotcha `shadcn-names-and-css-layers`).
  - Keep the `:root` block (`--cw`, `--fs`, `--fs-grow-*`, lines 1-17) unlayered: custom properties only.
  - Wrap the element and global rules (lines 21-82: `main`, `*`, `html, body`, `body`, `button`, `button:hover`, `button:disabled`, `button.primary`, `select`, `code`, the hover-lift, drag, targeting rules and the coarse-pointer minimum) in `@layer base { … }`. Rules on board classes (`.card`, `.dragging`, `.targeting`, `.drag-ghost`) can stay unlayered. Only element-type selectors must move, but keeping the block together is simpler; verify with the guard.
  - Add the Tailwind v4 cursor fix from the shadcn docs (`button:not(:disabled), [role=button]:not(:disabled) { cursor: pointer; }`) inside `@layer base`, matching today's pointer cursor.
  - If the guard shows preflight side effects (e.g. `img, svg { display: block }`, `h1-h6` sizes, list padding), restore today's values with rules in `@layer base` until the guard matches.
- `web/src/main.js:3-4` — unchanged order (tokens.css, then app.css). tokens.css stays unlayered, so Studio's `--font-sans`/`--font-mono` beat Tailwind's default theme copies.
- `internal/design/scan.go` / `scan_test.go:14` — no change expected. Confirm `web/src/app.css`'s new at-rules raise no stray values. If `@theme`/`@import` lines trip the scanner, the theme lives in `internal/design/shadcn.css`, outside the scan, by design.
- `internal/design/design_test.go:124` — unchanged (`main.js` still imports tokens.css).

**Complexity:** Medium
**Token estimate:** ~40k tokens
**Agent strategy:** Single agent, sequential execution, iterating build → `npx playwright test e2e/below-header.spec.js e2e/header-height.spec.js e2e/themes.spec.js` until green, then the full board suite once.

### Task: Add the header shadcn components with touch sizes

**File changes:**
- `web/src/lib/components/ui/{breadcrumb,select,tabs,switch,badge,button,tooltip,popover,separator,label}/` (new) — `cd web && npx shadcn-svelte@latest add breadcrumb select tabs switch badge button tooltip popover separator label`. With `"typescript": false` the CLI writes `.svelte` (JS) and `index.js` barrels.
- `web/src/lib/components/ui/button/button.svelte` — in `buttonVariants`: add `pointer-coarse:min-h-(--touch-target)` to `base`, and `pointer-coarse:min-w-(--touch-target)` to the `icon*` sizes. Replace `text-white` in `destructive` with `text-primary-foreground` (palette colours are cleared by the generated theme and would render nothing).
- `web/src/lib/components/ui/tabs/tabs-trigger.svelte`, `tabs-list.svelte` — `pointer-coarse:min-h-(--touch-target)` on the trigger, and `pointer-coarse:h-auto` on the list so it grows.
- `web/src/lib/components/ui/select/select-trigger.svelte` — `pointer-coarse:min-h-(--touch-target)`. `select-item.svelte` gets the same for its rows.
- `web/src/lib/components/ui/badge/badge.svelte` — replace `text-white` in `destructive` with a role class.
- `web/src/lib/components/ui/**` — grep every component for palette utilities (`white`, `black`, `gray-`, `slate-`, `red-`, `zinc-`, `neutral-`…) and replace each with the matching role (`bg-black/50` → `bg-foreground/50` or `bg-background/80`).
- `web/src/App.svelte:1-16` — `import * as Tooltip from '$lib/components/ui/tooltip/index.js'` and wrap the app's root `<div class="app">` (`App.svelte:306`) content in `<Tooltip.Provider>`.
- `internal/design/shadcn_test.go` or a new `internal/design/ui_test.go` — optional guard: walk `web/src/lib/components/ui` and fail on any Tailwind palette colour utility (regex `\b(?:bg|text|border|ring|fill|stroke|outline|shadow)-(?:white|black|(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-\d+)\b`). Include it: it keeps "nothing copies a colour by hand" true in `class=` attributes, which `scan.go` does not read.

**Complexity:** Medium
**Token estimate:** ~30k tokens
**Agent strategy:** Single agent, sequential execution (the CLI run, then edits). Verify that bits-ui's Select trigger renders `role="combobox"`, Switch `role="switch"` and Tabs `role="tablist"`/`tab`. If any differs, STOP and report: the header's accessible-name contract depends on them.

### Task: Rebuild the header from the shadcn components

**File changes:**
- `web/src/App.svelte:1-16` — imports: Breadcrumb, Select, Tabs, Switch, Label, Badge, Button, Tooltip, Popover, Separator from `$lib/components/ui/*/index.js`. Lucide icons from `@lucide/svelte/icons/<name>`: `git-branch`, `menu`, `triangle-alert`, `contrast`, `panel-right`, `panel-bottom`, `chevron-right` (if the breadcrumb separator doesn't bring its own).
- `web/src/App.svelte:197-217` — `checkout(ev)` becomes `checkout(name)` (the Select's `onValueChange`), and `pickMode(mode)` is reused by Tabs `onValueChange`. `setReveal(ev)` becomes `setReveal(checked)` for the Switch's `onCheckedChange`. The phone ☰ menu's native controls keep calling the event-based versions: keep both signatures or adapt the menu's call sites (`App.svelte:389, 395, 397`). `warnOpen` stays and is bound to the Popover's `open`.
- `web/src/App.svelte:283-302` (`{#snippet warnings()}`) — replace with a `Popover.Root bind:open={warnOpen}`. The `Popover.Trigger` renders a warn-coloured badge button: Badge styling via `badgeVariants` with an outline variant, its colours from Studio's `--warn-bg`/`--warn-line`/`--warn-ink` through scoped CSS. Warn colours have no shadcn role; they stay Studio tokens. It shows the Lucide `triangle-alert`, the count and `.warn-word`, keeps `aria-label="{n} warning(s)"` and keeps the `warn` class. `Popover.Content` gets `role="dialog"` and `aria-label="Warnings"` and holds today's `.warning` rows. Remove the hand-built `.backdrop`/`.dropdown.warn-list` for warnings.
- `web/src/App.svelte:304` — the Escape handler keeps closing `menuOpen`. The Popover handles its own Escape.
- `web/src/App.svelte:307-375` (non-phone header):
  - `.brand` with the mark `<img>`, unchanged, then a `Separator orientation="vertical"` as in the mockup.
  - `nav.game` → `Breadcrumb.Root` (keeps `aria-label="Breadcrumb"`) with `Breadcrumb.Item` "Games" (plain text, `.crumb`), `Breadcrumb.Separator` (`.crumb`) and `Breadcrumb.Page` holding `snap.game`.
  - The branch `<label><select>` → `Select.Root type="single" value={snap.branch} onValueChange={checkout} items={…}` with `Select.Trigger aria-label="branch" class="font-mono"` showing `git-branch` and `{branch} · #{head}`, and `Select.Content` with one `Select.Item` per branch (`font-mono`). Keep the `.branch-label` "Branch" text hidden below 1200px as today.
  - The `.mode` radiogroup → `Tabs.Root value={review ? 'review' : 'play'} onValueChange={pickMode}` with `Tabs.List aria-label="Mode"` and triggers "Play"/"Review". No `Tabs.Content`.
  - The Reveal all checkbox → `{#if review}` `Switch id="reveal-all" checked={app.reveal} onCheckedChange={setReveal}` plus `<Label for="reveal-all">Reveal all</Label>`.
- `web/src/App.svelte:350-352` (`conn` snippet) — `Badge variant="outline" class="conn"` containing `<span class="dot" class:on={app.connected}>` and the text "Live" or "Reconnecting…". Keep the `conn`, `dot` and `on` classes: `header .dot.on` is the suite's ready signal (`web/e2e/fixtures.js:39` and about 12 specs).
- `web/src/App.svelte:354-372`:
  - The tablet timeline toggle → `Button variant="ghost" size="icon"` with `aria-label`/`aria-pressed` unchanged and Lucide `panel-right`/`panel-bottom` by `app.panelAt`, wrapped in a Tooltip.
  - The theme button → `Button variant="ghost" size="icon" class="theme"` with Lucide `contrast`, the same aria-label and a Tooltip "Light or dark interface".
- `web/src/App.svelte:374-377` — ☰ → `Button variant="outline" size="icon" class="burger"` with `aria-label="Menu"`, `aria-haspopup="menu"`, `aria-expanded={menuOpen}`, the Lucide `menu` icon and the phone `.badge` count. The dropdown below it (`App.svelte:378-443`) is unchanged (spec 2).
- `web/src/App.svelte:308-321` (phone header) — the dot, `.turn-tag` and `.whose` unchanged (mat.spec reads them); warnings via the new snippet; ☰ as above. In the short-phone layout (`App.svelte:707-712`, max-height 739px), where the header lies transparent over the mat, set `data-scope={phone && screenH < 740 ? 'mat' : undefined}` on `<header>` (`screenH` is already bound at `App.svelte:304`), so its ☰ and warnings take the mat's dark scope only while they sit on the mat.
- `web/src/App.svelte:679-727, 752-867, 1056-1067` (styles):
  - Delete the rules for controls the components now draw (`.branch select`, `.mode*`, `.toggle*`, `header button*`, `header .warn*`, `header svg*`, the warn-list dropdown).
  - Keep layout: header flex, gaps, padding, `min-height: var(--header-height)`, `font-size: var(--fs-grow-13)`, the 1199px breakpoint hiding `.crumb`/`.branch-label`/`.warn-word`/`.theme`, the tablet rule, `.dot`/`.dot.on`, `.turn-tag`, `.whose`, the phone header sizes and the short-phone absolute header.
  - Header controls take the header's text size: pass `class="text-[length:inherit]"` (or set it once with `header :global([data-slot]) { font-size: inherit }`). Use `:global` with care: it must not reach the ☰ dropdown, which isn't `[data-slot]`.
  - Keep the coarse-pointer header `min-height: 60px` (`App.svelte:1058`) and phone 52px so heights are exact.
  - `.warn` keeps the warn token colours (scoped `:global(.warn)` on the trigger, or a class on the Badge).
- `web/src/App.svelte` overall — no `#hex` and no px font sizes in `<style>` (`scan.go`). Every `var()` resolves (`refs_test.go`).

**Complexity:** High
**Token estimate:** ~60k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent drafts the desktop/tablet header and one the phone header plus the warnings Popover, from the same design notes. A single integrating agent merges them into `App.svelte` (one file, so edits must be sequential) and iterates build → `npx playwright test e2e/below-header.spec.js e2e/header-height.spec.js e2e/header.spec.js` (header.spec failures from the old markup are expected until the next task) → screenshots in the light and dark interfaces for a visual check against `.spektacular/work/shadcn-redesign/before-after.html` §1.

### Task: Test the new header and move the specs that drove the old one

**File changes:**
- `web/e2e/header.spec.js:1-86` — rewrite:
  - The mark test stays (`.brand img`).
  - Live: `header .conn` has text "Live" and contains `.dot.on`.
  - Breadcrumb: `getByRole('navigation', { name: 'Breadcrumb' })` contains `snap.game`'s text (the test game's name).
  - Branch: `getByRole('combobox', { name: 'branch' })` — create a second branch with `act(page,'rewind',{event, name:'other-line'})` (as `analytics.spec.js:112-113`), open the combobox, expect two `option`s, choose `main`, and expect the trigger text to start with `main · #`.
  - Mode: `getByRole('tablist', { name: 'Mode' })` with tabs Play/Review and `aria-selected`; choosing Play hides the switch and choosing Review shows it.
  - Reveal: `getByRole('switch', { name: 'Reveal all' })` toggles `.app.reveal` and the reveal banner.
  - Warnings: `act(page,'move',{iid:'p1-59',to:'hand'})`, `act(page,'play_trainer',{iid:'p1-59'})`, then the button `/^\d+ warnings?$/` opens `getByRole('dialog',{name:'Warnings'})` with "is played as a pair", and Escape closes it.
  - The tablet timeline button tests (keep, lines 19-41), the theme button on desktop (switches `data-theme`) and ☰ opening `.dropdown`.
  - Touch: every header button, the combobox, tabs and switch row ≥44×44 (`isTouch`).
  - Accessible names: each control has a non-empty name.
- `web/e2e/header.spec.js` (colours, new tests):
  - For each theme × mat (set via localStorage then reload, as `mat.spec.js:282-296`), read computed colours: header background = `--panel`; the selected tab's background = `--primary` and colour = `--on-primary`; the Select trigger border = `--control-line` and text = `--ink`; muted breadcrumb text = `--muted`; the warnings badge = `--warn-bg`/`--warn-ink`. Expected values come from `getComputedStyle(documentElement).getPropertyValue('--token')` normalised to hex, as `themes.spec.js:12-27`, so the test reads the generated chain rather than copying hex.
  - Token-change test: `page.addStyleTag({ content: ':root, [data-theme] { --primary: #123456 !important; --panel: #654321 !important }' })` and expect the selected tab and the header background to repaint, with no other edit.
  - Mat scope: `page.evaluate` appends `<div data-scope="mat">` inside `main` and reads `getPropertyValue('--ui-card')`, `--ui-secondary`, `--ui-foreground` and `--ui-primary`, which must equal `--mat-zone`, `--mat-chip`, `--mat-ink` and `--accent` under each mat.
- `web/e2e/header.spec.js` (fonts) — `getComputedStyle(header).fontFamily` matches `/^"IBM Plex Sans"/`; the combobox's value span matches `/^"IBM Plex Mono"/` (the `MONO` pattern used in `menus.spec.js:153`).
- `web/e2e/analytics.spec.js:101-118` — `branchPicker`: on the mat, click the combobox and pick `getByRole('option', { name: /^main/ })`; assert the trigger text instead of `toHaveValue`; `locator('option')` → `getByRole('option')` once open. The phone path (native select in ☰) keeps `selectOption`.
- `web/e2e/drag.spec.js:291-305` — `standingWarnings` on a mat: if the warnings button exists, open it, read `getByRole('dialog',{name:'Warnings'}).locator('.warning')` texts (strip the leading ⚠), and close with Escape. It no longer reads the `title` attribute (the Tooltip replaces it).
- `web/e2e/phone.spec.js:168-186` — keep. Check that the `.warn` class and the dialog name still hold, and adjust only the locators that break.
- `web/e2e/mat.spec.js:384`, `web/e2e/no-scroll.spec.js:38-45` — `getByLabel('Reveal all').setChecked()` works on `role=switch`. Adjust if Playwright refuses.
- `web/e2e/desktop.spec.js:70-86` — keep. The header still computes 13px up to 1920px.
- `web/e2e/touch.spec.js:93-123` — phone ☰ native branch select, unchanged.

**Complexity:** Medium
**Token estimate:** ~45k tokens
**Agent strategy:** 2-3 parallel agents for independent changes: one rewrites `header.spec.js` (behaviour, colours, fonts, mat scope), one moves `analytics.spec.js` and `drag.spec.js`, and one runs the specs that use the header for breakage (`phone`, `mat`, `no-scroll`, `themes`, `desktop`, `touch`) and fixes locators. Then one sequential full run of the board suite.

### Task: Announce the new header to players

**File changes:**
- `site/src/data/whats-new.yaml:18` — insert a new first entry: `date:` the ship day (`YYYY-MM-DD`), `title: A new look for the board's header`, `refresh: false`. `changes:` are plain player lines, for example:
  - the branch picker, Play and Review tabs, the Reveal all switch, the Live badge and the warnings badge, in the Studio colours, in both interfaces and on every mat;
  - the header's buttons have icons and tooltips;
  - the header takes no more room than before.

  Quote any line containing `: ` (convention `whats-new-entries`). Don't name old addresses or the ChatGPT directory.

**Complexity:** Low
**Token estimate:** ~5k tokens
**Agent strategy:** Single agent, sequential execution. Build the site (`make site`) or run `site/e2e/whats-new.spec.js`.

### Task: Re-record the board baselines and run every suite

**File changes:**
- `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/board.png`, `web/e2e/__screenshots__/desktop/board-docked.png`, `web/e2e/__screenshots__/{phone,tablet,desktop}/menu.png` — re-record with `cd web && npm run build && npx playwright test e2e/screenshots.spec.js --update-snapshots`, then run twice without the flag. Compare each against the old baseline (`git diff` image or a pixel diff below `header.bottom`) to confirm the changes are confined to the header. The `below-header.png` baselines must not be re-recorded.
- No source changes expected. If a suite fails, fix the cause in the task that owns it (header markup → the rebuild task, tests → the test task) instead of loosening a test.
- Run once, at the end (convention `fast-design-iteration`): `go generate ./internal/design` (no diff), `go test ./...`, `make test` (board suite in all profiles plus the site suite).

**Complexity:** Low
**Token estimate:** ~15k tokens
**Agent strategy:** Single agent, sequential execution.

## Testing Strategy

- **Guard and heights (task "Guard the board below the header and pin the header heights"):** `web/e2e/below-header.spec.js` (clipped screenshots below the header, all four profiles, recorded before any change) and `web/e2e/header-height.spec.js` (today's heights ±4px). These are the regression net for every later task.
- **Generator (task "Generate the shadcn theme from the design tokens"):** Go tests in `internal/design`: `TestShadcnGeneratedCurrent`, `TestShadcnCatchesEdits`, `TestShadcnMatchesDesign`, `TestShadcnReferencesOnly`, `TestShadcnFollowsTokens`, `TestParseRejectsRoles`. Existing scan, refs and legacy tests keep running.
- **Tailwind arrival (task "Add Tailwind CSS v4 and shadcn-svelte to the board"):** no new tests. Pass the guard, the heights, `themes.spec.js` and then the full board suite unchanged.
- **Components (task "Add the header shadcn components with touch sizes"):** a Go guard against Tailwind palette classes in `web/src/lib/components/ui`, and the guard again.
- **Header (tasks "Rebuild the header from the shadcn components" and "Test the new header and move the specs that drove the old one"):** `web/e2e/header.spec.js` rewritten around roles. It covers behaviour per control, colours in six theme × mat pairs read from the resolved tokens, a token override repainting the header, the mat scope resolving to mat colours, Plex Sans/Mono, 44px touch sizes and heights. `analytics.spec.js` and `drag.spec.js` move to the new controls.
- **Release (task "Re-record the board baselines and run every suite"):** re-record `screenshots.spec.js` baselines (header changes only), then `go test ./...` and `make test` once.
- **Success metric, header height within 4px:** behavioural (`header-height.spec.js`).
- **Manual — captured in the implementation test plan:**
  - the design review of the header against the design and mockup in both interfaces at desktop, tablet and phone sizes;
  - the header in Safari on an iPhone and an iPad;
  - a review that the re-recorded baselines differ only in the header.
- Iterate with targeted specs per round (convention `fast-design-iteration`). Build first every time (`cd web && npm run build`).

## Project References

- Spec: `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (`spektacular spec file read …`).
- Designs (design source `design`): `shadcn-duo/design.md` (binding), `studio/design.md`, `mobile-board/design.md`, `wide-board/design.md`.
- Mockup: `.spektacular/work/shadcn-redesign/before-after.html` §1 (header).
- Sibling specs in the epic: `20261206135504-8c5d0aa4-interface-restyle`, `20261206135504-7a3fb132-layouts-by-screen-shape`.
- Knowledge (repo `tcgreplay`):
  - conventions: `board-never-scrolls`, `fast-design-iteration`, `privacy-page-tracks-outside-services`, `signed-off-design-wins`, `whats-new-entries`;
  - gotchas: `shadcn-names-and-css-layers` (written by this plan), `svelte-css-sharp-edges`, `board-test-server-serves-built-board`, `playwright-touch-tests`, `board-browser-test-blind-spots`, `board-mat-display-contents`, `site-dark-surfaces-and-font-routing`.
- Repo root: tcgreplay at `/home/nicj/code/github.com/nicholasjackson/tcgreplay` (the only registered repo). Every requirement is carried out there: the generator and tokens in `internal/design/`, the board in `web/`, the release note in `site/src/data/whats-new.yaml`.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

Per task:
- guard ~15k (Low);
- generator ~35k (Medium, single agent: one Go package);
- Tailwind ~40k (Medium, single agent: the build and stylesheet are one integration);
- components ~30k (Medium);
- header rebuild ~60k (High: parallel drafts of the desktop/tablet and phone headers, one integrator for `App.svelte`);
- header tests ~45k (Medium, 2-3 agents);
- What's new ~5k (Low);
- release ~15k (Low).

Keep `App.svelte` edits to one agent at a time.

## Migration Notes

- New npm devDependencies: run `npm ci` in `web/` in every worktree after pulling (gotcha `board-test-server-serves-built-board`). The Dockerfile and `make web` already run `npm ci`.
- `internal/design/shadcn.css` is a new generated, committed file. Anyone changing `tokens.json` must run `go generate ./internal/design`, which now writes both files.
- The later specs of the epic start from this plan's merged result: the `ui` folder, the generated theme, the `@layer base` arrangement in `app.css`, the `[data-scope='mat']` scope and the `pointer-coarse` touch sizing.
- No data, storage or server migration.

## Performance Considerations

- Tailwind v4 emits only the utilities used, and Lucide icons are imported per icon, so the bundle grows by roughly the bits-ui primitives in use plus a small CSS layer. Check the built `internal/webui/dist/app` CSS and JS sizes before and after, and note them in the implementation log.
- No runtime cost on the board's hot paths (card layout, drag), which this plan does not touch. Popover and Tooltip mount only when opened.
