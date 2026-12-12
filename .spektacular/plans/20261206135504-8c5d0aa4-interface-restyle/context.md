---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Context: 20261206135504-8c5d0aa4-interface-restyle

## Current State Analysis

The plan starts from the board as it will stand once the foundation plan (`20261206125626-af9039a7-shadcn-board-and-duo-layouts`) has landed. That plan is planned but not yet built, so at commit `3c7388a` there is no `web/src/lib/components` folder.
- **From the foundation:** Tailwind v4, shadcn-svelte JS components in `web/src/lib/components/ui/` (breadcrumb, select, tabs, switch, badge, button, tooltip, popover, separator, label), the generated `internal/design/shadcn.css` (`--ui-*` roles, a `[data-scope='mat']` block, `@theme inline` clearing the palette), board globals in `@layer base`, `pointer-coarse:` touch sizes from `--touch-target`, the Go palette-class guard over the ui folder, and the restyled header with `header .dot.on` as the ready signal.
- **Everything below the header is still hand-built Svelte with scoped CSS:**
  - the ☰ dropdown (`web/src/App.svelte:374-443`): `role=menu`, `.menu-check` checkboxes, radiogroups;
  - the card menu renderer with its three modes (`web/src/components/ActionSheet.svelte`), with `Stepper`, `AttackPanel` and `CountPanel`;
  - `TargetBanner.svelte` (`role=region`);
  - `Modal.svelte` and `Zoom.svelte`, with the key strip at `Modal.svelte:174-194` and `app.actionKey` in `web/src/lib/store.svelte.js:77,94,142-150`;
  - `Timeline.svelte` and `PlaybackBar.svelte` (a native range and select);
  - the mat's `CounterBar`, `Side`, `Strip` and `Stack`;
  - the board's own toast list (`store.svelte.js:186-198`, `App.svelte:539-543`, styles `:1026-1050`).
- **Icons** are hand-drawn in `web/src/components/Icon.svelte`.
- **Tests** find most parts by class (`.sheet`, `.item`, `.psum`, `.modal`, `.dropdown`, `.toast`, `.key`, `.pab`) and check colours against hex tables (`web/e2e/menus.spec.js:10-21`, `web/e2e/mat.spec.js`).
- **The prize reminder** is a server warning, "Knocked Out: <seat> takes <n> prize card(s) for <name>." (`internal/game/verbs.go:805`). `take_prize` with no slot takes the seat's first remaining prize (`internal/webui/actions.go:400`, `internal/game/verbs.go:834-853`).

## Per-Task Technical Notes

Line numbers are as of commit `3c7388a`. The foundation plan (`20261206125626-af9039a7-shadcn-board-and-duo-layouts`) lands first and moves `web/src/App.svelte`'s header lines, so re-locate by the quoted markup where numbers have shifted. Every task:
- builds the board first (`cd web && npm run build`; gotcha `board-test-server-serves-built-board`);
- runs only its own specs while iterating (convention `fast-design-iteration`);
- leaves the full suites and the baseline re-record to the last task.

Keep edits to one file to one agent at a time: `App.svelte`, `ActionSheet.svelte` and `Modal.svelte` are each touched by more than one task.

### Task: Record mouse sizes and untouched parts before the restyle

**File changes:**
- `web/e2e/mouse-sizes.spec.js` (new) — desktop and wide projects only (`test.skip(isTouch(testInfo))`).
  - For each control kind, open what shows it, then read `getBoundingClientRect()` width and height. Store them in a `BEFORE` table keyed by `project:kind`, written in after a first run on the unchanged board, with a comment saying they are the pre-shadcn sizes. Then assert `Math.abs(actual - want) <= 4`.
  - Kinds:
    - ☰ menu item ("Deck list") and a checkbox row ("Prize reminders");
    - popover rows (a Pokémon's "Retreat", a Damage stepper button and its field, a condition toggle) — open by right-clicking p1 Active Makuhita (p1-5), as `web/e2e/menus.spec.js:36-42`;
    - the attack panel's ×2 Weakness toggle and primary button;
    - the deck menu's "Draw 1";
    - Draw N's field and Go;
    - the target banner's Cancel (start Attach as `web/e2e/target.spec.js`);
    - a pile view's action cell (`Modal.svelte:200-206`, 36×36 per `pileactions.spec.js:189-201`) and its close;
    - the playback bar's Previous step and Go live, the speed select, a line's Play button and a heading's Rewind (`Timeline.svelte:119-170`);
    - the counters and pile chips (`Side.svelte:192-201`), Flip coin, Draw and End turn (`Strip.svelte:134-157`);
    - the quick damage buttons (`Stack.svelte:107-112`, hover the Active first).
  - Keep locators role-based where today's markup allows. Where it doesn't, use the same accessible names the later tasks keep (names are in context "Data Structures"), so the spec needs no change after the restyle.
- `web/e2e/untouched.spec.js` (new) — every profile.
  - After `settle(page)` (moved to fixtures by the foundation's guard task; if it isn't there yet, import it the same way), take clipped element screenshots:
    - `card-active.png`: p1 Active's card, `region('p1 Active').locator('.main > .card')`;
    - `card-bench.png`: a benched card;
    - `card-hand.png`: one hand card with the pointer parked at (1,1);
    - `energy.png`: the Active readout's `.dots`, after attaching an Energy with `act(page,'move',{iid:'p1-58',to:'active',as:'energy'})` and a reload, as `touch.spec.js:41-42`;
    - `prize-pips.png`: `.prizes .pips` on today's and the landscape mat, the counters' Prizes chip on the phone;
    - `mat-surface.png`: a 120×80 clip of `main` in an area with no controls (the gap between the strip and a Bench, found from their boxes).
  - Record with `--update-snapshots` on the unchanged board, then run twice without it.
- `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/{card-active,card-bench,card-hand,energy,prize-pips,mat-surface}.png` (new).

**Complexity:** Low
**Token estimate:** ~20k tokens
**Agent strategy:** Single agent, sequential execution. Measure first, write the table, then rerun twice.

### Task: Add the interface shadcn components with touch sizes

**File changes:**
- `web/src/lib/components/ui/{dropdown-menu,dialog,drawer,sheet,toggle,toggle-group,button-group,input,item,alert,sonner,slider,scroll-area,sidebar,progress}/` (new) — `cd web && npx shadcn-svelte@latest add dropdown-menu dialog drawer sheet toggle toggle-group button-group input item alert sonner slider scroll-area sidebar progress`. The Sidebar pulls in `skeleton`, `is-mobile` (in `$lib/hooks`) and reuses input, tooltip, separator, button and sheet. With `"typescript": false` the CLI writes JS.
- `web/package.json`, `web/package-lock.json` — the CLI adds `svelte-sonner`, `vaul-svelte` (1.0.0-next.7) and `mode-watcher`. Re-pin each with `npm install -E -D` to exact versions, and `npm uninstall mode-watcher`. bits-ui and the others are already present from the foundation.
- `web/src/lib/components/ui/sonner/sonner.svelte` — delete the `mode-watcher` import and `theme={mode.current}`. Accept `theme` as a prop (App passes `app.theme`). Point the wrapper's inline style variables (`--normal-bg`, `--normal-text`, `--normal-border`) at `var(--ui-popover)`, `var(--ui-popover-foreground)` and `var(--ui-border)`, because `@theme inline` emits no `--color-*` custom properties at runtime. Merge the caller's `toastOptions` with the wrapper's own instead of replacing them.
- `web/src/lib/components/ui/sidebar/sidebar-provider.svelte` (and wherever the CLI puts `setOpen` and the `<svelte:window onkeydown>` Ctrl/Cmd+B handler) — remove the `document.cookie = …sidebar_state…` line and the keyboard shortcut. `web/e2e/analytics.spec.js:170-173` fails on any cookie.
- `web/src/lib/components/ui/drawer/drawer.svelte` — default `shouldScaleBackground` to `false`. Keep the decorative handle div, and give it `aria-hidden="true"`.
- `web/src/lib/components/ui/{dialog,sheet,drawer}/*-overlay.svelte` — replace `bg-black/10` (vega) with `bg-(--scrim)`, Studio's scrim token, as today's tablet backdrop (`ActionSheet.svelte:230`).
- `web/src/lib/components/ui/slider/slider.svelte` — thumb `bg-white` → `bg-background`. Accept an optional `track` snippet rendered inside the track under the range (the timeline's per-turn stretches), and a `rangeClass`. Under `pointer-coarse:` give the thumb a transparent 44px box (`pointer-coarse:size-(--touch-target)` with the visible dot drawn by a `before:` pseudo-element), so the thumb element itself measures 44×44.
- `web/src/lib/components/ui/progress/progress.svelte` — accept an `indicatorClass` prop merged with `cn()` over the hard-coded `bg-primary`, so the HP bar can pass `bg-(--hp)`.
- `web/src/lib/components/ui/dropdown-menu/dropdown-menu-{item,checkbox-item,radio-item,sub-trigger}.svelte` — add `pointer-coarse:min-h-(--touch-target)`.
- `web/src/lib/components/ui/toggle/toggle.svelte` (`toggleVariants`) and `toggle-group/toggle-group-item.svelte` — `pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)`.
- `web/src/lib/components/ui/input/input.svelte` — `pointer-coarse:h-(--touch-target)`.
- `web/src/lib/components/ui/dialog/dialog-content.svelte`, `sheet/sheet-content.svelte` — the close X: `pointer-coarse:size-(--touch-target)`.
- `web/src/lib/components/ui/button/button.svelte` — the foundation already gives every size `pointer-coarse:min-h` and icon sizes `min-w`. Confirm `icon-xs` and `xs` (used by the timeline lines) get both.
- `web/src/lib/components/ui/**` — grep for palette classes (`white`, `black`, `gray-`, `zinc-`, `neutral-`, `slate-`, `red-` …) and replace each with a role class.
- `internal/design/tokens.json` (the `shadcn` section the foundation adds) — add `sidebar` ← `{panel}`, `sidebar-foreground` ← `{ink}`, `sidebar-border` ← `{line}`, `sidebar-accent` ← `{hover}`, `sidebar-accent-foreground` ← `{ink}`, `sidebar-primary` ← `{primary}`, `sidebar-primary-foreground` ← `{on-primary}` and `sidebar-ring` ← `{brand-cyan}`, with mat values following the foundation's mat mapping (`sidebar` ← `{mat-zone}`, `-foreground` ← `{mat-ink}`, `-border` ← `{mat-slot-line}`, `-accent` ← `{mat-chip}`, `-primary` ← `{accent}`, `-primary-foreground` ← `{on-accent}`). Then `go generate ./internal/design` to regenerate `internal/design/shadcn.css`.
- `internal/design/shadcn_test.go` (foundation) — add the eight roles to `TestShadcnMatchesDesign`'s table.
- `internal/design/ui_test.go` (the foundation's palette guard) — widen the walk from `web/src/lib/components/ui` to all of `web/src` (`.svelte` and `.js`). Add a pattern for arbitrary colour values in class lists: `\b(?:bg|text|border|ring|fill|stroke|outline|shadow|from|to|via)-\[(?:#|rgb|hsl|oklch)`.
- `web/src/App.svelte` — mount `<Toaster theme={app.theme} />` from `$lib/components/ui/sonner/index.js` once, beside the existing `.toasts` (removed in the toasts task), so the next tasks can use it.

**Risk check (do this straight after the add):** build, then in a scratch spec or the dev server at 390×844 with touch, open a `Drawer.Root` with a `Drawer.Content`, close it with its close button, with Escape and with a CDP touch swipe down (`touchStart` from `web/e2e/fixtures.js:87`). If vaul-svelte throws or misbehaves on bits-ui v2, STOP and ask (Open Questions). Do not quietly swap in another drawer.

**Complexity:** Medium
**Token estimate:** ~45k tokens
**Agent strategy:** 2-3 parallel agents for independent changes: one adds the components and edits the ui files (sequential within the ui folder), one does the token roles, regeneration and Go guards, and one runs the drawer risk check once the components exist.

### Task: Rebuild the board menu with a Timeline submenu

**File changes:**
- `web/src/App.svelte:374-443` (the `.more` block) — replace with a `DropdownMenu.Root bind:open={menuOpen}`:
  - **Trigger:** `DropdownMenu.Trigger` with a `child` snippet rendering the foundation's ☰ `Button` (variant outline, icon, `aria-label="Menu"`, Lucide `menu` and the phone's warnings count badge), so "Menu" stays its name.
  - **Phone part (`{#if snap && phone}`):**
    - a `DropdownMenu.Label` with `snap.game`;
    - the warnings as plain `div.warning` rows (not items);
    - a `DropdownMenu.Sub` "Branch" (`git-branch` icon) whose `SubContent` holds a `DropdownMenu.RadioGroup value={snap.branch} onValueChange={(b) => act('checkout', {branch: b})}` with one `RadioItem` per branch (`{name} · #{head}`, `font-mono`);
    - `CheckboxItem`s "Review mode" (`checked={review}`, `onCheckedChange={(c) => act('set_mode', {mode: c ? 'review' : 'play'})}`) and "Reveal all" (review only, `act('set_reveal', {reveal: c})`);
    - a `Separator`.
  - **Common part:**
    - `Item` "Deck list" (`list` icon, `title` kept) → `openDeckList(app.human)`.
    - **Timeline:** on a phone, `Item` "Show timeline" → `timelineOpen = true`. Otherwise `DropdownMenu.Sub` with `SubTrigger` "Timeline" (`panel-right` icon) and a `SubContent` holding `Item` "{Hide|Show} timeline" (`eye-off` / `eye`) and, while `app.panelOpen`, `Item` "Move timeline {below|beside} the board" (`panel-bottom` / `panel-right`) → `setPanelAt(...)`. Names are unchanged from today (`App.svelte:401-410`), so desktop.spec, no-scroll.spec, wide.spec and phone.spec find them by role once the submenu is open.
    - **Settings:** `CheckboxItem` "Prize reminders" (title kept) → `setPrizeReminders`, and `CheckboxItem` "Autoplay {assistant}'s moves" → `setAutoplay`.
    - **Interface:** `DropdownMenu.Group` with `GroupHeading` "Interface" and a `RadioGroup value={app.theme} onValueChange={setTheme}` of `RadioItem` "Light" and "Dark".
    - **Mat:** the same shape for "Mat" with `MATS` (`setMat`).
    - `Item` "About tcgreplay" (`info`).
    - If `app.account`: a `Label` with the account (title kept), then the sign-out form with `Item` "Sign out" rendering a submit button via `child`.
- `web/src/App.svelte:223-235` — `menu(run)` stays. `setMode(ev)` and `setReveal(ev)` gain checked-value versions; the foundation already made `setReveal(checked)`. The window Escape handler (`App.svelte:304`) stops touching `menuOpen`, since the DropdownMenu handles its own Escape.
- `web/src/App.svelte:872-912` (styles `.dropdown`, `.menu-check`, `.sep`, `.menu-group`, `.menu-label`) and `:711` (`.app.phone .dropdown`) — delete. Keep a small `.warning` style for the phone's warning rows (warn tokens).
- **Tests moved to roles:**
  - `web/e2e/themes.spec.js:41-44` — `getByRole('menuitemradio', {name})`, and the menu open or closed by `getByRole('menu')`.
  - `web/e2e/about.spec.js:69` — `.dropdown` → `getByRole('menu')` count 0.
  - `web/e2e/rules.spec.js:77` — `getByRole('menuitemcheckbox', {name: 'Prize reminders'}).click()`.
  - `web/e2e/desktop.spec.js:50-58,140-150`, `web/e2e/no-scroll.spec.js:54-55`, `web/e2e/wide.spec.js:180-186,371`, `web/e2e/phone.spec.js:396-399,432` and `web/e2e/timeline.spec.js:341` — open "Timeline" (`getByRole('menuitem', {name: 'Timeline'})`, hover or click) before the timeline items. Add a helper `timelineItem(page, name, testInfo)` in `web/e2e/fixtures.js`.
  - `web/e2e/phone.spec.js:261-292,392-399` and `web/e2e/touch.spec.js:93-94,120-125` — branch via the Branch submenu (`menuitemradio` `/^main/`), Review mode and Reveal all via `menuitemcheckbox`, `.dropdown` → `getByRole('menu')`, `label.branch` → the Branch submenu.
  - `web/e2e/drag.spec.js:298-302` — the phone warnings in ☰: `getByRole('menu').locator('.warning')`, closed with Escape instead of `.more .backdrop`.
  - `web/e2e/account.spec.js:17,25,32` — `header .account[title]` → `getByRole('menu').getByText(account)` with its title.
  - `web/e2e/analytics.spec.js` phone path — the branch via the submenu.
- `web/e2e/menu.spec.js` (new, or a section of `web/e2e/header.spec.js`) — the ☰ checks from the Testing Approach:
  - checkbox and radio roles with `aria-checked`;
  - the Timeline submenu's items and their effects;
  - the phone's Branch submenu checking out a second branch (made with `act(page,'rewind',{event, name:'other-line'})` as `analytics.spec.js:112-113`);
  - 44px items on touch.

**Complexity:** Medium
**Token estimate:** ~40k tokens
**Agent strategy:** 2-3 parallel agents for independent changes: one rewrites the menu in `App.svelte`, and one or two move the specs listed above. Integrate, then run the listed specs in all four profiles.

### Task: Rebuild the card menus in their three containers

**File changes:**
- `web/src/components/ActionSheet.svelte:1-88` (script) — keep `s`, `model`, `mode`, `showText`, `panel`, `pushed`, history, `close`, `popstate`, `choose` and the swipe logic.
  - Add `anchor = { getBoundingClientRect: () => DOMRect.fromRect({x: s.x, y: s.y, width: 0, height: 0}) }` for the popover.
  - Remove `el`/`pos` and the clamping effect (`:45-49`); the Popover's collision handling replaces it.
  - Each container's `onOpenChange(false)` calls `close()`, so ✕, Escape, an outside tap, vaul's swipe and Back all clear `app.sheet` once and pop the history entry once (Back goes through `popstate`, which already clears without `history.back()`).
  - Keep the window Escape handler only if the containers don't already close on Escape. Never close twice.
- `web/src/components/ActionSheet.svelte:90-225` (markup) — split into a `{#snippet body()}` and a container switch:
  - **`popover`:** `Popover.Root open onOpenChange` with `Popover.Content customAnchor={anchor} side="bottom" align="start" sideOffset={0} collisionPadding={8} trapFocus={false}`. It has `role="dialog"`, `aria-label={model.title}`, `data-mode="popover"` and the ContextMenu content classes (`bg-popover text-popover-foreground rounded-md border p-1 shadow-md`), a width of `var(--popover-width)` (today 264px) and `max-h-[80vh] overflow-y-auto`. The head shows title, `chain` and a mono summary, with a `Separator`.
  - **`tablet`:** `Dialog.Root open onOpenChange` with `Dialog.Content data-mode="tablet" aria-label={model.title}`. It is a two-column grid: left, the card and `Tabs.Root value={showText ? 'text' : 'card'}` with triggers "Card" and "Text" (named so `button(page,'Card')` becomes `getByRole('tab',{name:'Card'})`); right, `Dialog.Title`, the mono summary, then `body()` scrolling on its own. Size: up to 900px wide and 90vh tall, as mobile-board's tablet panel. The shadcn close X is the "Close" button.
  - **`phone`:** `Drawer.Root open onOpenChange direction="bottom"` with `Drawer.Content data-mode="phone" aria-label={model.title}`, positioned with its top at the bottom of the opponent's counter row. Use `top: var(--drawer-top)`, set from App: the measured bottom of the first board row (`main`'s first child's `getBoundingClientRect().bottom`, about 96px on a 390×844 phone, as the mockup). The `max-h-[80vh] mt-24` defaults are overridden.
    - The header keeps the card (`--cw: 96px`), `h3` title, mono facts, Energy dots, the link `Button` "Card text ›" / "Actions ›" with `aria-expanded`, and the close `Button` "Close" (ghost icon, Lucide `x`).
    - The header keeps `onpointerdown`/`onpointerup` swipe handling (`:83-87`) and `touch-action: none`.
    - The body scrolls inside (`overflow-y-auto`).
  - **`hidden`:** `s.hidden` must keep the container mounted and invisible (the attack panel's Change ›). Pass `open={!s.hidden}` only if unmounting doesn't lose the panel state. Otherwise keep `open` true and hide with a `hidden` class on Content and Overlay, as today (`:236-237`).
  - **`body()`:**
    - each section is a `<section role="group" aria-label={sec.label}>` with a sentence-case label (`text-xs font-medium text-muted-foreground`, no `text-transform`);
    - **`stepper`:** the number control (Stepper, rebuilt below);
    - **`toggles`:** `ToggleGroup.Root type="multiple" value={on labels} onValueChange` → `t.set`, items `size="sm"` keeping text and `aria-pressed`;
    - **`list` (Attached):** `Item.Root` per item with `child` snippet as a `<button>`, the thumb (`:104-117`) as `Item.Media`, label as `Item.Title`, detail as `Item.Description` and a chevron;
    - **other items:** in popover mode, menu rows (`button` with ContextMenu item classes: `flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-sm hover:bg-accent`, destructive rows `text-destructive`, the attack's cost dots and mono damage in a `ml-auto` span, chevron or `crosshair` icon). In the touch modes, `Button` (variant `default` for `item.primary`, `outline` otherwise, a destructive outline for `item.danger`, size `lg` for touch) in the existing wrap/grid rules (phone two per row, attacks stacked from three, conditions three-column grid, Other two-column grid: `:367-387`, ported as Tailwind grid classes or kept scoped).
  - **Icons:** `Icon` → a Lucide lookup `{ close: X, chevron: ChevronRight, target: Crosshair, eye: Eye, text: FileText, … }` in `web/src/lib/icons.js` (new), which `actions.js` item `icon` names resolve through.
- `web/src/components/ActionSheet.svelte:228-525` (styles) — delete chrome and colours. Keep only layout: the tablet grid, the phone header layout, the row wrap/grid rules, the Energy `.dot` colours (Energy dots stay the board's own) and the thumb tile colours.
- `web/src/components/Stepper.svelte` — `ButtonGroup.Root` holding `Button variant="outline"` "−{step}", an `Input inputmode="numeric" aria-label={label} class="font-mono text-center"`, and "+{step}". Quick additions go in a second `ButtonGroup`. Keep the `typed`, `clamp` and Enter-to-blur behaviour. Mono values (`font-mono`). Remove the scoped button and input styles (`:26-55`). The phone attack panel's input needs `w-0 flex-1 min-w-0` in a flex row (gotcha `svelte-css-sharp-edges`).
- `web/src/App.svelte` (the `main` attach area, `:462`) — measure the first board row's bottom into `--drawer-top` on `.app` (a ResizeObserver, like `measureMain`, phone only).
- **Tests moved:**
  - `web/e2e/sheet.spec.js` — `sheet = page.locator('[data-mode]')` (or `getByRole('dialog').and(page.locator('[data-mode]'))`). `menuOf` (`:34-46`) reads groups by role and items by role (`getByRole('button')`, `getByRole('textbox')`). It reads labels via the accessible name, details via `[data-detail]` (add a `data-detail` attribute on the detail span), and target items via the `crosshair` icon's `data-icon="target"` (add it).
  - `web/e2e/sheet.spec.js` (tablet and phone) — Card/Text become tabs (`:59-67`); the tablet's `.side`/`.main` checks (`:154-186`) use `[data-part="card"]` and `[data-part="sections"]` attributes on the two columns.
  - `web/e2e/sheet.spec.js` (phone geometry) — the phone sheet `{0,0,390,844}` (`:139`) becomes "the drawer's top is below the opponent's counters, which stay visible, and its bottom is the screen's bottom".
  - `web/e2e/sheet.spec.js` (popover geometry) — the popover width check (`:213`) becomes the recorded width ±4px.
  - `web/e2e/menus.spec.js:83-131` (`expectStudioSheet`) — rewrite to the shadcn look. Colours come from `getComputedStyle(documentElement).getPropertyValue('--ui-popover')` etc., normalised to hex, instead of the `STUDIO` table (`:10-21`). Labels are not uppercase. Close ≥44 on touch, the tablet dialog over a scrim (`--scrim`), and the selected Card tab in `--ui-primary`/`--ui-primary-foreground`.
  - `web/e2e/menus.spec.js` — `.psum`, `header .sum`, `.facts`, `.item .lbl`, `.item .cost .dot`, `.detail`, `.item .go svg` and `.item .ico svg` move to role names plus the `data-detail`/`data-icon` attributes.
  - `web/e2e/panels.spec.js:9`, `web/e2e/target.spec.js:9`, `web/e2e/rules.spec.js:7`, `web/e2e/attach.spec.js:9,73,147-156` and `web/e2e/pileactions.spec.js:21,219` — the `.sheet` helper → the new `sheet()`. `toHaveClass(/\bsheet\b/)` → `toHaveAttribute('data-mode')`.
  - `web/e2e/fixtures.js:293` (`attached()`) — `.sheet section[aria-label="Attached"]` → `sheet(page).getByRole('group',{name:'Attached'})`.
  - `web/e2e/touch.spec.js:9,47-52` — the new `sheet()`.
  - `web/e2e/touch.spec.js:16` (`tooSmall`) — extend the selector to `[role=menuitem], [role=menuitemcheckbox], [role=menuitemradio], [role=tab], [role=switch], [role=option], [role=slider], [role=combobox]`.
  - `web/e2e/analytics.spec.js:127-130` — the sheet's Close via the new helper.

**Complexity:** High
**Token estimate:** ~80k tokens
**Agent strategy:** Parallel analysis, sequential integration. Three agents draft each container's markup and its spec changes (popover + desktop specs; tablet dialog + tablet specs; phone drawer + phone specs) from the shared body snippet, which one agent writes first. A single integrating agent merges them into `ActionSheet.svelte` (one file) and iterates build → `npx playwright test e2e/sheet.spec.js e2e/menus.spec.js e2e/target.spec.js e2e/attach.spec.js e2e/touch.spec.js e2e/mouse-sizes.spec.js e2e/untouched.spec.js`.

### Task: Rebuild the attack and count panels and the target banner

**File changes:**
- `web/src/components/AttackPanel.svelte:58-100` (markup):
  - **Header:** cost dots, `h2` name and printed damage as `Badge variant="secondary" class="font-mono"`, effect text in `text-muted-foreground`.
  - **No attack data:** the name field as `Input` with a visible label "Attack name".
  - **Damage group:** a `section role="group" aria-label="Damage"` holding `Stepper label="Attack damage"` and `ToggleGroup.Root type="multiple"` with items "×2 Weakness" and "−30 Resistance" (aria-pressed kept).
  - **Target group:** `Item.Root` with the target's card thumb (`Item.Media`), name (`Item.Title`) and place (`Item.Description`, keeping the `.where` text), plus `Button variant="outline" size="sm"` "Change ›" in `Item.Actions`. The KO note `p.ko` becomes `<p data-ko>` in `text-destructive`.
  - **Primary:** a full-width `Button` "Attack {name} for {damage}".
  - The "‹ Actions" back is a ghost `Button` with Lucide `chevron-left` (in ActionSheet's `back()` snippet, `ActionSheet.svelte:119-121`).
- `web/src/components/AttackPanel.svelte:102-212` (styles) — delete control styling. Keep the layout and the Energy dot colours.
- `web/src/components/CountPanel.svelte:25-72` — a group with label, `Stepper`, the mono "{max} in the deck" line (`<p data-left>`) and a full-width `Button` Go. Delete the scoped `.go` and `:global(.sheet.popover)` styles. Popover sizing comes from the container (Button `size="sm"` when `mode === 'popover'`, passed as a prop from ActionSheet).
- `web/src/components/TargetBanner.svelte` — `Alert.Root class="target-banner fixed top-2 left-1/2 -translate-x-1/2 w-[min(560px,calc(100vw-1rem))] z-[35] shadow-lg border-l-4 border-l-primary flex items-center gap-3"`. It holds the card (`size="xs"`), `Alert.Title` (prompt) and `Alert.Description` (hint), and `Button variant="outline"` "Cancel" → `endTarget`. Drop `role="region"`/`aria-label`/`aria-live`: Alert is `role="alert"`. Keep `target-banner` on the root, because `web/src/lib/target.js:40` lets clicks inside it through. Delete the scoped button style.
- **Tests:**
  - `web/e2e/menus.spec.js:30` and `web/e2e/panels.spec.js:49` — banner → `getByRole('alert')`.
  - `web/e2e/target.spec.js:10` — `getByRole('alert').filter({ hasText: … })`.
  - `web/e2e/menus.spec.js:336-342` — colours from `--ui-card`/`--ui-foreground`/`--ui-primary` (left border); Cancel 44px on touch.
  - `web/e2e/menus.spec.js:32,198-199,396-399` and `web/e2e/panels.spec.js` — `p.ko` → `[data-ko]`, `.target .where` → the target item's description, `.left .n` → `[data-left]`.
  - Behaviour assertions unchanged (panels.spec:28-142, target.spec all, menus.spec:363-370).

**Complexity:** Medium
**Token estimate:** ~35k tokens
**Agent strategy:** 2-3 parallel agents for independent changes: the attack panel, the count panel, and the target banner (three files), then one run of panels, menus and target specs in all profiles.

### Task: Move notices to toasts with a Take prize action

**File changes:**
- `web/src/lib/store.svelte.js:186-198` — `toast(text, kind = 'info', action)` calls svelte-sonner's `toast.error(text, opts)`, `toast.warning(text, opts)` or `toast(text, opts)`, with `opts = { duration: {error: 7000, warn: 5500, info: 3500}[kind], action: action && { label: action.label, onClick: action.run }, class: action ? 'has-action' : '' }`. Remove `toastId` and the timers. Remove `toasts: []` from `app` (`:36`).
- `web/src/lib/ws.js:96-105` — for each warning:
  - `const m = /^Knocked Out: (p[12]) takes \d+ prize card/.exec(w)`;
  - if `!app.prizeReminders` and `m`, skip (as today);
  - otherwise `toast(w, 'warn', m ? { label: 'Take prize', run: () => act('take_prize', m[1] === app.human ? {} : { seat: m[1] }) } : undefined)`.

  `take_prize` with no slot takes the seat's first remaining prize (`internal/webui/actions.go:400`, `internal/game/verbs.go:840-845`).
- `web/src/App.svelte:539-543` — remove the `.toasts` block. `web/src/App.svelte:1026-1050` — remove the `.toasts`/`.toast` styles.
- `web/src/App.svelte` (the Toaster mounted by the components task) — `<Toaster theme={app.theme} position="bottom-right" toastOptions={{ classes: { toast: 'board-toast', error: 'toast-error', warning: 'toast-warn' } }} />`. Colour the kinds through Sonner's own variables on the Toaster's `style` (not `@layer base` rules, which lose to Sonner's styles): `--error-bg`/`--error-border`/`--error-text` ← `--danger-bg`/`--danger-line`/`--danger`, and `--warning-bg`/`--warning-border`/`--warning-text` ← `--warn-bg`/`--warn-line`/`--warn-ink`. In `web/src/app.css`, Make `[data-sonner-toast]:not(.has-action) { pointer-events: none }`, so a toast never takes a touch unless it has an action (today's rule, `App.svelte:1035-1037`).
- **Tests:**
  - `web/e2e/rules.spec.js:72-84` — `toasts = page.locator('[data-sonner-toast]')`. Add: with reminders on, `toasts.getByRole('button', {name: 'Take prize'})` is clicked or tapped, then `expect.poll` p1's hand count grows by one and prizes_left drops by one (read via the counters or `act(page,'get_state')`-style state as `fixtures.js` already does).
  - `web/e2e/analytics.spec.js:190-191` — `.toast.error` → `[data-sonner-toast][data-type="error"]`.
  - `web/e2e/toasts.spec.js` (new) — a failed action (e.g. `act` of an illegal move from the page, or a take_prize with no prizes) shows one error toast in `--danger` colours. A warning shows a warning toast. A plain toast lets a tap through (`elementFromPoint` at its centre is not inside it). The theme follows `data-theme`.

**Complexity:** Medium
**Token estimate:** ~30k tokens
**Agent strategy:** Single agent, sequential execution (store, ws, App, specs are one chain).

### Task: Rebuild the pile views and card view as dialogs without the key strip

**File changes:**
- `web/src/components/Modal.svelte:256-350` (the `{#if m}` block):
  - Replace `.backdrop` + `.modal` with `Dialog.Root open={!!m} onOpenChange={(o) => !o && close()}` and `Dialog.Content`. Keep the `data-kind={m.kind}` attribute.
  - **Title:** `Dialog.Title` with the existing heading words. For pile views, the count is in a `Badge variant="secondary" class="font-mono"`.
  - **Close:** the shadcn close X everywhere ("Close"). Search and look keep an outline `Button` "Done" in the header (the shuffle-on-close effect at `:51-62` keeps working for any close).
  - **Phone:** the dialog fills the screen (`pointer-coarse:` and phone classes), as today.
- `web/src/components/Modal.svelte:174-194` — delete the `keyButton` and `key` snippets and every `{@render key(...)}` and `{@render keyButton()}`.
- `web/src/components/Modal.svelte:195-210` (`row` snippet) — `Item.Root role="listitem"` holding:
  - `Item.Media` with the card (`size="xs"`, unchanged);
  - `Item.Content` with a `Button variant="link"` (`.ptxt` behaviour, opening the card's menu), its name (`Item.Title`) and category with position (`Item.Description`, mono position);
  - `Item.Actions` holding `role="group" aria-label={card name}` with two `ButtonGroup`s. Cells are grouped as the design's mockup: hand, bench, attach | deck top or bottom, discard, lost.
  - **Each cell:** `Button variant="outline" size="icon"` with the Lucide icon, `aria-label={k.name}`, and `disabled` with `title={k.reason}` when it can't act.
  - **Mouse:** wrap each enabled cell in `Tooltip.Root` / `Tooltip.Trigger child` / `Tooltip.Content` {k.name}. A disabled cell keeps its reason as a Tooltip.
  - **Touch (`app.layout !== 'desktop'`):** each cell is `Button variant="outline"` with the icon and the word (`k.word`, from `pileKey`'s words), at 44px. On a phone the two groups wrap under the name as a three-column grid (keep no sideways scroll).
- `web/src/components/Modal.svelte` (prizes, hand, deck list, end-of-turn, About) — the same Dialog shell. The prize take button becomes `Button variant="outline" size="icon"` with Lucide `hand-coins` (name kept: "Take this prize into your hand"). The deck list's filter `Input` and "Which cards to show" `Select`, the search form's `Input` and the Filter icon `Button`, the Shuffle `Button` with Lucide `shuffle`, and Refresh become ui components. The deck list's place tags become `Badge`.
- `web/src/components/Modal.svelte:352-602` (styles) — delete chrome, colours, `.key*`, `.hb`, `.pab` and `.x`. Keep the grids and the preview layout.
- `web/src/components/Zoom.svelte:43-100` — `Dialog.Root`/`Dialog.Content` with the `zoom` class and `aria-label={card.name}` kept (images.spec, sheet.spec, target.spec use `.zoom` and the dialog name). The card art stays as is. An attached card's header: `Dialog.Title` and the close X. The foot actions are `Button`s (first `default`, others `outline`). A click outside closes it, as today's backdrop.
- `web/src/lib/store.svelte.js:77,94,142-150` — remove `actionKey`, its load and `setActionKey`.
- `web/src/lib/actions.js:607-640` — `pileKey` stays only as the source of each cell's word for touch labels. Rename it to `pileWords` if nothing else uses it.
- `site/src/pages/privacy.astro:108-109` — "seven display settings (replay speed, autoplay, where the panel sits, prize reminders, the interface theme, the mat and whether the key to the action buttons shows)" → "six display settings (replay speed, autoplay, where the panel sits, prize reminders, the interface theme and the mat)".
- **Tests:**
  - `web/e2e/pileactions.spec.js:134-166` — replace the key tests. With a mouse: hover a cell, and `getByRole('tooltip')` (bits-ui Tooltip content) shows its name. On touch: each cell's accessible name and visible text are its word. localStorage never gets `actionKey`.
  - `web/e2e/pileactions.spec.js:168-201` — cell sizes: mouse 36×36 → the recorded size ±4. Touch ≥44, in two groups. The phone grid of three columns with no sideways scroll.
  - `web/e2e/pileactions.spec.js:9` and every `.modal` locator (`touch.spec.js`, `phone.spec.js`, `menus.spec.js:421-429`, `about.spec.js`, `cards.spec.js`, `images.spec.js`, `wide.spec.js`, `mat.spec.js`, `panels.spec.js:128-129`) — `.modal` → `page.locator('[data-kind]')` or `getByRole('dialog', {name})`. `.modal h2` → the dialog's heading.
  - `web/e2e/touch.spec.js:181-193` — on touch and with a mouse alike the close is the X named "Close". The mouse no longer shows the word, a design change.
  - `web/e2e/about.spec.js:12`, `web/e2e/analytics.spec.js:27` — drop `actionKey` from the allowlists.
  - `web/e2e/drag.spec.js:354-360`, `web/e2e/analytics.spec.js:79-82` — `.backdrop` clicks → a click outside the dialog (`page.mouse.click(5,5)`).

**Complexity:** High
**Token estimate:** ~70k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent drafts the card-list views (pile, search, look, prizes) and the pileactions spec, one the other views (hand, deck list, end-of-turn, About) and Zoom plus their specs, and one the store, privacy and allowlist changes. A single integrator merges `Modal.svelte`, then runs pileactions, touch, about, images, sheet, target and analytics specs.

### Task: Rebuild the timeline and playback controls

**File changes:**
- `web/src/App.svelte:483-530` (the `<aside>`) — inside the aside, `Sidebar.Provider` (open, no cookie) → `Sidebar.Root collapsible="none" class="w-full h-full"` (overrides `--sidebar-width`). It holds `Sidebar.Header` (the playback bar, or the phone's `h2` "Timeline" and the close `Button` "Close the timeline", ghost icon with Lucide `x`) and `Sidebar.Content` (the timeline). Keep `aria-label="Timeline"` on the `<aside>` (complementary), the `sheet` class on the phone's aside (phone.spec reads `aside.sheet`), the grip separator (`:495-506`, its own control, allowlisted) and `.aside-body`. The `dockButton` snippet (`:269-281`) becomes a ghost icon `Button` with Lucide `panel-right`/`panel-bottom`, keeping its aria-label and title.
- `web/src/components/PlaybackBar.svelte:96-145`:
  - **Toolbar:** keep `role="toolbar" aria-label="Playback"`. Previous step, Play/Pause and Next step are a `ButtonGroup` of `Button size="icon"` (outline, the play one `default`) with Lucide `skip-back`, `play`/`pause`, `skip-forward`, aria-labels and titles kept.
  - **Position:** `.pos` in `font-mono`, with `data-pos` added.
  - **Speed:** a `Select` (`type="single"`, `value={String(app.replaySpeed)}`, `onValueChange={(v) => setSpeed(Number(v))}`) whose trigger is named "Speed" (`aria-label`), so `getByRole('combobox')` in the toolbar still finds it.
  - **Go live / Skip to end:** `Button variant="outline" size="sm"`.
  - **Held row:** the Autoplay checkbox becomes `Switch` + `Label` "Autoplay" (Playwright `setChecked` works on `role=switch`).
  - **Scrubber:** `Slider type="single" min=0 max={stops-1} value={index}` with the thumb's `aria-label="Position"` and `aria-valuetext`. `onValueChange` → `seekEvent(..., false)`, `onValueCommit` → `seekEvent(..., true)`. The `track` snippet draws today's `.stretches` (`:62-64`) with the same per-turn token colours (`--scrub-p1`, `--scrub-p2`, `--scrub-setup`, primary for "now").
- `web/src/components/PlaybackBar.svelte:148-242` — delete control chrome. Keep the layout per `where` (`side`, `dock`, `overlay`), the overlay's panel look via `bg-card border rounded-lg shadow`, and the stretch colours.
- `web/src/components/Timeline.svelte:83-170` (markup):
  - **Rail:** buttons → `Button variant="ghost" size="icon-xs"` with the seat dot, aria-labels kept.
  - **Headings:** `h3` with `Badge` (`T{turn}` in `font-mono`, or "Setup"), seat dot and name, then `Button variant="ghost" size="sm"` "Rewind" (`rotate-ccw`) and "Play" (`play`), aria-labels and titles kept, `.head-btn` class dropped.
  - **Lines (not bare):** `.acts` → two `Button variant="ghost" size="icon-xs"` (`play`, `rotate-ccw`), aria-labels and titles kept.
  - **Lines (bare):** the `role="button"` row stays (a line, not a control: allowlisted). The revealed actions are `Button variant="ghost" size="sm"` "Play"/"Rewind".
  - Keep `.line`, `.line.now`, `.line .text`, `.id`, `.words` and `.row` (test contract, knowledge `board-browser-test-blind-spots`).
- `web/src/components/Timeline.svelte:51-66` — the list becomes `ScrollArea.Root` with `bind:viewportRef={list}`, and the viewport keeps the `timeline` class (screenshots.spec `settle` and timeline.spec read `.timeline`'s `scrollTop`). The `scrollIntoView` and `scrollTo` calls already target `list`, now the viewport.
- `web/src/components/Timeline.svelte:186-325` — delete button chrome and the hand-drawn icon snippets (`:72-77`). Keep the type sizes (`--fs-grow-*`, desktop.spec:70-99), the line states and the sticky headings.
- **Tests:**
  - `web/e2e/timeline.spec.js:241-277` — `.acts button` → the line's `getByRole('button', {name: /^Play from #/})`. `.head-btn` → heading buttons by name. `h3 .rw` → the icon (`touch.spec.js:111`) dropped for a name check. Sizes ≥43.5 on touch, recorded ±4 with a mouse.
  - `web/e2e/timeline.spec.js:166` — `.pos` → `[data-pos]`.
  - `web/e2e/timeline.spec.js:325-326` — slider and combobox roles unchanged. Add: choosing "2×" in the speed select stores `replaySpeed` 2.
  - `web/e2e/desktop.spec.js:18-19,60-66` — `.overlay .bar` → `getByRole('toolbar', {name: 'Playback'})` inside `.overlay`.
  - `web/e2e/touch.spec.js:100-131`, `web/e2e/phone.spec.js:442-462` — locators by name.

**Complexity:** High
**Token estimate:** ~60k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent drafts `PlaybackBar.svelte` with its slider track, one `Timeline.svelte` with the ScrollArea, and one the aside in `App.svelte` and the spec moves. Integrate sequentially, then run timeline, desktop, touch, phone, no-scroll, screenshots (compare only) and mouse-sizes specs.

### Task: Restyle the controls on the mat

**File changes:**
- `web/src/App.svelte:462` (`<main>`) — add `data-scope="mat"`, so every control on the board takes the mat scope (`--ui-card` ← mat zone, `--ui-secondary` ← chip, `--ui-primary` ← `--accent`). The landing and notice text in `main` keeps the mat's ink as today.
- `web/src/components/CounterBar.svelte:21-43` — each `.chip` → `Button variant="outline"` with `{@attach pile(...)}` passed through (Svelte forwards attachments via rest props), the label `small` and the count in `font-mono`, and names kept ("Hand 6" via `aria-label`, others via text `Deck 40`). The Prizes counter keeps its fill `bg-(--prize-chip-p1|p2)` and border. Styles (`:45-81`): keep the row layout. Drop the chip chrome but keep the heights and gaps measured in the before table.
- `web/src/components/Side.svelte:190-201` — today's-mat pile chips → `Button variant="outline" size="sm"` (`.chip`/`.pile` classes kept only if `fixtures.js:203` still needs them; prefer moving `pile()` to `getByRole('button', {name: /^Deck /})` within the side region). The prize row's `.count` → `Button variant="ghost" size="sm"` (`font-mono`). `button.pips` on a tablet → `Button variant="ghost"` holding the unchanged pips. The pips themselves (`.pip`/`.prize`) are unchanged.
- `web/src/components/Side.svelte:236-450` (styles):
  - `.zone` gains `border: 1px solid var(--ui-border)` (the mat scope's `mat-slot-line`). Keep the box size: use `box-shadow: inset 0 0 0 1px` or `outline`, so the hairline adds no height (board-never-scrolls).
  - Delete `.chip` chrome (`:358-373`, `:416-425`) but keep min-heights and paddings that match the before table.
  - `.slot-box` (`:393-399`) → a dashed outline (`outline: 1px dashed var(--ui-border)` inset), same size.
- `web/src/components/Stack.svelte` (Bench and Active slot styles, `:146-330`):
  - empty Bench slot (`.slot.empty`, `:214-219`) → a dashed outline instead of the inset solid line, same box;
  - the Active panel (`.slot.active`, `:307-316`) keeps its `inset 0 0 0 1.5px var(--seat-c)` ring;
  - the readout `.bar` (`:340`) → `Progress value={pct} class="h-[max(6px,0.5em)] bg-(--mat-track)" indicatorClass="bg-(--hp)"`;
  - `.tag` (`:125`) → `Badge class="font-mono bg-(--damage-bg) text-(--damage-ink) border-0"`;
  - `.cond` (`:126`) → `Badge`, with Poisoned/Burned `bg-(--condition-poisoned|burned)` and white text from `--glyph-ink`, the others `variant="secondary"` (mat chip);
  - the `.dmg` +n badge (`:105`) → `Badge` in damage colours with `title` kept;
  - the quick buttons (`:107-112`) → `Button variant="secondary" size="xs"` (Lucide `minus`, text "+10", "+50", Lucide `ellipsis` for More, titles kept).

  Keep `.hpleft`, `.readout`, `.dots` and `.card` untouched.
- `web/src/components/Strip.svelte:96,124-128` — the turn `.tag` → `Badge class="font-mono bg-(--brand-navy) text-(--turn-tag-ink)"` (Studio's turn tag colours, mat.spec checks them).
- `web/src/components/Strip.svelte:130-174`:
  - Flip coin → `Button variant="secondary"` with Lucide `coins` (or `circle-dot`) and the mono result, aria-label kept.
  - Mulligan and "{assistant} goes first" → `variant="secondary"`, "I go first" → `default`.
  - End action and Draw → `secondary`.
  - End turn → `default`, the primary role, which is `--accent` in the mat scope.
  - The effect × → `Button variant="ghost" size="icon-xs"` with Lucide `x`, aria-label kept.
- `web/src/components/Strip.svelte:179-405` — delete button chrome (`:274-292`, `:397-403`). Keep the layout, sizes from the before table and the strip panel gaining the hairline border (`box-shadow: inset 0 0 0 1px var(--ui-border)`).
- **Tests:**
  - `web/e2e/mat.spec.js:182-298` — `painted()` reads expected colours from the page's own tokens and `--ui-*` roles (no hex tables). Locators: `.strip button.primary` → `getByRole('button', {name: 'End turn'})`, `.readout .tag` → the damage Badge (`[data-slot=badge]` in the readout), `.bar span` → `getByRole('progressbar')`'s indicator. Add the dashed empty Bench and the hairline zone border.
  - `web/e2e/phone.spec.js`, `web/e2e/wide.spec.js`, `web/e2e/drag.spec.js:148-196` (drop zones on counters) — locators by role. Drop onto the counter buttons still works.
  - `web/e2e/fixtures.js:203-209` (`pile`, `pileLabel`) — role-based if the classes go.
  - `web/e2e/untouched.spec.js` and `web/e2e/mouse-sizes.spec.js` — must still pass unchanged.

**Complexity:** High
**Token estimate:** ~60k tokens
**Agent strategy:** Parallel analysis, sequential integration. One agent takes `CounterBar` and `Side`, one `Stack`, one `Strip`. Then an integrating agent moves `mat.spec.js` and the fixtures and runs mat, wide, phone, drag, no-scroll, untouched and mouse-sizes specs in all profiles.

### Task: Check control consistency and theme colours across the board

**File changes:**
- `web/e2e/consistency.spec.js` (new):
  - For each kind, collect every visible instance across the board with the ☰ menu, a card menu, a pile view and the timeline open in turn. Kinds: `[data-slot=button][data-variant=X][data-size=Y]` (add `data-variant`/`data-size` attributes in `button.svelte` if the CLI's Button lacks them), `[data-slot=select-trigger]`, `[data-slot=toggle]`/`toggle-group-item`, `[role=tab]`, `[role=menuitem]`.
  - Assert that each instance's computed height, `border-radius`, `background-color`, `color` and `:focus-visible` outline/box-shadow (focus each with the keyboard) equal the first instance's. Separate expected sets for inside and outside `[data-scope=mat]`, since the mat scope changes colours by design.
- `web/e2e/themes.spec.js:59` (colours-only check) — extend the box selector to the ☰ menu (open), a card menu (open), a pile view (open) and the timeline's controls. For each of the six theme × mat pairs, boxes are equal to light/slate's. Colours of a sample of controls equal that pair's `--ui-*` values (read from the page).
- `web/e2e/touch.spec.js` — new test: in each touch profile, with each container open in turn (☰ with its Timeline submenu, a card menu, the attack panel, a pile view, the phone timeline sheet), `tooSmall` (now role-aware) is empty.
- `web/e2e/mouse-sizes.spec.js` — already holds the table. Confirm it covers every kind in the spec's criterion.
- `internal/design/controls_test.go` (new) — walk `web/src/App.svelte` and `web/src/components/*.svelte` (not `web/src/lib/components/ui`). Fail on `<button`, `<select`, `<input` (other than `type="hidden"`) and `<textarea`, outside an allowlist with reasons:
  - prize pips in `Side.svelte`, the `.pip` buttons;
  - the landscape mat's pile boxes (`div role="button"` holding cards);
  - the cards (`Card.svelte`);
  - the timeline's grip separator and bare line rows.
- `web/src/components/Icon.svelte` — delete once `grep -r "Icon.svelte" web/src` is empty. Also delete `web/src/lib/icons.js` entries no longer used.

**Complexity:** Medium
**Token estimate:** ~40k tokens
**Agent strategy:** 2-3 parallel agents for independent changes: one writes `consistency.spec.js` and the touch additions, one the themes extension, and one the Go guard and the Icon removal.

### Task: Announce the restyle to players

**File changes:**
- `site/src/data/whats-new.yaml:18` — insert a new first entry: `date:` the ship day (`YYYY-MM-DD`), `title: A cleaner look for the board's menus, panels and timeline`, `refresh: false`. `changes:` are plain player lines, quoting any line containing `: `:
  - the menus, panels, pile views, timeline and mat controls have a new look in both interfaces and on every mat;
  - on a phone, a card's menu now rises from the bottom and leaves the top of the board in view, and still closes with ✕, a swipe down or Back;
  - in ☰, Hide timeline and Move timeline below the board are in a Timeline submenu;
  - the pile views drop the key across the top: point at an action to see its name, or read it on the button on a touch screen;
  - after a Knock Out, the prize reminder has a Take prize button.

  Don't name old addresses or the ChatGPT directory (convention `whats-new-entries`).

**Complexity:** Low
**Token estimate:** ~5k tokens
**Agent strategy:** Single agent, sequential execution. Run `site/e2e/whats-new.spec.js` or build the site.

### Task: Re-record the board baselines and run every suite

**File changes:**
- `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/board.png`, `web/e2e/__screenshots__/desktop/board-docked.png`, `web/e2e/__screenshots__/{phone,tablet,desktop}/menu.png` — re-record with `cd web && npm run build && npx playwright test e2e/screenshots.spec.js --update-snapshots`, then run twice without the flag. `web/e2e/screenshots.spec.js:66-75` waits for `[data-mode=…]` instead of `.sheet[data-mode=…]`.
- `web/e2e/__screenshots__/*/{card-active,card-bench,card-hand,energy,prize-pips,mat-surface}.png` and the foundation's `below-header.png` — must NOT be re-recorded. The foundation's below-header guard is expected to differ now (the rest of the board is restyled by design). Re-record `below-header.png` deliberately here, noting it in the implementation log, since it guarded the foundation's own change.
- No source changes expected. A failure is fixed in the task that owns it, not by loosening a test.
- Run once (convention `fast-design-iteration`): `go generate ./internal/design` (no diff), `go test ./...`, `make test` (the board suite in all profiles plus the site suite).

**Complexity:** Low
**Token estimate:** ~15k tokens
**Agent strategy:** Single agent, sequential execution.

## Testing Strategy

The strategy is the plan's Testing Approach. Per task:
- **Record mouse sizes and untouched parts before the restyle** — new `mouse-sizes.spec.js` (desktop and wide) and `untouched.spec.js` (all profiles), recorded on the unchanged board. Every later task runs both.
- **Add the interface shadcn components with touch sizes** — Go: `shadcn_test.go` gains the sidebar roles, and `ui_test.go` widens to all of `web/src`. Browser: the drawer risk check and a build.
- **Rebuild the board menu with a Timeline submenu** — the new ☰ menu spec, plus themes, about, rules, desktop, no-scroll, wide, phone, touch, drag, account and analytics moved to roles.
- **Rebuild the card menus in their three containers** — sheet, menus, panels, target, rules, attach, pileactions and touch on the new `sheet()` helper, with role-aware `tooSmall`.
- **Rebuild the attack and count panels and the target banner** — panels, menus and target, the banner as `alert`.
- **Move notices to toasts with a Take prize action** — rules (Take prize checked in state), analytics, and the new toasts spec.
- **Rebuild the pile views and card view as dialogs without the key strip** — pileactions (tooltips and touch words), touch, about, images, sheet, target and analytics, with `actionKey` dropped from the allowlists.
- **Rebuild the timeline and playback controls** — timeline, desktop, touch and phone; screenshots compared only.
- **Restyle the controls on the mat** — mat (token-read colours), wide, phone, drag, no-scroll, untouched and mouse-sizes.
- **Check control consistency and theme colours across the board** — new consistency spec, themes extended, touch per-container scan, and the Go `controls_test.go` guard.
- **Announce the restyle to players** — site What's new spec or build.
- **Re-record the board baselines and run every suite** — screenshots re-recorded and run twice, then `go test ./...` and `make test`.

The manual checks (design review, iPhone and iPad Safari, review of the baseline diffs) are carried in the implementation test plan.

## Project References

- **Repo:** `tcgreplay`, root `/home/nicj/code/github.com/nicholasjackson/tcgreplay` (the only registered repo). Code under `web/`, `internal/design/`, `site/`.
- **Spec:** `20261206135504-8c5d0aa4-interface-restyle`. Downstream spec: `20261206135504-7a3fb132-layouts-by-screen-shape`. Epic: `20261206125626-af9039a7-shadcn-board-and-duo-layouts`.
- **Upstream plan:** `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (must be merged first).
- **Designs (source `design`):** `shadcn-duo/design.md` (binding), `mobile-board/design.md`, `studio/design.md`, `wide-board/design.md`. Mockups: `.spektacular/work/shadcn-redesign/before-after.html` §2-9 and `iphone.html`.
- **Knowledge (repo `tcgreplay`):**
  - conventions: `signed-off-design-wins`, `board-never-scrolls`, `whats-new-entries`, `privacy-page-tracks-outside-services`, `fast-design-iteration`;
  - gotchas: `shadcn-names-and-css-layers`, `shadcn-svelte-component-traps` (written by this plan), `svelte-css-sharp-edges`, `playwright-touch-tests`, `board-mat-display-contents`, `board-browser-test-blind-spots`, `board-test-server-serves-built-board`.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

Per-task estimates total about 510k tokens. The four High tasks (card menus, pile views, timeline, mat) each integrate in one agent per shared file (`ActionSheet.svelte`, `Modal.svelte`, `App.svelte`). Tasks touching `App.svelte` (board menu, card menus' drawer-top measure, toasts, timeline aside, mat scope) run one at a time on that file.

## Migration Notes

- **No stored data changes.** A browser left holding an `actionKey` value in localStorage keeps it harmlessly: nothing reads it. The board's other remembered settings keep their keys and values.
- **No server or protocol change**, so the board and server need no coordinated release.
- **The foundation plan must be merged first.** Line numbers in `App.svelte` will have moved, so locate code by the quoted markup.

## Performance Considerations

- **Bundle size:** svelte-sonner, vaul-svelte and more bits-ui parts are bundled. Lucide icons are imported one by one (`@lucide/svelte/icons/<name>`), so only the icons used ship. Expect a modest growth in the board's JS. No new network requests.
- **The phone drawer must not scale the board** (`shouldScaleBackground` off), so opening a menu causes no board re-layout or `fitBoard` pass.
- **Timeline scrolling** moves to the ScrollArea viewport. Long games must scroll as smoothly as today. The viewport keeps the `timeline` class the screenshot settle waits on.
- **The board never scrolls:** mouse control sizes stay exactly as today, so card sizes are unchanged.
