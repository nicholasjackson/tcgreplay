---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# The board's header, rebuilt from shadcn components

## What was built

The board's header is now built from shadcn-svelte components on Tailwind CSS v4, painted in the Studio colours and fonts in both interfaces and on every mat.

**The header**
- The mark, and the game name in a breadcrumb ("Games ›" before it on wide mouse layouts).
- The branch as a Select showing `name · #step` in IBM Plex Mono.
- Play and Review as tabs, and Reveal all as a switch (review mode only).
- The connection as a "Live" badge holding the connected dot.
- The warnings as a badge with their count, which opens their list in a popover.
- The timeline (tablet), theme (mouse layouts from 1200px) and ☰ controls as icon buttons with Lucide icons and tooltips.
- Every control calls the same action as before.
- The header keeps its heights: 56px on desktop, 60px on a touch tablet, 52px on a phone. The upright tablet measures 111px against 107px, within the 4px allowance.
- On a touch screen every header control is at least 44×44px.
- The phone's slim header keeps its dot, turn tag, whose-turn text, warnings and ☰. On a short phone it takes the mat's colours where it lies over the mat.

**Colours come from the tokens, not copies**
- The design package's generate step now writes a shadcn theme (`internal/design/shadcn.css`) beside `tokens.css`. It is built from a new `shadcn` section of `tokens.json`: 19 roles, each a reference to a Studio token, with a mat-scope value for `[data-scope='mat']`.
- The roles are named `--ui-*`, so they don't collide with Studio's own `--muted`, `--accent` and `--primary`. Tailwind's default palette is cleared.
- Go tests check that:
  - the generated file is current;
  - the mapping matches the design;
  - every role is a token reference;
  - `Parse` refuses bad roles;
  - the components in `web/src/lib/components/ui/` use no palette classes, carry their touch sizes and are JavaScript.

**Tailwind on the board**
- Tailwind v4, tw-animate-css and the shadcn-svelte toolchain are pinned exactly in `web/`.
- The board's global element rules moved into `@layer base`, so component utilities can override them.
- The eight shadcn-svelte state variants that `init` would add (`data-checked:` and the like) live in `app.css`.
- `<small>` keeps the browser's "smaller" size rather than preflight's 80%.

**Tests**
- New browser specs:
  - a below-the-header guard, recorded on the unchanged board;
  - header heights per profile;
  - Tailwind/Studio coexistence;
  - a rewritten header spec covering every control by role and name, the colours in all six interface and mat pairs, token overrides repainting the header, mat-scope roles, fonts and touch sizes.
- The specs that drove the old native branch select, radio mode switch and warnings pill (analytics, drag, phone, touch, timeline) use the new controls.
- The full-board screenshot baselines were re-recorded.

**Announcement:** the website's What's new page gains a "The board's header, redrawn" entry (2026-12-06, no refresh needed).

## Why it matters

This is the first part of the board built from one consistent set of controls. The header now follows the shared design tokens in every theme, so a token change reaches the header with no colour copied by hand. The rest of the interface moves to the same components in the specs that follow.

## Deviations from the plan

**Criteria reworded (by the user, through the orchestrator)**
- **Task 2, criterion 1:** "committed" became "tracked, to be committed with the spec's branch", because agents don't commit.
- **Task 5, criterion 6:** now excepts the warnings badge and the Live dot, which have no shadcn role and keep Studio's generated warn and live tokens.
- **Task 8, criteria 1 and 2:** now allow Chromium's run-to-run anti-aliasing noise (well under the suite's 0.002 tolerance) and tests already flaky on the base commit. `web/e2e/pileactions.spec.js:67` fails about 1 run in 40 on the base commit and 4 in 40 on this branch.

**Implementation**
- The shadcn-svelte vega components needed the custom state variants from shadcn-svelte's tailwind.css, which `init` would have added. Without them the Switch had no track and the Tabs no active fill.
- The board's base `button` rule painted shadcn buttons, so Button and the Select trigger name `text-foreground` and the ghost variant sets `bg-transparent`.
- The Switch is 44×44 on touch (padding plus `bg-clip-content`).
- The branch font is `font-(family-name:--font-mono)`.
- The breadcrumb is named "Breadcrumb", overriding shadcn's lowercase default.
- `shadcn-svelte add` loosened version pins to `^`, so they were re-pinned exactly.
- Tailwind's preflight shrank `<small>` text on the card faces. The change sat inside the guard's tolerance and was found only by a pixel comparison when the baselines were re-recorded. `app.css` now restores it.
- The plan's Tailwind cursor fix was left out, because the board's own rule already restores the pointer.
- `timeline.spec.js` also read the old native branch select and was moved too.
- The What's new title isn't the plan's example "A new look for the board's header", because the What's new spec finds the earlier Studio entry by an h2 containing "A new look".
- The site's What's new screenshots were re-recorded for the new entry.
- The board's JS bundle grew from 179 kB to 446 kB (bits-ui, Lucide) and its CSS from 119 kB to 167 kB.
- The site suite ran from a temporary config on other ports, because an unrelated `boardtest` process held port 7791.

**Manual checks** are left in the test plan: a design review, iPhone and iPad Safari, and a review of the re-recorded baselines.
