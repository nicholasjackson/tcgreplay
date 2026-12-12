---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Research: 20261206135504-8c5d0aa4-interface-restyle

## Alternatives considered and rejected

- **Build the mouse menu on bits-ui ContextMenu, as the design's table names it.** Rejected as the primitive, kept as the look. Today the popover opens from several gestures, not just a right-click: a right-click on a card, a left click on the deck pile or chip (`web/src/components/Side.svelte:74-82,194-199`), the Pokémon's ⋯ quick button (`Stack.svelte:111`), a tucked strip's right-click (`Stack.svelte:96`), and a pile row's name (`Modal.svelte:192`). A ContextMenu opens only from right-clicking its own Trigger. Its content is `role="menu"`, and the menu model also holds a typed damage stepper, condition toggles and sub-panels (the attack panel, Draw N), which a menu cannot hold accessibly: arrow keys and typeahead act on the menu, not on the input. The spec's acceptance criterion asks for "a popover at the pointer with its sections", and the binding design keeps "the menu model, its renderer and the three containers" as mobile-board describes them. So the mouse container is a bits-ui Popover anchored at the pointer, drawn with the ContextMenu's parts: rows, labels, separators, a destructive item and chevrons, as the mockup (`.spektacular/work/shadcn-redesign/before-after.html` §3) shows.
- **Use the shadcn Sidebar as it ships (collapsible, with its cookie, shortcut and mobile Sheet).** Rejected. Its provider writes a `sidebar_state` cookie whenever it toggles, binds Ctrl/Cmd+B to toggle, and below 768px renders a Sheet instead (REG sidebar). The board's timeline is a grid column or a docked row whose size `fitBoard` and `--main-h` depend on (`App.svelte:470-540`), and on a phone it is a full-screen sheet. The analytics spec fails on any cookie (`web/e2e/analytics.spec.js:170-173`), and a cookie would be a new remembered setting for the privacy page. Chosen instead: the Sidebar added by the CLI and used as `collapsible="none"`, which renders a plain panel and never consults the mobile hook, inside the timeline's existing `<aside>`. The owned code loses the cookie write and the keyboard shortcut, and the theme gains the `sidebar-*` roles it reads.
- **Build the phone drawer from Dialog with the board's own swipe, instead of shadcn-svelte's Drawer (vaul-svelte).** Rejected as the first choice, kept as the fallback. Drawbacks of vaul-svelte: it is `1.0.0-next.7`, unmaintained since 2025-03; it lists bits-ui only as a dev dependency, at v1 (issues #130, #135); and it has open iOS reports (#68, #73, #141). But the spec requires shadcn-svelte's components, and the design names the Drawer with its swipe handle. The plan uses the Drawer, checks right after adding it that it works on bits-ui v2, and STOPs to ask before falling back.
- **Keep the pile views' key strip and add tooltips beside it.** Rejected: the design removes the key ("The key strip goes"), and the spec lists tooltips in place of the key strip as an allowed change.
- **Move the timeline's per-line ▶ and ↺ onto every line in the docked and touch timelines.** Rejected: knowledge `board-mat-display-contents` records that those lines carry no buttons and reveal Play and Rewind when tapped. The spec keeps the timeline's content and behaviour as they are.
- **Hand-write each part's markup with Tailwind classes and skip the ui components.** Rejected: the spec requires shadcn-svelte's components, and the foundation plan's rule is that generic controls come from `ui`.
- **Change the server to send structured warnings so the prize reminder knows its seat.** Rejected: the warning text already names the seat (`internal/game/verbs.go:805`, "Knocked Out: p1 takes 1 prize card for Makuhita."), and `take_prize` with no slot takes that seat's first remaining prize (`internal/webui/actions.go:400`, `internal/game/verbs.go:834-853`). That avoids a protocol change in a restyle.
- **Rename every test hook in one pass.** Rejected: knowledge `board-browser-test-blind-spots` lists names that are part of the test contract (`.line .text`, page-level `.body`), and `header .dot.on` is the suite's ready signal. The spec moves locators to roles and labels "wherever possible". Where no role says what a test needs (the container mode, a line's text), the hook is kept as a data attribute or a class.

## Chosen approach — evidence

- **Menu renderer:** `web/src/components/ActionSheet.svelte:1-300` is the one renderer. It picks `mode` from `pointerType` and `app.layout` (`:16`), pushes a history entry for touch modes (`:39-44`), closes on popstate (`:58-62`), swaps in a panel (`:66-69`) or another menu (`:72-75`), and closes on a header swipe of more than 60px (`:83-87`). The menu model (`web/src/lib/actions.js:269-548`: `handMenu`, `stackMenu`, `attachmentMenu`, `deckMenu`) is untouched by the restyle. Sections are `{label, items | stepper | toggles, grid, list}`. Items are `{label, detail, cost, icon, thumb, primary, danger, panel, menu, target, opens}`.
- **Panels:** `AttackPanel.svelte` (Stepper, the ×2/−30 toggles, the target with Change ›, the primary button), `CountPanel.svelte` (Stepper, Go), `Stepper.svelte` (−step, a typed field, +step, quick additions). The design gives Stepper as a ButtonGroup around an Input, and the toggles as a ToggleGroup.
- **Target banner:** `TargetBanner.svelte` (`role="region"`, `aria-label="Choose a target"`, `aria-live="polite"`) and `lib/target.js:36-47`. Clicks inside `.target-banner` pass through target mode, so that class stays on the Alert.
- **☰ menu:** `App.svelte:378-443`, a hand-built `.dropdown` with `role="menu"`, `menuitem` buttons, checkbox labels (Prize reminders, Autoplay, plus the phone's Review mode and Reveal all), radio groups "Interface" and "Mat", a phone-only branch `<select>` and the warnings list. "Move timeline … the board" shows only while the timeline is open (`:405-410`).
- **Toasts:** `lib/store.svelte.js:186-198` (`toast(text, kind)`, TTLs of 7s for errors, 5.5s for warnings and 3.5s for info), `lib/ws.js:96-105` (errors, warnings, the prize-reminder filter), `App.svelte:530-534`, and styles at `:1026-1050` (`pointer-events: none` so a toast never takes a touch meant for the hand).
- **Pile and other views:** `Modal.svelte` (pile, prizes, hand, search, look, deck list, end-of-turn prompt, About). The key strip is at `:181-194`, with `app.actionKey` in `store.svelte.js:77,94,143-150`. Action cells come from `pileCells` and `pileKey` (`actions.js:607-640`). `Zoom.svelte` has an attached card's actions at its foot.
- **Timeline:** `Timeline.svelte` (bare mode `:19`, the turn rail `:83-100`, half headings with Rewind/Play, lines with `.acts` or tap-to-reveal) and `PlaybackBar.svelte` (toolbar "Playback", step/play/next, `.pos`, the scrubber as a native range `aria-label="Position"` over coloured stretches, the speed `<select>`, Go live or Skip to end, the held-moves row with Autoplay).
- **Mat controls:** `CounterBar.svelte` (phone counters: chips that are drop zones via `{@attach pile(...)}`), `Side.svelte` (today's mat chips, landscape piles, prize row, bench zones, the empty `slot-box`), `Strip.svelte:130-175` (Flip coin, Mulligan, I go first, End action, Draw, End turn, effect ×), `Stack.svelte:104-130` (the +n damage badge, mouse-only quick buttons, the readout's HP and `.bar`, the damage `.tag`, the condition `.cond`). Studio sets the tag colours (studio design: damage tag `#FFB4B4` on `#5B1E22`, HP fill `#4ADE80`, Poisoned and Burned in condition colours, other conditions in the mat chip colour), and the tokens exist (`damage-bg`, `damage-ink`, `hp`, `condition-poisoned`, `condition-burned`, `turn-tag-ink`, `brand-navy`).
- **Foundation contract (plan `20261206125626-af9039a7-shadcn-board-and-duo-layouts`):** the `ui` folder, generated `internal/design/shadcn.css` (`--ui-*` raw roles, the `[data-scope='mat']` scope, `@theme inline` with the palette cleared), the board's globals in `@layer base`, `pointer-coarse:` touch sizes from `--touch-target`, the Go palette-class guard over `web/src/lib/components/ui`, and the components already added (breadcrumb, select, tabs, switch, badge, button, tooltip, popover, separator, label). Adding a role is one line in the `shadcn` section of `tokens.json`.
- **Attachments pass through components:** Svelte 5 forwards `{@attach ...}` on a component as a symbol-keyed prop, which shadcn's Button spreads onto its `<button>` with `...restProps`. So the counters' drop-zone attachments keep working on Buttons.
- **Tests that pin behaviour (kept):** sheet.spec (closing with ✕, Escape, Back and a backdrop tap at `:427-448`; a swipe at `:450-459`; the popover at the pointer, `|x−click| ≤ 1`, at `:188-220`; the phone's no-sideways-scroll check at `:129-152`), panels.spec, target.spec, pileactions.spec (cells and grid), timeline.spec (`lineButton`, the toolbar, slider "Position", the speed combobox), rules.spec:70-85 (the prize reminder toast), touch.spec `tooSmall` (`:14-31`), analytics.spec:148-175 (no cookies, only known localStorage keys).
- **Tests that pin the old look (rewritten to the design, convention `signed-off-design-wins`):** menus.spec `expectStudioSheet` (uppercase labels, popover width 264, tablet panel 900×660, the phone's full-screen sheet), the hex `STUDIO` table at `menus.spec.js:10-21`, `mat.spec.js:182-298` hex tables, pileactions.spec key tests `:134-166,182-199`, touch.spec `:181-193` (the modal's close is an icon on touch and the word with a mouse).

## Files examined

- tcgreplay:web/src/App.svelte:1-560 — the ☰ dropdown, the warnings snippet, toasts, the timeline aside, the overlay, `fitBoard`/`measureMain`; styles `:560-1068` (dropdown `:313-351`, toasts `:1026-1050`, the coarse block `:1056-1067`).
- tcgreplay:web/src/components/ActionSheet.svelte:1-525 — the three containers, history, swipe, sections, items, the thumb, and per-mode styles.
- tcgreplay:web/src/components/AttackPanel.svelte:1-212 — the attack panel.
- tcgreplay:web/src/components/CountPanel.svelte, Stepper.svelte — Draw N, Look at top N, the stepper.
- tcgreplay:web/src/components/TargetBanner.svelte; web/src/lib/target.js — the banner and the capture-phase click, contextmenu and Escape handlers.
- tcgreplay:web/src/components/Modal.svelte:1-602 — every view, the key strip, action cells (`.pab`), header buttons (`.hb`), the preview.
- tcgreplay:web/src/components/Zoom.svelte — the card view, an attached card's foot actions.
- tcgreplay:web/src/components/Timeline.svelte, PlaybackBar.svelte — timeline lines, headings, rail, playback toolbar.
- tcgreplay:web/src/components/CounterBar.svelte, Side.svelte, Strip.svelte, Stack.svelte — mat controls, tags, HP bar, zones.
- tcgreplay:web/src/components/Icon.svelte — the hand-drawn icons (replaced by Lucide).
- tcgreplay:web/src/lib/store.svelte.js:36-198 — `layout` (`:101-111`), `openSheet` (`:127-130`), `setActionKey`, `toast`.
- tcgreplay:web/src/lib/ws.js:40-114 — `act()` errors and warnings as toasts, the prize-reminder filter.
- tcgreplay:web/src/lib/actions.js:269-660 — the menu builders, `deckMenu`, `pileCells`, `pileKey`, `endTurn` (prize-reminder `ignore_prizes`).
- tcgreplay:internal/game/verbs.go:805,834-853 — the prize-reminder text; `TakePrize` with slot < 0.
- tcgreplay:internal/webui/actions.go:185-192,399-400 — `take_prize` allowed while the opponent acts; slot defaults to -1.
- tcgreplay:internal/design/scan.go — the stray-value scanner reads style blocks and attributes, not `class=`.
- tcgreplay:internal/design/tokens.json (names) — the tokens the tags, HP bar and toasts need.
- tcgreplay:site/src/pages/privacy.astro:108-109 — "seven display settings … whether the key to the action buttons shows".
- tcgreplay:web/e2e/*.spec.js, fixtures.js — the locator inventory (summarised in context.md per task).
- tcgreplay:web/playwright.config.js — phone 390×844 and tablet 1024×768 in Chromium touch, desktop 1440×900, wide 2560×1440; screenshot `maxDiffPixelRatio: 0.002`.
- tcgreplay:.spektacular/work/shadcn-redesign/before-after.html §2-9 — the mockups for the ☰ menu, the mouse menu, the attack panel, the tablet dialog, the phone drawer (top at 96px of 844), the timeline, the pile view and the turn strip with a toast.

## External references

Read by a research agent from the sources: shallow clones of huntabyte/shadcn-svelte (main, 2026-11-30) and huntabyte/bits-ui (2.24.0), the registry JSON that CLI 1.8.2 downloads (`https://shadcn-svelte.com/registry/styles/vega/<name>.json`), and the npm tarballs of svelte-sonner 1.2.3 and vaul-svelte 1.0.0-next.7.

- **CLI 1.8.2 registry style "vega"** (https://shadcn-svelte.com/registry/styles/vega/) — the style the CLI fetches. Its palette classes are `bg-black/10` on the dialog, sheet and drawer overlays and `bg-white` on the slider thumb. Destructive uses `bg-destructive/10 text-destructive`, with no `text-white`. The foundation's palette guard catches the two that remain.
- **bits-ui Popover** (https://bits-ui.com/docs/components/popover) — `customAnchor` (selector, element or `{getBoundingClientRect}`) is documented. `bind:open` works with no Trigger. Content is `role="dialog"` (no `aria-modal`). `trapFocus` defaults to true. Escape and an outside interaction close it (`interactOutsideBehavior`). This is how the mouse menu opens at the pointer from any gesture.
- **bits-ui ContextMenu / Menu** (https://bits-ui.com/docs/components/context-menu, `bits/menu/menu.svelte.ts`) — content is `role="menu"`. Its keydown handler takes arrows, Home, End and typeahead from inside any child input. It anchors to the trigger's last right-click or long-press. That is why the menu primitive is not used for the card menus.
- **bits-ui DropdownMenu** (https://bits-ui.com/docs/components/dropdown-menu, REG dropdown-menu) — CheckboxItem is `menuitemcheckbox` and RadioItem is `menuitemradio`, both with `aria-checked`. SubTrigger has `aria-haspopup="menu"`. The shadcn wrappers set `closeOnSelect=false` on CheckboxItem and RadioItem. The shadcn `Label` is a plain div; use `GroupHeading` in a Group for a named group. The Trigger's `child` snippet keeps the ☰ button's own attributes.
- **bits-ui Dialog / shadcn dialog** (REG dialog) — `role="dialog"` with `aria-modal="true"`, labelled by Dialog.Title. Ships an X with an sr-only "Close" (`showCloseButton`). Overlay `bg-black/10`.
- **shadcn-svelte Drawer** (https://shadcn-svelte.com/docs/components/drawer) — vaul-svelte@1.0.0-next.7 (peer svelte ^5, deps runed and svelte-toolbelt). Props: `snapPoints`, `handleOnly` (needs vaul's `Drawer.Handle`; the shadcn wrapper draws a decorative div), `dismissible`, `modal`, `direction`, `shouldScaleBackground` (wrapper default true), `noBodyStyles`. No browser-back handling. Content is a bits Dialog.Content.
- **svelte-sonner 1.2.3 / shadcn sonner** (REG sonner) — the generated `sonner.svelte` imports `mode-watcher`, and the registry installs it. A `theme` prop overrides it. API: `toast(msg, {id, duration, action:{label,onClick}})`, `toast.error/warning/info`, `toast.dismiss`. The region is `section[aria-live=polite]` with an aria-label. `toastOptions.classes` has per-type classes. Passing `toastOptions` replaces the wrapper's own.
- **bits-ui Slider** (REG slider) — the thumb is `role="slider"` with aria values. `type` is required. The wrapper hard-codes track `bg-muted`, range `bg-primary` and thumb `bg-white`, so a turn-coloured track means editing the owned file.
- **bits-ui ToggleGroup** — `type="multiple"` items are buttons with `aria-pressed`. `type="single"` items are `role="radio"` inside a `group`.
- **button-group, item, field, input-group, kbd, empty, spinner** (https://shadcn-svelte.com/docs/changelog, October 2025) — all present. ButtonGroup and Field are `role="group"`. Item is a div, or the caller's element through `child`.
- **alert** (REG alert) — `role="alert"`, variants default and destructive.
- **scroll-area** (bits-ui ScrollArea) — native scrolling in a Viewport with drawn scrollbars. Scroll code must target the Viewport (`viewportRef`), which wraps children in an extra div.
- **sidebar** (REG sidebar) — needs `Sidebar.Provider`. Writes cookie `sidebar_state` on toggle. Ctrl/Cmd+B shortcut. Mobile Sheet below 768px. `collapsible: offcanvas|icon|none`. Dependencies: is-mobile, input, tooltip, skeleton, separator, button, sheet.
- **progress** — `role="progressbar"`. The indicator is hard-coded `bg-primary` (`[data-slot=progress-indicator]`).
- **tooltip** (https://bits-ui.com/docs/components/tooltip) — never opens on touch (it returns early for `pointerType === "touch"`). That is why touch screens label the pile buttons with words.
- **Svelte 5 attachments on components** (https://svelte.dev/docs/svelte/@attach) — `{@attach}` on a component is passed as a prop and lands on the element the component spreads its rest props onto.

## Prior plans / specs consulted

- Plan `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (plan, context, research) — the foundation this plan builds on, with its decisions taken as settled: `--ui-*` roles in the generated `shadcn.css`, the `data-scope="mat"` scope, `@layer base` for the board's globals, unlayered scoped CSS, touch sizes inside the ui components, components added by the CLI as JavaScript with palette classes replaced (Go guard), exact-pinned dev dependencies, `header .dot.on` kept, and its own header What's new entry.
- Spec `20261206135504-7a3fb132-layouts-by-screen-shape` — read only for scope: layouts, the tablet timeline sheet and Reveal all moving into ☰ are its own, as is the What's new entry for the full look.
- Design `design:shadcn-duo/design.md` (binding), `design:mobile-board/design.md` (containers, the menu model, target mode), `design:studio/design.md` (tag and HP colours, fonts).
- Knowledge (repo `tcgreplay`): conventions `board-never-scrolls`, `fast-design-iteration`, `privacy-page-tracks-outside-services`, `signed-off-design-wins`, `whats-new-entries`; gotchas `shadcn-names-and-css-layers`, `svelte-css-sharp-edges`, `playwright-touch-tests`, `tucked-attachments`, `board-browser-test-blind-spots`, `board-test-server-serves-built-board`, `board-mat-display-contents`, `board-boxes-settle-before-comparing`, `board-card-size-follows-board-area`.

## Open assumptions

- **vaul-svelte 1.0.0-next.7 works with the board's bits-ui v2** at runtime (open, swipe to close, close by ✕ and Escape), with `shouldScaleBackground` off and the board's own history entry for Back. If it does not, STOP and ask before falling back to a bottom Dialog with the board's own swipe.
- **The phone drawer can sit with its top at about 96px of the 844px phone** (the mockup) and scroll inside itself, without vaul fighting the inner scroll. The phone sheet's no-sideways-scroll check still holds.
- **A Popover anchored at a zero-size point at the pointer, with `side="bottom" align="start" sideOffset=0`,** puts its left edge within 1px of the click and its top at or above it, as sheet.spec requires, while collision handling keeps it on screen.
- **Popover focus trapping does not break the mouse menu's stepper input or the attack panel's Change ›,** which hides the container while a target is tapped. `app.sheet.hidden` must keep the popover mounted but hidden, so the attack panel's state survives target mode.
- **The Sidebar with `collapsible="none"` renders no Sheet and needs no cookie** once the owned file's cookie write and shortcut are removed. Its `--sidebar-width` is overridden to fill the board's own timeline column.
- **svelte-sonner can leave a toast without an action free of pointer events** (a class on default, error and warning toasts), so a toast over the phone's hand still never takes a touch, while a toast with an action takes taps on itself only.
- **Mouse control sizes can be held within 4px of today's,** and in practice exactly, so card sizes (`--cw`, `fitBoard`) and the cards, Energy dots, prize pips and mat surface stay pixel-identical. The before-change captures prove or disprove this.
- **Removing `actionKey` needs no migration:** a stale `actionKey` value left in a browser is simply ignored. The analytics, about and timeline allowlists tolerate its absence.
- **No new outside resource:** svelte-sonner, vaul-svelte and the new bits-ui parts are bundled. So the privacy page changes only to drop the action-key setting.

## Drafting assumptions

### Chosen direction: rebuild each part in place from ui components, behind its existing state and menu model (architecture)
- **Decision**: Each of the board's own components keeps its file, state and calls, and is redrawn from shadcn-svelte `ui` components: ActionSheet with its panels, TargetBanner, Modal, Zoom, Timeline, PlaybackBar, CounterBar, Side, Strip and Stack, plus the ☰ menu and toasts in App. Only the design's listed changes alter behaviour.
  - The renderer has three containers: Popover at the pointer with the ContextMenu look, Dialog on a touch tablet, Drawer on a phone.
  - ☰ is a DropdownMenu with a Timeline submenu.
  - Toasts are Sonner, with an action on the prize reminder.
  - Views are Dialogs with Items, ButtonGroups and Tooltips, and no key strip.
  - The timeline is the Sidebar as a fixed panel with ButtonGroup, Select, Slider, ScrollArea and Badges.
  - Mat controls are Buttons, Badges and Progress inside `data-scope="mat"`.
  - Lucide replaces every hand-drawn icon.

  A first task records today's mouse sizes and pictures of the untouched parts. Each part's task moves its own tests to roles and labels. A last task adds the cross-cutting checks and re-records the baselines.
- **Rationale**: The design fixes the components per part. Rebuilding in place keeps the menu model and stores untouched, so behaviour holds by construction. Each diff stays reviewable, and the suite stays green part by part.
- **Rejected**: a big-bang rewrite into new component files (huge diff, tests broken until the end); an extra layer of board composite components (a third tree for little reuse); the stock ContextMenu, collapsible Sidebar or mode-watcher (each breaks a gesture, the no-cookie rule or `data-theme` switching).

### The phone's branch becomes a Branch submenu (architecture)
- **Decision**: In the phone's ☰ menu, the native branch `<select>` becomes a "Branch" submenu of radio items (`name · #head`, in IBM Plex Mono). Choosing one checks it out. The phone's warnings stay as plain text rows at the top of the menu.
- **Rationale**: A Select popup nested inside a DropdownMenu fights the menu's focus and keyboard handling. Radio items are the menu's own idiom for one-of-many.
- **Rejected**: keeping the native select (not a shadcn component); a Select inside the menu.

### The phone's Prizes counter keeps its player tint (architecture)
- **Decision**: The phone's counters are outline Buttons in the mat scope. The Prizes counter keeps its fill in the player's prize colour (`prize-chip-p1` / `prize-chip-p2`), as the iPhone mockup draws it (`.chip.pz`).
- **Rationale**: The tint says whose prizes they are. The design's mockup keeps it, and mat.spec checks it.
- **Rejected**: a plain outline Prizes counter (loses whose it is).

### Lucide icons for the pile actions (architecture)
- **Decision**: The pile cells use Lucide icons: hand → `hand`, bench → `sofa`, attach → `paperclip`, deck top → `arrow-up-to-line`, deck bottom → `arrow-down-to-line`, discard → `trash-2`, Lost Zone → `orbit`, take → `hand-coins`. The menus use `crosshair` for target, `chevron-right`, `x`, `undo-2`, `arrow-down` and `info`, and the timeline `play`, `pause`, `skip-back`, `skip-forward` and `rotate-ccw`. If a name doesn't exist in the installed `@lucide/svelte`, the closest Lucide icon is used and noted in the implementation log for the design review.
- **Rationale**: The design says Lucide replaces the hand-drawn icons. Lucide has no exact bench or spiral, so the nearest shapes are chosen and the maintainer's design review confirms them.
- **Rejected**: keeping the hand-drawn bench and Lost Zone icons (contradicts the design's icon rule).

### Conventions applied (architecture)
- **Decision**: Applied: signed-off-design-wins, board-never-scrolls, whats-new-entries, privacy-page-tracks-outside-services, fast-design-iteration. Not applied: skills-text-and-packaging.
- **Rationale**: The first five bear directly on a visible restyle that removes a remembered setting. No guide or packaging changes.
- **Rejected**: none.

### Take prize reads the seat from the reminder's text (discovery)
- **Decision**: The prize reminder toast is recognised by its warning text, `Knocked Out: <seat> takes N prize card(s) for <name>.` (`internal/game/verbs.go:805`). Its Take prize action sends `take_prize` with no slot, which takes that seat's first remaining prize (`internal/webui/actions.go:400`, `internal/game/verbs.go:840`), passing `seat` when it is not the player's own. The toast keeps the warning's full text.
- **Rationale**: No server change is needed, the existing take_prize rules (including taking a prize late) apply unchanged, and rules.spec already pins the text.
- **Rejected**: a structured warning field from the server (a server and protocol change outside this restyle); opening the prize view instead of taking a card (the spec says the action takes a prize card); splitting the text into a "Knocked Out" title and a shorter line as the mockup draws it (changes content the spec keeps).

### Removing the key strip removes the actionKey setting (discovery)
- **Decision**: With the key strip gone, the `actionKey` setting, its Show the key / Hide key buttons and its localStorage key go too. The privacy page's list of remembered display settings drops from seven to six, and the about and analytics specs' allowlists lose `actionKey`.
- **Rationale**: A setting that no longer does anything should not be stored. The privacy-page convention says the page must list exactly what the board remembers.
- **Rejected**: keeping a dead setting so the privacy page need not change.

### The docked and touch timelines keep tap-to-reveal Play and Rewind (discovery)
- **Decision**: In the timeline docked below the board and the touch timeline beside it ("bare"), lines keep no buttons of their own. Tapping a line still reveals its ▶ Play and ↺ Rewind, now drawn as the design's extra-small ghost icon buttons. Lines elsewhere (the mouse timeline beside the board, the phone's sheet) carry both buttons, as today.
- **Rationale**: The spec keeps the timeline's content and behaviour, and the knowledge entry `board-mat-display-contents` records the bare timeline's tap-to-reveal design. Read this way, "every line has ▶ and ↺" means every line offers both buttons in its timeline. The last line has never had ↺, because rewinding to it changes nothing.
- **Rejected**: putting buttons on every line in the bare timelines (changes behaviour, and contradicts the knowledge entry).

### This spec ships its own What's new entry (discovery)
- **Decision**: One What's new entry describes this spec's player-visible changes: the restyled menus and panels, the phone drawer, the Timeline submenu, pile-view tooltips in place of the key, toasts with Take prize and the restyled mat controls. The entry for the layouts by screen shape stays with that spec.
- **Rationale**: The `whats-new-entries` convention requires an entry in every change players can see, and each merge to main deploys. This spec may ship before the layouts spec.
- **Rejected**: leaving every entry to the layouts spec (this spec would then ship visible changes with no entry).

### The mouse menu is a Popover at the pointer, drawn with the ContextMenu's parts (discovery)
- **Decision**: With a mouse, the card menus open in a bits-ui Popover anchored at the pointer (`customAnchor`, a zero-size point), keeping `role="dialog"` named by the card. Inside, the rows, section labels, separators, the destructive Knock Out, the chevrons and the attack submenu look follow the shadcn ContextMenu, as the mockup (§3) draws it. The attack panel and Draw N / Look at top N open inside the same popover, as today.
- **Rationale**: The spec's acceptance criterion asks for "a popover at the pointer with its sections". The popover opens today from left clicks too (the deck, the ⋯ quick button, a pile row's name), but a ContextMenu opens only from right-clicking its Trigger. The menu model holds a typed damage field, toggles and sub-panels, and a `role="menu"` would take their arrow keys and typeahead. The design keeps the menu model, renderer and containers as mobile-board describes them ("opens at the pointer").
- **Rejected**: bits-ui ContextMenu or DropdownMenu with a custom anchor (menu semantics and keyboard handling break the stepper and toggles, and its `customAnchor` is undocumented for ContextMenu).

### The timeline uses the Sidebar component as a fixed panel, without its cookie or shortcut (discovery)
- **Decision**: The Sidebar is added by the CLI and used with `collapsible="none"` inside the timeline's existing `<aside>` (beside, docked below, or the phone's sheet). The owned sidebar file loses its `sidebar_state` cookie write and its Ctrl/Cmd+B shortcut. Its `sidebar-*` colour roles are added to the token source's `shadcn` section: sidebar ← panel, sidebar-foreground ← ink, sidebar-border ← line, sidebar-accent ← hover, sidebar-accent-foreground ← ink, sidebar-primary ← primary, sidebar-primary-foreground ← on-primary, sidebar-ring ← brand-cyan.
- **Rationale**: This follows the design's "Sidebar (inset)" without a cookie (the analytics spec forbids cookies, and the privacy page would need a new remembered setting) and without a second layout system fighting `fitBoard`. Spec 3 owns the tablet timeline sheet.
- **Rejected**: the stock collapsible Sidebar (cookie, shortcut, a mobile Sheet below 768px); not using the Sidebar at all (strays from the design).

### shadcn-svelte's Drawer (vaul-svelte) for the phone, with a checked fallback (discovery)
- **Decision**: The phone container is shadcn-svelte's Drawer from the bottom with its handle, `shouldScaleBackground` off, its top below the board's top rows (about 96px on a 390×844 phone, as the mockup draws it). The board keeps its own history entry, so Back still closes it, and its own header swipe handler alongside vaul's drag. The components task checks vaul-svelte on bits-ui v2 straight away.
- **Rationale**: The spec requires shadcn-svelte's components, and the design names the Drawer and its swipe handle. vaul-svelte is old and lists bits-ui v1 as a dev dependency, so the risk is checked first, not discovered late.
- **Rejected**: a bottom Dialog with the board's own swipe as the first choice. It is the fallback only, and only after asking.

### Sonner without mode-watcher (discovery)
- **Decision**: The generated `sonner.svelte` loses its `mode-watcher` import. The Toaster takes `theme={app.theme}`, and `mode-watcher` is not installed (or is uninstalled if the CLI adds it).
- **Rationale**: The foundation plan rejected mode-watcher. The board switches themes with `data-theme`.
- **Rejected**: installing mode-watcher for one component.

### Toasts without an action take no touches (discovery)
- **Decision**: Error, warning and info toasts keep `pointer-events: none`, so a toast over the phone's hand never blocks a drag, as today. A toast with an action (the prize reminder) takes taps on itself only, and stays up for the warning's 5.5s. The Toaster stays in the bottom-right corner (full width at the bottom on a phone), and errors and warnings keep Studio's danger and warn colours.
- **Rationale**: The spec keeps toast behaviour apart from adding actions. A toast that must be tapped has to take pointer events.
- **Rejected**: every toast taking pointer events (they would block the hand on a phone); moving toasts to the top (a layout change the design does not make).

### The success metric is enforced by a Go guard (components)
- **Decision**: A design-package test scans the board's own Svelte files (outside `lib/components/ui`) and fails on any native `<button>`, `<select>`, text `<input>` or checkbox, apart from an explicit allowlist of the parts the spec keeps: cards, prize pips, the landscape mat's card piles and the timeline's resize handle. The palette-class guard widens from the `ui` folder to every board component, and also catches arbitrary colour values (`bg-[#…]`) in class lists.
- **Rationale**: The metric ("all interface parts on the component library") becomes a binary, automated check. The stray-value scanner doesn't read `class=` attributes.
- **Rejected**: a manual audit only (not repeatable); counting components in tests (indirect).

### Kept test hooks: data-mode, .line/.line .text, target-banner, header .dot.on (data_structures)
- **Decision**: The card menu's container keeps its `data-mode` attribute, timeline lines keep `.line` and `.line .text`, and the Alert keeps the `target-banner` class. Everything else the tests find moves to roles and accessible names. The `.sheet`, `.item`, `.tog`, `.psum`, `.seg`, `.backdrop`, `.dropdown`, `.toast`, `.key` and `.pab` hooks go with their markup.
- **Rationale**: No ARIA role says which container is open or where a timeline line's text is. `target-banner` is what target mode lets clicks through (`lib/target.js`). Knowledge `board-browser-test-blind-spots` names `.line .text` as part of the test contract.
- **Rejected**: keeping every old class as a hook (keeps tests pinned to old markup, against the spec's "roles and labels"); renaming the line hooks (breaks `timelineLines`, which many specs share).

### Twelve tasks over four milestones, one repo (tasks)
- **Decision**: All twelve tasks are `agent` tasks in `tcgreplay`. The before-change records and the components come first, and both are independent. Each interface part is then its own task, and three closing tasks follow: the cross-cutting checks, What's new, and the baselines with the full suites.
- **Rationale**: Nothing needs secrets, deploys or hardware. The reviews (design, Safari, baseline diffs) are manual items in the Testing Approach, not tasks. Splitting by part keeps each task's specs green on its own and lets independent parts run in parallel.
- **Rejected**: one task per component file (too many cross-file dependencies through `App.svelte`); a human task for the Safari check (reviews are never tasks).

### Phone drawer top measured from the board's first row (tasks)
- **Decision**: The drawer's top is set from the measured bottom of the board's first row (the opponent's counters) into a CSS variable, about 96px on a 390×844 phone, as the mockup shows.
- **Rationale**: The spec's criterion is "the top of the board stays visible". A measured edge holds as the header and rows change size, and the next spec's layouts reuse it.
- **Rejected**: a fixed 96px (breaks when the header or counter row height changes); vaul's default `mt-24`/80vh (does not track the board).

### below-header baseline re-recorded deliberately in the last task (tasks)
- **Decision**: The foundation's below-header screenshot guard is re-recorded on purpose in the final task, with a note in the implementation log. The before-change pictures of cards, Energy dots, prize pips and mat are never re-recorded.
- **Rationale**: That guard proved the foundation left the board alone. This spec restyles the board by design, so it must change. The untouched-parts pictures take over its job for what must stay.
- **Rejected**: deleting the guard (loses a record future work may want); leaving it failing.

### Hidden-container fallback decided by the implementer (open_questions)
- **Decision**: If no bits-ui container can stay mounted and hidden during target mode, the attack panel's state moves into the open sheet. The implementer picks the route and logs it.
- **Rationale**: Either route keeps the behaviour the spec requires (the panel returns after Change ›), so it is not the user's decision.
- **Rejected**: parking it for the user (no user-visible difference).

## Rehydration cues

- `spektacular spec file read 20261206135504-8c5d0aa4-interface-restyle`
- `spektacular design read --data '{"source":"design","path":"shadcn-duo/design.md"}'` and `mobile-board/design.md` (the Containers section)
- `spektacular plan file read 20261206125626-af9039a7-shadcn-board-and-duo-layouts plan` (plus `context` and `research`) — the foundation contract
- `spektacular knowledge read --data '{"tier":"repo","name":"tcgreplay","path":"gotchas/shadcn-names-and-css-layers.md"}'`, and `gotchas/svelte-css-sharp-edges.md`, `gotchas/playwright-touch-tests.md`, `gotchas/board-mat-display-contents.md`
- Re-read `web/src/components/ActionSheet.svelte`, `Modal.svelte`, `Timeline.svelte`, `PlaybackBar.svelte`, `Strip.svelte`, `CounterBar.svelte`, `Side.svelte`, and `web/src/App.svelte` lines 378-443 (☰) and 530-534 (toasts)
- Re-read `web/e2e/menus.spec.js`, `sheet.spec.js`, `touch.spec.js` (`tooSmall`), `pileactions.spec.js`, `timeline.spec.js` (`lineButton`), `rules.spec.js:70-85`, `analytics.spec.js:148-175`
- Mockup `.spektacular/work/shadcn-redesign/before-after.html` §2-9