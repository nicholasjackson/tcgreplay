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
const HEIGHTS = {
  // 52px, calc(var(--space-12) + var(--space-1)); on a short phone the
  // header lies over the mat, still 52px tall.
  phone: [
    { size: null, height: 52 },
    { size: { width: 390, height: 667 }, height: 52 },
  ],
  // A touch tablet's header is 60px; held upright the header's controls
  // wrap onto a second row today, 107px tall.
  tablet: [
    { size: null, height: 60 },
    { size: { width: 768, height: 1024 }, height: 107 },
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
