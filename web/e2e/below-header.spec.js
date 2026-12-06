// A guard for the shadcn redesign of the header (spec
// 20261206125626-af9039a7-shadcn-board-and-duo-layouts): captures of the
// board below the header, in every profile, recorded from the board as it
// was before the redesign began. The header may change; nothing under it
// may move by a pixel. Unlike the full-board baselines in
// screenshots.spec.js, these are never re-recorded for a header change.
// The phone profile's 390×844 is tall enough that the header takes its own
// 52px row rather than lying over the mat, so the capture starts under it.
import { test, expect, settle } from './fixtures.js';

test('the board below the header looks as recorded', async ({ page }) => {
  await settle(page);
  const bottom = await page.evaluate(() => Math.ceil(document.querySelector('header').getBoundingClientRect().bottom));
  const { width, height } = page.viewportSize();
  await expect(page).toHaveScreenshot('below-header.png', { clip: { x: 0, y: bottom, width, height: height - bottom } });
});
