---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
designs:
    - source: design
      path: shadcn-duo/design.md
epic: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
---

# Feature: 20261206125626-af9039a7-shadcn-board-and-duo-layouts

<!--
  OVERVIEW
  A concise 2-3 sentence summary of the feature. Answer three questions:
    1. What is being built?
    2. What problem does it solve?
    3. Who benefits and why does it matter?
  Avoid implementation details — this should be readable by any stakeholder.
-->
## Overview

Rebuild the board's header in the Studio colours and fonts, with colours that follow the shared design tokens in every theme, as the first part of the board built from one consistent set of controls. Players see the new header in the light and dark interfaces and on every mat; the rest of the interface follows in the next specs.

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

- [x] **Studio colours and fonts on every theme**
  The header's controls use the Studio colours (the colour tokens `studio/design.md` sets out) and fonts (IBM Plex Sans for text, IBM Plex Mono for numbers and branch names) in the light and dark interfaces and on all three mats (slate, felt, navy).
- [x] **Header**
  The header offers the game name, a branch picker, Play/Review, Reveal all, the Live state, warnings, the timeline button and ☰. It behaves as it does today.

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

- [x] **Colours follow the tokens**
  After a colour in the design tokens is changed, the header shows the new colour in the light and dark interfaces and on each mat, with no other edit.
- [x] **Fonts**
  The header's text is in IBM Plex Sans, and the branch name and step number are in IBM Plex Mono.
- [x] **Header controls**
  The header shows the game name, and offers the branch as a select, Play and Review as tabs, Reveal all as a switch, the connection state as a Live badge, warnings as a badge with their count that opens their list, and the timeline and ☰ as buttons, each with an accessible name. Choosing each does what it does today.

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

- **Tailwind:** run shadcn-svelte on Tailwind CSS v4, adding components with its CLI as code the board owns.
- **Theme variables:** generate shadcn's theme variables from the design tokens, in the step that already generates the board's token stylesheet. Include a dark scope on the mat built from the current mat's colours.
- **Icons:** use Lucide, shadcn's icon set, in place of hand-drawn icons and text glyphs. The glyphs the requirements use (☰, ▶, ↺, ✕) name the menu, play, rewind and close controls, which are drawn as Lucide icons.

<!--
  SUCCESS METRICS
  How you will know the feature is working well after delivery. Be specific:
    - Quantitative: "p99 latency < 200ms", "error rate < 0.1%"
    - Behavioural: "users complete the flow without support intervention"
  Format: one bullet point per metric.
  Leave blank if not applicable.
-->
## Success Metrics

- **Header height:** the header's height on each kind of screen stays within 4px of today's, so the board loses no space to the new header.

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
- **The rest of the interface and the layouts by screen shape.** They are the next two specs in this epic.
