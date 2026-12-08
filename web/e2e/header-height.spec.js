// The header's height on each kind of screen. These are the heights the
// board measured before the shadcn redesign (spec
// 20261206125626-af9039a7-shadcn-board-and-duo-layouts), written in as
// constants so a restyled header cannot take room from the board: the
// header may move by at most 4px from them (the spec's success metric),
// and the redesign aims to keep them exactly.
import { test, expect } from './fixtures.js';

// SLACK is how far the header's height may move from today's.
const SLACK = 4;

// HEIGHTS lists, per profile, today's header height at the profile's own
// size and at the extra window sizes each kind of screen meets.
// A phone has no header row since layout A (phone upright): its header,
// the dot and ☰, is a cell of the board beside the opponent's counters
// (phone.spec.js), so it takes no room of its own.
const HEIGHTS = {
  // A touch tablet's header is 60px. Held upright it used to wrap its
  // controls onto a second row, 107px tall; since the tablet upright
  // layout (spec 20261206135504-7a3fb132-layouts-by-screen-shape) it keeps
  // one 60px row, Reveal all moving into ☰.
  tablet: [
    { size: null, height: 60 },
    { size: { width: 768, height: 1024 }, height: 60 },
  ],
  // --header-height, 56px; a narrow desktop window hides the crumb and the
  // theme button but keeps the height.
  desktop: [
    { size: null, height: 56 },
    { size: { width: 1000, height: 800 }, height: 56 },
  ],
  wide: [{ size: null, height: 56 }],
};

test('the header keeps today\'s height on every kind of screen', async ({ page }, testInfo) => {
  test.skip(!HEIGHTS[testInfo.project.name], 'a phone has no header row: its header is a cell of the board, in the opponent\'s counter row (phone.spec.js)');
  for (const { size, height } of HEIGHTS[testInfo.project.name]) {
    if (size) await page.setViewportSize(size);
    const where = size ? `${size.width}×${size.height}` : 'the profile size';
    await expect
      .poll(async () => Math.abs((await page.locator('header').boundingBox()).height - height), {
        message: `header height at ${where} within ${SLACK}px of ${height}px`,
      })
      .toBeLessThanOrEqual(SLACK);
  }
});
