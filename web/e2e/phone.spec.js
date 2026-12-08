// The phone board (phone upright, layout A): no sideways page scroll,
// counters for each player's piles and prizes, both Actives in one row, a
// bench row reaching all 8 slots, the board's own header (the dot and ☰,
// beside the opponent's counters) with the header's controls behind ☰,
// and a notice when the phone is held sideways. Tablets
// and desktops keep the mat.
import { test, expect, act, isPhone, isTouch, isLandscape, pile, menuOf, branchItems, timelineItem, showTimeline } from './fixtures.js';

const region = (page, name) => page.getByRole('region', { name, exact: true });
const counters = (page, seat) => page.getByRole('group', { name: `${seat} counters` });
const chip = (page, seat, name) => counters(page, seat).getByRole('button', { name: new RegExp(`^${name} `) });
const menu = (page) => page.getByRole('button', { name: 'Menu' });

test('a phone in portrait has no sideways scroll, and its cards are large enough to read and tap', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  // Neither the page nor the board inside it scrolls sideways.
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  expect(await page.locator('main').evaluate((m) => m.scrollWidth - m.clientWidth)).toBe(0);
  for (const title of ['Makuhita (p1-5)', 'Riolu (p1-1)', 'Makuhita (p2-5)', 'Riolu (p1-2)', 'Band (p1-9)']) {
    const box = await page.locator(`.card[title="${title}"]`).first().boundingBox();
    expect(box.width, title).toBeGreaterThanOrEqual(48);
  }
});

test('the phone board fits the screen with the hand along the bottom, no scrolling', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  // 390×664 is an iPhone 13 in Safari, its toolbars showing.
  for (const size of [{ width: 390, height: 844 }, { width: 390, height: 664 }, { width: 375, height: 812 }, { width: 375, height: 667 }]) {
    await page.setViewportSize(size);
    const fit = () =>
      page.evaluate(() => {
        const hand = document.querySelector('[aria-label="p1 hand"]').getBoundingClientRect();
        const main = document.querySelector('main');
        return { page: document.documentElement.scrollHeight - innerHeight, board: main.scrollHeight - main.clientHeight, handOver: Math.round(hand.bottom) - innerHeight };
      });
    // The cards follow the board area's measured height, a frame after
    // the resize.
    const at = `${size.width}×${size.height}`;
    await expect.poll(async () => (await fit()).page, `page scroll at ${at}`).toBeLessThanOrEqual(0);
    await expect.poll(async () => (await fit()).handOver, `hand on screen at ${at}`).toBeLessThanOrEqual(0);
    await expect.poll(async () => (await fit()).board, `board scroll at ${at}`).toBeLessThanOrEqual(0);
    // The rows, side-by-side items counted once, fit the board's height.
    await expect.poll(() => overflow(page), `rows overflow at ${at}`).toBeLessThanOrEqual(0.5);
  }
  // Each counter bar is one row.
  for (const seat of ['p1', 'p2']) {
    const chips = await page.getByRole('group', { name: `${seat} counters` }).getByRole('button').evaluateAll((bs) => bs.map((b) => Math.round(b.getBoundingClientRect().top)));
    expect(new Set(chips).size, `${seat} counters on one row`).toBe(1);
  }
});

// overflow sums the phone board's rows, flattening the halves (laid out
// as display: contents, gotcha board-mat-display-contents) and counting
// items side by side (the header beside the opponent's counters, the two
// Actives) as one row by the tallest, as fitBoard does, with the least gap
// between rows, less the board's height.
async function overflow(page) {
  return page.locator('main').evaluate((m) => {
    const flat = (els) => els.flatMap((c) => (getComputedStyle(c).display === 'contents' ? flat([...c.children]) : [c]));
    const boxes = flat([...m.children])
      .filter((c) => getComputedStyle(c).position !== 'absolute')
      .map((c) => c.getBoundingClientRect())
      .sort((a, b) => a.top - b.top);
    const rows = [];
    for (const r of boxes) {
      const last = rows.at(-1);
      if (last && r.top < last.bottom - 1) {
        last.bottom = Math.max(last.bottom, r.bottom);
        last.h = Math.max(last.h, r.height);
      } else rows.push({ bottom: r.bottom, h: r.height });
    }
    const cs = getComputedStyle(m);
    const gaps = (parseFloat(cs.rowGap) || 0) * (rows.length - 1);
    return rows.reduce((h, r) => h + r.h, gaps + parseFloat(cs.paddingTop) + parseFloat(cs.paddingBottom)) - m.clientHeight;
  });
}

test('a busy phone board still fits: a two-row strip and Pokémon with several attachments', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  await page.setViewportSize({ width: 390, height: 664 });
  // An open action adds End action to the strip; Tools and Energy pile up.
  await act(page, 'play_trainer', { iid: 'p1-7' });
  for (const [iid, as] of [['p1-9', 'tool'], ['p1-17', 'energy'], ['p1-18', 'energy']]) await act(page, 'move', { iid, to: 'bench:1', as });
  await expect(page.getByRole('button', { name: 'End action', exact: true })).toBeVisible();
  // The phone draws the Energy as dots under the card, no attachment hangs
  // below it.
  await expect(region(page, 'p1 bench 2').getByLabel('2 Energy')).toBeVisible();
  await expect(region(page, 'p1 bench 2').locator('.tuck')).toHaveCount(0);
  await expect.poll(() => overflow(page)).toBeLessThanOrEqual(0);
  // Both players' counters are on screen, above the hand.
  const hand = await page.getByRole('list', { name: 'p1 hand' }).boundingBox();
  for (const seat of ['p1', 'p2']) {
    const bar = await page.getByRole('group', { name: `${seat} counters` }).boundingBox();
    expect(bar.y, `${seat} counters on screen`).toBeGreaterThanOrEqual(0);
    expect(bar.y + bar.height, `${seat} counters above the hand`).toBeLessThanOrEqual(hand.y + 1);
  }
});

// cwOf reads the board's card width, --cw on .app.
function cwOf(page) {
  return page.evaluate(() => {
    const probe = document.createElement('div');
    probe.style.width = 'var(--cw)';
    document.querySelector('.app').append(probe);
    const cw = probe.getBoundingClientRect().width;
    probe.remove();
    return cw;
  });
}

test('the phone board is layout A: the header in the opponent\'s counters, both Actives in one row, the strip above your Bench, cards at --cw', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  const b = async (l) => {
    const r = await l.boundingBox();
    return { ...r, right: r.x + r.width, bottom: r.y + r.height };
  };
  await expect(page.locator('.app')).toHaveAttribute('data-layout', 'phone-upright');
  // No header row above the board: the only header is the board's own,
  // a cell of <main>.
  await expect(page.locator('header')).toHaveCount(1);
  await expect(page.locator('main > header.phone-head')).toHaveCount(1);
  const head = await b(page.locator('header'));
  const main = await b(page.locator('main'));
  const top = await b(counters(page, 'p2'));
  const p2Bench = await b(page.locator('.side.phone.mirrored .bench'));
  const p1Active = await b(region(page, 'p1 Active'));
  const p2Active = await b(region(page, 'p2 Active'));
  const strip = await b(page.locator('.strip'));
  const p1Bench = await b(page.locator('.side.phone:not(.mirrored) .bench'));
  const bottom = await b(counters(page, 'p1'));
  const hand = await b(page.getByRole('list', { name: 'p1 hand' }));
  // The header (the dot and ☰) shares the opponent's counter row, to its
  // left, at the top of the board.
  expect(head.y, 'the header in the opponent\'s counter row').toBeLessThan(top.bottom);
  expect(head.bottom, 'the header in the opponent\'s counter row').toBeGreaterThan(top.y);
  expect(head.right, 'the header left of the counters\' chips').toBeLessThanOrEqual((await b(counters(page, 'p2').getByRole('button').first())).x + 1);
  expect(Math.min(head.y, top.y) - main.y, 'the first row at the top of the board').toBeLessThanOrEqual(1);
  // Both Actives share a row, yours on the left, each about half the
  // board's width.
  expect(Math.abs(p1Active.y - p2Active.y), 'the Actives\' tops level').toBeLessThanOrEqual(2);
  expect(p1Active.right, 'your Active left of the opponent\'s').toBeLessThanOrEqual(p2Active.x);
  for (const [who, a] of [['p1', p1Active], ['p2', p2Active]]) {
    expect(a.width, `${who} Active about half the width`).toBeGreaterThan(main.width * 0.4);
    expect(a.width, `${who} Active about half the width`).toBeLessThanOrEqual(main.width * 0.5);
  }
  const actives = { y: Math.min(p1Active.y, p2Active.y), bottom: Math.max(p1Active.bottom, p2Active.bottom) };
  // Top to bottom: the opponent's counters (and the header), Bench, the
  // Actives, the strip, your Bench, counters and hand, 10px off the foot,
  // with at least the least gap (4px) between rows.
  const first = { y: Math.min(head.y, top.y), bottom: Math.max(head.bottom, top.bottom) };
  const rows = [first, p2Bench, actives, strip, p1Bench, bottom, hand];
  const names = ['counters', 'opponent\'s Bench', 'Actives', 'strip', 'your Bench', 'your counters', 'hand'];
  for (let i = 1; i < rows.length; i++) expect(rows[i].y - rows[i - 1].bottom, `gap above the ${names[i]}`).toBeGreaterThanOrEqual(3.5);
  expect(844 - hand.bottom).toBeCloseTo(10, 0);
  // Each row is 12px in from the screen's edges (a counter bar's chips,
  // the Actives' outer edges).
  const chips = async (seat) => {
    const all = counters(page, seat).getByRole('button');
    const [first, last] = [await b(all.first()), await b(all.last())];
    return { x: first.x, right: last.right };
  };
  expect(head.x + 12, 'the header\'s dot 12px in').toBeCloseTo((await b(page.locator('header .dot'))).x, 0);
  const edges = [
    ['p2 counters', { x: head.x + 12, right: (await chips('p2')).right }],
    ['p2 Bench', p2Bench],
    ['Actives', { x: p1Active.x, right: p2Active.right }],
    ['strip', strip],
    ['p1 Bench', p1Bench],
    ['p1 counters', await chips('p1')],
  ];
  for (const [i, r] of edges) {
    expect(r.x, `${i} left`).toBeCloseTo(12, 0);
    expect(390 - r.right, `${i} right`).toBeCloseTo(12, 0);
  }
  // A benched card is --cw wide, no longer capped at 56px: at 390×844 the
  // width bounds it, five across, (390 - 72) / 5.
  const cw = await cwOf(page);
  expect(cw, '--cw at 390×844').toBeCloseTo((390 - 72) / 5, 0);
  expect((await b(region(page, 'p1 bench 1').locator('.card'))).width).toBeCloseTo(cw, 0);
  expect((await b(region(page, 'p2 bench 1').locator('.card'))).width).toBeCloseTo(cw, 0);
  // Each empty spot is a box of a card's size.
  const empty = await b(region(page, 'p1 bench 5'));
  expect(empty.width).toBeCloseTo(cw, 0);
  expect(empty.height).toBeCloseTo((cw * 88) / 63, 0);
  // Both Active cards and the hand's cards are 1.07 --cw; no "N Energy"
  // or "HP" words, and no attached card hanging below.
  for (const seat of ['p1', 'p2']) expect((await b(region(page, `${seat} Active`).locator('.main .card'))).width, `${seat} Active card`).toBeCloseTo(1.07 * cw, 0);
  expect((await b(page.getByRole('list', { name: 'p1 hand' }).locator('.card').first())).width, 'a hand card').toBeCloseTo(1.07 * cw, 0);
  await expect(region(page, 'p1 Active').locator('.readout')).not.toContainText('Energy');
  await expect(region(page, 'p1 Active').locator('.readout')).not.toContainText('HP');
  await expect(region(page, 'p1 Active').getByLabel('1 Energy')).toBeVisible();
  await expect(region(page, 'p1 Active').locator('.tuck')).toHaveCount(0);
  // The strip: the Stadium, the turn over its name, a 44px coin and End
  // turn; no Draw.
  await expect(page.locator('.strip .turn')).toBeVisible();
  await expect(page.locator('.strip .turn')).toHaveText(/T1\s*Your turn/);
  await expect(page.locator('.strip .stadium-name')).toHaveText(/Arena/);
  const coin = await b(page.locator('.strip').getByRole('button', { name: 'Flip coin' }));
  expect(coin.width).toBeCloseTo(44, 0);
  expect(coin.height).toBeCloseTo(44, 0);
  await expect(page.locator('.strip').getByRole('button', { name: 'End turn' })).toBeVisible();
  await expect(page.locator('.strip').getByRole('button', { name: 'Draw', exact: true })).toHaveCount(0);
});

test('on a phone the Deck counter draws, as the strip has no Draw', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  await expect(chip(page, 'p1', 'Hand')).toHaveText('Hand 8');
  await chip(page, 'p1', 'Deck').tap();
  await page.getByRole('dialog', { name: 'Your deck' }).getByRole('button', { name: 'Draw 1' }).tap();
  await expect(chip(page, 'p1', 'Hand')).toHaveText('Hand 9');
  await expect(chip(page, 'p1', 'Deck')).toHaveText('Deck 39');
});

test('a Pokémon\'s attachments are listed last in its phone sheet, each opening its card\'s view with its actions', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  await act(page, 'move', { iid: 'p1-9', to: 'active', as: 'tool' });
  await page.locator('.card[title="Makuhita (p1-5)"]').tap();
  const sheet = page.getByRole('dialog', { name: 'Makuhita' });
  const attached = sheet.getByRole('group', { name: 'Attached' });
  await expect(attached.getByRole('button')).toHaveText([/^Band\s*Tool/, /^Fighting Energy\s*Energy/]);
  await expect(attached.locator('.thumb')).toHaveCount(2);
  // The Energy's view replaces the sheet and offers its moves.
  await attached.getByRole('button', { name: /^Fighting Energy/ }).tap();
  const energy = page.getByRole('dialog', { name: 'Fighting Energy' });
  await expect(energy).toHaveClass(/\bzoom\b/);
  await expect(page.locator('[data-mode]')).toHaveCount(0);
  await expect(energy).toContainText('Energy on Active (Makuhita)');
  await energy.getByRole('button', { name: 'To hand' }).tap();
  await expect(energy).toHaveCount(0);
  // 8 in hand, less the Band, plus the Energy.
  await expect(chip(page, 'p1', 'Hand')).toHaveText('Hand 8');
  await expect(region(page, 'p1 Active').getByLabel('1 Energy')).toHaveCount(0);
});

test('on a phone the warnings are a count on ☰ and a list inside it', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  await expect(menu(page).getByLabel(/^\d+ warnings$/)).toHaveCount(0);
  // Half of a Stadium played as a pair, played alone, warns.
  await act(page, 'move', { iid: 'p1-59', to: 'hand' });
  await act(page, 'play_trainer', { iid: 'p1-59' });
  const badge = menu(page).getByLabel(/^\d+ warnings$/);
  await expect(badge).toBeVisible();
  await expect(badge).toHaveText(/^\d+$/);
  // The phone has no separate warnings button: the count rides on ☰,
  // which is a fingertip wide.
  await expect(page.locator('header').getByRole('button', { name: /^\d+ warnings?$/ })).toHaveCount(0);
  const box = await menu(page).boundingBox();
  expect(box.height).toBeGreaterThanOrEqual(44);
  expect(box.width).toBeGreaterThanOrEqual(44);
  // The badge sits on ☰'s corner.
  const bb = await badge.boundingBox();
  expect(bb.x + bb.width / 2, 'the badge on ☰').toBeGreaterThan(box.x + box.width / 2);
  expect(bb.y + bb.height / 2, 'the badge on ☰').toBeLessThan(box.y + box.height / 2);
  // ☰ lists them, on screen.
  await menu(page).tap();
  const list = menuOf(page).locator('.warning');
  const n = Number(await badge.textContent());
  await expect(list).toHaveCount(n);
  await expect(list.first()).toContainText('is played as a pair');
  const lb = await menuOf(page).boundingBox();
  expect(lb.x).toBeGreaterThanOrEqual(0);
  expect(lb.x + lb.width).toBeLessThanOrEqual(390);
});

test('each player has counters for the deck, discard, Lost Zone and prizes', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  for (const seat of ['p1', 'p2']) {
    await expect(chip(page, seat, 'Deck')).toHaveText(seat === 'p1' ? 'Deck 40' : 'Deck 46');
    await expect(chip(page, seat, 'Discard')).toHaveText(seat === 'p1' ? 'Discard 1' : 'Discard 0');
    await expect(chip(page, seat, 'Lost')).toHaveText('Lost 0');
    await expect(chip(page, seat, 'Prizes')).toHaveText('Prizes 6');
  }
  // The opponent's hand is a count in their counters.
  await expect(counters(page, 'p2').getByLabel('Hand 6')).toBeVisible();
  await expect(page.getByRole('list', { name: 'p2 hand' })).toHaveCount(0);
});

test('a counter opens its pile, the deck\'s actions or the prizes', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  const modal = page.locator('[data-kind]');
  const closeModal = () => modal.getByRole('button', { name: 'Close' }).tap();

  await chip(page, 'p1', 'Deck').tap();
  await expect(page.getByRole('dialog', { name: 'Your deck' })).toBeVisible();
  await page.getByRole('button', { name: 'Close' }).tap();

  await chip(page, 'p1', 'Discard').tap();
  await expect(modal.locator('h2')).toHaveText(/^p1 discard\s*1$/);
  await closeModal();

  await chip(page, 'p2', 'Lost').tap();
  await expect(modal.locator('h2')).toHaveText(/^p2 Lost Zone\s*0$/);
  await closeModal();

  // The prize view takes a prize.
  await chip(page, 'p1', 'Prizes').tap();
  await expect(modal.locator('h2')).toHaveText(/^p1 prizes\s*6\s*left$/);
  await modal.getByRole('button', { name: 'Take this prize into your hand', exact: true }).first().tap();
  await expect(modal.locator('h2')).toHaveText(/^p1 prizes\s*5\s*left$/);
  await closeModal();
  await expect(chip(page, 'p1', 'Prizes')).toHaveText('Prizes 5');
});

test('a full bench of 8 can be reached by scrolling the bench row', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  // Area Zero Underdepths' rule (Deep Zone here) and eight benched cards.
  await act(page, 'move', { iid: 'p1-11', to: 'discard' });
  await act(page, 'move', { iid: 'p1-12', to: 'stadium' });
  const extra = [['p1-2', 2], ['p1-3', 3], ['p1-4', 4], ['p1-19', 5], ['p1-20', 6], ['p1-21', 7]];
  for (const [iid, slot] of extra) await act(page, 'move', { iid, to: `bench:${slot}`, as: 'pokemon' });
  const last = region(page, 'p1 bench 8');
  await expect(last.locator('.card')).toHaveCount(1);

  const row = page.locator('.side.phone:not(.mirrored) .bench');
  await row.scrollIntoViewIfNeeded();
  const [scrollWidth, clientWidth] = await row.evaluate((r) => [r.scrollWidth, r.clientWidth]);
  expect(scrollWidth).toBeGreaterThan(clientWidth);
  // The row hints at the slots off screen.
  await expect(page.locator('.side.phone:not(.mirrored) .more')).toHaveText(/^\+\d+ ›$/);

  // A finger swiping the row brings the eighth slot into view.
  const box = await row.boundingBox();
  const cdp = await page.context().newCDPSession(page);
  const touch = (type, x) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y: box.y + box.height / 2, id: 1 }] });
  await touch('touchStart', box.x + box.width - 20);
  for (let i = 1; i <= 10; i++) await touch('touchMove', box.x + box.width - 20 - i * 40);
  await touch('touchEnd');
  await expect.poll(() => row.evaluate((r) => r.scrollLeft)).toBeGreaterThan(0);
  await row.evaluate((r) => r.scrollTo({ left: r.scrollWidth }));
  const slot = await last.boundingBox();
  expect(slot.x).toBeGreaterThanOrEqual(0);
  expect(slot.x + slot.width).toBeLessThanOrEqual(390);
});

// sideways lists what on the board scrolls sideways (content wider than
// its box, and free to scroll), with the page and <main> themselves.
function sideways(page) {
  return page.evaluate(() => {
    const doc = document.scrollingElement;
    const main = document.querySelector('main');
    const scrollers = [...main.querySelectorAll('*')]
      .filter((el) => ['auto', 'scroll'].includes(getComputedStyle(el).overflowX) && el.scrollWidth > el.clientWidth + 1)
      .map((el) => el.closest('[aria-label="p1 hand"]') ? 'hand' : el.matches('.bench') ? el.closest('[aria-label$=" side"]').getAttribute('aria-label').replace(' side', ' bench') : el.className);
    return { page: doc.scrollWidth - innerWidth, main: main.scrollWidth - main.clientWidth, scrollers };
  });
}

test('only the hand and a Bench past five scroll sideways, and every control is a fingertip wide', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  // Eight in hand and the starting Benches: only the hand may run past
  // the screen.
  let got = await sideways(page);
  expect(got.page, 'the page').toBeLessThanOrEqual(0);
  expect(got.main, 'the board').toBeLessThanOrEqual(1);
  for (const s of got.scrollers) expect(s, 'a sideways scroller').toBe('hand');
  // Five on your Bench still fit; a sixth (Area Zero Underdepths' rule,
  // Deep Zone here) makes the Bench scroll, and nothing else.
  for (const [iid, slot] of [['p1-2', 2], ['p1-3', 3], ['p1-4', 4]]) await act(page, 'move', { iid, to: `bench:${slot}`, as: 'pokemon' });
  await expect(region(page, 'p1 bench 5').locator('.card')).toHaveCount(1);
  got = await sideways(page);
  expect(got.scrollers.filter((s) => s !== 'hand'), 'five on the Bench fit').toEqual([]);
  await act(page, 'move', { iid: 'p1-11', to: 'discard' });
  await act(page, 'move', { iid: 'p1-12', to: 'stadium' });
  await act(page, 'move', { iid: 'p1-19', to: 'bench:5', as: 'pokemon' });
  await expect(region(page, 'p1 bench 6').locator('.card')).toHaveCount(1);
  await expect.poll(async () => (await sideways(page)).scrollers, 'the Bench scrolls').toContain('p1 bench');
  got = await sideways(page);
  // (The hand, down to two cards, may no longer need to.)
  for (const s of got.scrollers) expect(['hand', 'p1 bench'], 'a sideways scroller').toContain(s);
  expect(got.page, 'the page').toBeLessThanOrEqual(0);
  expect(got.main, 'the board').toBeLessThanOrEqual(1);
  // Every control and card is at least 44×44 (touch.spec.js's check, on
  // the busy board).
  const small = await page.evaluate(() =>
    [...document.querySelectorAll('main :is(button, [role="button"], .card)')]
      .filter((el) => {
        const r = el.getBoundingClientRect();
        const st = getComputedStyle(el);
        return r.width > 0 && r.height > 0 && st.visibility !== 'hidden' && st.pointerEvents !== 'none' && el.checkVisibility({ opacityProperty: true });
      })
      .map((el) => [el.title || el.getAttribute('aria-label') || el.textContent.trim().slice(0, 30), el.getBoundingClientRect()])
      .filter(([, r]) => r.width < 43.5 || r.height < 43.5)
      .map(([n, r]) => `${n} ${Math.round(r.width)}×${Math.round(r.height)}`),
  );
  expect(small).toEqual([]);
});

test('the board\'s header keeps the dot and ☰ in the opponent\'s counter row, and ☰ reaches every other control', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  const header = page.locator('header');
  await expect(header.locator('.dot')).toBeVisible();
  await expect(menu(page)).toBeVisible();
  // No header row above the board: the header is a cell of <main>, its dot
  // and ☰ within the opponent's counter row's band, and nothing of the
  // page sits above the board.
  await expect(page.locator('main header')).toHaveCount(1);
  await expect(page.locator('header:not(main header)')).toHaveCount(0);
  const band = await counters(page, 'p2').boundingBox();
  for (const [what, l] of [['the dot', header.locator('.dot')], ['☰', menu(page)]]) {
    const r = await l.boundingBox();
    expect(r.y, `${what} in the opponent's counter row`).toBeGreaterThanOrEqual(band.y - 1);
    expect(r.y + r.height, `${what} in the opponent's counter row`).toBeLessThanOrEqual(band.y + band.height + 1);
  }
  expect((await page.locator('main').boundingBox()).y, 'the board at the top of the page').toBeLessThanOrEqual(1);
  // The header itself has no branch picker or mode tabs on a phone.
  await expect(header.getByRole('combobox', { name: 'branch' })).toHaveCount(0);
  await expect(header.getByRole('tablist', { name: 'Mode' })).toHaveCount(0);

  await menu(page).tap();
  await expect(menuOf(page)).toContainText('board-test');
  // The Branch submenu lists the branches, the current one chosen.
  const branches = await branchItems(page);
  await expect(branches).toHaveCount(1);
  await expect(branches.first()).toHaveText(/^\s*main · #\d+$/);
  await expect(branches.first()).toHaveAttribute('aria-checked', 'true');
  await page.keyboard.press('Escape');
  await expect(page.getByRole('menu')).toHaveCount(0);
  await menu(page).tap();
  // Reveal all shows both hands.
  const reveal = page.getByRole('menuitemcheckbox', { name: 'Reveal all' });
  const reviewMode = page.getByRole('menuitemcheckbox', { name: 'Review mode' });
  await reveal.tap();
  await expect(page.locator('.reveal-banner')).toBeVisible();
  await reveal.tap();
  await expect(page.locator('.reveal-banner')).toHaveCount(0);
  // Review mode switches to play.
  await reviewMode.tap();
  await expect(reviewMode).toHaveAttribute('aria-checked', 'false');
  await expect(reveal).toHaveCount(0);
  await reviewMode.tap();
  await expect(reviewMode).toHaveAttribute('aria-checked', 'true');

  // The deck list.
  await page.getByRole('menuitem', { name: 'Deck list' }).tap();
  await expect(page.locator('[data-kind] h2')).toContainText('Your deck');
  await page.locator('[data-kind]').getByRole('button', { name: 'Close' }).tap();

  // The timeline opens full screen and closes.
  await menu(page).tap();
  await page.getByRole('menuitem', { name: 'Show timeline' }).tap();
  const timeline = page.locator('aside.sheet');
  expect(await timeline.boundingBox()).toEqual({ x: 0, y: 0, width: 390, height: 844 });
  await expect(timeline.locator('.line').first()).toBeVisible();
  await page.getByRole('button', { name: 'Close the timeline' }).tap();
  await expect(timeline).toHaveCount(0);
});

test('held sideways, a phone asks to be turned upright and loses nothing', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  await act(page, 'move', { iid: 'p1-2', to: 'bench:2' });
  await expect(region(page, 'p1 bench 3').locator('.card[title="Riolu (p1-2)"]')).toBeVisible();

  await page.setViewportSize({ width: 844, height: 390 });
  await expect(page.getByRole('status').filter({ hasText: 'Turn your phone upright' })).toBeVisible();
  await expect(page.locator('main')).toHaveCount(0);

  await page.setViewportSize({ width: 390, height: 844 });
  await expect(page.getByRole('status').filter({ hasText: 'Turn your phone upright' })).toHaveCount(0);
  await expect(region(page, 'p1 bench 3').locator('.card[title="Riolu (p1-2)"]')).toBeVisible();
  await expect(chip(page, 'p1', 'Deck')).toBeVisible();
});

test('tablets and desktops keep the mat: piles and prizes beside it, no counters', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'the mat');
  test.skip(isLandscape(testInfo), 'the landscape mat (wide.spec.js, layouts.spec.js)');
  for (const seat of ['p1', 'p2']) {
    await expect(counters(page, seat)).toHaveCount(0);
    const side = region(page, `${seat} side`);
    await expect(side.locator('.piles')).toBeVisible();
    await expect(side.locator('.prizes .prize')).toHaveCount(6);
  }
  await expect(pile(page, 'Deck')).toBeVisible();
  // The opponent's hand is the Hand chip in their player block, opening
  // the hand view; it is not drawn on the mat.
  await expect(page.getByRole('list', { name: 'p2 hand' })).toHaveCount(0);
  await expect(region(page, 'p2 side').getByRole('button', { name: 'Hand 6' })).toBeVisible();
  await expect(page.locator('aside')).toBeVisible();
  await expect(page.locator('aside')).not.toHaveClass(/\bsheet\b/);
});

// handCount measures a hand's "N in hand" against the hand's last card and
// a benched card's width (one card width).
async function handCount(page, seat) {
  return page.evaluate((seat) => {
    const hand = document.querySelector(`[aria-label="${seat} hand"]`);
    const slots = hand.querySelectorAll('.slot');
    const last = slots[slots.length - 1].getBoundingClientRect();
    const count = hand.querySelector('.count');
    const box = count.getBoundingClientRect();
    const bench = document.querySelector('[aria-label="p1 bench 1"] .card, [aria-label="p1 bench 0"] .card');
    return {
      text: count.textContent,
      position: getComputedStyle(count).position,
      gap: box.left - last.right,
      cw: bench ? bench.getBoundingClientRect().width : null,
      handRight: hand.getBoundingClientRect().right,
      countRight: box.right,
    };
  }, seat);
}

test('on the mat each "N in hand" sits right beside its hand', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'the mat');
  for (const size of [null, { width: 1920, height: 1080 }]) {
    if (size) await page.setViewportSize(size);
    // Today's mat draws your hand only; the landscape mat both.
    const landscape = (await page.locator('.app').getAttribute('data-wide')) === 'true';
    for (const seat of landscape ? ['p1', 'p2'] : ['p1']) {
      const m = await handCount(page, seat);
      expect(m.text, seat).toMatch(/^\d+ in hand$/);
      // Within one card width of the hand's nearest (last) card, never
      // overlapping it.
      expect(m.gap, `${seat} gap`).toBeGreaterThanOrEqual(-1);
      expect(m.gap, `${seat} gap`).toBeLessThanOrEqual(m.cw);
    }
  }
});

test('on a phone the hand count stays in the strip\'s corner', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  const m = await handCount(page, 'p1');
  expect(m.text).toMatch(/^\d+ in hand$/);
  expect(m.position).toBe('absolute');
  expect(m.handRight - m.countRight).toBeCloseTo(12, 0);
});

test('tablets and desktops use none of the phone board', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'the mat');
  // No phone layout anywhere: the mat's hand fan, middle strip and sides.
  await expect(page.locator('.app')).not.toHaveClass(/\bphone\b/);
  await expect(page.locator('.hand.phone, .strip.phone, .side.phone')).toHaveCount(0);
  // Each player block names its player: "you" and your name; the
  // opponent's name and status. The landscape mat names each by seat.
  if (isLandscape(testInfo)) {
    await expect(page.locator('.seat-name').filter({ hasText: 'Alice · p1' })).toBeVisible();
    await expect(page.locator('.seat-name').filter({ hasText: 'Bob · p2' })).toBeVisible();
  } else {
    await expect(region(page, 'p1 side').locator('.seat-name')).toHaveText(/^you\s*Alice$/);
    await expect(region(page, 'p2 side').locator('.seat-name')).toHaveText(/^Bob\s*waiting$/);
  }

  // The header keeps its controls, and ☰ its timeline choices.
  const header = page.locator('header');
  await expect(header.getByText('TCG Replay', { exact: true })).toBeVisible();
  await expect(header.getByRole('combobox', { name: 'branch' }).locator('[data-slot="select-value"]')).toHaveText(/^main · #\d+$/);
  await expect(header.getByRole('tablist', { name: 'Mode' }).getByRole('tab', { name: 'Review', exact: true })).toHaveAttribute('aria-selected', 'true');
  await expect(header.getByRole('switch', { name: 'Reveal all' })).toBeVisible();
  await page.getByRole('button', { name: 'Menu' }).click();
  if (isTouch(testInfo)) {
    // A touch tablet's timeline is a sheet over the board, closed at load:
    // ☰ only shows it, and never moves it below the board.
    await expect(await timelineItem(page, 'Show timeline')).toBeVisible();
    await expect(page.getByRole('menuitem', { name: 'Move timeline below the board' })).toHaveCount(0);
  } else {
    await expect(await timelineItem(page, 'Hide timeline')).toBeVisible();
    // Beside the board the timeline's control row has no room for the dock
    // button (the Studio design), so moving the timeline is in ☰.
    await expect(page.getByRole('menuitem', { name: 'Move timeline below the board' })).toBeVisible();
  }
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await expect(page.getByRole('menu')).toHaveCount(0);

  // With a mouse the timeline sits beside the board (on a touch tablet it
  // is closed, the board taking the whole width), and the cards keep the
  // mat's size: --cw from the root rule (timeline beside: the height, and
  // the width the widest row needs, --cw-w). The landscape mat sizes its
  // cards from the board area instead.
  if (isTouch(testInfo)) {
    await expect(page.locator('aside')).toHaveCount(0);
    // No timeline column: the board takes the whole width but its gutters.
    expect(page.viewportSize().width - (await page.locator('main').boundingBox()).width).toBeLessThanOrEqual(16);
  } else {
    const [aside, main] = [await page.locator('aside').boundingBox(), await page.locator('main').boundingBox()];
    expect(aside.x).toBeGreaterThanOrEqual(main.x + main.width - 1);
  }
  if (!isLandscape(testInfo)) {
    // A benched card is a little under one --cw wide, 0.88 of it, as the
    // Studio design draws the Bench (today's mat, the desktop).
    const width = await page.evaluate(() => {
      const probe = document.createElement('div');
      probe.style.width = 'var(--cw)';
      document.querySelector('.app').append(probe);
      const cw = probe.getBoundingClientRect().width;
      probe.remove();
      const card = document.querySelector('[aria-label="p1 bench 1"] .card').getBoundingClientRect().width;
      return { card: Math.round(card), cw: Math.round(Math.max(cw * 0.88, matchMedia('(pointer: coarse)').matches ? 44 : 0)) };
    });
    expect(width.card).toBe(width.cw);
  }

  await page.setViewportSize({ width: 1024, height: 560 });
  if (isTouch(testInfo)) {
    // A touch screen 1024×560 is held sideways and under 640px tall (and
    // 400px tall or more): a phone held sideways, so not the tablet's mat
    // but the phone sideways board (layout B), no notice.
    await expect.poll(() => page.locator('.app').getAttribute('data-layout')).toBe('phone-sideways');
    await expect(page.getByRole('status').filter({ hasText: 'Turn your phone upright' })).toHaveCount(0);
    await expect(page.locator('main')).toBeVisible();
    await expect(page.locator('.app')).toHaveClass(/\bphone\b/);
  } else {
    // A mouse window that short is not a phone held sideways.
    await expect.poll(() => page.locator('.app').getAttribute('data-layout')).toBe('mat');
    await expect(page.getByRole('status').filter({ hasText: 'Turn your phone upright' })).toHaveCount(0);
    await expect(page.locator('main')).toBeVisible();
  }
});

test('☰ moves the timeline below the board, and the docked timeline\'s dock button moves it back', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'the phone timeline is a sheet');
  test.skip(isTouch(testInfo), 'only a mouse moves the timeline below the board; a touch tablet\'s is a sheet over it');
  const aside = page.locator('aside');
  await page.getByRole('button', { name: 'Menu' }).click();
  await (await timelineItem(page, 'Move timeline below the board')).click();
  await expect(page.locator('.body')).toHaveClass(/\bbottom\b/);
  let [a, m] = [await aside.boundingBox(), await page.locator('main').boundingBox()];
  expect(a.y).toBeGreaterThanOrEqual(m.y + m.height - 1);
  await aside.getByRole('button', { name: 'Move timeline beside the board' }).click();
  await expect(page.locator('.body')).not.toHaveClass(/\bbottom\b/);
  [a, m] = [await aside.boundingBox(), await page.locator('main').boundingBox()];
  expect(a.x).toBeGreaterThanOrEqual(m.x + m.width - 1);
});

test('the last timeline entry has no rewind button: rewinding there would change nothing', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'the phone timeline is a sheet');
  // A tablet's timeline is a sheet over the board, opened from the header.
  await showTimeline(page, testInfo);
  const lines = page.locator('aside .line');
  // A tablet's lines show their buttons when tapped (the Studio design has
  // no per-line buttons on a touch screen's timeline beside the board).
  const show = async (l) => {
    if (testInfo.project.name === 'tablet' && (await l.locator('.row').getAttribute('aria-expanded')) !== 'true') await l.locator('.row').tap();
  };
  await show(lines.last());
  await expect(lines.last().getByRole('button', { name: /^Rewind to just after #/ })).toHaveCount(0);
  await expect(lines.last().getByTitle('Play from here')).toHaveCount(1);
  await show(lines.nth(-2));
  await expect(lines.nth(-2).getByRole('button', { name: /^Rewind to just after #/ })).toHaveCount(1);
  // A new event moves the missing button to the new last entry.
  await act(page, 'move', { iid: 'p1-2', to: 'discard' });
  await expect(lines.last()).toContainText('p1-2 Riolu p1:hand → p1:discard');
  await show(lines.last());
  await expect(lines.last().getByRole('button', { name: /^Rewind to just after #/ })).toHaveCount(0);
  await show(lines.nth(-2));
  await expect(lines.nth(-2).getByRole('button', { name: /^Rewind to just after #/ })).toHaveCount(1);
});

test('a Stadium pair shows both halves side by side, on screen and clear of the Active', async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'the phone board');
  const pair = ['p1-59', 'p1-60']; // the two prints of Twin Peak (webtest.TwinPeak)
  for (const iid of pair) await act(page, 'move', { iid, to: 'hand' });
  await act(page, 'play_trainer', { iid: pair[0], pair_iid: pair[1] });
  const stadium = page.getByRole('region', { name: 'Stadium' });
  const active = await region(page, 'p1 Active').locator('.card').first().boundingBox();
  for (const iid of pair) {
    const half = stadium.locator(`.card[title="Twin Peak (${iid})"]`);
    await expect(half).toBeInViewport();
    const box = await half.boundingBox();
    const apart = box.x + box.width <= active.x || active.x + active.width <= box.x || box.y + box.height <= active.y || active.y + active.height <= box.y;
    expect(apart, `${iid} overlaps the Active`).toBe(true);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});
