---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Test plan: interface restyle (shadcn menus, panels, timeline and mat controls)

The success metric, every interface part on the component library except the cards, Energy dots, prize pips and mat surface, is covered by automated tests. These are `internal/design/controls_test.go` and the board suite: `consistency.spec.js`, `themes.spec.js`, `touch.spec.js`, `mouse-sizes.spec.js` and `untouched.spec.js`. The plan lists three manual reviews, which follow.

All three need the built board running. Use one of these:
- **The board with its test game:** from the repo root, `cd web && npm run build && cd .. && go run ./internal/webui/webtest/cmd/boardtest -addr 127.0.0.1:7899`, then open `http://127.0.0.1:7899/`.
- **The dev daemon with a real game:** `make dev`. The playmat is at `http://$(DEV_UI)/`.

## 1. Design review against shadcn-duo

- **Who / when:** the designer or maintainer, before release.
- **What to look at:** every rebuilt part, against `shadcn-duo/design.md` and its mockups (`.spektacular/work/shadcn-redesign/before-after.html` §2-9 and `iphone.html`). The parts are:
  - the ☰ menu with its Timeline and Branch submenus;
  - the card menu in its three containers: the popover (right-click a card with a mouse), the tablet dialog with Card/Text tabs, and the phone drawer;
  - the attack and count panels, and the target banner (Attack › Change on the Active Pokémon);
  - the toasts (an error, a warning, and a Knock Out with prize reminders on, which shows Take prize);
  - the pile views and the card view (click Discard, then a card);
  - the timeline: the playback toolbar, the Speed select, the scrubber, the line ▶/↺ buttons and the heading Rewind/Play;
  - the mat controls: counters, Flip coin, Draw, End turn, the turn, damage and condition tags, the HP bar, the hairline panels, the Active outline and the dashed empty Bench.
- **Where:** in the light and dark interfaces (☰ › Light/Dark) on each mat (☰ › Slate/Felt/Navy), with the browser window at desktop (1440×900), tablet (1024×768, touch emulation) and phone (390×844, touch emulation) sizes.
- **Look for:**
  - spacing, type (IBM Plex Sans; Plex Mono for counts, HP, damage and turn tags), corner radii and colours as the design draws them;
  - the Lucide icons chosen where Lucide has no exact match: Bench is `armchair` and Lost Zone is `orbit` in the pile view cells;
  - the timeline note's pencil (Lucide `pencil`).
- **Pass:** no part differs from the design in a way the reviewer would send back. Any difference is recorded as a follow-up.

## 2. Safari on an iPhone and an iPad

- **Who / when:** the maintainer on real devices, before release. The automated suite runs only Chromium.
- **How:** run `make dev`, or the boardtest command above with `-addr 0.0.0.0:7899`, and open the board from Safari on a phone and a tablet on the same network.
- **Check:**
  1. **Phone card menu:** tap a card on the board. The drawer rises from the bottom, and the opponent's counters stay visible above it. Its list scrolls. A swipe down on its header closes it, and so do ✕ and the browser's Back.
  2. **Tablet card menu:** tap a card. The dialog opens over the board. The Card and Text tabs switch by touch. A tap outside closes it, and so does ✕.
  3. **☰ menu:** tap ☰. Its Timeline submenu (tablet) and Branch submenu (phone) open, and their items act by touch.
  4. **Toasts:** with prize reminders on, knock out a Pokémon. The reminder's Take prize button takes a prize when tapped. While other toasts show, tapping a hand card under them still works.
  5. **Timeline:** dragging the scrubber moves the board, and so does each step button, Play, and each line's or heading's Play/Rewind. On the tablet, tap a line or a heading to show its buttons.
- **Pass:** every step behaves as described on both devices, with no stuck overlay, no scroll of the whole page and no control that needs a second tap.

## 3. Review of the re-recorded screenshot baselines

- **Who / when:** the reviewer of this change, before it is merged.
- **What:** the old and new versions of `web/e2e/__screenshots__/{phone,tablet,desktop,wide}/board.png`, `desktop/board-docked.png`, `{phone,tablet,desktop}/menu.png` and `{phone,tablet,desktop,wide}/below-header.png`. Compare them in the commit's diff view, or with `git show <base>:<path>` against the working copy.
- **Look for:** the only differences should be the restyled controls (header excepted, which the foundation already changed): counters, strip buttons, tags, HP bar, panel borders, timeline controls, and the card menu container. The cards, Energy dots, prize pips and mat surface must look the same. Their own pictures (`card-active`, `card-bench`, `card-hand`, `energy`, `prize-pips`, `mat-surface`) were recorded before the restyle and were not re-recorded. `untouched.spec.js` checks them against the board automatically.
- **Pass:** no difference outside the restyled controls.
