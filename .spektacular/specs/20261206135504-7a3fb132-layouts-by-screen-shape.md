---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
designs:
    - source: design
      path: shadcn-duo/design.md
epic: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
---

# Feature: 20261206135504-7a3fb132-layouts-by-screen-shape

<!--
  OVERVIEW
  A concise 2-3 sentence summary of the feature. Answer three questions:
    1. What is being built?
    2. What problem does it solve?
    3. Who benefits and why does it matter?
  Avoid implementation details — this should be readable by any stakeholder.
-->
## Overview

Have the board choose its layout from the screen's shape and size. The iPhone Duo (open or folded, upright or sideways), iPads and iPhones then each get a board that fits without scrolling, with large cards, and touch tablets get a timeline that slides over the board. Mouse layouts are unchanged.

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

- [x] **Layout chosen by screen shape**
  The board chooses its layout from the size and shape of the board area and whether the player uses a touch screen or a mouse. Upright means the board area is at least as tall as it is wide; sideways means it is wider than it is tall:
  - touch, upright, narrower than 640px: phone upright, or its compact form when phone upright's Bench cards would be smaller than 44px;
  - touch, sideways, 400–639px tall: phone sideways;
  - touch, sideways, under 400px tall: the "turn your phone upright" notice;
  - touch, upright, 640px wide or more: tablet upright;
  - touch, sideways, 640px tall or more, whatever its width: the landscape mat;
  - mouse: today's layouts, unchanged.
  It chooses again whenever the screen is rotated, folded or unfolded, resized, Safari's toolbars appear or go, or the timeline moves.
- [x] **Phone, upright**
  Both Active Pokémon share one row, the header's controls sit in the opponent's counter bar, and cards are as large as fits without scrolling, up to five Bench cards across. The compact form puts the Stadium between the Active Pokémon and the turn controls on the player's counter bar.
- [x] **Phone, sideways**
  Four card rows: the opponent's Bench, the Active Pokémon and Stadium, the player's Bench and the player's hand. Counters sit in a left column; ☰ and the turn controls in a right column. Nothing sits under a notch or Dynamic Island.
- [x] **Tablet, upright**
  A player bar per side (name, prizes, Hand, Deck, Discard, Lost, top of the discard), both Active Pokémon in one row, the turn strip, and each player's hand partly visible along their edge of the board. The header fits on one row, with Reveal all moving into ☰.
- [x] **Timeline sheet on touch tablets**
  On touch tablets the timeline slides in from the right over the board from the header's timeline button, and closes with ✕, by tapping the board or with the button. Phones keep the full-screen timeline; mouse layouts keep the timeline beside or below the board.
- [x] **What's new**
  The website's What's new page gets an entry describing the new look and the Duo layouts.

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

- [x] **Duo folded, upright**
  In a touch viewport of 466×678 CSS px, with five Pokémon on each Bench, the board shows phone upright without scrolling, with Bench cards at least 70px wide. At 466×490 it shows the compact form without scrolling, with Bench cards at least 44px wide. In phone upright both Active Pokémon share one row and ☰ sits in the opponent's counter bar; in the compact form the Stadium sits between the Active Pokémon and Coin and End turn sit on the player's counter bar.
- [x] **Duo folded, sideways**
  In a touch viewport of 678×466 CSS px, the board shows phone sideways without scrolling, with Bench cards at least 70px wide (62px at 678×410). The middle shows four card rows (the opponent's Bench, the Active Pokémon and Stadium, the player's Bench, the player's hand); the counters are in the left column, and ☰, Coin, Draw (when it applies) and End turn are in the right column.
- [x] **Clear of the notch**
  In phone sideways with a 50px safe-area inset on the left, and again on the right, no control or card sits within the inset.
- [x] **Duo open, upright**
  In a touch viewport of 669×951 CSS px, the board shows tablet upright without scrolling, with Bench cards at least 93px wide (78px at 669×855). Each side has a player bar with its name, prizes, Hand, Deck, Discard, Lost and the top of its discard; the turn strip sits between the Active Pokémon and the player's Bench; and each hand is partly visible along its edge of the board. The header is one row, and Reveal all is in ☰.
- [x] **Duo open, sideways, and iPads**
  In a touch viewport of 951×669 CSS px, the board shows the landscape mat without scrolling, with Bench cards at least 78px wide; at 1180×820, at least 98px. At 744×1133, tablet upright shows Bench cards at least 118px wide.
- [x] **Short phones held sideways**
  In a touch viewport of 852×340 CSS px, the "turn your phone upright" notice shows.
- [x] **Mouse layouts unchanged**
  With a mouse at 1440×900 the board shows today's desktop mat with the timeline beside it. When the board area is 1600px wide or more it shows the landscape mat.
- [x] **Layout follows the screen live**
  In a touch viewport, these switch the layout to match without a reload, keeping the game, the position and any open timeline:
  - resizing from 466×678 to 669×951;
  - resizing from 466×678 to 466×490, as Safari's toolbars appearing would;
  - rotating from 669×951 to 951×669;
  - moving the timeline below the board.
- [x] **Tablet timeline sheet**
  On a touch tablet, the header's timeline button slides the timeline in from the right over the board, and the board doesn't shrink. ✕, tapping the board, or the button again closes it.
- [x] **Phone timeline**
  On a phone, the timeline opens from ☰ as a full-screen sheet with the same per-line and per-turn controls.
- [x] **What's new**
  The What's new page has an entry for the new look and the Duo layouts, and the site's tests pass.
- [x] **Test suites pass**
  The full browser test suite and the Go test suite pass.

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

- **Layout choice:** extend today's measurement of the board area to take in its shape and the pointer type, so one rule picks every layout.
- **Browser tests:** new tests use roles and labels.

<!--
  SUCCESS METRICS
  How you will know the feature is working well after delivery. Be specific:
    - Quantitative: "p99 latency < 200ms", "error rate < 0.1%"
    - Behavioural: "users complete the flow without support intervention"
  Format: one bullet point per metric.
  Leave blank if not applicable.
-->
## Success Metrics

- **Duo folded, upright:** Bench cards go from 56px (today's cap) to 70px or more.
- **Duo folded, sideways:** from a notice to a board with Bench cards of 70px or more.
- **Duo open, upright:** from running past the screen with 44–53px cards to fitting with 93px or more.
- **Duo open, sideways:** from running past the screen with 44–53px cards to fitting with 78px or more.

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
- **A board for phones held sideways under 400px tall.**
- **A native app, or installing the board as an app.**
