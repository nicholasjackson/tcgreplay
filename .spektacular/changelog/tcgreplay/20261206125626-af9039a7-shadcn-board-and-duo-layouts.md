---
created_date: "2026-12-06"
document_status: draft
project: tcgreplay
spec: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
plan: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
---

# The board's header, redrawn

The board's header has a new look in the Studio colours and fonts, in both the light and dark interface and on every mat. The branch is a picker showing its name and step, Play and Review are tabs, Reveal all is a switch, and the connection and any warnings show as badges. Click the warnings badge to see the list. Icon buttons show their names on mouse hover. The header takes no more room than before, and every control in it is still big enough to tap on a touch screen.

> Derived from project tcgreplay (local), spec/plan 20261206125626-af9039a7-shadcn-board-and-duo-layouts. See the project-level record for the full feature.

## What changed in this repo

**Design tokens to a shadcn theme**
- `internal/design/tokens.json` gains a `shadcn` section of 19 roles. Each role references a Studio token, with a value for the mat scope.
- `go generate ./internal/design` now also writes `internal/design/shadcn.css`:
  - `--ui-*` roles on `:root`, `[data-theme]` and `[data-mat]`;
  - a `[data-scope='mat']` block;
  - a `dark` variant;
  - a Tailwind `@theme inline` block that maps `--color-*` to the roles, clears the default palette and sets the radius scale.
- Go tests cover the generated file, the mapping against the design, references-only values, `Parse`'s rejections and the shadcn components. The var-resolution check reads the new file.

**Tailwind CSS v4 and shadcn-svelte on the board**
- New exact-pinned devDependencies in `web/package.json`: `tailwindcss`, `@tailwindcss/vite`, `tw-animate-css`, `clsx`, `tailwind-merge`, `tailwind-variants`, `bits-ui`, `@internationalized/date`, `@lucide/svelte`.
- `web/vite.config.js`, `web/jsconfig.json`, `web/components.json` and `web/src/lib/utils.js` (`cn()`).
- `web/src/app.css` imports Tailwind, tw-animate-css and the shadcn theme, and adds shadcn-svelte's state variants. It moves the board's global element rules into `@layer base`, and keeps `<small>` at "smaller".
- Ten components in `web/src/lib/components/ui/`: breadcrumb, select, tabs, switch, badge, button, tooltip, popover, separator and label, as JavaScript Svelte. They gained coarse-pointer 44px touch sizes and role-coloured text.

**The header**
- `web/src/App.svelte`'s header is rebuilt from those components with the same actions, heights and hooks.
- The warnings list is a popover, and the phone header keeps its slim layout.

**Tests and baselines**
- New: `web/e2e/below-header.spec.js` with its `below-header.png` captures, `header-height.spec.js` and `tailwind.spec.js`.
- Rewritten: `header.spec.js`.
- `analytics`, `drag`, `phone`, `touch` and `timeline` specs moved to the new controls.
- Re-recorded: the `screenshots.spec.js` baselines.
- `settle()` moved to `web/e2e/fixtures.js`.

**Website**
- `site/src/data/whats-new.yaml` has a new top entry, "The board's header, redrawn" (2026-12-06, no refresh needed).
- `site/e2e/whats-new.spec.js` tests the new entry, and the What's new page screenshots were re-recorded.

## Why

This is the first step to a board built from one consistent set of controls, with colours that follow the shared design tokens in every theme. Nothing copies a colour by hand: change a token and the header follows. This repo holds the board, the design tokens and the website, so the whole change lands here.

Two notes for later work:
- The board's JS bundle grew from 179 kB to 446 kB with bits-ui and Lucide.
- `web/e2e/pileactions.spec.js:67` was already flaky on the base commit.
