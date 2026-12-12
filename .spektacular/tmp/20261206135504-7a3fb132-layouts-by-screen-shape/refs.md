- **Spec:** `20261206135504-7a3fb132-layouts-by-screen-shape` (`spektacular spec file read …`). Epic: `20261206125626-af9039a7-shadcn-board-and-duo-layouts` (the last spec of the epic).
- **Upstream plans (must be merged first):** `20261206125626-af9039a7-shadcn-board-and-duo-layouts` and `20261206135504-8c5d0aa4-interface-restyle`.
- **Designs (source `design`):** `shadcn-duo/design.md` (binding), `wide-board/design.md`, `mobile-board/design.md`, `studio/design.md`. Mockups: `.spektacular/work/shadcn-redesign/iphone.html` and `.spektacular/work/phone-layouts/mockups.html` (with screenshots of today's board in `phone-layouts/today/`).
- **User decisions (2026-12-06):**
  - touch screens never dock or column the timeline: the tablet sheet or the phone sheet, with Move items shown only with a mouse;
  - mouse windows under 640px wide get the new phone board.
- **Knowledge (repo `tcgreplay`):**
  - conventions: `board-never-scrolls`, `signed-off-design-wins`, `whats-new-entries`, `fast-design-iteration`, `privacy-page-tracks-outside-services`;
  - gotchas: `board-card-size-follows-board-area`, `css-container-units-card-size`, `landscape-mat-fit-stall`, `board-mat-display-contents`, `board-area-safe-center`, `playwright-touch-tests`, `board-browser-test-blind-spots`, `board-boxes-settle-before-comparing`, `board-test-server-serves-built-board`, `svelte-css-sharp-edges`, `tucked-attachments`, `shadcn-names-and-css-layers`, `shadcn-svelte-component-traps`.
- **Repo root:** tcgreplay at `/home/nicj/code/github.com/nicholasjackson/tcgreplay` (the only registered repo). Every requirement is carried out there: the board in `web/`, the release note in `site/src/data/whats-new.yaml`.

**Requirement to repo and files:**
- **Layout chosen by screen shape:** tcgreplay, in `web/src/lib/layout.js`, `web/src/lib/store.svelte.js` and `web/src/App.svelte`.
- **Phone, upright** (with the compact form): tcgreplay, in `web/src/App.svelte`, `web/src/components/{Side,Strip,CounterBar}.svelte` and `web/src/lib/layout.js`.
- **Phone, sideways:** tcgreplay, in `web/src/App.svelte`, `web/index.html`, `web/src/components/{CounterBar,Side,Strip,Hand,ActionSheet,Modal}.svelte`.
- **Tablet, upright:** tcgreplay, in `web/src/components/PlayerBar.svelte` (new), `web/src/components/{Side,Strip,Hand}.svelte` and `web/src/App.svelte` (header, ☰).
- **Timeline sheet on touch tablets:** tcgreplay, in `web/src/App.svelte`.
- **What's new:** tcgreplay, in `site/src/data/whats-new.yaml`.
- **Tests:** tcgreplay, in `web/e2e/*`.
