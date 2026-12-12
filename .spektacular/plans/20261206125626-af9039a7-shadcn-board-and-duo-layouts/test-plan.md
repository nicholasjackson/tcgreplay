---
created_date: "2026-12-06"
document_status: final
closed_date: "2026-12-06"
---

# Test plan: shadcn board header

Every success metric in the spec is covered by automated tests:
- the header height within 4px of today's on each kind of screen: `web/e2e/header-height.spec.js`;
- the header's controls, colours, fonts and touch sizes: `web/e2e/header.spec.js`;
- the token-to-theme chain: the `internal/design` Go tests.

The plan's Testing Approach lists three manual reviews. Each is set out below, against what was built.

The steps below run the branch's build. Run the board's commands from the spec's worktree (`.spektacular/worktrees/20261206125626-af9039a7-shadcn-board-and-duo-layouts/tcgreplay`), or from the main checkout once the branch is merged.

## 1. Design review of the new header

- **Who / when:** the maintainer, before the branch merges (the signed-off-design convention).
- **What to look at:** the board's header against the design `shadcn-duo/design.md` (read it with `spektacular design read --data '{"source":"design","path":"shadcn-duo/design.md"}'`). Compare it with the signed-off mockup, `.spektacular/work/shadcn-redesign/before-after.html` §1, which you can open in a browser.
- **How:**
  1. Run `make dev`. It builds the board and serves the playmat at http://127.0.0.1:7778/.
  2. Open the playmat, import or open any game, and switch to review mode so Reveal all shows.
  3. Make a warning appear so the warnings badge shows, for example by playing one half of a pair-played Stadium.
  4. Look at the header in both interfaces (☰ → Light / Dark) and on all three mats (☰ → Slate / Felt / Navy), at these sizes in the browser's device toolbar:
     - desktop 1440×900, with the breadcrumb showing "Games ›";
     - desktop 1000×800, where the game name stands alone with no theme button;
     - tablet 1024×768 with touch, which has the timeline button;
     - phone 390×844, which has the dot, the turn tag, whose turn it is, the warnings and ☰ only;
     - phone 390×667, where the header lies over the mat and ☰ and the warnings take the mat's colours.
- **What to look for:**
  - the mark and the game name in a breadcrumb;
  - the branch Select showing `name · #step` in IBM Plex Mono with the git-branch icon;
  - Play/Review tabs with the selected tab filled in the primary colour;
  - Reveal all as a switch with its label;
  - the Live badge with its green dot;
  - the warnings badge in the warn colours, with a triangle and its count;
  - ghost icon buttons with Lucide icons and tooltips on mouse hover, and ☰ as an outline icon button.

  Colours must be the Studio's in every interface and mat pair, with nothing in shadcn's stock neutral grey.
- **Pass:** the header matches the mockup and the design in each interface, mat and size. Note any difference, with a screenshot, as a follow-up.

## 2. The header in Safari on an iPhone and an iPad

- **Who / when:** the maintainer, on a real iPhone and iPad (iOS/iPadOS Safari), before the branch merges. The suite runs only Chromium, because Playwright's WebKit doesn't run on the developer's machine.
- **How:** serve the branch's build where the devices can reach it. Either run the hosted container (`make docker-build && make docker-run`, then open port 8080 from the device), or run `make dev` with `DEV_UI` set to the machine's LAN address, for example `make dev DEV_UI=192.168.1.20:7778`. Then, by touch only:
  1. **iPad, landscape:** tap the branch Select. Its list opens, and tapping another branch checks it out, so the board and the step number change. To get a second branch, rewind from the timeline first.
  2. **iPad:** tap Play, then Review. The mode changes, and the Reveal all switch appears only in review.
  3. **iPad:** tap the Reveal all switch on and off. The reveal border and banner appear and go.
  4. **iPad:** make a warning, then tap the warnings badge. Its list opens. Tap outside it, and it closes.
  5. **iPad:** tap the timeline button. The timeline hides and shows. Tap ☰, and the menu opens.
  6. **iPad:** check that no control needs a long-press or hover. Tooltips don't open on touch, which is expected.
  7. **iPhone, portrait:** the header shows the dot, the turn tag, whose turn it is, the warnings and ☰. Tap the warnings badge, and its list opens and closes. Tap ☰, and the menu opens, with the branch picker, mode and Reveal all inside it.
  8. **iPhone, on a short screen (or in landscape):** the header lies over the mat, and ☰ and the warnings are readable on it.
- **Pass:** every control opens, closes and acts by touch on both devices. Nothing is stuck open, the page doesn't scroll or zoom when a control is tapped, and every target is comfortable to tap.

## 3. Review of the re-recorded full-board baselines

- **Who / when:** the maintainer, before the branch merges.
- **What to look at:** the re-recorded baselines under `web/e2e/__screenshots__/`:
  - `phone/board.png`, `tablet/board.png`, `desktop/board.png`, `wide/board.png`;
  - `desktop/board-docked.png`;
  - `tablet/menu.png`, `desktop/menu.png`.

  Also look at the site's `site/e2e/__screenshots__/{laptop,phone}/docs-whats-new.png`.
- **How:** compare each with its version on the base branch, for example `git diff --stat` and an image diff tool, or by opening the old file (`git show <base>:web/e2e/__screenshots__/desktop/board.png > /tmp/old.png`) beside the new one.
- **What to look for:**
  - Only the header (the top 52px on phone, 60px on tablet, 56px on desktop and wide) has changed.
  - Below it, at most a few dozen pixels may differ, by a shade or two at rounded card corners. That is Chromium's run-to-run anti-aliasing noise, also seen between two recordings of the same build.
  - Anything else changing below the header is a fault. One such change was found and fixed in this work: the card faces' stage text had shrunk under Tailwind's preflight.
  - The site's What's new captures differ only by the new top entry.
- **Pass:** every visible difference is in the header, or is the What's new page's new entry.
