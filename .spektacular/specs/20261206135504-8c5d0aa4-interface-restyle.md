---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
designs:
    - source: design
      path: shadcn-duo/design.md
epic: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
---

# Feature: 20261206135504-8c5d0aa4-interface-restyle

<!--
  OVERVIEW
  A concise 2-3 sentence summary of the feature. Answer three questions:
    1. What is being built?
    2. What problem does it solve?
    3. Who benefits and why does it matter?
  Avoid implementation details — this should be readable by any stakeholder.
-->
## Overview

Rebuild the rest of the board's interface from the component library in the Studio colours, with touch-sized controls on touch screens. That covers the ☰ menu, the card menus in all three containers, the attack and number panels, the target banner, the pile view, the timeline, toasts and the controls on the mat. Behaviour stays as it is, apart from small listed improvements such as an action on the prize reminder.

<!--
  REQUIREMENTS
  Specific, testable behaviours the feature must deliver.
  Format: bold title on the checkbox line, detail indented below.
  Rules:
    - Use active voice: "Users can...", "The system must..."
    - Each requirement should be independently verifiable
    - Focus on WHAT, not HOW — avoid prescribing implementation
    - Keep each item atomic — one behaviour per line
-->
## Requirements

- [x] **Consistent controls**
  Every control of the same kind (button, select, toggle, tab, menu item) has the same shape, colours and states (hover, focus, pressed, disabled) wherever it appears on the board.
- [x] **Control sizes**
  With a mouse, controls keep the size they have before this change.
- [x] **☰ menu**
  The ☰ menu offers its settings as checkable items, the interface and mat as choices, and a Timeline submenu holding Hide timeline and Move timeline below the board.
- [x] **Card menus in their three containers**
  The menus for a Pokémon in play, a card in the hand, an attached card and the deck, the attack panel, and the Draw N and Look at top N panels appear, with "phone" and "touch tablet" as the board classifies them today (a touch screen narrower than 640px is a phone):
  - with a mouse, as a popover where the player clicked;
  - on a touch tablet, as a dialog over the board;
  - on a phone, as a drawer from the bottom that leaves the top of the board visible, and closes with ✕, a swipe down on its header or the browser's back.
- [x] **Target mode banner**
  While the player chooses a target, a banner names the action and the card, with Cancel. It behaves as today.
- [x] **Pile view**
  The pile view lists each card with its actions as icon buttons. The key strip is removed. Instead, with a mouse each action names itself on hover, and on a touch screen each button shows its name.
- [x] **Timeline**
  The timeline offers playback buttons, a speed choice, a scrubber coloured by turn, turn headings with Rewind and Play, and ▶ and ↺ on every line. Its content and behaviour stay as they are.
- [x] **Toasts with actions**
  Errors, warnings and the prize reminder show as toast notifications. A toast can carry an action, and the prize reminder offers Take prize.
- [x] **Controls on the mat**
  The counters, Coin, Draw and End turn take the new button look, and the turn, damage and condition tags the new tag look. The HP bar becomes a rounded bar. The Bench, Active and turn-strip panels become panels with a hairline border, the Active panels keep an outline in the player's colour, and empty Bench spaces show as dashed outlines. The cards, Energy dots, prize pips and the mat surface keep their current appearance.

<!--
  CONSTRAINTS
  Hard boundaries the solution must operate within. These are non-negotiable.
  Format: one bullet point per constraint.
  Examples:
    - Must integrate with the existing authentication system
    - Cannot introduce breaking changes to the public API
    - Must support the current minimum supported runtime versions
  Leave blank if there are no constraints.
-->
## Constraints

- **The board is built to the design document `shadcn-duo/design.md`.** The design documents `mobile-board/design.md`, `studio/design.md` and `wide-board/design.md` still apply wherever it doesn't replace them. Where they conflict, `shadcn-duo/design.md` wins.
- **The interface components must be shadcn/ui's, through shadcn-svelte, the Svelte version.**
- **The shared design tokens stay the single source of colour** for the board and the website. Nothing copies a colour by hand.
- **The board never scrolls.** Card sizes come from the board area's size.
- **Touch targets are at least 44×44px** on a touch screen.
- **Themes change colours only:** the light or dark interface, and the slate, felt or navy mat.
- **No change to what the board does** (actions, rules, gestures, the menu model), except the changes the design lists:
  - the Timeline submenu;
  - the phone drawer leaving the top of the board visible;
  - pile-view tooltips in place of the key strip;
  - actions on toasts;
  - the timeline sheet on touch tablets;
  - Reveal all moving into ☰ on tablet upright.
- **One build serves every device.** The layout is chosen in the browser from the screen, never from the device's name.
- **The board must work in Safari on iOS and iPadOS** at the screen sizes the design document lists.
- **Browser tests run against the built board,** with touch tests in Chromium's touch emulation.

<!--
  ACCEPTANCE CRITERIA
  The specific, binary conditions that define "done".
  Format: bold title on the checkbox line, verifiable detail indented below.
  Each criterion must be:
    - Independently verifiable (pass/fail, not subjective)
    - Traceable back to a requirement above
    - Testable by someone who didn't write the code
-->
## Acceptance Criteria

- [x] **Consistent controls**
  Every button of a given kind shows the same height, corner radius, colours and focus ring wherever it appears; so do selects, toggles, tabs and menu items.
- [x] **Themes change colours only**
  For each combination of interface (light, dark) and mat (slate, felt, navy), every control's position and size are unchanged, and its colours match the tokens for that combination.
- [x] **Control sizes**
  In every touch layout, every button, menu item, toggle, tab, select and slider measures at least 44×44px. Cards and prize pips keep today's touch handling. With a mouse, controls measure what they measured before this change, within 4px.
- [x] **☰ menu**
  The ☰ menu lists its settings as checkable items and the interface and mat as radio choices. Hide timeline and Move timeline below the board sit in a Timeline submenu, and each works as it does today.
- [x] **Card menu with a mouse**
  Right-clicking a Pokémon, a card in the hand, an attached card or the deck opens a popover at the pointer with its sections. Choosing an attack opens the attack panel inside it, and its button attacks for the shown damage.
- [x] **Card menu on a touch tablet**
  On a touch tablet, tapping a Pokémon, a card in the hand, an attached card or the deck opens a dialog over the board with the card, Card/Text tabs and the sections. Tapping outside it or ✕ closes it.
- [x] **Card menu on a phone**
  On a phone, tapping a Pokémon, a card in the hand, an attached card or the deck opens a drawer from the bottom with the top of the board still visible. It closes with ✕, with a swipe down on its header, and with the browser's back.
- [x] **Draw N and Look at top N**
  From the deck's menu, Draw N and Look at top N each open a panel with a number control and Go, in every container. Go draws or shows that many cards.
- [x] **Target mode banner**
  Starting a targeted action (such as Attach) shows a banner, announced as an alert, that names the action and card, with a Cancel button. Cancel and Escape end target mode with nothing done.
- [x] **Pile view without the key strip**
  The pile view has no key strip. With a mouse, hovering an action button shows its name. On a touch screen each action button shows its name. Every action still moves the card where it says.
- [x] **Timeline controls**
  The timeline offers previous, play and next as buttons, speed as a select and the scrubber as a slider; every line has ▶ and ↺ buttons, and every turn heading has Rewind and Play. Each moves the board as it does today.
- [x] **Toasts**
  A failed action shows an error toast, and an action that returns warnings shows a warning toast for each.
- [x] **Prize reminder action**
  After a Knock Out with prize reminders on, the reminder toast offers Take prize, and choosing it takes a prize card for the right player.
- [x] **Mat controls**
  On the mat, the Hand, Deck, Discard, Lost and Prizes counters are buttons that open what they open today. Coin, Draw and End turn are buttons that act as today, and the turn, damage and conditions show as tags with the same text as today. Counts, HP, damage and turn tags are in IBM Plex Mono. The cards, Energy dots, prize pips and mat surface match screenshots taken before this change.
- [x] **Behaviour unchanged**
  The existing browser tests for gestures, dragging, target mode, the attack flow, menus, the timeline and pile views pass with no change to what they check.

<!--
  TECHNICAL APPROACH
  High-level technical direction to guide the planning agent. Include:
    - Key architectural decisions already made
    - Preferred patterns or technologies if known
    - Integration points with existing systems
    - Known risks or areas of uncertainty
  Format: one bullet point per direction/steer.
  Leave blank if you want the planner to propose the approach.
-->
## Technical Approach

- **Menus:** the existing menu renderer draws with the components in place of its own markup.
- **Browser tests:** move the existing tests from the board's own class names to roles and labels, and check colours against the generated variables.

<!--
  SUCCESS METRICS
  How you will know the feature is working well after delivery. Be specific:
    - Quantitative: "p99 latency < 200ms", "error rate < 0.1%"
    - Behavioural: "users complete the flow without support intervention"
  Format: one bullet point per metric.
  Leave blank if not applicable.
-->
## Success Metrics

- **Interface parts on the component library:** from none of the interface parts today to all of them, apart from the cards, Energy dots, prize pips and mat surface.

<!--
  NON-GOALS
  Explicitly state what this spec does NOT cover. This is as important as
  the requirements — it prevents scope creep and sets clear expectations.
  Format: one bullet point per exclusion.
  Examples:
    - "Mobile support is out of scope (tracked in #456)"
    - "Internationalisation will be addressed in a follow-up spec"
  Leave blank if there are no explicit exclusions to call out.
-->
## Non-Goals

- **The website's look** (`site/`), apart from the What's new entry.
- **Changes to how card images are drawn.**
- **The layouts by screen shape.** They are the next spec in this epic.
