---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Interface restyle: the board's menus, panels, timeline and mat controls on shadcn

## What was built

The rest of the board's interface, everything below the header that the foundation spec had already rebuilt, now uses the shadcn-svelte component library in the Studio colours. Every control is touch-sized (44×44) on touch screens and keeps its recorded size with a mouse. The board still behaves as before, apart from a few listed improvements.

- **Guards first.** Before any part changed, two specs were recorded from the unchanged board:
  - `mouse-sizes.spec.js` holds the mouse size of every control kind on the desktop and the landscape mat, with a 4px tolerance;
  - `untouched.spec.js` holds pictures of the cards, the Energy dots, the prize pips (not on the phone, which shows prizes only as a counter) and the mat surface.

  Every later part was checked against both.
- **Components.** Fifteen shadcn components were added and fitted to the board: DropdownMenu, Dialog, Drawer, Sheet, Toggle, ToggleGroup, ButtonGroup, Input, Item, Alert, Sonner, Slider, ScrollArea, Sidebar and Progress. A Textarea was added later. Each has a touch size, the Studio scrim and role colours. The Sidebar has no cookie or shortcut, the drawer never scales the board, and the versions are exact-pinned.
- **☰ menu.** A DropdownMenu with checkable settings and radio groups for the interface and the mat. Hide timeline and Move timeline below the board are in a Timeline submenu. On a phone, the branch picker is a Branch submenu.
- **Card menus** come from one renderer in three containers:
  - with a mouse, a popover at the pointer;
  - on a touch tablet, a dialog with Card/Text tabs;
  - on a phone, a drawer from the bottom whose top sits below the opponent's counters. It closes with ✕, Escape, Back or a swipe.

  Inside, the conditions are a ToggleGroup, the attached cards are Item rows, the damage stepper is a ButtonGroup and the actions are library Buttons.
- **Attack and count panels, and the target banner.** The panels use Badge, ToggleGroup, Item, Input and Button. The target banner is an Alert with Cancel.
- **Toasts.** Every notice is a Sonner toast in the board's danger, warning and interface colours. After a Knock Out, the prize reminder has a **Take prize** button that takes a prize for the seat it names.
- **Pile views and the card view** are Dialogs without the key strip. With a mouse each action cell names itself in a tooltip. On touch each cell shows its word. Titles are headings, with the count in a badge.
- **Timeline.**
  - The playback toolbar is a ButtonGroup with a Speed Select, an Autoplay Switch and a Slider scrubber coloured by turn.
  - The list is a ScrollArea with ghost icon Buttons for each line's ▶/↺ and each heading's Rewind/Play.
  - Where lines have no buttons of their own (the touch tablet's timeline and the docked one), tapping a line or a heading shows its buttons.
  - The aside is built from Sidebar parts.
- **Mat controls.**
  - The counters and the strip's Coin, Draw and End turn are Buttons, and the counters still take dropped cards.
  - The turn, damage and conditions are Badges in IBM Plex Mono.
  - The HP bar is a rounded Progress bar, and the panels have hairline borders.
  - The Active panels keep their outline in the player's colour, and empty Bench spaces are dashed.
  - The mat is a colour scope (`data-scope="mat"`), so its controls take the mat's roles.
- **Checks across the whole board:**
  - a consistency spec: every control of a kind has the same height, corners, colours and focus ring wherever it appears;
  - a themes check: for all six theme and mat pairs, with ☰, a card menu and a pile view open, nothing moves and the controls take their roles' colours;
  - touch scans of every container;
  - a Go guard: outside the library, the board draws no button, select, text field, control role or hand-drawn icon, except the cards, prize pips, the landscape mat's piles and the timeline's resize handle.

  The hand-drawn icon component is gone, and every icon is Lucide.
- **Players are told.** A What's new entry dated 2026-12-07, with no refresh needed. The privacy page lists six display settings, since the pile view key setting is gone.
- **Final state.** The board's screenshot baselines were re-recorded for the new look. The pictures of the untouched parts were not. Go tests, the full board suite (785 tests in four profiles) and the site suite (290) all pass.

## Why it matters

The board's interface was a mix of hand-built controls with slightly different shapes, colours and touch sizes. Moving it onto one component library in the Studio colours means:
- every control of a kind looks and behaves the same;
- the light/dark interfaces and the three mats recolour it all from tokens;
- touch screens get fingertip-sized targets everywhere.

Guards against regressions in sizes, untouched parts and drawn controls keep it that way. The phone's card menu now leaves the top of the board in view, and the prize reminder can take the prize directly.

## Deviations from the plan

- **Task 1:** the phone has no prize-pips picture, because the phone shows prizes only as a counter. The user corrected the criterion to say so.
- **The shadcn CLI** asks to overwrite edited dependencies even with `--yes`, so those were moved aside during the add.
- **The phone's ☰** keeps Show timeline as a plain item rather than a one-item submenu.
- **Card menus.** The drawer's top is measured as it opens rather than by App. AttackPanel and CountPanel got a selector rename one task early.
- **The pile view's X** keeps its recorded mouse size, 58×32. Escape is still handled by a window handler, because bits-ui missed it once focus had left the dialog. Two fixes landed outside Modal: pointer.svelte.js, and `!important` on the drag pass-through over bits-ui's inline pointer-events.
- **Timeline:**
  - The scrubber seeks only while a person moves it. The Slider also reported a change when it clamped its value as the log grew, which moved the live board.
  - Headings on the bare layouts gained tap-to-show Rewind/Play, to meet "every turn heading has Rewind and Play".
- **Mat:**
  - Empty Bench spaces are a dashed border, not an outline, because drop zones must have no outline.
  - drag.spec's "barely moves" test now hovers the rising hand card before pressing.
  - header.spec reads the interface's colours from the root, since `main` is now the mat scope.
- **Consistency task:**
  - The card menu rows, the paste prompt and the bare timeline rows were converted to library components.
  - The condition toggles' focus ring was restored.
  - The phone sheet's close button now has the standard corner.
  - The timeline note's pencil became Lucide's.
  - The consistency spec's exclusions are written in its header: stateful colours, grouped-button radius, wrapped-text height, and no ring on menu items.
- **What's new:** privacy.spec and the site's pictures of `/docs/whats-new` and `/privacy` were updated, because both pages' content changed.
- **Ports.** Suites ran from temporary configs on other ports, because a stale server holds port 7791. `make test` itself was not run.
- **Helper agents.** Several tasks used one helper agent's drafts, or none, rather than the planned parallel agents.
