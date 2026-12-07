// A guard for the shadcn restyle of the board's interface (spec
// 20261206135504-8c5d0aa4-interface-restyle): with a mouse, every kind of
// control the restyle redraws keeps the size it had before the restyle
// began, within 4px (the spec's bound), so the board's card size (--cw,
// fitBoard) sees the same room (convention board-never-scrolls). BEFORE
// holds the sizes measured on the board as it was before the restyle, the
// pre-shadcn sizes, keyed by profile and kind. They are never re-measured
// to make a later change pass. Locators are by role and accessible name
// (or match both the old markup and the new), so the spec needs no change
// as each part is rebuilt.
import { test, expect, isTouch, isWide, pile, settle } from './fixtures.js';

// BEFORE: [width, height] in CSS pixels, measured on the unchanged board.
const BEFORE = {
  'desktop:menu item': [256, 34],
  'desktop:menu checkbox': [256, 34],
  'desktop:popover row': [264, 34],
  'desktop:stepper button': [39, 28],
  'desktop:stepper field': [52, 28],
  'desktop:toggle': [72, 26],
  'desktop:attack toggle': [93, 28],
  'desktop:attack primary': [236, 36],
  'desktop:deck row': [236, 32],
  'desktop:count field': [52, 28],
  'desktop:count go': [236, 32],
  'desktop:banner cancel': [78, 44],
  'desktop:pile cell': [36, 36],
  'desktop:view close': [58, 32],
  'desktop:playback button': [36, 36],
  'desktop:go live': [61, 30],
  'desktop:speed select': [48, 30],
  'desktop:line button': [24, 24],
  'desktop:heading button': [71, 26],
  'desktop:counter': [59.2, 28],
  'desktop:prize count': [15.8, 25.9],
  'desktop:pile': [64.2, 28],
  'desktop:flip coin': [99.3, 34],
  'desktop:draw': [57.4, 34],
  'desktop:end turn': [78.4, 34],
  'desktop:quick damage': [32.9, 25.4],
  'wide:menu item': [256, 34],
  'wide:menu checkbox': [256, 34],
  'wide:popover row': [264, 34],
  'wide:stepper button': [39, 28],
  'wide:stepper field': [52, 28],
  'wide:toggle': [72, 26],
  'wide:attack toggle': [93, 28],
  'wide:attack primary': [236, 36],
  'wide:deck row': [236, 32],
  'wide:count field': [52, 28],
  'wide:count go': [236, 32],
  'wide:banner cancel': [78, 44],
  'wide:pile cell': [36, 36],
  'wide:view close': [58, 32],
  'wide:playback button': [36, 36],
  'wide:go live': [61, 30],
  'wide:speed select': [48, 30],
  'wide:line button': [24, 24],
  'wide:heading button': [75.5, 26],
  'wide:prize count': [33.6, 53.3],
  'wide:pile': [138.3, 224.2],
  'wide:flip coin': [215.6, 77.7],
  'wide:draw': [130.8, 77.7],
  'wide:end turn': [175.8, 77.7],
  'wide:quick damage': [60.9, 46.8],
};

const TOLERANCE = 4;

const region = (page, name) => page.getByRole('region', { name, exact: true });
const sheet = (page) => page.locator('[data-mode]').first();
const sheetButton = (page, name) => sheet(page).getByRole('button', { name, exact: true }).first();
const menu = (page) => page.getByRole('menu').first();
const timeline = (page) => page.getByRole('complementary', { name: 'Timeline' });
const playback = (page) => page.getByRole('toolbar', { name: 'Playback' }).first();

async function size(locator) {
  await expect(locator).toBeAttached();
  // Menus and popovers zoom in as they open: measure once they have.
  const b = await locator.evaluate(async (el) => {
    await Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().endTime !== Infinity)
        .map((a) => a.finished.catch(() => {})),
    );
    return el.getBoundingClientRect().toJSON();
  });
  return [Math.round(b.width * 10) / 10, Math.round(b.height * 10) / 10];
}

async function openActive(page) {
  await page.mouse.move(1, 1);
  await region(page, 'p1 Active').locator('.card[title="Makuhita (p1-5)"]').click({ button: 'right' });
  await expect(sheet(page)).toBeVisible();
}

async function closeAll(page) {
  await page.keyboard.press('Escape');
  await page.mouse.move(1, 1);
}

// measure opens each part in turn and reads one control of each kind.
async function measure(page, testInfo) {
  const got = {};

  // The ☰ menu: a command and a checkable setting.
  await page.getByRole('button', { name: 'Menu' }).click();
  await expect(menu(page)).toBeVisible();
  got['menu item'] = await size(menu(page).getByRole('menuitem', { name: 'Deck list' }));
  got['menu checkbox'] = await size(
    menu(page).getByRole('menuitemcheckbox', { name: /^Prize reminders/ }).or(menu(page).locator('label', { hasText: 'Prize reminders' })).first(),
  );
  await closeAll(page);
  await expect(page.getByRole('menu')).toHaveCount(0);

  // The popover a right-click opens: a row, the Damage stepper's button
  // and field, and a condition toggle.
  await openActive(page);
  got['popover row'] = await size(sheetButton(page, 'Retreat'));
  const damage = sheet(page).getByRole('group', { name: 'Damage' });
  got['stepper button'] = await size(damage.getByRole('button', { name: '+10', exact: true }).first());
  got['stepper field'] = await size(damage.getByRole('textbox', { name: 'Damage total' }));
  got['toggle'] = await size(sheet(page).getByRole('button', { name: 'Poisoned', exact: true }));

  // The attack panel: the ×2 Weakness toggle and the attack button.
  const attack = sheet(page).getByRole('group', { name: 'Attack' }).getByRole('button').first();
  await attack.click();
  got['attack toggle'] = await size(sheet(page).getByRole('button', { name: '×2 Weakness' }));
  got['attack primary'] = await size(sheet(page).getByRole('button', { name: /^Attack .* for \d+$/ }));
  await closeAll(page);
  await expect(page.locator('[data-mode]')).toHaveCount(0);

  // The deck's menu: Draw 1, then Draw N's field and button.
  await pile(page, 'Deck').click({ button: 'right' });
  await expect(sheet(page)).toBeVisible();
  got['deck row'] = await size(sheetButton(page, 'Draw 1'));
  await sheetButton(page, 'Draw N…').click();
  got['count field'] = await size(sheet(page).getByRole('textbox', { name: 'Cards to draw' }));
  got['count go'] = await size(sheet(page).getByRole('button', { name: /^Draw \d+$/ }));
  await closeAll(page);
  await expect(page.locator('[data-mode]')).toHaveCount(0);

  // The target banner's Cancel, from Attach on an Energy in the hand.
  await page.getByRole('list', { name: 'p1 hand' }).locator('.card[title="Fighting Energy (p1-18)"]').click({ button: 'right' });
  await expect(sheet(page)).toBeVisible();
  await sheetButton(page, 'Attach').click();
  const cancel = page.locator('.target-banner').getByRole('button', { name: 'Cancel' });
  got['banner cancel'] = await size(cancel);
  await cancel.click();
  await expect(page.locator('.target-banner')).toHaveCount(0);

  // A pile view: an action cell and the close button.
  await page.mouse.move(1, 1);
  await pile(page, 'Discard').click();
  const view = page.getByRole('dialog').filter({ has: page.getByRole('listitem') }).first();
  await expect(view).toBeVisible();
  got['pile cell'] = await size(view.getByRole('group', { name: 'Fighting Energy', exact: true }).first().getByRole('button').first());
  got['view close'] = await size(view.getByRole('button', { name: 'Close', exact: true }).first());
  await closeAll(page);
  await expect(page.getByRole('dialog')).toHaveCount(0);

  // The timeline: playback, speed, a line's Play and a heading's Rewind.
  await settle(page);
  got['playback button'] = await size(playback(page).getByRole('button', { name: 'Previous step' }));
  got['go live'] = await size(playback(page).getByRole('button', { name: /^(Go live|Skip to end)$/ }));
  got['speed select'] = await size(playback(page).getByRole('combobox').first());
  got['line button'] = await size(timeline(page).getByRole('button', { name: /^Play from #/ }).last());
  got['heading button'] = await size(timeline(page).getByRole('button', { name: /^Rewind to the start of/ }).last());

  // The mat: the counters (the opponent's hand, on today's mat only, and
  // the prize count), a pile, the strip's buttons and an Active's quick
  // damage button.
  if (!isWide(testInfo)) got['counter'] = await size(region(page, 'p2 side').getByRole('button', { name: /^Hand \d+$/ }));
  got['prize count'] = await size(region(page, 'p1 side').getByRole('button', { name: /^Open the prizes/ }).last());
  got['pile'] = await size(pile(page, 'Deck').first());
  got['flip coin'] = await size(page.getByRole('button', { name: /^Flip coin/ }));
  got['draw'] = await size(page.getByRole('button', { name: 'Draw', exact: true }));
  got['end turn'] = await size(page.getByRole('button', { name: 'End turn', exact: true }));
  const active = region(page, 'p1 Active');
  await active.locator('.card[title="Makuhita (p1-5)"]').hover();
  got['quick damage'] = await size(active.getByRole('button', { name: '+10', exact: true }));
  return got;
}

test('with a mouse every control keeps the size it had before the restyle', async ({ page }, testInfo) => {
  test.skip(isTouch(testInfo), 'mouse sizes: the desktop and the landscape mat');
  const got = await measure(page, testInfo);
  for (const [kind, [w, h]] of Object.entries(got)) {
    const want = BEFORE[`${testInfo.project.name}:${kind}`];
    expect(want, `a recorded size for ${kind}`).toBeDefined();
    expect(Math.abs(w - want[0]), `${kind} width ${w}, before ${want[0]}`).toBeLessThanOrEqual(TOLERANCE);
    expect(Math.abs(h - want[1]), `${kind} height ${h}, before ${want[1]}`).toBeLessThanOrEqual(TOLERANCE);
  }
});
