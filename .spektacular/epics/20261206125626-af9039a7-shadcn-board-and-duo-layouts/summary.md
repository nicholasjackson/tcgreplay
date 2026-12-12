---
created_date: "2026-12-06"
---

# Planning summary: 20261206125626-af9039a7-shadcn-board-and-duo-layouts

## Decisions
None.

## Order added for shared files
None added.

## 20261206125626-af9039a7-shadcn-board-and-duo-layouts
### Approach
Builds the foundation the `shadcn-duo` design describes, in one repo (tcgreplay):
- **Generated theme:** `tokens.json` gains a `shadcn` section; `go generate ./internal/design` also writes `internal/design/shadcn.css` with `--ui-*` colour variables pointing at Studio tokens, a `[data-scope='mat']` block, a Tailwind `@theme inline` block that clears the default palette and maps shadcn's names onto `--ui-*`, and a dark variant.
- **Tailwind v4 and shadcn-svelte:** Tailwind through its Vite plugin; shadcn-svelte components as JavaScript (`"typescript": false`); `components.json` and `utils.js` written by hand (no `init`); the board's global rules in `app.css` move into `@layer base`. Header components (Breadcrumb, Select, Tabs, Switch, Badge, Button, Tooltip, Popover, Separator, Label) go into `web/src/lib/components/ui/`, 44px under a coarse pointer from `--touch-target`.
- **Header:** rebuilt in place in `App.svelte` with Lucide icons and tooltips; same actions; heights stay 56/60/52px; test hooks `.conn`, `.dot.on`, "branch", "Menu", "N warnings", "Warnings" kept. A test compares everything below the header with pre-change captures.

### Milestones and tasks
- **M1, foundation with no visible change:** guard the board below the header and pin header heights; generate the shadcn theme from the tokens; add Tailwind v4 and shadcn-svelte; add the header components with touch sizes.
- **M2, new header:** rebuild the header from shadcn components; test it and move the specs that drove the old one.
- **M3, ship:** What's new entry for the header; re-record baselines and run every suite.

### Tasks for a person
None: all eight tasks are agent tasks.

### Out of scope
The website's look (apart from What's new); the rest of the interface (interface-restyle); layouts by screen shape, the tablet timeline sheet, Reveal all in ☰ and the phone header move (layouts-by-screen-shape; the phone keeps its current header here); icons outside the header; moving class-based tests to roles beyond the header; shadcn `init`, mode-watcher, TypeScript; the privacy page.

### Drafting assumptions
- **Colour variables are named `--ui-*`, not shadcn's stock names**, because Studio already uses `--muted`, `--accent` and `--primary` with other meanings. Each role still gets the design's colour. Flagged for review.
- The shadcn theme is a second generated file, not appended to `tokens.css`; JavaScript components, no `init`.
- Tailwind's preflight is kept; board globals move into `@layer base`; Tailwind's default palette is cleared.
- The header stays in `App.svelte`.
- Mat roles the design leaves out: background = mat surface, popover = mat zone, muted/accent = mat chip, border/input = mat slot line, ring = brand cyan, destructive = damage ink, primary text = on-accent.
- Header controls use 13px text (growing above 1920px); heights kept exactly.
- Play/Review are tabs in a tablist named "Mode".
- On short phones (under 740px tall) the header takes the mat scope only while over the mat.

### Project-wide rules
- Decides: shadcn colours come only from generated `internal/design/shadcn.css`, as `--ui-*`; Studio's `--muted`, `--accent`, `--primary` are never redefined.
- Decides: `data-scope="mat"` gives any element the dark mat colours.
- Decides: board global element rules live in `@layer base`; scoped component CSS stays unlayered.
- Decides: coarse-pointer touch sizing lives inside the ui components, from `--touch-target`.
- Decides: ui components come from the shadcn-svelte CLI as JavaScript in `web/src/lib/components/ui/<name>/`; palette colour classes become role classes, guarded by a Go test.
- Decides: new npm packages are exact-pinned dev dependencies.
- Decides: `header .dot.on` stays the browser suite's ready signal.
- Relies on: What's new — this spec adds its own `refresh: false` header entry.
- Relies on: privacy page checked, no change; fast iteration; signed-off design wins over old tests; the board never scrolls.

### Manual checks
- Design review of the header against `shadcn-duo` and its mockup, light and dark, at desktop, tablet and phone sizes.
- Safari on a real iPhone and iPad: Select, Tabs, Switch, warnings popover and tooltips open, close and act by touch.
- The re-recorded baselines differ from the old ones only in the header.

## 20261206135504-8c5d0aa4-interface-restyle
### Approach
Each board part keeps its file, state and menu model and is rebuilt in place from the foundation's shadcn-svelte `ui` components in the Studio colours, with the mat scope on `<main>`:
- **Card menus:** one shared body in three containers — mouse: a Popover at the pointer drawn with the ContextMenu's look; touch tablet: a Dialog with Card and Text tabs; phone: a vaul Drawer whose top is measured from the bottom of the board's first row.
- **☰ menu:** a DropdownMenu with a Timeline submenu, plus a Branch submenu on phones.
- **Toasts:** Sonner through the existing `toast()`; the prize reminder gains a Take prize action.
- **Views:** Dialogs with pile rows from Item, ButtonGroup and Tooltip; the key strip and the `actionKey` setting are removed.
- **Timeline:** a Sidebar with `collapsible="none"`, no cookie or shortcut, plus Slider and Select.
- **Mat controls:** Buttons, Badges and Progress. Lucide icons throughout.

### Milestones and tasks
- **M1, menus, panels and notices:** record mouse sizes and untouched parts; add the interface components with touch sizes (including the vaul check); rebuild the board menu with a Timeline submenu; rebuild the card menus in three containers; rebuild the attack and count panels and the target banner; move notices to toasts with Take prize.
- **M2, views and timeline:** pile views and card view as dialogs without the key strip; timeline and playback controls.
- **M3, mat:** restyle the controls on the mat.
- **M4, ship:** check control consistency and theme colours; What's new entry for the restyle; re-record baselines and run every suite.

### Tasks for a person
None: all twelve tasks are agent tasks.

### Out of scope
The website's look (apart from What's new and one privacy-page sentence); how cards, Energy dots, prize pips and the mat are drawn; layouts by screen shape, the tablet timeline sheet and Reveal all in ☰ (layouts-by-screen-shape); the header (foundation); any game, server or protocol change; a collapsible or remembered sidebar; a ContextMenu primitive; WebKit in the automated suite.

### Drafting assumptions
- **Mouse card menu is a Popover with the ContextMenu's look**, not a ContextMenu as the design's table names, because the spec requires a popover from every gesture that opens it today. Flagged for review.
- **The phone Drawer (vaul-svelte 1.0.0-next.7) is unverified on bits-ui v2**; if it fails, the implementer stops and asks. `shouldScaleBackground` off.
- On phones the branch picker is a Branch submenu of radio items; warnings stay as text rows; the phone Prizes counter keeps its player tint.
- Pile action icons: hand, sofa (bench), paperclip, arrow-up-to-line, arrow-down-to-line, trash-2, orbit (Lost Zone), hand-coins (take a prize).
- Take prize reads the seat from the reminder text and sends `take_prize` with no slot.
- Removing the key strip removes `actionKey`; the privacy page goes from seven display settings to six.
- Timelines keep tap-to-reveal Play and Rewind.
- The timeline Sidebar is a fixed panel with new `sidebar-*` roles in tokens.json.
- Sonner runs without mode-watcher, with `theme={app.theme}`; action-less toasts take no touches.
- The phone drawer's top is measured from the board's first row (about 96px), not fixed.
- The foundation's below-header baseline is re-recorded on purpose in the last task; the before-change pictures are never re-recorded.
- If no container can stay mounted but hidden in target mode, the attack panel's state moves into the open sheet.

### Project-wide rules
- What's new: adds its own entry for the restyle (foundation owns the header entry, layouts-by-screen-shape the full look).
- Privacy page: drops the action-key setting, "seven display settings" becomes "six".
- tokens.json `shadcn` section gains `sidebar-*` roles, including mat values; other plans editing that section merge with it.
- Palette guard widened to all of `web/src`, plus a check for arbitrary colour values in class lists.
- New Go guard `controls_test.go`: no native button, select, input or checkbox outside `ui`, apart from an allowlist (cards, prize pips, landscape mat piles, timeline grip, bare line rows).
- `touch.spec` `tooSmall` covers menuitem, tab, switch, option, slider and combobox roles.
- Colour tests read expected colours from `--ui-*` roles and Studio tokens; hex tables retired.
- New `mouse-sizes` and `untouched` baselines; board, menu and below-header baselines re-recorded in the last task.
- Locally owned shadcn files: no cookies, no mode-watcher, no Ctrl/Cmd+B; palette classes become role classes.
- svelte-sonner and vaul-svelte added as exact-pinned dev dependencies; mode-watcher not installed.
- `toast()` gains an optional `{label, run}` action; `app.toasts` is removed.
- Test hooks kept: `data-mode`, `.line`, `.line .text`, `.timeline` on the scroll viewport, `target-banner`, `header .dot.on`; everything else moves to roles and accessible names.

### Manual checks
- Design review of every rebuilt part against `shadcn-duo/design.md` and its mockups, light and dark, on each mat, at desktop, tablet and phone sizes, including the bench and Lost Zone icons.
- Safari on iPhone and iPad: the drawer opens, scrolls, swipes closed and closes with Back; the tablet dialog and its tabs work by touch; ☰ with its Timeline and Branch submenus works by touch; the Take prize toast can be tapped while other toasts never block taps; the timeline slider and buttons work by touch.
- The re-recorded baselines differ only in the restyled controls; cards, Energy dots, prize pips and the mat are unchanged.

## 20261206135504-7a3fb132-layouts-by-screen-shape
### Approach
- **One rule picks the layout.** A pure module, `web/src/lib/layout.js`, holds the design's layout table and returns one of seven layouts: phone upright, phone compact, phone sideways, the "turn your phone upright" notice, tablet upright, the landscape mat, and today's desktop mat.
- **What it measures:** the app shell's own box (visible window less safe-area insets), touch or mouse pointer, and with a mouse the board area's width (the 1600px landscape-mat test). The result is written to the store on every change.
- **What others read:** `app.layout` keeps its phone/tablet/desktop meaning; `app.wide` now means "the board is the landscape mat"; the page exposes `data-layout`.
- **How layouts are built:** CSS grids in the app shell placing the existing Side, Strip, Hand and CounterBar parts in named areas, plus a new PlayerBar for tablet upright, each with its own card-size formula; the fit check counts side-by-side items once per row.

### User decisions recorded in the plan
- On touch the timeline is always a sheet (right sheet on tablets, full screen on phones); "Move timeline below/beside the board" appears in ☰ only with a mouse, and the live-layout criterion's timeline move is tested with a mouse.
- Mouse windows under 640px wide get the new phone board (layout A or its compact form); wider mouse windows are unchanged.

### Milestones and tasks
- **M1:** choose the layout from screen shape and pointer (unbuilt layouts show today's board until built; tablet tests move to the landscape mat); slide the timeline over the board on touch tablets.
- **M2, phones:** phone upright with the menu in the counter bar; compact phone for short screens; phone sideways clear of the notch.
- **M3:** tablet upright.
- **M4, ship:** check every layout against the table and live; What's new entry for the new look and the Duo layouts; re-record baselines and run every suite.
- Layout tasks run one after another because they all edit `App.svelte`, Side and Strip.

### Tasks for a person
None: all nine tasks are agent tasks.

### Out of scope
The website's look (apart from What's new); a board for phones sideways under 400px tall; the hand-as-drawer alternative; a native app or install-as-app; mouse-layout changes beyond narrow mouse windows; a docked timeline on touch; restyling interface parts; new actions, rules or gestures; remembering the timeline sheet's state or any new setting; WebKit in the automated suite; new Playwright projects per Duo size; naming devices in code.

### Drafting assumptions
- On touch the rule measures the whole visible window, with no header subtracted; otherwise 951×669 would become phone sideways and fail the spec's criterion.
- The compact form is chosen from layout A's predicted card size (constants shared with the CSS), never the fitted size, so it can't oscillate.
- Phones keep a `<header>` holding the dot and ☰ (and the turn tag in compact), in the opponent's counter row, or at the top of the right column sideways.
- The four Playwright projects stay: phone (390×844) runs layout A, tablet (1024×768) runs the landscape mat with the sheet; a new layouts spec covers every table row.
- Safe-area insets come from `viewport-fit=cover`; the notch test uses CDP `Emulation.setSafeAreaInsetsOverride` (Chromium 156).
- One page-only open state serves both phone and tablet timeline sheets, starting closed; remembered mouse timeline settings apply only with a mouse.
- Tablet upright's header: mark, game name, branch, Play/Review, connection dot (its "Live" word for screen readers only), warnings count, timeline button and ☰; Reveal all becomes a checkable ☰ item in review mode.
- Tablet upright's player bar is named "<seat> counters" so existing pile test helpers find it.
- The foundation's and restyle's What's new entries are left as they are.
- Open at implementation (implementer stops and asks): layout A constants giving 70px+ at 466×678 and compact at 466×490; 44px targets in the compact counter bar around 375px wide; whether the tablet upright header (669px) and the landscape mat header with Reveal all on touch (951px) fit one row. If Safari's toolbars don't reach the measurement, a `visualViewport` listener is added.

### Project-wide rules
- What's new: one `refresh: false` entry, "The board's new look fits every screen, including the iPhone Duo", closing the new look; the other two entries are untouched.
- `header .dot.on` stays the ready signal; phones keep a `<header>` inside the board.
- `app.layout` keeps its meaning; new `app.shape` and `.app[data-layout]`; `app.wide` means the landscape mat; `app.landscapePhone` is removed.
- On touch the timeline is always a sheet; move items show only with a mouse; remembered `panelAt` is mouse-only.
- The phone Drawer's top is still measured from the board; each phone layout marks the edge (opponent's counter row upright and compact, opponent's Bench row sideways).
- Safe area: `viewport-fit=cover` in `web/index.html`, the app padded by `env(safe-area-inset-*)`, phone sheets, drawers and dialogs padded too.
- Relies on the earlier plans' rules unchanged; does not touch tokens.json's `shadcn` section; no new npm packages.
- Privacy page unchanged; fast iteration; signed-off design wins (tablet tests move to the landscape mat, phone tests to layout A).

### Manual checks
- The four Bench-card success metrics (70px+ Duo folded upright and sideways, 93px+ Duo open upright, 78px+ Duo open sideways) are automated, not manual.
- Design review of every layout against `shadcn-duo/design.md` and its mockups, light and dark, on each mat, at the Duo's four sizes plus an iPad and an iPhone.
- Safari on a real iPhone and iPad (and the Duo where available): rotating, folding and Safari's toolbars switch the layout live; nothing sits under the notch sideways; the hand clears the home indicator; the tablet timeline sheet opens, scrolls and closes by ✕ and by a tap on the board.
- Review of the re-recorded phone and tablet baselines and the new compact, sideways and tablet-upright captures: only the new layouts differ.
