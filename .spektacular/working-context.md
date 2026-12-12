# Working context: shadcn-board-and-duo-layouts

## Problem and motivation
- The user started with "we need to look at the iphone duo display mode, it is not working so well", then "we should optimise for both landscape and portrait".
- Today's board on the Duo:
  - Open, the Duo is treated as a tablet: today's mat plus a 380px timeline column. It overflows by 64–199px and gives 44–53px cards.
  - Folded and held sideways, it shows the "turn upright" notice.
  - Folded and held upright, the phone layout caps cards at 56px.
- The user then asked to "look at https://ui.shadcn.com/ and redesign the ui using these components", seeing before/after examples first. They approved the direction: "can we build the ui to use shadcn and add the duo interface".

## Decisions (user-confirmed)
- **Colours:** the Studio colours on shadcn components. The user said "I would go with the Studio colors". End turn stays sky blue on the mat, and navy stays primary.
- **Design document:** "we need a design doc, spek or epic, your call". The design was written at design source `design`, path `shadcn-duo/design.md`, and the user said "yes just write" without changes. It is the binding design: reference it as a constraint.
- **Shape of the work:** an epic of three specs, by my call:
  1. foundation: Tailwind v4, shadcn-svelte, and theme variables generated from `internal/design/tokens.json`;
  2. the interface restyle, part by part;
  3. layouts by screen shape, covering the Duo open and folded, portrait and landscape, and the timeline sheet on tablets.
- **Choices in the design the user accepted by writing it unchanged:**
  - use the real libraries, not a CSS copy of the look;
  - the timeline on touch tablets is a sheet from the right;
  - the hand hangs off the bottom edge on tablets;
  - the mouse layouts are unchanged apart from the restyle;
  - phones under 400px tall held sideways keep the "turn upright" notice;
  - layout B for the folded Duo held sideways.
- **Dropped from consideration:** layout C (the hand as a drawer) and ordinary-iPhone landscape layouts. The user cut them from the mockups: "just show open, folded, portrait and landscape".

## Facts learned
- The board is Svelte 5 with Vite and plain CSS. There is no Tailwind today.
- `web/src/main.js` imports `internal/design/tokens.css`, which `go generate ./internal/design` builds from `tokens.json`. The design package has tests (scan, refs, legacy, contrast).
- Toasts already exist: `toast()` in `web/src/lib/ws.js` shows errors and warnings. The prize reminder is a 'Knocked Out:' warning, filtered by the `prizeReminders` setting.
- Playwright tests:
  - They serve the built board, so run `make web` first.
  - Touch tests run in Chromium only.
  - Many find elements by class (`.sheet`); `menus.spec.js` checks Studio colours.
- Layout flags today: `app.layout` (phone <640px, tablet = coarse pointer, desktop), `app.landscapePhone`, and `app.wide` (board area ≥1600px).
- The Duo's sizes:
  - folded: 466×678;
  - open: 669×951, or 951×669 sideways.
  
  These come from simulator measurements, not Apple.
- Mockups:
  - `.spektacular/work/shadcn-redesign/before-after.html`
  - `.spektacular/work/shadcn-redesign/iphone.html`
  - `.spektacular/work/phone-layouts/mockups.html`

## Repo
- The only repo is tcgreplay at /home/nicj/code/github.com/nicholasjackson/tcgreplay.

## Progress
- Spec written with the reviewer fixes the user confirmed, including the Safari iOS/iPadOS constraint. Next: split into an epic of three (foundation, interface, layouts).
- Split done: epic 20261206125626-af9039a7-shadcn-board-and-duo-layouts with specs: the original (foundation and header), 20261206135504-8c5d0aa4-interface-restyle (depends on the foundation), 20261206135504-7a3fb132-layouts-by-screen-shape (depends on both). All three reference shadcn-duo/design.md.

## Epic planning run (spek-plan-epic, 2026-12-06)
- Epic: 20261206125626-af9039a7-shadcn-board-and-duo-layouts. Specs are chained: foundation -> interface-restyle -> layouts-by-screen-shape, so they plan one after another.
- Started child for 20261206125626-af9039a7-shadcn-board-and-duo-layouts (start).
- Foundation DONE (summary kept at .spektacular/work/epic-plan/foundation-done.md). Started child for 20261206135504-8c5d0aa4-interface-restyle (start).
- interface-restyle DONE (summary at .spektacular/work/epic-plan/interface-restyle-done.md). Started child for 20261206135504-7a3fb132-layouts-by-screen-shape (start).
- layouts-by-screen-shape child handed back QUESTION at discovery: Q1 timeline below board on touch (A: never on touch, mouse-only menu item, criterion tested with mouse; B: tablets may dock below); Q2 mouse window <640px (A: new phone layout A; B: desktop/landscape mat always; C: keep old phone board). Child recommends A/A. Awaiting user.
- User answered layouts questions: Q1 = A (timeline never docks on touch; move-timeline item mouse-only; criterion tested with mouse). Q2 = A (narrow mouse <640px gets new phone layout A / compact). Answer sent back to the same child.
- layouts-by-screen-shape DONE (summary at .spektacular/work/epic-plan/layouts-done.md). All three planned; next Step 6 (cross-plan check, summary write, epic order).
- Step 6 done: no cross-plan disagreements; three summary sections written; epic order added nothing. Next: end-of-planning review with user.

## Epic implement run (spek-implement-epic, 2026-12-06)
- Epic: 20261206125626-af9039a7-shadcn-board-and-duo-layouts. Not dirty, no problems. Chain: foundation -> interface-restyle -> layouts-by-screen-shape (one at a time).
- Started child for 20261206125626-af9039a7-shadcn-board-and-duo-layouts (start), worktree .spektacular/worktrees/20261206125626-af9039a7-shadcn-board-and-duo-layouts/tcgreplay.
- Foundation child QUESTION at task 2 goal check (attempt 2/3): criterion 1 says shadcn.css must be 'committed'; child won't commit (auto_commit off + global no-commit rule). Options: 1 commit in worktree, 2 accept shortfall, 3 reword criterion to 'tracked, committed with branch' (child recommends 3). Asking user.
- User answered: option 3, reword criterion 1 in the plan to 'tracked (not git-ignored), committed with the spec's branch'. Answer sent to the same child.
- Foundation child QUESTION at task 5 (header rebuild) goal check, exhausted: criterion 6 'no colour by hand, all from shadcn roles' vs warn badge (--warn-*) and Live dot (--live), which have no shadcn role (plan's tech detail says warn stays Studio tokens). Options: recheck with reworded criterion (recommended), accept, keep_fixing (add roles, needs design amendment), skip. Asking user.
- User answered: reword criterion 6 (except warnings badge and Live dot, keep Studio warn/live tokens) and recheck. Sent to same child.
- Foundation child QUESTION at task 8 (baselines + every suite) goal check, exhausted. Tasks 1-7 done. Crit 1: baseline diffs below header = AA noise (<=94px, run-to-run same, tol 0.002). Crit 2: pileactions.spec.js:67 desktop flake (4/40 worktree, 1/40 base). Options: recheck with reworded criteria (recommended), accept, keep_fixing, skip. Knowledge written: repo/tcgreplay gotchas/shadcn-svelte-without-init.md. Stale boardtest pid 4118564 holds port 7791. Asking user.
- User answered: reword task 8 criteria 1 and 2 as child proposed, recheck. Sent to same child.
- Foundation child DONE with 8/8 tasks, but stopped before 'finished' (that step commits on the branch); status: in_progress at reconcile_spec, 44 paths uncommitted in worktree. Knowledge: repo/tcgreplay gotchas/shadcn-svelte-without-init.md. Asking user to authorise branch commits + merge to main for this epic run (global rule: no commits unless asked).
- User authorised (2026-12-06): for this whole epic run, each spec's finished step commits on its spek/<spec> branch and the orchestrator merges each finished spec into main. Told foundation child to run finished (commit) and hand back DONE.
- Foundation committed f229791 on branch, MERGED into main; worktree removed.
- Started child for 20261206135504-8c5d0aa4-interface-restyle (start), worktree .spektacular/worktrees/20261206135504-8c5d0aa4-interface-restyle/tcgreplay.
- Restyle child QUESTION at task 1 goal check: crit 2 'prize pips for every profile' impossible (phone has no pips, only Prizes counter that the mat task restyles). Options: reword+recheck (recommended), keep_fixing (capture chip), accept, skip. Asking user.
- User answered: reword restyle task 1 crit 2 (prize pips only where shown) and recheck. Sent to same child.
- Restyle DONE (12/12, a8f5405), MERGED into main. Knowledge: updated gotchas/shadcn-svelte-component-traps.md, new gotchas/board-test-harness-tricks.md, updated gotchas/shadcn-svelte-without-init.md (repo/tcgreplay).
- Started child for 20261206135504-7a3fb132-layouts-by-screen-shape (start).
- Layouts child QUESTION at task 3 goal check (retry): crit 5 'phone specs pass' fails on 5 screenshot guards (below-header, untouched, screenshots) changed by design; plan gap: task 9 re-records only screenshots board/menu. Options: 1 amend plan (crit 5 exception + task 9 re-records below-header/untouched for phone+tablet) recommended; 2 re-record now in task 3; 3 retire guards on phone/tablet. Asking user.
- User answered (2026-12-08): option 1, amend layouts plan (crit 5 exception for baselines task 9 re-records; task 9 re-records phone+tablet below-header and untouched; guard headers updated; same exception on later matching criteria, listed in hand-back). Sent to same child.
- Layouts task 3 accepted. Child QUESTION at task 4 (plan Open Q2): compact counter bar fits only >=420px wide (Coin covers Hand chip at 375). Options: 1 icon-only End turn <420px + tighter spacing (recommended), 2 spacing only, 3 icon-only always, 4 accept 420 limit. Deviations planned: iPhone SE 375x548 gets phone upright not compact; Draw left out of compact counter bar (design wins over plan text). Asking user.
- User answered: option 1 (icon-only End turn + tighter spacing below 420px wide, 375x500 test row); both deviations approved (SE = phone upright; no Draw in compact bar). Sent to same child.
- Layouts DONE (9/9, 957d351), MERGED into main. Epic complete.
