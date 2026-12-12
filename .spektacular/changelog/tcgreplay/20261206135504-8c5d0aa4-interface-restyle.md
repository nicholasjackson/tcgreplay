---
created_date: "2026-12-07"
document_status: draft
project: tcgreplay
spec: 20261206135504-8c5d0aa4-interface-restyle
plan: 20261206135504-8c5d0aa4-interface-restyle
---

# A cleaner look for the board's menus, panels, timeline and mat

The board's menus, card menus, panels, pile views, timeline, notices and mat controls have a new, consistent look in the Studio colours, in both the light and dark interface and on every mat. On touch screens every control is big enough to tap. With a mouse every control keeps its size, so the cards do not shrink. On a phone a card's menu now rises from the bottom and leaves the top of the board in view, ☰ has a Timeline submenu, the pile views name their actions on hover (or on the button by touch) instead of showing a key, and the prize reminder after a Knock Out has a Take prize button.

> Derived from project tcgreplay (local), spec/plan 20261206135504-8c5d0aa4-interface-restyle. See the project-level record for the full feature.

## What changed in this repo

- **Board components** (`web/src/`):
  - ☰ is a DropdownMenu with a Timeline submenu. On a phone it has a Branch submenu.
  - Card menus are a popover with a mouse, a dialog on a touch tablet and a drawer on a phone, all from one renderer (`ActionSheet.svelte`).
  - The attack and count panels and the target banner use the library (`AttackPanel`, `CountPanel`, `TargetBanner`).
  - Notices are Sonner toasts, and a Knock Out reminder has a Take prize action (`lib/store.svelte.js`, `lib/ws.js`).
  - The pile views and card view are Dialogs with tooltips on mouse cells and words on touch cells (`Modal.svelte`, `Zoom.svelte`).
  - The timeline uses ButtonGroup, Select, Switch, Slider, ScrollArea and Sidebar parts (`PlaybackBar.svelte`, `Timeline.svelte`, `App.svelte`). The scrubber seeks only while a person moves it.
  - The mat controls use Button, Badge and Progress inside a mat colour scope (`CounterBar`, `Side`, `Stack`, `Strip`, `App.svelte`).
  - The hand-drawn `Icon.svelte` is gone, and icons come from Lucide (`lib/icons.js`).
  - The `actionKey` setting is gone.
- **Library components** (`web/src/lib/components/ui/`): DropdownMenu, Dialog, Drawer, Sheet, Toggle, ToggleGroup, ButtonGroup, Input, Item, Alert, Sonner, Slider, ScrollArea, Sidebar, Progress and Textarea were added, each fitted with touch sizes and Studio colours. Button gained `data-variant`/`data-size`, Slider gained `thumbProps`/`track`, and ScrollArea gained `viewportClass`. `svelte-sonner` and `vaul-svelte` are exact-pinned.
- **Tests:**
  - new board specs: `mouse-sizes`, `untouched`, `toasts`, `consistency`;
  - many specs moved to roles and accessible names;
  - `themes` checks all six theme and mat pairs with the containers open;
  - `touch` scans every container;
  - a new Go guard, `internal/design/controls_test.go`, rejects raw controls and hand-drawn icons in board components;
  - the board's screenshot baselines were re-recorded for the new look.
- **Website** (`site/`): a What's new entry for 2026-12-07. The privacy page lists six display settings. The site's checks and its pictures of the What's new and privacy pages were updated.

## Why

The board's interface was a mix of hand-built controls whose shapes, colours and touch sizes differed from part to part. Building every part from one component library in the Studio colours makes controls of a kind look and behave the same everywhere. The interface theme and the mat recolour everything from tokens, and touch screens get fingertip-sized targets. Guards on mouse sizes, untouched parts and drawn controls keep it that way.
