// Screenshot baselines of the board in every layout: phone, tablet,
// desktop and wide (the landscape mat) from the fixed position, plus the
// desktop with the timeline docked below, and a card's actions in each of
// their three containers: the desktop popover, the tablet panel and the
// phone sheet. They prove a change that should
// look the same does, and are re-recorded deliberately when the look
// changes (npx playwright test e2e/screenshots.spec.js --update-snapshots).
// The tablet profile also records the touch layouts it does not start in:
// the compact phone form, phone sideways and tablet upright, for the
// design review. Captures park the pointer and wait for finite
// animations, so they repeat.
import { test, expect, isTouch, settle } from './fixtures.js';

test('the board looks as recorded', async ({ page }) => {
  await settle(page);
  await expect(page).toHaveScreenshot('board.png');
});

test('the board with the timeline docked below looks as recorded', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop', 'the docked timeline is a desktop layout');
  await page.evaluate(() => localStorage.setItem('panelAt', 'bottom'));
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
  await expect(page.locator('.body.panel.bottom')).toBeVisible();
  await settle(page);
  await expect(page).toHaveScreenshot('board-docked.png');
});

// A card's actions, opened on your Active Makuhita: right-clicked open as
// the popover on desktop, tapped open as the panel on a tablet and the
// full-screen sheet on a phone. The landscape mat's popover is the
// desktop's, so it is not recorded twice.
test('a card\'s actions look as recorded in their container', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name === 'wide', 'the same popover as desktop');
  const active = page.getByRole('region', { name: 'p1 Active', exact: true }).locator('.card[title="Makuhita (p1-5)"]');
  if (isTouch(testInfo)) await active.tap();
  else await active.click({ button: 'right' });
  const sheet = page.locator('[data-mode]');
  await expect(sheet).toHaveAttribute('data-mode', isTouch(testInfo) ? testInfo.project.name : 'popover');
  await settle(page);
  await expect(page).toHaveScreenshot('menu.png');
});

// The touch layouts by screen shape (spec
// 20261206135504-7a3fb132-layouts-by-screen-shape), on the tablet
// profile's touch screen resized: the compact phone form (the iPhone Duo
// folded with Safari's toolbars), phone sideways (the Duo folded, held
// sideways) and tablet upright (the Duo open, held upright).
for (const [name, width, height, layout] of [['compact', 466, 490, 'phone-compact'], ['sideways', 678, 466, 'phone-sideways'], ['upright', 669, 951, 'tablet-upright']]) {
  test(`the ${layout} board looks as recorded at ${width}×${height}`, async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'tablet', 'a touch screen resized to each layout');
    await page.setViewportSize({ width, height });
    await page.reload();
    await expect(page.locator('header .dot.on')).toBeVisible();
    await expect.poll(() => page.locator('.app').getAttribute('data-layout')).toBe(layout);
    await settle(page);
    await expect(page).toHaveScreenshot(`${name}.png`);
  });
}
