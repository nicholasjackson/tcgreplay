---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Plan: 20261206125626-af9039a7-shadcn-board-and-duo-layouts

<!-- Metadata -->
<!-- Created: 2026-12-06T14:11:13Z -->
<!-- Commit: 3c7388a -->
<!-- Branch: main -->
<!-- Repository: tcgreplay (/home/nicj/code/github.com/nicholasjackson/tcgreplay) -->

## Overview

Lay the foundation of the shadcn redesign: bring Tailwind CSS v4 and shadcn-svelte into the board, with shadcn's colour roles generated from the Studio design tokens (and a dark scope for controls on the mat), and rebuild the board's header from shadcn components in the Studio colours and IBM Plex fonts. Players get a cleaner, consistent header in the light and dark interfaces and on every mat, with the same controls, behaviour and height as today. The two later specs of the epic (the rest of the interface, and layouts by screen shape) build on this foundation.

## Conventions

- **The signed-off design wins over shipped code and old tests** — the header is built to `shadcn-duo/design.md` and its mockup. Browser tests that pin the old markup (radiogroup "Mode", `.brand`, the warn pill's `title`, native branch `<select>` in the header) are updated to roles and labels, not kept by preserving the old look.
- **The board's main view never scrolls vertically** — the restyled header must not grow. Its heights stay at today's 56/60/52px so `fitBoard` and `--cw` see the same room, and the no-scroll suite still passes with Reveal all on and the game over.
- **Every player-visible change ships with a What's new entry** — the new header is visible to players, so `site/src/data/whats-new.yaml` gets an entry (`refresh: false`) in the same change.
- **Update the privacy page with any new outside resource or remembered setting** — checked and found not to apply. Tailwind, bits-ui and Lucide are bundled into the build (nothing new loads from another site), and no new browser setting is added, so the privacy page is not changed. Recorded so the reviewer sees it was considered.
- **While iterating on design, run targeted specs only** — during implementation each round rebuilds the board and runs only the header, themes and screenshot-guard specs. The full board suite, the site suite, the Go tests and the deliberate baseline re-record happen once at the end.

## Architecture & Design Decisions

All of this work lands in the one registered repo, **tcgreplay** (root `/home/nicj/code/github.com/nicholasjackson/tcgreplay`), in three places. **`internal/design`** owns the colour source and its generator. **`web/`** is the board: its build, its new `src/lib/components/ui/` and `App.svelte`'s header. **`site/src/data/whats-new.yaml`** gets the release note. The shape is fixed by the binding design `design:shadcn-duo/design.md` ("shadcn foundation" and the Header row of "The interface, part by part"). This plan builds it in three layers, bottom up.

**1. A second generated stylesheet from the same tokens.** `tokens.json` gains a `shadcn` section holding the design's mapping table as data: for each shadcn role (background, foreground, card, popover, primary, secondary, muted, accent, destructive, border, input, ring, radius and their `-foreground` partners), a token reference for the interface and a token reference for the mat scope. The design package's existing generate step keeps writing `tokens.css` and now also writes `internal/design/shadcn.css`, containing:
- raw `--ui-<role>` variables, declared on `:root, [data-theme], [data-mat]` as `var(--<studio token>)`, so they follow every theme and mat with no values of their own;
- a `[data-scope='mat']` block re-pointing them at the current mat's colours (card ← zone, secondary ← chip, foreground/muted-foreground ← mat ink/muted, primary ← End turn's `accent` with `on-accent`);
- a Tailwind `@theme inline` block that resets Tailwind's default palette (`--color-*: initial`) and maps `--color-<role>` and the `--radius-*` steps onto the `--ui-*` variables;
- `@custom-variant dark` matching `[data-theme=dark]` and the mat scope.

The raw variables are prefixed `--ui-` instead of shadcn's stock names. Studio already owns `--muted` (a text colour), `--accent` (End turn's cyan) and `--primary` with other meanings, used across the board and the website. shadcn's components only read colours through the `--color-*` utilities, so the design's table holds role for role (gotcha `shadcn-names-and-css-layers`). Because every value is a `var()` reference to a Studio token, changing a colour in `tokens.json` and regenerating changes the header with no other edit. The palette reset means a stray `text-white` or `bg-black/50` in a component produces nothing, so no colour can be written by hand in a class either. The existing stale-file test is extended to the new file, as are the stray-value and var-resolution checks.

**2. Tailwind v4 and shadcn-svelte in the board, as owned JS code.** `web/` gains `tailwindcss` and `@tailwindcss/vite`, plus the libraries the CLI's components need (`bits-ui`, `tailwind-variants`, `tailwind-merge`, `clsx`, `tw-animate-css`, `@lucide/svelte`), exact-pinned like the existing dependencies. It also gains a `$lib` alias (vite.config and `jsconfig.json`), a hand-written `components.json` (`"typescript": false`, `tailwind.css: src/app.css`, ui alias `$lib/components/ui`) and `src/lib/utils.js` (`cn`). `shadcn-svelte init` is not run, because it overwrites the CSS file it is given. `web/src/app.css` imports Tailwind, `tw-animate-css` and the generated theme. The board's own global element rules (`button`, `select`, their hover and coarse-pointer minimums) move into `@layer base`, so Tailwind's utilities can style shadcn controls while the rest of the board keeps its look. Svelte's scoped component styles stay as they are, since they cannot reach into a child component. The components the header needs are added with the shadcn-svelte CLI's add command into `web/src/lib/components/ui/<name>/`: breadcrumb, select, tabs, switch, badge, button, tooltip, popover, separator, label. Their colour classes are checked so none uses a palette colour. Button, Tabs and Select gain the design's touch size as `pointer-coarse:` classes reading `--touch-target` (44px), with shadcn's sizes kept for a mouse. One `Tooltip.Provider` wraps the app.

**3. The header rebuilt from those components, behaviour unchanged.** In `App.svelte`, the header is drawn as the mockup (`.spektacular/work/shadcn-redesign/before-after.html` §1):
- the mark (unchanged image) and a Breadcrumb ("Games › name", the game name alone below 1200px and on a tablet);
- the branch as a Select (Lucide git-branch icon, value in IBM Plex Mono, still named "branch");
- Play/Review as Tabs named "Mode";
- Reveal all as a labelled Switch (review mode only, as today);
- the connection as an outline Badge holding the `.dot` and "Live" or "Reconnecting…";
- warnings as a warn-coloured Badge button with the count, opening a Popover "Warnings" list;
- the tablet's timeline toggle, the desktop's theme button and ☰ as ghost or outline icon Buttons with Lucide icons, aria-labels and Tooltips.

The phone header keeps its content (dot, turn tag, whose turn, warnings, ☰) and swaps its warnings and ☰ for the same components. The short phone's transparent header over the mat takes the mat scope. The ☰ dropdown's contents stay as today, because they belong to the next spec. The header's controls take the header's own text size (13px, growing above 1920px) and fit today's heights exactly (56px desktop, 60px touch tablet, 52px phone). Test hooks other specs depend on are kept: `.conn` and `.dot.on` are the suite's ready signal, along with the names "branch", "Menu", "N warnings" and "Warnings".

This direction beats the alternatives because it keeps one source of colour without touching the website, stays inside the board's JS toolchain, and confines visible change to the header. A screenshot guard of everything below the header, recorded before any change, proves the rest of the board did not move. Rejected options (stock variable names, a hand-written theme, appending to tokens.css, running init, TypeScript components, dropping preflight, mode-watcher) and their evidence are in [research.md](research.md#alternatives-considered-and-rejected).

Conventions that drive specific choices:
- **The signed-off design wins**: the header follows the mockup and design, and old tests that pin the old markup (radiogroup "Mode", `.brand`, `.warn` title) are updated to it.
- **The board never scrolls**: header heights stay exactly as today.
- **What's new entries**: this change ships a What's new entry.
- **Privacy page**: no outside resource or remembered setting is added, so the privacy page is left alone.
- **Fast design iteration**: the implement loop runs targeted specs per round, and the full suites plus baseline re-recording once at the end.

## Component Breakdown

- **Design token source (changed).** The token source gains a `shadcn` section: the design's mapping table as data, one entry per shadcn colour role (plus the radius), each naming the Studio token it takes in the interface and the one it takes inside the mat scope. It stays the only place a colour value is written. Parsing validates the new section the way it validates the rest: every reference names a known token, and no role is repeated or unnamed.
- **Token generator (changed).** The existing `go generate` step keeps writing the shared token stylesheet unchanged and now also writes the shadcn theme stylesheet from the new section. It reuses the same reference-to-`var()` conversion, so the new file contains only references to Studio tokens and no values of its own.
- **shadcn theme stylesheet (new, generated, committed).** The bridge between Studio tokens and shadcn components. It owns the `--ui-*` role variables (following the interface theme and mat because they are references), the mat scope that re-points them at the current mat's colours, Tailwind's theme mapping from `--color-<role>` and the radius steps onto those variables (with Tailwind's default palette cleared), and the `dark` variant used by shadcn's `dark:` classes. Only the board imports it. The website keeps the shared token stylesheet alone.
- **Design package tests (changed).** The stale-file check covers the new stylesheet. A generator test checks the mapping matches the design's table, that every role is a reference (so a token edit flows through), and that the mat scope uses mat tokens. The board's var-resolution check learns the variables the new file defines.
- **Board build (changed).** The Vite config gains the Tailwind plugin and the `$lib` alias. The package manifest gains Tailwind, the shadcn runtime libraries and Lucide. A shadcn-svelte configuration (JS, the board's CSS entry, the ui folder) and a path alias config let the shadcn CLI add components as owned code.
- **Board global stylesheet (changed).** It imports Tailwind, the animation helpers and the generated shadcn theme, and moves the board's own element rules into Tailwind's base layer, so shadcn utilities win on shadcn controls while the rest of the board looks the same. It defines nothing colour-related of its own.
- **Class helper (new).** The `cn` helper shadcn components use to merge class lists, in the location `components.json` names.
- **shadcn ui components (new, owned).** Breadcrumb, Select, Tabs, Switch, Badge, Button, Tooltip, Popover, Separator and Label, added by the CLI, one folder each. Button, Tabs and Select gain the design's 44px touch size under a coarse pointer. Any palette colour class from the registry is replaced with a role class. They know nothing about the board. Spec 2 adds more components beside them and reuses these.
- **App shell and header (changed).** The header in the app shell is redrawn from the ui components (mark, Breadcrumb, branch Select, Play/Review Tabs, Reveal all Switch, Live Badge, warnings Badge with its Popover list, icon Buttons with Lucide icons and Tooltips). It calls the same actions as today (checkout, set mode, set reveal, toggle timeline, toggle theme, open ☰) and keeps today's heights and test hooks. One Tooltip provider wraps the app. The ☰ dropdown, the board, the timeline and every other part are untouched.
- **Browser test suite (changed).** The header spec moves to roles (tablist "Mode", switch "Reveal all", combobox "branch" with its listbox, the warnings Popover) and gains colour, font and height checks. Specs that drove the old header controls (the analytics branch switch, the drag spec's standing warnings) follow the new controls. A new guard compares everything below the header with baselines recorded before the change. The full-board baselines are re-recorded on purpose at the end.
- **What's new list (changed).** One entry describing the new header look for players.

## Data Structures & Interfaces

**`shadcn` section of the token source (new).** The design's mapping table as data, beside the existing `color`, `mats`, `type` and other families:

```json
"shadcn": {
  "scope": "mat",
  "roles": [
    { "name": "background",         "value": "{bg}",          "mat": "{mat-surface}" },
    { "name": "foreground",         "value": "{ink}",         "mat": "{mat-ink}" },
    { "name": "card",               "value": "{panel}",       "mat": "{mat-zone}" },
    { "name": "popover",            "value": "{panel-raised}","mat": "{mat-zone}" },
    { "name": "primary",            "value": "{primary}",     "mat": "{accent}" },
    { "name": "primary-foreground", "value": "{on-primary}",  "mat": "{on-accent}" },
    { "name": "muted",              "value": "{panel-sunk}",  "mat": "{mat-chip}" },
    { "name": "accent",             "value": "{hover}",       "mat": "{mat-chip}" },
    { "name": "ring",               "value": "{brand-cyan}" },
    { "name": "radius",             "value": "calc(var(--radius-s) + 2px)" }
    // … every role the design's table names, each -foreground partner included
  ]
}
```

Each role has a `value` (a `{token}` reference for the interface, which already varies by theme) and an optional `mat` (its reference inside the mat scope, falling back to `value`). A role is one of shadcn's names: background, foreground, card(-foreground), popover(-foreground), primary(-foreground), secondary(-foreground), muted(-foreground), accent(-foreground), destructive, border, input, ring, radius. The Go model gains a `Shadcn` struct (`Scope string`, `Roles []Role`, with `Role{Name, Value, Mat string}`). `Parse` rejects an unnamed or repeated role and a reference to an unknown token, as it does for colour tokens.

**Generated shadcn theme stylesheet (new contract between `internal/design` and the board).** A committed, generated file whose shape is:

```css
:root, [data-theme], [data-mat] { --ui-background: var(--bg); --ui-muted: var(--panel-sunk); … }
[data-scope='mat']              { --ui-card: var(--mat-zone); --ui-primary: var(--accent); … }
@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *, [data-scope=mat], [data-scope=mat] *));
@theme inline {
  --color-*: initial;
  --color-background: var(--ui-background); --color-muted: var(--ui-muted); …
  --radius-sm: calc(var(--ui-radius) - 4px); --radius-md: calc(var(--ui-radius) - 2px);
  --radius-lg: var(--ui-radius); --radius-xl: calc(var(--ui-radius) + 4px);
}
```

The contract components rely on is the set of Tailwind colour utilities (`bg-<role>`, `text-<role>`, `border-<role>`, `ring-<role>`) and `rounded-{sm,md,lg,xl}`. The `--ui-*` names are internal to the bridge. Nothing in `web/src` names a Studio colour through it. `[data-scope='mat']` is the attribute any element on the mat sets to take the dark mat scope, and `dark:` utilities apply inside it.

**`components.json` (new, read by the shadcn-svelte CLI).** `{ "tailwind": { "css": "src/app.css" }, "typescript": false, "aliases": { "lib": "$lib", "utils": "$lib/utils", "components": "$lib/components", "ui": "$lib/components/ui", "hooks": "$lib/hooks" }, "registry": "https://shadcn-svelte.com/registry" }`.

**`cn(...classes)` (new).** `cn(...inputs) → string`: `clsx` then `tailwind-merge`, the helper every ui component imports from `$lib/utils`.

**Touch size.** No new type. Button, Tabs trigger and Select trigger carry `pointer-coarse:` minimum height (and width for icon sizes) of `var(--touch-target)`, applied automatically under a coarse pointer.

**Header accessibility contract (kept and extended).** No data type changes. The header's accessible names are part of the test contract:
- breadcrumb landmark "Breadcrumb";
- combobox "branch";
- tablist "Mode" with tabs "Play" and "Review";
- switch "Reveal all";
- `.conn` badge with `.dot.on` and text "Live";
- button "N warning(s)" opening dialog "Warnings";
- buttons "Hide timeline"/"Show timeline" (`aria-pressed`), "Use the light interface"/"Use the dark interface" and "Menu".

No server, websocket or game-state structures change. The header sends the same `checkout`, `set_mode` and `set_reveal` actions as today.

## Implementation Detail

**New pattern: a generated theme bridge.** The design package already turns one JSON source into one stylesheet. It now turns the same source into two, and the second is a Tailwind theme. The generator gains a sibling of the existing CSS writer that emits the role variables, the mat scope, the `dark` variant and the `@theme inline` mapping. The command that runs under `go generate` writes both files. A developer changing a colour still edits one JSON value and runs one command. A developer adding a shadcn role adds one line to the `shadcn` section. Nobody edits either generated file by hand, and the stale-file test says so when someone does.

**New pattern: owned ui components beside the board's own components.** The board gets a second component tree. The board's existing components (cards, sides, strip, hand, menus) stay where they are, styled with scoped `<style>` blocks and token `var()`s. shadcn components live in their own `ui` folder, one folder per component with an `index.js` barrel, styled only with Tailwind classes, and know nothing about the game. The header is the first consumer. The rule a reader will see:
- board-specific pieces use scoped CSS and tokens;
- generic controls come from `ui`;
- `ui` components may be edited, but only to fit the board's rules (touch size, role colours), never to add game logic.

**New pattern: CSS cascade layers.** Until now all the board's CSS was unlayered. Tailwind brings `theme`, `base`, `components` and `utilities` layers. The board's global element rules join `base`, so a shadcn control's utilities beat them, while Svelte's scoped rules on board components (unlayered, and limited to their own elements) keep winning where they apply. This ordering is what lets the old and the new coexist through specs 2 and 3. A comment at the top of the global stylesheet explains it, because the failure mode (a utility silently ignored) is invisible.

**New pattern: touch sizing inside the components.** The board's 44px rule has been a global coarse-pointer minimum on `button`/`select`, plus per-component overrides. For shadcn controls it moves into the components, as `pointer-coarse:` variants that read the `--touch-target` token. Every consumer gets it with no extra classes, and the mouse keeps shadcn's sizes. The global minimum stays (in `base`) for the board's own controls until spec 2 replaces them.

**Header code shape.** The header stays in the app shell, still branching on phone, tablet and desktop. Hand-rolled markup becomes component calls:
- the native branch `<select>` becomes a controlled Select fed from the branch list;
- the radio pair becomes Tabs whose value is the game mode;
- the checkbox becomes a Switch with a Label;
- the pill and its hand-built dropdown become a Badge-styled trigger and a Popover;
- the hand-drawn SVGs become Lucide icon imports.

The header's scoped CSS shrinks to layout (gaps, padding, heights, the breakpoints that hide the crumb and the theme button). Colour and control styling come from the components. The header's state (open warnings, mode, reveal) and its action calls are unchanged. The warnings list's open state moves into the Popover, and the hand-built backdrop and Escape handling for it go. The ☰ menu keeps its own until spec 2.

**Followed, not invented.** Themes still switch only on `data-theme`/`data-mat` on the root, and the mat scope follows the same attribute style. Fonts still come from Studio's `--font-sans`/`--font-mono` (the header's mono parts use the `font-mono` utility, which resolves to Plex Mono through the token). The test suite still runs against the built board, and touch tests still use Chromium's emulation.

## Dependencies

**Design documents this plan was built on:**
- **`shadcn-duo/design.md` from the `design` design source** — binding. It fixes the shadcn foundation (shadcn-svelte on Tailwind v4, components in `web/src/lib/components/ui/`, theme variables generated from `internal/design/tokens.json` in the `go generate` step, the mapping table, the mat scope, Lucide icons, the 44px touch size) and the header's components (Breadcrumb, Select, Tabs, Switch, Badge, ghost/outline icon Buttons, Tooltip; warnings as Badge and Popover).
- **`studio/design.md` from the `design` design source** — still applies where shadcn-duo doesn't replace it. It sets the colour roles, themes and mats, and the fonts (IBM Plex Sans for text, IBM Plex Mono for numbers, step numbers and branch names), and the header's content.
- **`mobile-board/design.md` and `wide-board/design.md` from the `design` design source** — read for the constraint that interaction and the menu model don't change. Nothing in them changes here.

**Internal packages:**
- **`internal/design` (token source, generator, tests)** — changes: a `shadcn` section in the source, a second generated file, extended tests. Everything else in the package is unchanged.
- **The board (`web/`)** — changes: build config, global stylesheet, new `ui` components, the header in the app shell, browser tests.
- **The board test server (`internal/webui/webtest`)** — used as is. It serves the built board for the browser suite.
- **The website's What's new list (`site/src/data/whats-new.yaml`)** — one new entry. The website's build validates it.

**External libraries (new, all build-time devDependencies, bundled into the board, exact-pinned):**
- **`tailwindcss` and `@tailwindcss/vite` (v4.3.x)** — Tailwind v4 and its Vite plugin. The plugin's peer range includes Vite 8, which the board uses.
- **`bits-ui` (v2.x)** — the headless primitives under shadcn-svelte's Select, Tabs, Switch, Tooltip, Popover and Label. It needs Svelte ≥5.33 (the board has 5.57) and the peer `@internationalized/date`, which is installed too.
- **`tailwind-variants`, `tailwind-merge`, `clsx`** — the variant and class-merging helpers the components and `cn` use.
- **`tw-animate-css`** — the enter/exit animation classes the Popover, Tooltip and Select content use.
- **`@lucide/svelte`** — shadcn's icon set, imported per icon.
- **`shadcn-svelte` CLI** — run on demand to add components, not a dependency of the build.

**External services:** none new. IBM Plex still loads from Google Fonts as today. No new outside resource reaches the browser, so the privacy page is unchanged.

**Upstream specs and plans:** none must land first. This is the first spec of the epic `20261206125626-af9039a7-shadcn-board-and-duo-layouts`. **Downstream:** `20261206135504-8c5d0aa4-interface-restyle` and `20261206135504-7a3fb132-layouts-by-screen-shape` build on the foundation this plan lays (the generated theme, the `ui` folder, the cascade-layer arrangement, the mat scope and the touch size), so they must start from this plan's merged result.

## Testing Approach

Testing follows the project's two existing layers: Go unit tests in the design package, and the Playwright board suite run against the built board, in all four profiles (phone and tablet in Chromium's touch emulation, desktop and wide with a mouse). No new test framework is introduced.

**Go unit tests (design package): the colour pipeline.** The most coverage goes here, because the token-to-theme bridge is what makes "nothing copies a colour by hand" true:
- **Generated-current:** the committed shadcn stylesheet equals what the generator produces now, as tokens.css already is checked. A hand edit or a forgotten regenerate fails.
- **Mapping matches the design:** every role in the design's table is present with the Studio token the table names, in the interface and in the mat scope (card ← zone, secondary ← chip, foreground/muted-foreground ← mat ink/muted, primary ← End turn's colour).
- **References only:** every role's value in the generated file is a `var(--token)` reference (or a calc over one, for the radius), never a literal colour. The default palette is cleared. A test that edits a token value in a parsed copy shows the edit reaching the role through the reference.
- **Parse rejects** a repeated or unnamed role and a reference to an unknown token.
- The existing stray-value, legacy-name and var-resolution checks keep running over `web/src`, now including the `ui` components. The var-resolution check learns the variables the generated file defines.

**Browser tests (board suite): the header's behaviour, look and size.**
- **Header controls (behavioural, per profile):** the header shows the game name in a Breadcrumb landmark. The branch is a combobox named "branch" whose listbox lists the branches, and choosing one checks it out. Play and Review are tabs in a tablist "Mode", and choosing each switches the game's mode, with Reveal all appearing only in review. Reveal all is a switch that turns the reveal view on and off. The connection is a "Live" badge holding the connected dot. Warnings (made by playing half a pair Stadium) show as a button with their count that opens a "Warnings" list. The tablet's timeline button hides and shows the timeline, the desktop's theme button switches the interface, and ☰ opens the menu. Each control has an accessible name, and on touch profiles each is at least 44×44px.
- **Colours follow the tokens:** for each of the six interface and mat pairs, the header's controls are painted in the resolved Studio values (panel, ink, muted, control line, primary and on-primary on the selected tab, warn colours on the warnings badge). An injected override of a Studio token on the root (standing in for a token edit and regenerate) repaints the matching header control with no other change. This proves the chain has no copied colour. An element given the mat scope resolves its card, secondary, foreground and primary roles to the current mat's colours under each mat.
- **Fonts:** the header's text computes to IBM Plex Sans, and the branch value (name and step number) to IBM Plex Mono, with the local Plex copy served by the existing font fixture.
- **Behaviour unchanged elsewhere (regression):** every existing spec still passes. Specs that drove the old header controls are moved to the new roles. A new guard compares the board below the header (clipped captures in every profile), recorded on today's board before any change, with the board after each step, so Tailwind's preflight or the layer move cannot change the rest of the board unnoticed. The full-board screenshot baselines, which include the header, are re-recorded deliberately at the end. The theme suite's "colours only, nothing moves" check and the no-scroll suite cover the header too.

**Success metrics:**
- **Header height within 4px of today's on each kind of screen — behavioural test.** The header's height is measured in each profile (phone, tablet, desktop, wide) and at a narrow desktop and a short phone size, and compared with today's measured heights (56px desktop, 60px touch tablet, 52px phone), recorded in the test before the change. The test fails beyond 4px. The plan targets an exact match so the below-header guard holds.

**Manual reviews:**
- **Manual — captured in the implementation test plan:** a design review of the new header against the shadcn-duo design and its mockup, in the light and dark interfaces, at desktop, tablet and phone sizes. The maintainer checks the look matches what was signed off (the signed-off-design convention).
- **Manual — captured in the implementation test plan:** a check of the header in Safari on an iPhone and an iPad, because the spec requires iOS/iPadOS Safari and the suite runs only Chromium. The branch Select, the Tabs, the Switch, the warnings Popover and the Tooltips must open, close and act by touch.
- **Manual — captured in the implementation test plan:** a review of the re-recorded full-board screenshot baselines, confirming the only differences from the old baselines are in the header.

**Deliberate gaps:** no new Go integration tests, because no server or game-state code changes. No WebKit runs in the suite (the existing gotcha: Playwright's WebKit does not run on the developer's machine), which is why Safari is a manual check. Spec 2's components (menus, toasts, mat controls) are not tested here.

## Milestones & Tasks

### Milestone 1: The board can draw shadcn controls in the Studio colours, and looks exactly the same

**What changes**: Nothing a player can see. This is an internal foundation, worth its own milestone because both later specs of the epic build on it and because it carries the riskiest change, a new CSS framework under a board that must not move. The board gains Tailwind CSS v4 and shadcn-svelte, with shadcn's colour roles generated from the Studio design tokens by the same step that already writes the token stylesheet. That includes a dark scope for controls on the mat, following the current mat. The board's own styles are rearranged so the framework's controls and the existing board coexist. A guard captures the board below the header before any of this lands and proves afterwards that not a pixel of it changed.

**Validation point**: the design package's tests pass with the new generated file, including the stale-file, mapping and references-only checks. The built board passes the full existing browser suite unchanged. The below-the-header captures, recorded on today's board, still match in all four profiles.

#### - [x] Task: Guard the board below the header and pin the header heights
**Id:** 71664004-6927-4401-9909-572c0c719775
**Repo:** tcgreplay
**Depends on:** none
**Execution:** agent

Before anything changes, record what must not change. A new browser test captures the board below the header in every profile and stores those captures as baselines taken from today's board. A header-height test records today's header height on each kind of screen. Every later task is then checked against both: the rest of the board must stay pixel-identical, and the header must keep its height.

*Technical detail:* [context.md#task-guard-the-board-below-the-header-and-pin-the-header-heights](./context.md#task-guard-the-board-below-the-header-and-pin-the-header-heights)

**Acceptance criteria**:
- [x] Baselines of the board below the header exist for the phone, tablet, desktop and wide profiles, recorded from the unchanged board, and pass twice in a row against it.
- [x] A test states today's header height for each profile (and a short phone and a narrow desktop window) and passes on the unchanged board, failing if a height moves by more than 4px.
- [x] No existing test or baseline was changed by this task.

#### - [x] Task: Generate the shadcn theme from the design tokens
**Id:** 1a39882d-5f14-4011-a493-9b2e84810557
**Repo:** tcgreplay
**Depends on:** none
**Execution:** agent

Add the design's mapping table to the design token source as data, and have the existing generate step write a second stylesheet from it: shadcn's colour roles and radius as references to Studio tokens, a dark scope for controls on the mat built from the current mat's colours, the Tailwind theme mapping with Tailwind's default palette cleared, and the `dark` variant. Studio's own token stylesheet, which the website also uses, is unchanged. Tests prove the generated file is current, matches the design's table, and holds only references, so a token edit flows straight through.

*Technical detail:* [context.md#task-generate-the-shadcn-theme-from-the-design-tokens](./context.md#task-generate-the-shadcn-theme-from-the-design-tokens)

**Acceptance criteria**:
- [x] Running the design package's generate step writes both the unchanged token stylesheet and the new shadcn theme stylesheet, and both are tracked in the repository (not git-ignored), to be committed with the spec's branch.
- [x] Every role in the design's mapping table appears with the Studio token the table names, in the interface and inside the mat scope, and no role carries a colour value of its own.
- [x] Changing a colour in the token source and regenerating changes the matching shadcn role with no other edit, and a stale or hand-edited theme file fails the tests.
- [x] The token source refuses a repeated or unnamed role and a role naming an unknown token.
- [x] Studio's `--muted`, `--accent` and `--primary` keep their meaning on the board and the website.

#### - [x] Task: Add Tailwind CSS v4 and shadcn-svelte to the board
**Id:** 3b9948d3-f460-4b2d-b4c7-5da50e1ccc5f
**Repo:** tcgreplay
**Depends on:**
- 71664004-6927-4401-9909-572c0c719775 — Guard the board below the header and pin the header heights
- 1a39882d-5f14-4011-a493-9b2e84810557 — Generate the shadcn theme from the design tokens
**Execution:** agent

Bring Tailwind v4 and shadcn-svelte's tooling into the board's build as JavaScript, without running shadcn's init (which would overwrite the board's stylesheet). The board's stylesheet imports Tailwind, the animation helpers and the generated theme. The board's own global element rules move into Tailwind's base layer, so shadcn controls can be styled by their classes while the rest of the board keeps its look. The guard from the first task must still match, which is how this task proves the framework changed nothing visible.

*Technical detail:* [context.md#task-add-tailwind-css-v4-and-shadcn-svelte-to-the-board](./context.md#task-add-tailwind-css-v4-and-shadcn-svelte-to-the-board)

**Acceptance criteria**:
- [x] The board builds with Tailwind v4 and the shadcn-svelte configuration (JavaScript components, the board's stylesheet, the ui folder), and the shadcn CLI can add a component into the ui folder.
- [x] The below-the-header captures and the header-height test still pass in every profile, and the existing browser suite passes unchanged.
- [x] The board's fonts are still IBM Plex Sans and Mono, and switching the interface and mat still changes colours only.
- [x] A Tailwind palette class such as a plain white text colour produces no style in the built board.
- [x] The design package's stray-value, legacy-name and var-resolution checks pass.

#### - [x] Task: Add the header shadcn components with touch sizes
**Id:** 9f3241ff-175f-491e-b506-c3757f0ae161
**Repo:** tcgreplay
**Depends on:**
- 3b9948d3-f460-4b2d-b4c7-5da50e1ccc5f — Add Tailwind CSS v4 and shadcn-svelte to the board
**Execution:** agent

Add, with the shadcn CLI, the components the header uses: Breadcrumb, Select, Tabs, Switch, Badge, Button, Tooltip, Popover, Separator and Label, as code the board owns. Give Button, Tabs and Select the design's 44px touch size under a coarse pointer, reading the touch-target token, while a mouse keeps shadcn's sizes. Replace any palette colour from the registry with a colour role, so every colour still comes from the tokens. Add Lucide and a single tooltip provider around the app.

*Technical detail:* [context.md#task-add-the-header-shadcn-components-with-touch-sizes](./context.md#task-add-the-header-shadcn-components-with-touch-sizes)

**Acceptance criteria**:
- [x] The ten components exist in the board's ui folder, one folder each, as JavaScript, and the board builds with them.
- [x] Under a coarse pointer, Button, Tabs triggers and the Select trigger are at least 44px in the dimension a finger needs; with a mouse they keep shadcn's sizes.
- [x] No component uses a Tailwind palette colour; every colour class names a shadcn role.
- [x] The rest of the board still matches the below-the-header captures.

### Milestone 2: The header is rebuilt from shadcn controls in the Studio colours and fonts

**What changes**: Players see a new header in the light and dark interfaces and on every mat. The game name sits in a breadcrumb. The branch is a select showing its name and step number in IBM Plex Mono. Play and Review are tabs, and Reveal all is a switch. The connection is a Live badge, and warnings are a badge with their count that opens their list. The timeline, theme and ☰ controls are icon buttons with Lucide icons and tooltips. Everything does what it did before, the header is the same height as today on every kind of screen, and every control is at least a fingertip in size on a touch screen. The phone keeps its slim header, with the same new warnings and ☰ controls.

**Validation point**: the header browser tests pass in all four profiles: controls by role and name, behaviour, colours across the six interface and mat pairs (including a token change flowing through), fonts, 44px touch sizes and heights within 4px of today's (exactly equal in practice). The below-the-header guard still matches, and the rest of the existing suite passes with its header-driving specs moved to the new controls.

#### - [x] Task: Rebuild the header from the shadcn components
**Id:** 6a7c3e7b-ebda-41a1-82b0-a20fbdde943f
**Repo:** tcgreplay
**Depends on:**
- 9f3241ff-175f-491e-b506-c3757f0ae161 — Add the header shadcn components with touch sizes
**Execution:** agent

Redraw the board's header from the components, as the design and its mockup show:
- the mark and a breadcrumb with the game name;
- the branch as a select with its name and step number in IBM Plex Mono;
- Play and Review as tabs;
- Reveal all as a switch, still in review mode only;
- the connection as a Live badge;
- warnings as a badge with their count that opens their list;
- the timeline, theme and ☰ controls as icon buttons with Lucide icons and tooltips.

Every control calls the same action as today. The header keeps today's heights, its breakpoints and the hooks other tests use. The phone's slim header gets the same warnings and ☰ controls, and the ☰ menu's contents stay for the next spec.

*Technical detail:* [context.md#task-rebuild-the-header-from-the-shadcn-components](./context.md#task-rebuild-the-header-from-the-shadcn-components)

**Acceptance criteria**:
- [x] On desktop, tablet and wide screens the header shows the mark, the game name, the branch select, the Play/Review tabs, Reveal all as a switch in review mode, the Live badge, the warnings badge when there are warnings, and the timeline (tablet), theme (desktop from 1200px) and ☰ buttons, each with an accessible name.
- [x] Choosing a branch checks it out, choosing Play or Review changes the mode, the switch turns the reveal view on and off, the warnings badge opens and closes the list, and the timeline, theme and ☰ buttons do what they did before.
- [x] The header's text is IBM Plex Sans, and the branch name and step number are IBM Plex Mono.
- [x] The header is the same height as before on every kind of screen, and on a touch screen every header control is at least 44×44px.
- [x] The phone's header still shows the dot, turn tag, whose turn it is, the warnings and ☰, and the board below the header still matches the guard captures.
- [x] No colour in the header is written by hand: its controls are painted from the shadcn roles generated from the tokens, except the warnings badge and the Live dot, which have no shadcn role and keep Studio's generated warn and live tokens.

#### - [x] Task: Test the new header and move the specs that drove the old one
**Id:** f5fd68ae-f7fb-42d5-a2f6-b9e7e3cf4d15
**Repo:** tcgreplay
**Depends on:**
- 6a7c3e7b-ebda-41a1-82b0-a20fbdde943f — Rebuild the header from the shadcn components
**Execution:** agent

Rewrite the header's browser tests around roles and names, and add the checks the spec's acceptance criteria call for. Behaviour of every control, colours in all six interface and mat pairs, a token change flowing through to the header, the mat scope taking the mat's colours, fonts, touch sizes and heights. Move the specs that drove the old header controls (the branch switch in the analytics spec, the drag spec's warnings reader) onto the new controls, so the suite stays green on the new markup.

*Technical detail:* [context.md#task-test-the-new-header-and-move-the-specs-that-drove-the-old-one](./context.md#task-test-the-new-header-and-move-the-specs-that-drove-the-old-one)

**Acceptance criteria**:
- [x] The header tests find every control by its role and accessible name and confirm each does what it does today, in all four profiles.
- [x] For each of the six interface and mat pairs, the header's controls are painted in the Studio colours, and an override of a Studio token on the page repaints the matching control with no other change.
- [x] An element given the mat scope takes the current mat's colours for its card, secondary, text and primary roles under each mat.
- [x] The tests confirm IBM Plex Sans for the header's text and IBM Plex Mono for the branch name and step number.
- [x] Every spec that drove the old header controls passes against the new ones, and no test still relies on the native branch select or the radio Play/Review switch in the header.

### Milestone 3: The new header ships: recorded, announced and checked end to end

**What changes**: Players are told about the new header on the website's What's new page. The board's screenshot records are updated to the new header, so future changes are compared against the new look. The work is checked end to end: the full board suite, the website suite and the Go tests run once on the finished change.

**Validation point**: the What's new entry builds on the website. The re-recorded full-board baselines pass twice in a row. The Go tests, the full board suite and the site suite all pass. The manual checks in the test plan (design review, iPhone and iPad Safari, baseline diff review) are ready for the maintainer.

#### - [x] Task: Announce the new header to players
**Id:** 6db2e3c9-7ec9-4216-a979-2f741b287e41
**Repo:** tcgreplay
**Depends on:**
- 6a7c3e7b-ebda-41a1-82b0-a20fbdde943f — Rebuild the header from the shadcn components
**Execution:** agent

Add an entry to the top of the website's What's new list telling players about the new header, in the docs' plain voice. No tools or guides change, so players need not refresh their assistant's connection.

*Technical detail:* [context.md#task-announce-the-new-header-to-players](./context.md#task-announce-the-new-header-to-players)

**Acceptance criteria**:
- [x] The What's new page's newest entry describes the new header in player terms, dated the day it ships, and says no refresh is needed.
- [x] The website builds and its What's new checks pass.

#### - [x] Task: Re-record the board baselines and run every suite
**Id:** 0a55d1bb-f133-4e49-b054-c8622602f655
**Repo:** tcgreplay
**Depends on:**
- f5fd68ae-f7fb-42d5-a2f6-b9e7e3cf4d15 — Test the new header and move the specs that drove the old one
- 6db2e3c9-7ec9-4216-a979-2f741b287e41 — Announce the new header to players
**Execution:** agent

Re-record the full-board screenshot baselines, which include the header, on purpose, now that the header's look is final. Then run every suite once on the finished change: the Go tests, the full board suite in all profiles and the website suite, as the fast-iteration convention leaves for the end.

*Technical detail:* [context.md#task-re-record-the-board-baselines-and-run-every-suite](./context.md#task-re-record-the-board-baselines-and-run-every-suite)

**Acceptance criteria**:
- [x] The full-board baselines show the new header and pass twice in a row, and their differences from the old baselines are confined to the header, apart from Chromium's run-to-run anti-aliasing noise (well under the suite's 0.002 screenshot tolerance).
- [x] The Go tests, the full board suite and the website suite all pass on the finished change, apart from tests already flaky on the base commit (named in the changelog).
- [x] The below-the-header guard captures are unchanged from the ones recorded before the work began.

## Open Questions

- **Can every side effect of Tailwind's preflight on the rest of the board be undone in the base layer?** This depends on which UA defaults the board's existing components quietly rely on, and only shows once preflight is in the built board and the below-the-header guard runs. When the guard fails, restore today's value with a base-layer rule. If a difference can't be removed without changing a board component's own styles, STOP and ask the user, showing the two captures side by side. The signed-off-design convention requires sign-off for any visible departure, and the rest of the board is out of this spec's scope.
- **Do bits-ui's Select, Switch and Tabs expose the roles and names the header's accessibility contract assumes (combobox "branch" with options, switch "Reveal all", tablist "Mode" with tabs)?** This depends on the bits-ui version the CLI installs, which the docs don't state. Check right after adding the components. If the Select trigger can't carry the accessible name "branch", or a control doesn't expose its role, STOP and ask the user before changing the names other specs and assistants rely on.
- **Can the header keep today's heights exactly with shadcn's controls?** This depends on the components' rendered sizes under the header's 13px text and the coarse-pointer 44px rule. The spec allows 4px. Aim for exact equality, which keeps the below-the-header guard valid. If a height differs by 1-4px, re-record the guard baselines for that profile only, with the difference noted in the implementation log. If it can only be kept within 4px by departing from the design's components, STOP and ask the user.

## Out of Scope

- **The website's look (`site/`).** It keeps its own markup and the shared token stylesheet, which this plan leaves unchanged. Its only change is the What's new entry. (Spec non-goal; design "Not part of this design".)
- **The rest of the interface:** the ☰ menu's contents and its Timeline submenu, the card menus in their three containers, the attack and number panels, the target banner, the pile view, the timeline, toasts (Sonner) and the controls on the mat. Their components are not added here. → spec `20261206135504-8c5d0aa4-interface-restyle`.
- **Layouts by screen shape:**
  - the phone upright, compact and sideways layouts, the tablet upright layout and the landscape mat on touch tablets;
  - the tablet timeline sheet;
  - moving Reveal all into ☰ on tablet upright;
  - moving the phone's header controls into the opponent's counter bar.

  The phone keeps its current header here. → spec `20261206135504-7a3fb132-layouts-by-screen-shape`, which also carries the What's new entry for the full new look and the Duo layouts.
- **Replacing the board's hand-drawn menu icons (`Icon.svelte`) and text glyphs (✕, ▶, ↺, ◎) outside the header with Lucide.** Only the header's icons change here. The rest go with the parts that use them in spec 2.
- **Moving the existing browser tests off the board's own class names** (`.sheet`, `.chip`, `.btn`) beyond the specs that drove the old header controls. → spec 2's test work. The suite-wide ready signal `header .dot.on` is deliberately kept.
- **Changing the mouse layouts, the board's actions, rules, gestures or the menu model.** The header behaves exactly as today.
- **A shadcn-svelte `init`, mode-watcher or TypeScript.** The board keeps its JS toolchain and its own `data-theme` switching.
- **The privacy page.** Nothing new loads from another site, and no new setting is remembered (checked against the privacy-page convention).

## Changelog

### 2026-12-06 — Task: Guard the board below the header and pin the header heights

**What was done**: Added a below-the-header screenshot guard (clipped captures from the header's bottom edge to the viewport's, in all four profiles) recorded from the unchanged board, and a header-height test pinning today's heights within 4px. The shared `settle()` helper moved from `screenshots.spec.js` into `fixtures.js` so both specs use it.

**Deviations**: The plan suggested a "tablet-portrait-like size" without a value; the test uses 768×1024 in the tablet project, where today's header wraps onto two rows and measures 107px. The short phone (390×667) measures 52px with the header absolute over the mat. Narrow desktop (1000×800) measures 56px.

**Files changed**:
- `web/e2e/below-header.spec.js`
- `web/e2e/header-height.spec.js`
- `web/e2e/fixtures.js`
- `web/e2e/screenshots.spec.js`
- `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/below-header.png`

**Discoveries**: On a tablet held upright (768×1024) the header already wraps to 107px today, so the redesign's height check pins that wrap too until spec 3 changes the tablet upright layout. Pre-Tailwind bundle sizes: CSS 119.31 kB, JS 179.37 kB.

### 2026-12-06 — Task: Generate the shadcn theme from the design tokens

**What was done**: Added a `shadcn` section to `tokens.json` (19 roles: the design's mapping table plus the plan's mat-scope choices, and the radius), a `Shadcn`/`Role` model validated in `Parse`, and `GenerateShadcn`/`ShadcnCSS`, which write `internal/design/shadcn.css`: `--ui-*` roles as `var(--token)` references, the `[data-scope='mat']` block, the `dark` custom variant and a Tailwind `@theme inline` block that clears the palette (`--color-*: initial`) and maps `--color-<role>` and `--radius-{sm,md,lg,xl}` onto the roles. `go generate ./internal/design` now writes both stylesheets; `tokens.css` is unchanged.

**Deviations**: Task criterion 1 was reworded (the user chose this, through the orchestrator): "…and both are committed" became "…and both are tracked in the repository (not git-ignored), to be committed with the spec's branch". The project's `auto_commit` is off and agents may not commit, so the goal check could not meet the old wording; the orchestrator commits the branch when the spec finishes. `shadcn.css` and `shadcn_test.go` are `git add`ed (index only). `Parse` also refuses a role with no value, a literal colour or colour function in a role, and roles with no scope. The plan didn't ask for these, but they enforce "no role carries a colour value of its own". The mat role `ring` is left out of the mat block (it keeps `{brand-cyan}`, so the value is the same).

**Amendments**: Plan only (not the spec): task 2's acceptance criterion 1 reworded as above. Any later criterion that says "committed" is read the same way.

**Files changed**:
- `internal/design/tokens.json`
- `internal/design/design.go`
- `internal/design/cmd/gen/main.go`
- `internal/design/gen.go`
- `internal/design/shadcn.css`
- `internal/design/design_test.go`
- `internal/design/shadcn_test.go`
- `internal/design/refs_test.go`

**Discoveries**: The stray-value named-colour check sees token names such as `brand-cyan` as the colour "cyan" unless `var(...)` calls are stripped first. Tailwind's `@theme` declares `--radius-xl`, which Studio's `tokens.css` also defines (16px). Tailwind puts it in `@layer theme`, so Studio's unlayered value should still win for `var(--radius-xl)`: check this when Tailwind lands (next task).

### 2026-12-06 — Task: Add Tailwind CSS v4 and shadcn-svelte to the board

**What was done**: Added Tailwind CSS v4 and the shadcn-svelte runtime libraries to `web/` as exact-pinned devDependencies: tailwindcss and @tailwindcss/vite 4.3.5, bits-ui 2.24.0, @internationalized/date 3.12.4, tailwind-variants 4.1.0, tailwind-merge 3.7.3, clsx 2.1.1, tw-animate-css 1.4.0 and @lucide/svelte 1.88.0. The Vite config gained the Tailwind plugin and a `$lib` alias. New files: `jsconfig.json`, `components.json` (JS, `src/app.css`, `$lib/components/ui`) and `src/lib/utils.js` (`cn`). `app.css` now imports Tailwind, tw-animate-css and the generated `shadcn.css`, keeps its `:root` custom properties unlayered, and moves the global element rules (and the coarse-pointer 44px minimum) into `@layer base`, with a comment on the layer order.

**Deviations**: The plan's Tailwind v4 cursor fix (`button:not(:disabled), [role=button]…`) was left out. The board's own `button { cursor: pointer }`, now in `@layer base` after preflight, already restores the pointer, and the fix would newly put a pointer on `[role=button]` elements. No base-layer restores for preflight were needed: the below-the-header guard matched on the first build. The shadcn CLI was proven by `npx shadcn-svelte@1.8.2 add label --yes` in a scratch copy of `web/` (it wrote JS `label.svelte` + `index.js` and left package.json and app.css alone), so this task adds nothing to the ui folder. Added `web/e2e/tailwind.spec.js`: a role class paints its Studio colour, palette classes paint nothing, and Studio keeps `--radius-xs/xl`, `--font-sans/mono`, `--muted`, `--accent` and `--primary`.

**Files changed**:
- `web/package.json`
- `web/package-lock.json`
- `web/vite.config.js`
- `web/jsconfig.json`
- `web/components.json`
- `web/src/lib/utils.js`
- `web/src/app.css`
- `web/e2e/tailwind.spec.js`

**Discoveries**: Tailwind v4 scans every non-ignored file under `web/`, `e2e/` included, so a class named in a test is generated. The tailwind spec relies on this to prove the palette reset. Words in the board's own class names that are bare Tailwind utilities (`block` in Side.svelte, `grid` in Modal.svelte) now also get Tailwind's `display` rule. Their scoped, unlayered rules still win, but a new board class named like a utility will pick one up. Bundle: CSS 119.31 → 132.20 kB (preflight plus scanned utilities), JS unchanged. `npm audit` reports a pre-existing high-severity advisory on vite 8.3.1 (fixed in 8.4.x), which this change doesn't touch.

### 2026-12-06 — Task: Add the header shadcn components with touch sizes

**What was done**: Added breadcrumb, select, tabs, switch, badge, button, tooltip, popover, separator and label with `npx shadcn-svelte@1.8.2 add … --yes`, as JS Svelte under `web/src/lib/components/ui/<name>/`. Button, the Tabs trigger, the Select trigger and the Select items gained `pointer-coarse:min-h-(--touch-target)`, and the icon button sizes gained `pointer-coarse:min-w-(--touch-target)`. The Tabs list gained `pointer-coarse:group-data-horizontal/tabs:h-auto` so its fixed 32px height can't cap the triggers. One `Tooltip.Provider` now wraps the app in `App.svelte`. A Go guard (`internal/design/ui_test.go`) fails on any Tailwind palette class in the ui folder, checks the touch classes are present, and checks the ten components are JS.

**Deviations**: The registry the CLI downloads (style "vega") had no `text-white` in Button or Badge: both destructive variants already use `text-destructive`, so there was nothing to replace. The one hand-copied stock variable was Button's secondary hover, `color-mix(…var(--secondary), var(--foreground)…)`, whose names don't exist under the `--ui-` prefix. It now mixes `var(--ui-secondary)` and `var(--ui-foreground)`. The CLI moved `tailwind-variants` to `^3.3.1` and `@lucide/svelte` to `^1.88.0`; both were re-pinned exactly (3.3.1, the version the generated components target, and 1.88.0). The touch size was also checked in the browser (a span carrying the same classes: at least 44×44 under touch, 32×32 with a mouse in `e2e/tailwind.spec.js`), because no header uses the components yet.

**Files changed**:
- `web/src/lib/components/ui/**` (ten component folders)
- `web/src/App.svelte`
- `web/package.json`
- `web/package-lock.json`
- `internal/design/ui_test.go`
- `web/e2e/tailwind.spec.js`

**Discoveries**: bits-ui 2.24.0 gives Select the `combobox`/`listbox`/`option` roles, Switch `switch` and Tabs `tablist`/`tab`, so the header's accessibility contract holds. The shadcn Switch is 18px tall and Tooltips never open on touch (knowledge `shadcn-svelte-component-traps`), so the header must give the Reveal all row its own 44px target and visible words. `shadcn-svelte add` runs `npm install` and loosens pins to `^`: re-pin after every add.

### 2026-12-06 — Task: Rebuild the header from the shadcn components

**What was done**: `App.svelte`'s header is now built from the shadcn components. It has the mark, a Separator, a Breadcrumb with the game name (and "Games" on wide mouse layouts), the branch as a Select showing `name · #step` in IBM Plex Mono with a Lucide git-branch icon, Play/Review as Tabs ("Mode"), and Reveal all as a Switch with its Label (review mode only). The connection is an outline Badge holding the `.dot`. The warnings are an outline Badge that triggers a Popover (`role="dialog"`, "Warnings") holding today's `.warning` rows. The timeline (tablet) and theme (from 1200px) are ghost icon buttons with Lucide icons and Tooltips, and ☰ is an outline icon Button. The controls call the same actions as before (`checkoutBranch`, `pickMode`, `revealAll`; the event-based versions stay for the phone menu). The phone header keeps its dot, turn tag and whose-turn text, and on short phones takes `data-scope="mat"`. The header bar's colours are the card/foreground/border roles, the disconnected dot is destructive, and the branch label is muted-foreground. `web/e2e/header.spec.js` was rewritten around roles and names (behaviour, fonts, touch sizes, phone).

**Deviations**:
- The vega registry's `data-checked`/`data-active`/`data-open` variants only exist in shadcn-svelte's own tailwind.css, which `init` would have added. Without them the Switch had no track and the Tabs no active fill, so the eight `@custom-variant` lines were added to `web/src/app.css`.
- The board's base `button` rule painted the shadcn buttons: on a short phone the ☰ was dark on the mat. Button and the Select trigger got `text-foreground` and the ghost variant got `bg-transparent`.
- On touch the Switch is 44×44: padding plus `bg-clip-content`, so the 32×18 track stays the size it is drawn. The Go guard now checks the switch's touch classes too.
- The branch font is `font-(family-name:--font-mono)`, so it reads Studio's `--font-mono` explicitly.
- shadcn's Breadcrumb names itself "breadcrumb". The header passes `aria-label="Breadcrumb"` to keep today's name.
- The upright tablet header measures 111px against 107px before, within the 4px slack. Every other height is unchanged.
- The warnings badge (`--warn-*`) and the Live dot (`--live`) keep Studio's generated tokens, because the theme has no shadcn role for them.
- Tests for the colour pairs and the specs that drove the old header are left for the next task. `touch.spec.js:89`, written for the native branch select, fails on tablet until then.
- The board's JS bundle grew from 179 kB to 446 kB (bits-ui, Lucide) and its CSS from 119 kB to 167 kB.

**Amendments**: The goal check's round ran out on criterion 6 ("controls are painted from the shadcn roles"), because the warnings badge and the Live dot have no shadcn role, as this task's technical detail already says. The user chose to reword it. It now reads: "No colour in the header is written by hand: its controls are painted from the shadcn roles generated from the tokens, except the warnings badge and the Live dot, which have no shadcn role and keep Studio's generated warn and live tokens." The goal check then accepted every criterion.

**Files changed**:
- `web/src/App.svelte`
- `web/src/app.css`
- `web/src/lib/components/ui/button/button.svelte`, `select/select-trigger.svelte`, `switch/switch.svelte`
- `internal/design/ui_test.go`
- `web/e2e/header.spec.js`

**Discoveries**:
- Tailwind v4 scans every non-ignored file under `web/`, the e2e specs included.
- shadcn-svelte's vega components need its custom variants when `init` isn't run.
- Unlayered board element rules (`button`, `select`) beat Tailwind's utilities, so a shadcn component that relies on inherited colour must name its role colour itself.
- `getByRole('option')` also matches the timeline speed select's options: scope it to the listbox.

### 2026-12-06 — Task: Test the new header and move the specs that drove the old one

**What was done**: `web/e2e/header.spec.js` finds every header control by its role and name (the breadcrumb navigation "Breadcrumb", combobox "branch", tablist "Mode", switch "Reveal all", the warnings button, timeline, theme and ☰ buttons) and tests what each does in all four profiles. It also gains three checks:
- **Colours**: for each of the six interface and mat pairs, the header background, the selected tab and its text, the branch trigger's border and text, the breadcrumb text and the warnings badge are compared with the Studio token each should show. Both sides are resolved through a probe element, so the test copies no hex.
- **Token override**: in each pair, a page override of `--primary` and `--panel` repaints the tab and the header bar and nothing else.
- **Mat scope**: under each mat, a `data-scope="mat"` element's `--ui-card`, `--ui-secondary`, `--ui-foreground` and `--ui-primary` equal `--mat-zone`, `--mat-chip`, `--mat-ink` and `--accent`.

The specs that drove the old controls now use the new ones:
- `analytics.spec.js`'s branch switch picks from the Select's listbox, then waits for it to close.
- `drag.spec.js`'s standing warnings read the Popover's list.
- `phone.spec.js` checks the mat header's Select value, Review tab and Reveal all switch, and that a phone's header has no branch picker or tabs.
- `touch.spec.js` and `timeline.spec.js` count the tablet and desktop branches in the opened listbox. Phones keep the native select behind ☰.

**Deviations**:
- `timeline.spec.js:149` also read the header's native branch select, so it moved too, although the plan didn't list it.
- The full suite's only other failures are `screenshots.spec.js`'s six recorded-board tests, whose baselines predate the new header. The next task re-records them.

**Files changed**:
- `web/e2e/header.spec.js`
- `web/e2e/analytics.spec.js`
- `web/e2e/drag.spec.js`
- `web/e2e/phone.spec.js`
- `web/e2e/touch.spec.js`
- `web/e2e/timeline.spec.js`

**Discoveries**:
- A bits-ui Select's list must be gone before the next click on the board, or the click lands on its dismiss layer. Tests wait for `getByRole('listbox')` to reach count 0 after choosing.
- `mat.spec`, `no-scroll` and `wide`'s `getByLabel('Reveal all').setChecked()` work unchanged on `role=switch`.

### 2026-12-06 — Task: Announce the new header to players

**What was done**: A new first entry in `site/src/data/whats-new.yaml`, dated 2026-12-06 with `refresh: false`, tells players in plain words about the redrawn header:
- the Studio colours in both interfaces and on every mat;
- the branch picker with its name and step;
- Play and Review as tabs, and Reveal all as a switch;
- the connection and warnings badges, with the warnings list one click away;
- icons on the buttons, with names on mouse hover;
- no extra room, and still big enough to tap.

Its last line says no refresh is needed. `site/e2e/whats-new.spec.js` gains a test that the newest entry is this one, with its date in words, "No refresh needed" and no refresh link.

**Deviations**:
- The title is "The board's header, redrawn", not the plan's example "A new look for the board's header". `whats-new.spec.js`'s Studio-redesign test finds its entry by an h2 containing "A new look", and a second match would break it.
- Port 7791 was held by an unrelated `boardtest` process left running from the main checkout. The site spec was run once from a temporary copy of the Playwright config on ports 7795/7796, and the copy was deleted.

**Files changed**:
- `site/src/data/whats-new.yaml`
- `site/e2e/whats-new.spec.js`

**Discoveries**: What's new titles must not contain an earlier entry's lookup text. `whats-new.spec.js` finds entries by `h2` substring ("A new look").

### 2026-12-06 — Note: a test already flaky on the base commit

`web/e2e/pileactions.spec.js:67` ("closing a deck search after taking a card shuffles the deck, unless it was shuffled") is flaky on the base commit. Its deck-search modal sometimes stays open after Escape, so the next click times out after 30s.
- Run alone 20 times on desktop and tablet, it failed 4 of 40 runs on this branch and 1 of 40 on an untouched export of the base commit (`git archive HEAD`, built and run the same way).
- It failed once (desktop) in the final full board suite run on the finished change: 732 passed, 1 failed. The two earlier full runs on this change were 733 passed, 0 failed.

Task 8's criterion 2 excepts it by name.

### 2026-12-06 — Task: Re-record the board baselines and run every suite

**What was done**: The full-board baselines were re-recorded with `--update-snapshots=all`: phone, tablet, desktop and wide `board.png`; desktop `board-docked.png`; tablet and desktop `menu.png`. Phone `menu.png` came out identical. They pass twice in a row. The `below-header.png` guard captures were never re-recorded: their checksums are unchanged since task 1. Then every suite ran on the finished change:
- `go generate ./internal/design`: no diff.
- `go vet ./...` and `go test ./...`: pass.
- Full board suite: 732 passed, 1 failed (`pileactions.spec.js:67`, flaky on the base commit; see the note above). Two earlier full runs on this change were 733/0.
- Website suite: 286 passed.

**Deviations**:
- A pixel comparison of the old and new baselines below the header found one real change. Tailwind's preflight sets `small { font-size: 80% }`, where the browser default is `smaller`, so the card faces' stage text ("Basic") had shrunk. It sat inside the guard's 0.002 tolerance. `web/src/app.css` now sets `small { font-size: smaller; }` in `@layer base`.
- After that fix, the old and new baselines differ below the header by 0–94 px per capture (at most 0.000077 of the area, max channel delta 13), at anti-aliased card corners. Recordings of the same build differ from each other by the same amount: up to 81 px, with deltas up to 52. Five recordings of the tablet board gave 0, 0, 28, 9 and 28 px against the old baseline.
- Plain `--update-snapshots` skips baselines that already match within the tolerance, which would have left the wide `board.png` showing the old header. `--update-snapshots=all` rewrites them all.
- The site's What's new page baselines (`site/e2e/__screenshots__/{laptop,phone}/docs-whats-new.png`) were re-recorded because the new entry makes the page taller. No other site baseline changed.
- Port 7791 is held by an unrelated `boardtest` process left running from the main checkout. The site suite ran from a temporary config copy on ports 7795/7796, with `analytics.spec.js`'s port changed to match and restored afterwards.

**Amendments**: The goal check's round ran out on criteria 1 and 2, read literally against the anti-aliasing noise and the pre-existing flake. The user chose to reword them:
- Criterion 1 now reads "…confined to the header, apart from Chromium's run-to-run anti-aliasing noise (well under the suite's 0.002 screenshot tolerance)".
- Criterion 2 now reads "…all pass on the finished change, apart from tests already flaky on the base commit (named in the changelog)".

The check then accepted every criterion.

**Files changed**:
- `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/board.png`, `desktop/board-docked.png`, `{tablet,desktop}/menu.png`
- `web/src/app.css`
- `site/e2e/__screenshots__/{laptop,phone}/docs-whats-new.png`

**Discoveries**:
- Tailwind's preflight is not neutral for the board. Beyond buttons, it resizes `<small>`. Within the suite's screenshot tolerance such changes pass unnoticed, so compare baselines pixel by pixel when adding a global reset.
- `--update-snapshots` defaults to "changed" and silently keeps baselines that match within tolerance.
