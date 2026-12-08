// Touch-friendly controls: fingertip-sized targets, no hover-only effects
// on a touch screen (hover kept for the mouse), the timeline's buttons
// shown without a hover, and cards a long touch cannot select.
import { test, expect, act, isTouch, pile, isPhone, branchItems, settle, showTimeline, settleSheet, timelineSheet } from './fixtures.js';

const hand = (page) => page.getByRole('list', { name: 'p1 hand' });
const region = (page, name) => page.getByRole('region', { name, exact: true });
const titled = (scope, title) => scope.locator(`.card[title="${title}"]`);
const sheet = (page) => page.locator('[data-mode]');

// tooSmall lists every control and card on screen smaller than 44×44 CSS
// px: buttons, anything acting as one (menu items, tabs, switches,
// options, sliders, comboboxes), selects, text inputs, a checkbox's label
// (its target) and cards.
function tooSmall(page) {
  return page.evaluate(() => {
    const sel = 'button, [role="button"], [role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"], [role="tab"], [role="switch"], [role="option"], [role="slider"], [role="combobox"], select, input:not([type="checkbox"]), label:has(> input[type="checkbox"]), .card';
    return [...document.querySelectorAll(sel)]
      .filter((el) => {
        const r = el.getBoundingClientRect();
        const style = getComputedStyle(el);
        // A tap passes through an element with pointer-events: none (a
        // Pokémon's tucked cards on a touch screen), so it is no target.
        return r.width > 0 && r.height > 0 && style.visibility !== 'hidden' && style.pointerEvents !== 'none' && el.checkVisibility({ opacityProperty: true });
      })
      .map((el) => {
        const r = el.getBoundingClientRect();
        return { el: el.title || el.getAttribute('aria-label') || el.textContent.trim().slice(0, 30) || el.className, w: Math.round(r.width * 10) / 10, h: Math.round(r.height * 10) / 10 };
      })
      .filter((t) => t.w < 43.5 || t.h < 43.5);
  });
}

test('every control and card on the board is at least 44×44 on a touch screen', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  expect(await tooSmall(page)).toEqual([]);
});

test('tucked cards are no targets of their own on a touch screen, so they need no 44px', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await act(page, 'move', { iid: 'p1-9', to: 'bench:0', as: 'tool' });
  await act(page, 'move', { iid: 'p1-58', to: 'active', as: 'energy' });
  await page.reload();
  if (!isPhone(testInfo)) await expect(page.locator('.tuck')).toHaveCount(2);
  expect(await tooSmall(page)).toEqual([]);
});

test('every control in the action sheet is at least 44×44 on a touch screen', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await titled(region(page, 'p1 Active'), 'Makuhita (p1-5)').tap();
  await expect(sheet(page)).toBeVisible();
  await settle(page); // the dialog zooms in as it opens
  expect(await tooSmall(page)).toEqual([]);
});

test('every control in the attack and count panels and the target banner is at least 44×44 on a touch screen', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  // The attack panel, then the target banner its Change › shows.
  await titled(region(page, 'p1 Active'), 'Makuhita (p1-5)').tap();
  await sheet(page).getByRole('group', { name: 'Attack' }).getByRole('button').first().tap();
  await expect(sheet(page).getByRole('textbox', { name: 'Attack damage' })).toBeVisible();
  await settle(page);
  expect(await tooSmall(page), 'attack panel').toEqual([]);
  await sheet(page).getByRole('button', { name: 'Change ›' }).tap();
  await expect(page.getByRole('alert', { name: 'Choose a target' })).toBeVisible();
  expect(await tooSmall(page), 'target banner').toEqual([]);
  await page.getByRole('alert', { name: 'Choose a target' }).getByRole('button', { name: 'Cancel' }).tap();
  await page.keyboard.press('Escape');
  await expect(sheet(page)).toHaveCount(0);
  // Draw N from the deck's menu.
  await pile(page, 'Deck').tap();
  await sheet(page).getByRole('button', { name: 'Draw N…' }).tap();
  await expect(sheet(page).getByRole('textbox', { name: 'Cards to draw' })).toBeVisible();
  await settle(page);
  expect(await tooSmall(page), 'count panel').toEqual([]);
});

test('every control in a pile view is at least 44×44 on a touch screen', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await pile(page, 'Discard').tap();
  await expect(page.locator('[data-kind]')).toBeVisible();
  await settle(page); // the view zooms in as it opens
  expect(await tooSmall(page)).toEqual([]);
});

test('every control in ☰, its Timeline submenu and the timeline sheet is at least 44×44 on a touch screen', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await page.getByRole('button', { name: 'Menu' }).tap();
  await expect(page.getByRole('menu').first()).toBeVisible();
  await settle(page);
  expect(await tooSmall(page)).toEqual([]);
  const sub = page.getByRole('menuitem', { name: 'Timeline', exact: true });
  if (await sub.count()) {
    // A tablet's Timeline submenu, whose Show timeline slides the
    // timeline's sheet in over the board.
    await sub.tap();
    await expect(page.getByRole('menu')).toHaveCount(2);
    await settle(page);
    expect(await tooSmall(page)).toEqual([]);
    await page.getByRole('menuitem', { name: 'Show timeline', exact: true }).tap();
    await expect(page.getByRole('menu')).toHaveCount(0);
    await expect(timelineSheet(page).getByRole('complementary', { name: 'Timeline' })).toBeVisible();
    await settleSheet(page);
    await settle(page);
    expect(await tooSmall(page)).toEqual([]);
  } else {
    // A phone shows the timeline in a sheet.
    await page.getByRole('menuitem', { name: 'Show timeline' }).tap();
    await expect(page.locator('aside.sheet')).toBeVisible();
    await settle(page);
    expect(await tooSmall(page)).toEqual([]);
  }
});

// A phone held sideways (the iPhone Duo folded, 678×466) gets layout B on
// the tablet profile's touch screen: its board, ☰ and a card's menu keep
// every control a fingertip wide too.
test('every control on the phone sideways board, in ☰ and in a card\'s menu is at least 44×44 at 678×466', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch screen resized to a phone held sideways');
  await page.setViewportSize({ width: 678, height: 466 });
  await expect.poll(() => page.locator('.app').getAttribute('data-layout')).toBe('phone-sideways');
  await expect(page.locator('main')).toBeVisible();
  await settle(page);
  expect(await tooSmall(page), 'the board').toEqual([]);

  await page.getByRole('button', { name: 'Menu' }).tap();
  await expect(page.getByRole('menu').first()).toBeVisible();
  await settle(page);
  expect(await tooSmall(page), '☰').toEqual([]);
  await page.keyboard.press('Escape');
  await expect(page.getByRole('menu')).toHaveCount(0);

  await titled(region(page, 'p1 Active'), 'Makuhita (p1-5)').tap();
  await expect(page.locator('[data-mode="phone"]')).toBeVisible();
  await settle(page); // the Drawer slides up as it opens
  expect(await tooSmall(page), 'a card\'s menu').toEqual([]);
});

// scaleOf is a card's current scale from its computed transform.
// Every touch layout keeps every control a fingertip wide, on the board,
// in ☰ and in a card's menu: phone upright and its compact form (the Duo
// folded, without and with Safari's toolbars), phone sideways, tablet
// upright and the landscape mat (the Duo open, either way up).
for (const [width, height, layout] of [[466, 678, 'phone-upright'], [466, 490, 'phone-compact'], [678, 466, 'phone-sideways'], [669, 951, 'tablet-upright'], [951, 669, 'landscape']]) {
  test(`every control on the ${layout} board, in ☰ and in a card's menu is at least 44×44 at ${width}×${height}`, async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'tablet', 'a touch screen resized to each layout');
    await page.setViewportSize({ width, height });
    await page.reload();
    await expect(page.locator('header .dot.on')).toBeVisible();
    await expect.poll(() => page.locator('.app').getAttribute('data-layout')).toBe(layout);
    await settle(page);
    expect(await tooSmall(page), 'the board').toEqual([]);

    await page.getByRole('button', { name: 'Menu' }).tap();
    await expect(page.getByRole('menu').first()).toBeVisible();
    await settle(page);
    expect(await tooSmall(page), '☰').toEqual([]);
    await page.keyboard.press('Escape');
    await expect(page.getByRole('menu')).toHaveCount(0);

    await titled(region(page, 'p1 Active'), 'Makuhita (p1-5)').tap();
    await expect(sheet(page)).toBeVisible();
    await settle(page); // a phone's Drawer slides up as it opens
    expect(await tooSmall(page), 'a card\'s menu').toEqual([]);
  });
}

function scaleOf(card) {
  return card.evaluate((el) => {
    const t = getComputedStyle(el).transform;
    return t === 'none' ? 1 : new DOMMatrix(t).a;
  });
}

test('a touched card does not enlarge or reveal the quick damage buttons', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  const riolu = titled(region(page, 'p1 bench 1'), 'Riolu (p1-1)');
  await riolu.tap();
  await page.keyboard.press('Escape');
  await expect(sheet(page)).toHaveCount(0);
  await page.waitForTimeout(400);
  expect(await scaleOf(riolu)).toBe(1);
  await expect(region(page, 'p1 bench 1').locator('.controls')).toBeHidden();
});

test('with a mouse, hover enlarges a card and shows the quick damage buttons', async ({ page }, testInfo) => {
  test.skip(isTouch(testInfo), 'mouse hover');
  const riolu = titled(region(page, 'p1 bench 1'), 'Riolu (p1-1)');
  await riolu.hover();
  await expect.poll(() => scaleOf(riolu)).toBeGreaterThan(1);
  await expect(region(page, 'p1 bench 1').locator('.controls')).toHaveCSS('opacity', '1');
  await expect(region(page, 'p1 bench 1').locator('.controls').getByRole('button', { name: '+10' })).toBeVisible();
});

test('the timeline shows its rewind and play buttons on a touch screen, and they work', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  // A phone keeps the timeline behind ☰, a tablet behind the header's
  // button.
  await showTimeline(page, testInfo);
  // A tablet's timeline sheet has no per-line or heading
  // buttons (the Studio design): tapping a line shows its two. A phone's
  // sheet keeps them on every line and heading.
  const tablet = testInfo.project.name === 'tablet';
  const line = page.locator('.line').filter({ hasText: 'Move Riolu' }).first();
  const rewind = line.getByRole('button', { name: /^Rewind to just after #/ });
  const play = line.getByRole('button', { name: /^Play from #/ });
  await line.scrollIntoViewIfNeeded();
  if (tablet) {
    await expect(rewind).toHaveCount(0);
    await line.locator('.row').tap();
  }
  await expect(rewind).toHaveCSS('opacity', '1');
  await expect(play).toBeVisible();
  // The heading's rewind and play show too, on a phone.
  if (!tablet) {
    const heading = page.locator('h3').first();
    await expect(heading.getByRole('button', { name: /^Rewind to the (start|end) of / })).toHaveCSS('opacity', '1');
    await expect(heading.getByRole('button', { name: /^Play from the (start|end) of / })).toBeVisible();
  }

  const id = Number((await line.locator('.id').innerText()).slice(1));
  await rewind.tap();
  // The board rewinds to just after that line, on a branch of its own.
  await expect.poll(async () => Number((await page.locator('.line .id').last().innerText()).slice(1))).toBe(id);
  // The branch picker gains the new branch (behind ☰ on a phone, under
  // the timeline sheet; in the header on a tablet, the sheet closed first
  // as on a phone, and opened again after).
  await page.getByRole('button', { name: 'Close the timeline' }).tap();
  await expect(page.locator('aside')).toHaveCount(0);
  if (isPhone(testInfo)) {
    await page.getByRole('button', { name: 'Menu' }).tap();
    await expect(await branchItems(page)).toHaveCount(2);
    await page.keyboard.press('Escape');
    await expect(page.getByRole('menu')).toHaveCount(0);
  } else {
    // The tablet's header Select lists its branches once opened.
    await page.getByRole('combobox', { name: 'branch' }).tap();
    await expect(page.getByRole('listbox').getByRole('option')).toHaveCount(2);
    await page.keyboard.press('Escape');
    await expect(page.getByRole('listbox')).toHaveCount(0);
  }
  await showTimeline(page, testInfo);

  const again = page.locator('.line').filter({ hasText: 'Move Riolu' }).first();
  if (tablet && (await again.locator('.row').getAttribute('aria-expanded')) !== 'true') await again.locator('.row').tap();
  await again.getByRole('button', { name: /^Play from #/ }).tap();
  await expect(page.locator('.line.now')).toHaveCount(1);
});

test('tapping a card in a pile or search view shows it large with its actions', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await pile(page, 'Discard').tap();
  await titled(page.locator('[data-kind]'), 'Fighting Energy (p1-16)').tap();
  await expect(titled(sheet(page), 'Fighting Energy (p1-16)')).toBeVisible();
  // The mouse-only preview beside the view does not stick after a tap.
  await expect(page.locator('img.preview')).toHaveCount(0);
  await sheet(page).getByRole('button', { name: 'Close' }).tap();
  await page.locator('[data-kind]').getByRole('button', { name: 'Close' }).tap();

  await pile(page, 'Deck').tap();
  await sheet(page).getByRole('button', { name: 'Search…', exact: true }).tap();
  const first = page.locator('[data-kind] .prow .card').first();
  const title = await first.getAttribute('title');
  await first.tap();
  await expect(titled(sheet(page), title)).toBeVisible();
});

test('tapping a card in the deck list shows it enlarged with its text', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await pile(page, 'Deck').tap();
  await sheet(page).getByRole('button', { name: 'Deck list…', exact: true }).tap();
  await page.locator('[data-kind] .card[title^="Lucario ("]').tap();
  await expect(page.locator('.zoom')).toBeVisible();
  await expect(page.locator('.zoom pre')).toContainText('Lucario (tst-2)');
});

test('a long touch on a card selects nothing and opens no callout', async ({ page }) => {
  const card = titled(hand(page), 'Riolu (p1-2)');
  expect(await card.evaluate((el) => getComputedStyle(el).userSelect)).toBe('none');
  // Chromium drops -webkit-touch-callout (it is iOS only), so check the
  // built stylesheet carries it for cards.
  const css = await page.evaluate(async () => {
    const hrefs = [...document.querySelectorAll('link[rel="stylesheet"]')].map((l) => l.href);
    return (await Promise.all(hrefs.map((h) => fetch(h).then((r) => r.text())))).join('\n');
  });
  expect(css).toMatch(/\.card\.svelte-[a-z0-9]+\{[^}]*-webkit-touch-callout:none/);
});

test('on a touch screen the pile and deck views close with an X icon, full screen on a phone', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  const modal = page.locator('[data-kind]');
  for (const open of [() => pile(page, 'Discard').tap(), () => openSearch(page)]) {
    await open();
    await expect(modal).toBeVisible();
    await settle(page); // the dialog zooms in as it opens
    // One close, the X icon (as in the action sheet), at least 44px; the
    // deck search keeps Done beside it.
    const close = modal.getByRole('button', { name: 'Close', exact: true });
    await expect(close).toHaveCount(1);
    await expect(close.locator('svg')).toHaveCount(1);
    // An icon, no visible word (the sr-only name is clipped to 1px).
  expect(await close.evaluate((b) => [...b.querySelectorAll('*')].filter((e) => !e.closest('svg') && e.getBoundingClientRect().width > 1 && e.textContent.trim()).length)).toBe(0);
    expect((await close.boundingBox()).height).toBeGreaterThanOrEqual(44);
    if (isPhone(testInfo)) expect(await modal.boundingBox()).toEqual({ x: 0, y: 0, width: 390, height: 844 });
    await modal.getByRole('button', { name: 'Close' }).tap();
    await expect(modal).toHaveCount(0);
  }
});

test('with a mouse the pile view closes with the same X', async ({ page }, testInfo) => {
  test.skip(isTouch(testInfo), 'mouse');
  await pile(page, 'Discard').click();
  const close = page.locator('[data-kind]').getByRole('button', { name: 'Close', exact: true });
  await expect(close.locator('svg')).toHaveCount(1);
  // An icon, no visible word (the sr-only name is clipped to 1px).
  expect(await close.evaluate((b) => [...b.querySelectorAll('*')].filter((e) => !e.closest('svg') && e.getBoundingClientRect().width > 1 && e.textContent.trim()).length)).toBe(0);
  await close.click();
  await expect(page.locator('[data-kind]')).toHaveCount(0);
});

// openSearch opens the deck search from the deck's actions.
async function openSearch(page) {
  await pile(page, 'Deck').tap();
  await sheet(page).getByRole('button', { name: 'Search…', exact: true }).tap();
}
