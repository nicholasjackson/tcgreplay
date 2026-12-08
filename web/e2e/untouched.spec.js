// A guard for the shadcn restyle of the board's interface (spec
// 20261206135504-8c5d0aa4-interface-restyle): the restyle redraws the
// controls, never the cards, the Energy dots, the prize pips or the mat's
// surface. These clipped captures, in every profile, were recorded from
// the board as it was before the restyle began. Unlike the full-board
// baselines in screenshots.spec.js, they are never re-recorded for the
// restyle: a difference here is a regression. The phone and tablet
// captures were re-recorded on purpose once, by spec
// 20261206135504-7a3fb132-layouts-by-screen-shape, whose layouts resize
// the cards on those profiles (and turn the tablet's 1024×768 into the
// landscape mat, with its own pips and surface); outside a deliberate
// layout change they are still never re-recorded.
import { test, expect, act, isPhone, settle } from './fixtures.js';

const region = (page, name) => page.getByRole('region', { name, exact: true });

// clipOf is the box around every element a locator matches, for a capture
// of the elements themselves without the control that may hold them.
async function clipOf(locator) {
  const boxes = await locator.evaluateAll((els) => els.map((el) => el.getBoundingClientRect().toJSON()));
  expect(boxes.length).toBeGreaterThan(0);
  const x = Math.floor(Math.min(...boxes.map((b) => b.x)));
  const y = Math.floor(Math.min(...boxes.map((b) => b.y)));
  const right = Math.ceil(Math.max(...boxes.map((b) => b.x + b.width)));
  const bottom = Math.ceil(Math.max(...boxes.map((b) => b.y + b.height)));
  return { x, y, width: right - x, height: bottom - y };
}

// surfaceClip finds the first patch of the board area, scanning from its
// top left, where every point is the mat itself (<main>), clear of any
// panel, card or control (the landscape mat's transparent .board box
// counts as the mat): 120×80 where the board has room, smaller where
// its rows sit close (the phone's gaps are 13px).
async function surfaceClip(page) {
  const clip = await page.evaluate(() => {
    const main = document.querySelector('main');
    const r = main.getBoundingClientRect();
    const board = main.querySelector(':scope > .board');
    const bare = (x, y) => {
      const el = document.elementFromPoint(x, y);
      return el === main || (board && el === board);
    };
    for (const [W, H] of [[120, 80], [60, 40], [40, 10]]) {
      const step = Math.max(2, H / 10);
      for (let y = Math.ceil(r.top) + 2; y + H <= r.bottom - 2; y += step) {
        for (let x = Math.ceil(r.left) + 2; x + W <= r.right - 2; x += step) {
          let ok = true;
          for (let dy = 0; ok && dy <= H; dy += Math.min(10, H)) for (let dx = 0; ok && dx <= W; dx += 10) ok = bare(x + dx, y + dy);
          if (ok) return { x, y, width: W, height: H };
        }
      }
    }
    return null;
  });
  expect(clip, 'a patch of bare mat').not.toBeNull();
  return clip;
}

test.beforeEach(async ({ page }) => {
  // Two Energy on your Active Makuhita, so its readout shows dots.
  await act(page, 'move', { iid: 'p1-58', to: 'active', as: 'energy' });
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
  await settle(page);
});

test('the cards look as they did before the restyle', async ({ page }) => {
  await expect(region(page, 'p1 Active').locator('.main > .card')).toHaveScreenshot('card-active.png');
  await expect(region(page, 'p1 bench 1').locator('.main > .card')).toHaveScreenshot('card-bench.png');
  const handCard = page.getByRole('list', { name: 'p1 hand' }).locator('.card').first();
  await handCard.scrollIntoViewIfNeeded();
  await settle(page);
  await expect(handCard).toHaveScreenshot('card-hand.png');
});

test('the Energy dots look as they did before the restyle', async ({ page }) => {
  await expect(region(page, 'p1 Active').locator('.dots').first()).toHaveScreenshot('energy.png');
});

test('the prize pips look as they did before the restyle', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'the phone shows prizes as a counter, not pips');
  await expect(page).toHaveScreenshot('prize-pips.png', { clip: await clipOf(region(page, 'p1 side').locator('.pip')) });
});

test('the mat surface looks as it did before the restyle', async ({ page }) => {
  await expect(page).toHaveScreenshot('mat-surface.png', { clip: await surfaceClip(page) });
});
