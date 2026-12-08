// Layouts by screen shape: the board picks its layout from one rule, from
// whether the pointer is touch or a mouse, the screen area's size and
// shape, and with a mouse the board area's width (src/lib/layout.js). The
// page names the chosen layout on .app (data-layout), and follows the
// window live, with no reload, as it is resized or rotated.
//
// Each row of the table is a screen and the layout it gets. Touch rows run
// in the tablet profile and mouse rows in the desktop profile, each at the
// row's size. A touch landscape row checks the board fits with five
// Pokémon on each Bench (the timeline, a sheet, closed at load), and its
// Bench cards are at least `bench` px wide; a phone row with a `bench`
// fills both Benches the same way.
import { test, expect, act, settle, settleSheet, timelineItem, timelineSheet, touchStart } from './fixtures.js';

const table = [
  // A iPhone Duo open and held sideways.
  { size: [951, 669], touch: true, layout: 'landscape', bench: 78 },
  // The tablet profile's own size.
  { size: [1024, 768], touch: true, layout: 'landscape' },
  // An iPad held sideways.
  { size: [1180, 820], touch: true, layout: 'landscape', bench: 98 },
  // An iPhone held sideways, under 400px tall: the notice.
  { size: [852, 340], touch: true, layout: 'notice' },
  // The iPhone Duo folded and held upright: phone upright (layout A), its
  // Bench cards at least 70px wide with five Pokémon on each Bench.
  { size: [466, 678], touch: true, layout: 'phone-upright', bench: 70 },
  // An iPhone 15 upright in Safari, its toolbars showing.
  { size: [393, 659], touch: true, layout: 'phone-upright' },
  // The iPhone Duo folded with Safari's toolbars showing: layout A's Bench
  // cards would be under 44px, so the compact form, at 44px or more.
  { size: [466, 490], touch: true, layout: 'phone-compact', bench: 44 },
  // An iPhone SE in Safari. The design names it as a compact example, but
  // layout A gives it 48px Bench cards, so the measured rule keeps it
  // upright (the user's decision, 2026-12-08).
  { size: [375, 548], touch: true, layout: 'phone-upright', bench: 44 },
  // A short screen 375px wide: the compact form, its End turn an icon so
  // your five counters keep 44px beside Coin and End turn.
  { size: [375, 500], touch: true, layout: 'phone-compact', bench: 44 },
  // The iPhone Duo folded and held sideways: phone sideways (layout B), its
  // Bench cards at least 70px wide with five Pokémon on each Bench.
  { size: [678, 466], touch: true, layout: 'phone-sideways', bench: 70 },
  // The Duo folded sideways with Safari's toolbars showing: still layout B
  // (400px tall or more), its Bench cards at least 62px wide.
  { size: [678, 410], touch: true, layout: 'phone-sideways', bench: 62 },
  // The iPhone Duo open and held upright: tablet upright, its Bench cards at
  // least 93px wide with five Pokémon on each Bench.
  { size: [669, 951], touch: true, layout: 'tablet-upright', bench: 93 },
  // The Duo open upright with Safari's toolbars showing: still tablet
  // upright, at least 78px.
  { size: [669, 855], touch: true, layout: 'tablet-upright', bench: 78 },
  // An iPad mini held upright: at least 118px.
  { size: [744, 1133], touch: true, layout: 'tablet-upright', bench: 118 },
  // A laptop: today's desktop mat (the board area beside the timeline is
  // under 1600px).
  { size: [1440, 900], touch: false, layout: 'mat' },
  // A big monitor: the board area beside the timeline is 1600px or more.
  { size: [2560, 1440], touch: false, layout: 'landscape' },
  // A mouse window under 640px wide: the same phone board as a phone.
  { size: [500, 800], touch: false, layout: 'phone-upright' },
];

const app = (page) => page.locator('.app');
const layoutOf = (page) => app(page).getAttribute('data-layout');
const notice = (page) => page.getByRole('status').filter({ hasText: 'Turn your phone upright to see the board.' });
const benchCard = (page, seat, n) => page.getByRole('region', { name: `${seat} bench ${n}`, exact: true }).locator('.card');

// overflow measures how far the page and the board area run past the
// window, down and across, and where your hand's foot sits against the
// window's.
function overflow(page) {
  return page.evaluate(() => {
    const main = document.querySelector('main');
    const doc = document.scrollingElement;
    const hand = document.querySelector('[aria-label="p1 hand"]')?.getBoundingClientRect();
    return {
      pageY: doc.scrollHeight - innerHeight,
      pageX: doc.scrollWidth - innerWidth,
      mainY: main ? main.scrollHeight - main.clientHeight : 0,
      mainX: main ? main.scrollWidth - main.clientWidth : 0,
      hand: hand ? Math.ceil(hand.bottom) - innerHeight : 0,
    };
  });
}

async function expectNoScroll(page, at) {
  // The cards follow the board area's measured size a frame after a change.
  await expect.poll(async () => (await overflow(page)).pageY, `page scrolls down at ${at}`).toBeLessThanOrEqual(0);
  await expect.poll(async () => (await overflow(page)).pageX, `page scrolls across at ${at}`).toBeLessThanOrEqual(0);
  await expect.poll(async () => (await overflow(page)).mainY, `board scrolls down at ${at}`).toBeLessThanOrEqual(1);
  await expect.poll(async () => (await overflow(page)).mainX, `board scrolls across at ${at}`).toBeLessThanOrEqual(1);
  await expect.poll(async () => (await overflow(page)).hand, `hand off screen at ${at}`).toBeLessThanOrEqual(0);
}

// fillBenches puts five Pokémon on each Bench. The moves arrive as another
// client's, which the board holds until a reload, so it reloads after.
async function fillBenches(page) {
  // p1's Bench starts with Riolu (p1-1) and Makuhita (p1-6), p2's with
  // Riolu (p2-1).
  for (const [iid, slot] of [['p1-2', 2], ['p1-3', 3], ['p1-4', 4]]) await act(page, 'move', { iid, to: `bench:${slot}` });
  for (const [iid, slot] of [['p2-2', 1], ['p2-3', 2], ['p2-4', 3], ['p2-6', 4]]) await act(page, 'move', { iid, to: `p2:bench:${slot}`, seat: 'p2' });
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
  for (const seat of ['p1', 'p2']) for (let n = 1; n <= 5; n++) await expect(benchCard(page, seat, n), `${seat} bench ${n}`).toHaveCount(1);
}

// tooSmall lists every control and card on the board under a fingertip,
// 44×44px (half a pixel's rounding allowed).
function tooSmall(page) {
  return page.evaluate(() =>
    [...document.querySelectorAll('main button, main [role="button"], main .card')]
      .filter((el) => el.checkVisibility())
      .map((el) => [el.getAttribute('aria-label') || el.title || el.textContent.trim().slice(0, 24), el.getBoundingClientRect()])
      .filter(([, r]) => r.width < 43.5 || r.height < 43.5)
      .map(([name, r]) => `${name} ${r.width.toFixed(1)}×${r.height.toFixed(1)}`),
  );
}

// expectCompact checks the compact form's places: the Stadium between the
// Actives in their row, the turn tag in the opponent's counter row beside
// ☰, Coin and End turn on your counter row clear of your counters, no
// strip of its own, and every control a fingertip wide.
async function expectCompact(page, at) {
  const box = (l) => l.boundingBox();
  const [mine, theirs, stadium] = [
    await box(page.getByRole('region', { name: 'p1 Active', exact: true })),
    await box(page.getByRole('region', { name: 'p2 Active', exact: true })),
    await box(page.getByRole('region', { name: 'Stadium', exact: true })),
  ];
  expect(stadium.x, `the Stadium right of your Active at ${at}`).toBeGreaterThanOrEqual(mine.x + mine.width - 1);
  expect(stadium.x + stadium.width, `the Stadium left of the opponent's Active at ${at}`).toBeLessThanOrEqual(theirs.x + 1);
  expect(stadium.y, `the Stadium in the Actives' row at ${at}`).toBeGreaterThanOrEqual(mine.y - 1);
  expect(stadium.y + stadium.height, `the Stadium in the Actives' row at ${at}`).toBeLessThanOrEqual(mine.y + mine.height + 1);
  await expect(page.locator('.phone-mid'), `no strip row at ${at}`).toHaveCount(0);

  const opp = await box(page.getByRole('group', { name: 'p2 counters' }));
  const tag = page.locator('main header .turn-tag');
  await expect(tag, `the turn tag at ${at}`).toHaveText(/^T\d+$/);
  const t = await box(tag);
  expect(t.y, `the turn tag in the opponent's counter row at ${at}`).toBeGreaterThanOrEqual(opp.y - 1);
  expect(t.y + t.height, `the turn tag in the opponent's counter row at ${at}`).toBeLessThanOrEqual(opp.y + opp.height + 1);

  const yours = page.getByRole('group', { name: 'p1 counters' });
  const row = await box(yours);
  const chips = await yours.locator('button, [role="button"]').evaluateAll((els) => els.map((e) => e.getBoundingClientRect().toJSON()));
  expect(chips.length, `your counters at ${at}`).toBeGreaterThanOrEqual(5);
  const chipsEnd = Math.max(...chips.map((c) => c.right));
  for (const [what, l] of [['Coin', page.getByRole('button', { name: /^Flip coin/ })], ['End turn', page.getByRole('button', { name: 'End turn', exact: true })]]) {
    const r = await box(l);
    expect(r.y, `${what} on your counter row at ${at}`).toBeGreaterThanOrEqual(row.y - 1);
    expect(r.y + r.height, `${what} on your counter row at ${at}`).toBeLessThanOrEqual(row.y + row.height + 1);
    expect(r.x, `${what} clear of your counters at ${at}`).toBeGreaterThanOrEqual(chipsEnd);
    expect(r.x + r.width, `${what} on screen at ${at}`).toBeLessThanOrEqual(page.viewportSize().width);
  }
  expect(await tooSmall(page), `every control a fingertip wide at ${at}`).toEqual([]);
}

// unionBox is the box that holds every visible element a locator matches.
async function unionBox(l) {
  const rs = await l.evaluateAll((els) => els.filter((e) => e.checkVisibility()).map((e) => e.getBoundingClientRect().toJSON()));
  if (!rs.length) return null;
  const [x, y] = [Math.min(...rs.map((r) => r.left)), Math.min(...rs.map((r) => r.top))];
  return { x, y, width: Math.max(...rs.map((r) => r.right)) - x, height: Math.max(...rs.map((r) => r.bottom)) - y };
}

// expectSideways checks phone sideways' places (layout B): four card rows
// down the middle, top to bottom the opponent's Bench, the Stadium and
// both Actives (the Stadium, your Active, the opponent's, left to right),
// your Bench and your hand; both counter groups in the column left of
// them; ☰, the dot, Coin, Draw and End turn in the column right of them;
// every control a fingertip wide; and nothing scrolling.
async function expectSideways(page, at) {
  const region = (name) => page.getByRole('region', { name, exact: true });
  const rows = {
    'the opponent\'s Bench': await unionBox(page.getByRole('region', { name: /^p2 bench \d+$/ })),
    'the Stadium': await region('Stadium').boundingBox(),
    'your Active': await region('p1 Active').boundingBox(),
    'the opponent\'s Active': await region('p2 Active').boundingBox(),
    'your Bench': await unionBox(page.getByRole('region', { name: /^p1 bench \d+$/ })),
    'your hand': await page.locator('[aria-label="p1 hand"]').boundingBox(),
  };
  for (const [what, r] of Object.entries(rows)) expect(r, `${what} at ${at}`).not.toBeNull();
  const bottom = (r) => r.y + r.height;
  const right = (r) => r.x + r.width;

  // The Actives' row: the Stadium left of your Active, yours left of the
  // opponent's, the three overlapping down the page.
  const [stadium, mine, theirs] = [rows['the Stadium'], rows['your Active'], rows['the opponent\'s Active']];
  expect(right(stadium), `the Stadium left of your Active at ${at}`).toBeLessThanOrEqual(mine.x + 1);
  expect(right(mine), `your Active left of the opponent's at ${at}`).toBeLessThanOrEqual(theirs.x + 1);
  for (const [what, a, b] of [['the Stadium and your Active', stadium, mine], ['the Stadium and the opponent\'s Active', stadium, theirs], ['the two Actives', mine, theirs]]) {
    expect(a.y < bottom(b) && b.y < bottom(a), `${what} share a row at ${at}`).toBe(true);
  }
  const actives = { y: Math.min(stadium.y, mine.y, theirs.y), bottom: Math.max(bottom(stadium), bottom(mine), bottom(theirs)) };

  // The four rows in order down the page.
  const order = [
    ['the opponent\'s Bench', rows['the opponent\'s Bench'].y, bottom(rows['the opponent\'s Bench'])],
    ['the Actives\' row', actives.y, actives.bottom],
    ['your Bench', rows['your Bench'].y, bottom(rows['your Bench'])],
    ['your hand', rows['your hand'].y, bottom(rows['your hand'])],
  ];
  for (let i = 1; i < order.length; i++) {
    expect(order[i - 1][2], `${order[i - 1][0]} above ${order[i][0]} at ${at}`).toBeLessThanOrEqual(order[i][1] + 1);
  }

  // The columns either side of the middle.
  const left = Math.min(...Object.values(rows).map((r) => r.x));
  const end = Math.max(...Object.values(rows).map(right));
  for (const seat of ['p2', 'p1']) {
    const g = await page.getByRole('group', { name: `${seat} counters` }).boundingBox();
    expect(g, `${seat} counters at ${at}`).not.toBeNull();
    expect(right(g), `${seat} counters left of the middle rows at ${at}`).toBeLessThanOrEqual(left + 1);
  }
  for (const [what, l] of [
    ['☰', page.getByRole('button', { name: 'Menu', exact: true })],
    ['the dot', page.locator('main header .dot')],
    ['Coin', page.getByRole('button', { name: /^Flip coin/ })],
    ['Draw', page.getByRole('button', { name: 'Draw', exact: true })],
    ['End turn', page.getByRole('button', { name: 'End turn', exact: true })],
  ]) {
    await expect(l, `${what} at ${at}`).toBeVisible();
    const r = await l.boundingBox();
    expect(r.x, `${what} right of the middle rows at ${at}`).toBeGreaterThanOrEqual(end - 1);
    expect(right(r), `${what} on screen at ${at}`).toBeLessThanOrEqual(page.viewportSize().width);
  }
  expect(await tooSmall(page), `every control a fingertip wide at ${at}`).toEqual([]);
  await expectNoScroll(page, at);
}

// benchWidths is the width of every Bench card, both players', smallest
// first.
function benchWidths(page) {
  return page.evaluate(() =>
    [...document.querySelectorAll('[aria-label$=" side"] [aria-label*=" bench "] .card')].map((c) => c.getBoundingClientRect().width).sort((a, b) => a - b),
  );
}

for (const row of table) {
  const [width, height] = row.size;
  const at = `${width}×${height} ${row.touch ? 'touch' : 'mouse'}`;
  test(`${at} shows the ${row.layout === 'notice' ? 'turn your phone upright notice' : `${row.layout} layout`}`, async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== (row.touch ? 'tablet' : 'desktop'), `${row.touch ? 'touch rows run in the tablet' : 'mouse rows run in the desktop'} profile`);
    await page.setViewportSize({ width, height });
    await expect.poll(() => layoutOf(page), at).toBe(row.layout);

    if (row.layout === 'notice') {
      await expect(notice(page)).toBeVisible();
      await expect(page.locator('main')).toHaveCount(0);
      await expectNoScroll(page, at);
      return;
    }
    await expect(notice(page)).toHaveCount(0);

    if (row.layout.startsWith('phone')) {
      // The phone board, with a mouse as with a finger: the board's own
      // header in the board (the opponent's counter row, or phone
      // sideways' right column), no header row above it.
      await expect(app(page)).toHaveClass(/\bphone\b/);
      await expect(page.locator('header:not(main header)')).toHaveCount(0);
      if (row.bench) {
        await fillBenches(page);
        await expect.poll(() => layoutOf(page), `${at} after the reload`).toBe(row.layout);
        await expect.poll(async () => (await benchWidths(page)).length, 'ten Bench cards').toBe(10);
        await expect.poll(async () => (await benchWidths(page))[0], `the smallest Bench card at ${at}`).toBeGreaterThanOrEqual(row.bench);
        testInfo.annotations.push({ type: 'bench', description: `${at}: Bench cards ${(await benchWidths(page))[0].toFixed(1)}px wide` });
      }
      if (row.layout === 'phone-sideways') {
        // Phone sideways (layout B): the middle's four card rows between
        // the counters' column and the controls' column; it checks too
        // that nothing scrolls.
        await expectSideways(page, row.bench ? `${at}, full Benches` : at);
        return;
      }
      // Layout A and its compact form: both Actives share one row, yours
      // on the left.
      const [mine, theirs] = [await page.getByRole('region', { name: 'p1 Active', exact: true }).boundingBox(), await page.getByRole('region', { name: 'p2 Active', exact: true }).boundingBox()];
      expect(Math.abs(mine.y - theirs.y), `the Actives share a row at ${at}`).toBeLessThanOrEqual(2);
      expect(mine.x + mine.width, `your Active left of the opponent's at ${at}`).toBeLessThanOrEqual(theirs.x);
      // ☰ and the connection dot lie in the opponent's counter row.
      const band = await page.getByRole('group', { name: 'p2 counters' }).boundingBox();
      for (const [what, l] of [['☰', page.getByRole('button', { name: 'Menu', exact: true })], ['the dot', page.locator('header .dot')]]) {
        const r = await l.boundingBox();
        expect(r.y, `${what} in the opponent's counter row at ${at}`).toBeGreaterThanOrEqual(band.y - 1);
        expect(r.y + r.height, `${what} in the opponent's counter row at ${at}`).toBeLessThanOrEqual(band.y + band.height + 1);
      }
      if (row.layout === 'phone-compact') await expectCompact(page, at);
      // Nothing scrolls, down or across: the hand and a Bench past five
      // scroll inside themselves.
      await expectNoScroll(page, row.bench ? `${at}, full Benches` : at);
      return;
    }
    await expect(app(page)).not.toHaveClass(/\bphone\b/);

    if (row.layout === 'tablet-upright') {
      // The tablet held upright: a tablet's board, not the phone's or the
      // landscape mat, with five Pokémon on each Bench and nothing
      // scrolling.
      await expect(app(page)).toHaveClass(/\btablet\b/);
      await expect(app(page)).toHaveAttribute('data-wide', 'false');
      await fillBenches(page);
      await expect.poll(() => layoutOf(page), `${at} after the reload`).toBe('tablet-upright');
      await expect.poll(async () => (await benchWidths(page)).length, 'ten Bench cards').toBe(10);
      await expect.poll(async () => (await benchWidths(page))[0], `the smallest Bench card at ${at}`).toBeGreaterThanOrEqual(row.bench);
      testInfo.annotations.push({ type: 'bench', description: `${at}: Bench cards ${(await benchWidths(page))[0].toFixed(1)}px wide` });
      await expectNoScroll(page, `${at}, full Benches`);
      return;
    }

    if (row.layout === 'mat') {
      // Today's desktop mat: the player blocks' fields, not the landscape mat.
      await expect(app(page)).toHaveAttribute('data-wide', 'false');
      await expect(app(page)).not.toHaveClass(/\blandscape\b/);
      await expect(page.locator('.side .field').first()).toBeVisible();
      await expect(page.locator('.side.wide')).toHaveCount(0);
      // The timeline is a column beside the board, right of it.
      const [main, aside] = [await page.locator('main').boundingBox(), await page.locator('aside').boundingBox()];
      expect(aside, 'the timeline is open beside the board').not.toBeNull();
      expect(aside.x, 'the timeline right of the board').toBeGreaterThanOrEqual(main.x + main.width - 1);
      expect(Math.abs(aside.y - main.y), 'the timeline beside the board, not below it').toBeLessThanOrEqual(2);
      expect(main.width, 'the board area').toBeLessThan(1600);
      await expectNoScroll(page, at);
      return;
    }

    // The landscape mat.
    await expect(app(page)).toHaveAttribute('data-wide', 'true');
    await expect(app(page)).toHaveClass(/\blandscape\b/);
    await expect(page.getByRole('region', { name: 'p1 side' })).toHaveClass(/\bwide\b/);
    if (!row.touch) {
      // With a mouse it is the board area's width that decides: 1600px or
      // more beside the timeline.
      await expect(page.locator('aside')).toBeVisible();
      expect((await page.locator('main').boundingBox()).width, 'the board area').toBeGreaterThanOrEqual(1600);
      await expectNoScroll(page, at);
      return;
    }

    // On a touch screen the landscape mat takes the screen's whole width,
    // the timeline a sheet over it, closed at load; five Pokémon go on each
    // Bench, its widest row.
    await fillBenches(page);
    await expect.poll(() => layoutOf(page), `${at} after the reload`).toBe('landscape');
    await expect(page.locator('aside'), 'the timeline is closed at load').toHaveCount(0);
    // No timeline column: the board takes the whole width but its gutters.
    expect(width - (await page.locator('main').boundingBox()).width, 'the board takes the whole width').toBeLessThanOrEqual(16);
    await expect.poll(async () => (await benchWidths(page)).length, 'ten Bench cards').toBe(10);
    if (row.bench) await expect.poll(async () => (await benchWidths(page))[0], `the smallest Bench card at ${at}`).toBeGreaterThanOrEqual(row.bench);
    testInfo.annotations.push({ type: 'bench', description: `${at}: Bench cards ${(await benchWidths(page))[0].toFixed(1)}px wide` });
    await expectNoScroll(page, `${at}, full Benches`);
  });
}

test('the layout follows a touch screen resized and rotated live, and the page names it', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch screen');
  // No reload: the same page follows every change.
  await page.evaluate(() => (window.__samePage = true));
  const steps = [
    // The iPhone Duo open, held sideways, then turned upright.
    { size: [951, 669], layout: 'landscape' },
    { size: [669, 951], layout: 'tablet-upright' },
    // An iPhone held sideways, then upright.
    { size: [852, 340], layout: 'notice' },
    { size: [393, 852], layout: 'phone-upright' },
    // The Duo folded and held sideways: a phone held sideways, 400px tall
    // or more, so the phone sideways board (layout B).
    { size: [678, 466], layout: 'phone-sideways' },
    // An iPad held sideways.
    { size: [1180, 820], layout: 'landscape' },
  ];
  for (const { size, layout } of steps) {
    const at = `${size[0]}×${size[1]}`;
    await page.setViewportSize({ width: size[0], height: size[1] });
    await expect.poll(() => layoutOf(page), at).toBe(layout);
    await expect(app(page), at).toHaveAttribute('data-wide', String(layout === 'landscape'));
    if (layout === 'notice') {
      await expect(notice(page), at).toBeVisible();
      await expect(page.locator('main'), at).toHaveCount(0);
    } else {
      await expect(notice(page), at).toHaveCount(0);
      await expect(page.locator('main'), at).toBeVisible();
      if (layout.startsWith('phone')) await expect(app(page), at).toHaveClass(/\bphone\b/);
      else await expect(app(page), at).not.toHaveClass(/\bphone\b/);
    }
  }
  // Every Active, bench slot and prize is back after the round trip.
  for (const seat of ['p1', 'p2']) await expect(page.getByRole('region', { name: `${seat} Active`, exact: true })).toHaveCount(1);
  await expect(page.getByRole('region', { name: 'p1 side' }).locator('.prizes .prize')).toHaveCount(6);
  expect(await page.evaluate(() => window.__samePage)).toBe(true);
});

// Safari's toolbars coming and going on the iPhone Duo folded: the board
// switches between phone upright and its compact form live, on the same
// page, at the same position in the game, and an open timeline stays open.
test('the Duo folded switches live between phone upright and the compact form as its toolbars come and go', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch screen');
  await page.setViewportSize({ width: 466, height: 678 });
  await expect.poll(() => layoutOf(page), '466×678').toBe('phone-upright');
  await page.evaluate(() => (window.__samePage = true));
  // The position: every card on the board and where it lies, and the
  // timeline's lines, read with the timeline open.
  const position = () =>
    page.evaluate(() => ({
      cards: [...document.querySelectorAll('main [aria-label] .card')].map((c) => `${c.closest('[aria-label]').getAttribute('aria-label')}: ${c.title}`).sort(),
      lines: [...document.querySelectorAll('aside.sheet .line')].map((l) => l.textContent.trim()),
    }));
  await page.getByRole('button', { name: 'Menu', exact: true }).tap();
  await page.getByRole('menuitem', { name: 'Show timeline' }).tap();
  const timeline = page.locator('aside.sheet');
  await expect(timeline.locator('.line').first()).toBeVisible();
  const before = await position();
  expect(before.cards.length, 'cards on the board').toBeGreaterThan(10);

  for (const [width, height, layout] of [[466, 490, 'phone-compact'], [466, 678, 'phone-upright'], [466, 490, 'phone-compact']]) {
    const at = `${width}×${height}`;
    await page.setViewportSize({ width, height });
    await expect.poll(() => layoutOf(page), at).toBe(layout);
    await expect(timeline, `the timeline stays open at ${at}`).toBeVisible();
    expect(await position(), `the game and its position are kept at ${at}`).toEqual(before);
  }
  await timeline.getByRole('button', { name: 'Close the timeline' }).tap();
  await expect(timeline).toHaveCount(0);
  await expectCompact(page, '466×490 after the switches');
  await expectNoScroll(page, '466×490 after the switches');
  expect(await page.evaluate(() => window.__samePage), 'no reload').toBe(true);
});

// boardPosition is what the board shows of the game, read the same way in
// every layout: the playback position, and the Pokémon on top in each
// Active Spot and Bench slot, the Stadium and the cards in your hand.
const boardPosition = (page) =>
  page.evaluate(() => ({
    pos: document.querySelector('[data-pos]')?.dataset.pos ?? null,
    cards: [
      ...[...document.querySelectorAll('[role="region"][aria-label$=" Active"], [role="region"][aria-label*=" bench "]')].map((r) => `${r.getAttribute('aria-label')}: ${r.querySelector('.main > .card')?.title ?? ''}`),
      ...[...document.querySelectorAll('[role="region"][aria-label="Stadium"] .card')].map((c) => `Stadium: ${c.title}`),
      ...[...document.querySelectorAll('[aria-label="p1 hand"] .card')].map((c) => `hand: ${c.title}`),
    ].sort(),
  }));

// The iPhone Duo unfolding: the phone board (466×678) with its timeline open
// becomes the tablet held upright (669×951) on the same page, the game and
// the position kept, and the timeline open as the tablet's sheet.
test('unfolding the Duo switches live from phone upright to tablet upright, keeping the game, the position and an open timeline', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch screen');
  await page.setViewportSize({ width: 466, height: 678 });
  await expect.poll(() => layoutOf(page), '466×678').toBe('phone-upright');
  await page.evaluate(() => (window.__samePage = true));
  // The game's name: in ☰ on a phone.
  await page.getByRole('button', { name: 'Menu', exact: true }).tap();
  const game = (await page.locator('.board-menu .account').first().textContent()).trim();
  expect(game, 'the game\'s name').not.toBe('');
  await page.getByRole('menuitem', { name: 'Show timeline' }).tap();
  await expect(page.locator('aside.sheet')).toBeVisible();
  // The phone shows no playback position; the timeline's lines stand in
  // for it, read in its sheet before and after.
  const lines = async () => (await page.locator('aside .line').allTextContents()).map((t) => t.replace(/\s+/g, ' ').trim());
  const before = { ...(await boardPosition(page)), pos: null, lines: await lines() };
  expect(before.lines.length, 'timeline lines').toBeGreaterThan(0);
  expect(before.cards.length, 'cards on the board').toBeGreaterThan(5);

  await page.setViewportSize({ width: 669, height: 951 });
  await expect.poll(() => layoutOf(page), '669×951').toBe('tablet-upright');
  await expect(timelineSheet(page).getByRole('complementary', { name: 'Timeline' }), 'the timeline is open as the tablet\'s sheet').toBeVisible();
  await settleSheet(page);
  await expect(page.locator('header .game-name'), 'the same game').toHaveText(game);
  expect({ ...(await boardPosition(page)), pos: null, lines: await lines() }, 'the same position').toEqual(before);
  expect(await page.evaluate(() => window.__samePage), 'no reload').toBe(true);
});

// The Duo open, turned from upright (669×951) to sideways (951×669): tablet
// upright becomes the landscape mat on the same page, the game and the
// position kept, and an open timeline sheet stays open.
test('rotating the Duo open switches live from tablet upright to the landscape mat, keeping the game, the position and an open timeline', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch screen');
  await page.setViewportSize({ width: 669, height: 951 });
  await expect.poll(() => layoutOf(page), '669×951').toBe('tablet-upright');
  await page.evaluate(() => (window.__samePage = true));
  const game = (await page.locator('header .game-name').textContent()).trim();
  expect(game, 'the game\'s name').not.toBe('');
  await page.locator('header').getByRole('button', { name: 'Show timeline', exact: true }).tap();
  const sheet = timelineSheet(page).getByRole('complementary', { name: 'Timeline' });
  await expect(sheet).toBeVisible();
  await settleSheet(page);
  const before = await boardPosition(page);
  expect(before.pos, 'the playback position').not.toBeNull();
  expect(before.cards.length, 'cards on the board').toBeGreaterThan(5);

  await page.setViewportSize({ width: 951, height: 669 });
  await expect.poll(() => layoutOf(page), '951×669').toBe('landscape');
  await expect(sheet, 'the timeline sheet stays open').toBeVisible();
  await expect(page.locator('header .game-name'), 'the same game').toHaveText(game);
  expect(await boardPosition(page), 'the same position').toEqual(before);
  expect(await page.evaluate(() => window.__samePage), 'no reload').toBe(true);
});

// The tablet held upright (the iPhone Duo open, 669×951): a player bar on
// each side, both Actives in a row of their own with the turn strip below
// them, each hand along its edge, and a one-row header.
const UPRIGHT = { width: 669, height: 951 };
const bar = (page, seat) => page.getByRole('group', { name: `${seat} counters` });

// dragFromEdge drags a card of your edge hand to a target with a finger,
// starting on the part of the card on screen. The fixtures' touchDrag
// scrolls its card into view first, which here scrolls the hand's row up
// inside its clip (a finger cannot: the row only pans sideways), leaving
// every card standing over your player bar.
async function dragFromEdge(page, card, target) {
  const r = await card.boundingBox();
  const vh = page.viewportSize().height;
  const at = { x: r.x + r.width / 2, y: (r.y + Math.min(r.y + r.height, vh)) / 2 };
  const finger = await touchStart(page, at);
  await finger.move({ x: at.x, y: at.y - 30 }, { steps: 4 });
  await finger.move(target);
  await finger.end();
}

async function upright(page) {
  await page.setViewportSize(UPRIGHT);
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
  await expect.poll(() => layoutOf(page), '669×951').toBe('tablet-upright');
}

test('held upright at 669×951, each side has a player bar on one line with its name, prizes, piles and the top of its discard', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch tablet');
  await upright(page);
  await fillBenches(page);
  for (const seat of ['p2', 'p1']) {
    const g = bar(page, seat);
    await expect(g, seat).toBeVisible();
    await expect(g.locator('strong'), `${seat}'s name`).toHaveText(/\S/);
    const parts = [
      ['the prizes', g.getByRole('button', { name: /^Open the prizes: \d left$/ })],
      ...['Hand', 'Deck', 'Discard', 'Lost'].map((n) => [n, g.getByRole('button', { name: new RegExp(`^${n} \\d+$`) })]),
      ['the top of the discard', g.getByRole('button', { name: /^Top of discard: / })],
    ];
    // All on the bar's one line.
    const line = await g.boundingBox();
    for (const [what, l] of parts) {
      await expect(l, `${seat}: ${what}`).toHaveCount(1);
      await expect(l, `${seat}: ${what}`).toBeVisible();
      const r = await l.boundingBox();
      expect(r.y, `${seat}: ${what} on the bar's line`).toBeGreaterThanOrEqual(line.y - 1);
      expect(r.y + r.height, `${seat}: ${what} on the bar's line`).toBeLessThanOrEqual(line.y + line.height + 1);
    }
  }
  // The opponent's bar above their Bench, yours below yours.
  const benchRow = (seat) => unionBox(page.getByRole('region', { name: new RegExp(`^${seat} bench \\d+$`) }));
  const [p2bar, p2bench, p1bench, p1bar] = [await bar(page, 'p2').boundingBox(), await benchRow('p2'), await benchRow('p1'), await bar(page, 'p1').boundingBox()];
  expect(p2bar.y + p2bar.height, 'the opponent\'s bar above their Bench').toBeLessThanOrEqual(p2bench.y + 1);
  expect(p1bench.y + p1bench.height, 'your bar below your Bench').toBeLessThanOrEqual(p1bar.y + 1);
});

test('held upright at 669×951, each pile in the player bar opens its view and takes a dropped card', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch tablet');
  await upright(page);
  const g = bar(page, 'p1');
  const modal = page.locator('[data-kind]');
  const close = async () => {
    await modal.getByRole('button', { name: 'Close', exact: true }).tap();
    await expect(modal).toHaveCount(0);
  };
  // The prizes, the hand, the discard (from its button and from its top
  // card) and the Lost Zone open their views; the deck its actions.
  for (const [what, l, kind, title] of [
    ['the prizes', g.getByRole('button', { name: /^Open the prizes/ }), 'prizes', /^p1 prizes/],
    ['Hand', g.getByRole('button', { name: /^Hand \d+$/ }), 'hand', null],
    ['Discard', g.getByRole('button', { name: /^Discard \d+$/ }), 'pile', /^p1 discard/],
    ['the top of the discard', g.getByRole('button', { name: /^Top of discard: / }), 'pile', /^p1 discard/],
    ['Lost', g.getByRole('button', { name: /^Lost \d+$/ }), 'pile', /^p1 Lost Zone/],
  ]) {
    await l.tap();
    await expect(modal, what).toHaveAttribute('data-kind', kind);
    if (title) await expect(modal.locator('h2'), what).toHaveText(title);
    await close();
  }
  await g.getByRole('button', { name: /^Deck \d+$/ }).tap();
  const menu = page.locator('[data-mode]');
  await expect(menu, 'the deck\'s actions').toBeVisible();
  await expect(menu.getByRole('button', { name: /^Draw/ }).or(menu.getByRole('menuitem', { name: /^Draw/ })).first(), 'the deck\'s actions').toBeVisible();
  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);

  // A hand card dropped on Discard, Lost, Deck and the top of the discard
  // goes there.
  const hand = page.getByRole('list', { name: 'p1 hand' });
  const count = async (name) => Number((await g.getByRole('button', { name: new RegExp(`^${name} \\d+$`) }).textContent()).match(/\d+/)[0]);
  const top = g.getByRole('button', { name: /^Top of discard: / });
  for (const [what, target, pile] of [
    ['Discard', g.getByRole('button', { name: /^Discard \d+$/ }), 'Discard'],
    ['Lost', g.getByRole('button', { name: /^Lost \d+$/ }), 'Lost'],
    ['Deck', g.getByRole('button', { name: /^Deck \d+$/ }), 'Deck'],
    ['the top of the discard', top, 'Discard'],
  ]) {
    const was = await count(pile);
    const held = hand.locator('.card').first();
    const name = (await held.getAttribute('title')).replace(/ \([^)]*\)$/, '');
    await dragFromEdge(page, held, target);
    await expect.poll(() => count(pile), `a card dropped on ${what}`).toBe(was + 1);
    if (pile === 'Discard') await expect(top, `${name} tops the discard`).toHaveAccessibleName(`Top of discard: ${name}`);
  }
});

test('held upright at 669×951, both Actives share a captioned row, the turn strip lies between them and your Bench, and each hand peeks in from its edge', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch tablet');
  await upright(page);
  await fillBenches(page);
  const region = (name) => page.getByRole('region', { name, exact: true });
  const [mine, theirs] = [await region('p1 Active').boundingBox(), await region('p2 Active').boundingBox()];
  expect(mine.y < theirs.y + theirs.height && theirs.y < mine.y + mine.height, 'the Actives share a row').toBe(true);
  expect(Math.abs(mine.y - theirs.y), 'the Actives share a row').toBeLessThanOrEqual(2);
  // Each captioned with whose it is, the name on its player bar.
  for (const seat of ['p1', 'p2']) {
    const name = await bar(page, seat).locator('strong').textContent();
    const spot = page.locator('figure.spot').filter({ has: region(`${seat} Active`) });
    await expect(spot.locator('figcaption'), `${seat}'s Active's caption`).toHaveText(`${name}'s Active`);
  }
  // The strip (the Stadium's row) below both Actives and above your Bench,
  // and the opponent's Bench above the Actives.
  const stadium = await region('Stadium').boundingBox();
  const p1bench = await unionBox(page.getByRole('region', { name: /^p1 bench \d+$/ }));
  const p2bench = await unionBox(page.getByRole('region', { name: /^p2 bench \d+$/ }));
  const activesBottom = Math.max(mine.y + mine.height, theirs.y + theirs.height);
  expect(stadium.y, 'the strip below the Actives').toBeGreaterThanOrEqual(activesBottom - 1);
  expect(stadium.y + stadium.height, 'the strip above your Bench').toBeLessThanOrEqual(p1bench.y + 1);
  expect(p2bench.y + p2bench.height, 'the opponent\'s Bench above the Actives').toBeLessThanOrEqual(Math.min(mine.y, theirs.y) + 1);
  for (const name of ['Coin', 'Draw', 'End turn']) {
    const l = name === 'Coin' ? page.getByRole('button', { name: /^Flip coin/ }) : page.getByRole('button', { name, exact: true });
    const r = await l.boundingBox();
    expect(r.y, `${name} in the strip`).toBeGreaterThanOrEqual(activesBottom - 1);
    expect(r.y + r.height, `${name} in the strip`).toBeLessThanOrEqual(p1bench.y + 1);
  }
  // Each hand's cards are partly on screen and partly past its edge: the
  // opponent's at the top, yours at the bottom.
  const vh = UPRIGHT.height;
  for (const [seat, edge] of [['p2', 'top'], ['p1', 'bottom']]) {
    const cards = page.getByRole('list', { name: `${seat} hand` }).locator('.card');
    expect(await cards.count(), `${seat}'s hand`).toBeGreaterThan(0);
    const r = await cards.first().boundingBox();
    if (edge === 'top') {
      expect(r.y, `${seat}'s hand runs past the top`).toBeLessThan(0);
      expect(r.y + r.height, `${seat}'s hand shows below the top`).toBeGreaterThan(0);
    } else {
      expect(r.y + r.height, `${seat}'s hand runs past the bottom`).toBeGreaterThan(vh);
      expect(r.y, `${seat}'s hand shows above the bottom`).toBeLessThan(vh);
      // About two thirds of each of your cards shows.
      expect((vh - r.y) / r.height, 'the share of your hand card on screen').toBeGreaterThan(0.5);
    }
  }
  await expectNoScroll(page, '669×951, full Benches');
  await settle(page);
  expect(await tooSmall(page), 'every control a fingertip wide, full Benches').toEqual([]);
});

test('held upright at 669×951, the header is one row and Reveal all is a checkable item in ☰ in review mode', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch tablet');
  await upright(page);
  const header = page.locator('header:not(main header)');
  const h = await header.boundingBox();
  expect(h.height, 'the header\'s height').toBeLessThanOrEqual(61);
  // A single line: every visible child of the header lies inside its box.
  const kids = await header.evaluate((el) => [...el.children].filter((c) => c.checkVisibility()).map((c) => [c.className.toString().slice(0, 30), c.getBoundingClientRect().toJSON()]));
  expect(kids.length, 'the header\'s children').toBeGreaterThan(2);
  for (const [what, r] of kids) {
    expect(r.top, `${what} within the header`).toBeGreaterThanOrEqual(h.y - 0.5);
    expect(r.bottom, `${what} within the header`).toBeLessThanOrEqual(h.y + h.height + 0.5);
  }
  // The board test server's game is in review mode: no Reveal all switch
  // in the header, but an item in ☰ that turns the reveal view on and off.
  await expect(page.getByRole('switch', { name: 'Reveal all' })).toHaveCount(0);
  await page.getByRole('button', { name: 'Menu', exact: true }).tap();
  const item = page.getByRole('menuitemcheckbox', { name: 'Reveal all' });
  await expect(item).toHaveAttribute('aria-checked', 'false');
  await expect(page.locator('.reveal-banner')).toHaveCount(0);
  await item.tap();
  await expect(item).toHaveAttribute('aria-checked', 'true');
  await expect(page.locator('.reveal-banner')).toBeVisible();
  await expect(app(page)).toHaveClass(/\breveal\b/);
  await item.tap();
  await expect(item).toHaveAttribute('aria-checked', 'false');
  await expect(page.locator('.reveal-banner')).toHaveCount(0);
  await expect(app(page)).not.toHaveClass(/\breveal\b/);
  await page.keyboard.press('Escape');
  await expect(page.getByRole('menu')).toHaveCount(0);
});

test('held upright at 669×951, a card\'s menu opens, a hand card drags to the Bench, and every control is a fingertip wide', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch tablet');
  await upright(page);
  // A card's menu: the tablet's action sheet.
  await page.getByRole('region', { name: 'p1 Active', exact: true }).locator('.card').first().tap();
  await expect(page.locator('[data-mode="tablet"]')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(page.locator('[data-mode]')).toHaveCount(0);
  // A Basic Pokémon dragged from the hand to an empty Bench spot.
  const hand = page.getByRole('list', { name: 'p1 hand' });
  const riolu = hand.locator('.card[title="Riolu (p1-2)"]');
  const spot = page.getByRole('region', { name: 'p1 bench 3', exact: true });
  await expect(spot.locator('.card')).toHaveCount(0);
  await dragFromEdge(page, riolu, spot);
  await expect(spot.locator('.card[title="Riolu (p1-2)"]')).toBeVisible();
  await expect(hand.locator('.card[title="Riolu (p1-2)"]')).toHaveCount(0);
  await settle(page);
  expect(await tooSmall(page), 'every control a fingertip wide').toEqual([]);
});

// boardBoxes is the box of every card on the board (none of the timeline's,
// which lies in its sheet), and cw the mat's card width (--cw) on .app.
function boardBoxes(page) {
  return page.evaluate(() => {
    const probe = document.createElement('div');
    probe.style.width = 'var(--cw)';
    document.querySelector('.app').append(probe);
    const cw = probe.getBoundingClientRect().width;
    probe.remove();
    const cards = [...document.querySelectorAll('main .card')].map((c) => {
      const r = c.getBoundingClientRect();
      return [c.title, Math.round(r.x * 10) / 10, Math.round(r.y * 10) / 10, Math.round(r.width * 10) / 10, Math.round(r.height * 10) / 10];
    });
    return { cw, cards };
  });
}

// On a touch tablet the timeline is a sheet sliding in from the right over
// the board: the board never shrinks for it, so every card keeps its place
// and size and the layout and card width stay as they were. Its ✕, a tap
// on the board and the header's button close it, and ☰ only shows and
// hides it.
for (const [width, height, layout] of [[1024, 768, 'landscape'], [669, 951, 'tablet-upright']]) {
  const at = `${width}×${height} touch`;
  test(`at ${at} the timeline sheet slides in over the board, which keeps every card's place and size`, async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'tablet', 'a touch tablet');
    await page.setViewportSize({ width, height });
    await expect.poll(() => layoutOf(page), at).toBe(layout);
    const sheet = timelineSheet(page);
    const button = (name) => page.locator('header').getByRole('button', { name, exact: true });
    await expect(page.locator('aside'), 'closed at load').toHaveCount(0);
    await settle(page);
    const before = await boardBoxes(page);
    expect(before.cards.length, 'cards on the board').toBeGreaterThan(10);

    const open = async () => {
      await button('Show timeline').tap();
      await expect(sheet.getByRole('complementary', { name: 'Timeline' })).toBeVisible();
      await expect(button('Hide timeline')).toHaveAttribute('aria-pressed', 'true');
      await settleSheet(page);
    };
    const closed = async (how) => {
      await expect(sheet, how).toHaveCount(0);
      await expect(page.locator('aside'), how).toHaveCount(0);
      await expect(button('Show timeline'), how).toHaveAttribute('aria-pressed', 'false');
    };

    await open();
    // The sheet lies over the board, against the window's right edge.
    const s = await sheet.boundingBox();
    expect(Math.round(s.x + s.width), 'the sheet meets the right edge').toBe(width);
    expect(s.x, 'the sheet is narrower than the window').toBeGreaterThan(0);
    await settle(page);
    expect(await layoutOf(page), 'the layout is unchanged').toBe(layout);
    expect(await boardBoxes(page), 'every card keeps its place and size, and --cw its value').toEqual(before);

    await sheet.getByRole('button', { name: 'Close the timeline' }).tap();
    await closed('✕');

    await open();
    // A tap on the board left of the sheet and below the header.
    const m = await page.locator('main').boundingBox();
    const sx = (await sheet.boundingBox()).x;
    await page.touchscreen.tap(Math.max(m.x + 10, sx / 2), m.y + m.height / 2);
    await closed('a tap on the board');

    await open();
    await button('Hide timeline').tap();
    await closed('the button again');
    await settle(page);
    expect(await boardBoxes(page), 'the board is as it was').toEqual(before);

    // ☰'s Timeline submenu only shows the sheet: a touch screen's
    // timeline never moves below the board.
    await page.getByRole('button', { name: 'Menu' }).tap();
    const show = await timelineItem(page, 'Show timeline');
    await expect(page.getByRole('menu').last().getByRole('menuitem')).toHaveText(['Show timeline']);
    await expect(page.getByRole('menuitem', { name: 'Move timeline below the board' })).toHaveCount(0);
    await show.tap();
    await expect(page.getByRole('menu')).toHaveCount(0);
    await expect(sheet.getByRole('complementary', { name: 'Timeline' })).toBeVisible();
    await settleSheet(page);
    await settle(page);
    expect(await boardBoxes(page), 'opened from ☰, the board is as it was').toEqual(before);
    await sheet.getByRole('button', { name: 'Close the timeline' }).tap();
    await closed('✕ after ☰');
  });
}

// With a mouse the board area's width decides the landscape mat, and the
// timeline moved below the board gives the board the window's whole width:
// at 1800×1000 that passes 1600px, so the board turns to the landscape mat,
// and moving the timeline back beside it returns today's mat, live.
test('with a mouse, moving the timeline below the board at 1800×1000 switches to the landscape mat, and back beside returns today\'s mat', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop', 'a mouse');
  await page.setViewportSize({ width: 1800, height: 1000 });
  await expect.poll(() => layoutOf(page), 'beside the timeline').toBe('mat');
  await expect(page.locator('aside')).toBeVisible();
  expect((await page.locator('main').boundingBox()).width, 'the board area beside the timeline').toBeLessThan(1600);
  await page.evaluate(() => (window.__samePage = true));

  await page.getByRole('button', { name: 'Menu' }).click();
  await (await timelineItem(page, 'Move timeline below the board')).click();
  await expect(page.locator('.body')).toHaveClass(/\bbottom\b/);
  await expect.poll(() => layoutOf(page), 'the timeline below').toBe('landscape');
  await expect(app(page)).toHaveAttribute('data-wide', 'true');
  await expect(page.getByRole('region', { name: 'p1 side' })).toHaveClass(/\bwide\b/);
  expect((await page.locator('main').boundingBox()).width, 'the board area over the timeline').toBeGreaterThanOrEqual(1600);

  await page.getByRole('button', { name: 'Menu' }).click();
  await (await timelineItem(page, 'Move timeline beside the board')).click();
  await expect(page.locator('.body')).not.toHaveClass(/\bbottom\b/);
  await expect.poll(() => layoutOf(page), 'beside the timeline again').toBe('mat');
  await expect(app(page)).toHaveAttribute('data-wide', 'false');
  await expect(page.locator('.side .field').first()).toBeVisible();
  expect(await page.evaluate(() => window.__samePage), 'no reload').toBe(true);
});

// shownBoxes is the box of every visible element a selector matches, each
// cut to what its scrolling or clipping ancestors show (a hand card
// scrolled out of its row is not on screen); elements shown not at all are
// left out.
function shownBoxes(page, selector) {
  return page.evaluate((selector) => {
    const out = [];
    for (const el of document.querySelectorAll(selector)) {
      if (!el.checkVisibility()) continue;
      const r = el.getBoundingClientRect();
      let [l, t, rt, b] = [r.left, r.top, r.right, r.bottom];
      for (let p = el.parentElement; p && p !== document.documentElement; p = p.parentElement) {
        const s = getComputedStyle(p);
        if (s.overflowX === 'visible' && s.overflowY === 'visible') continue;
        const c = p.getBoundingClientRect();
        if (s.overflowX !== 'visible') [l, rt] = [Math.max(l, c.left), Math.min(rt, c.right)];
        if (s.overflowY !== 'visible') [t, b] = [Math.max(t, c.top), Math.min(b, c.bottom)];
      }
      if (rt - l < 1 || b - t < 1) continue;
      const name = el.getAttribute('aria-label') || el.title || el.textContent.trim().slice(0, 24) || el.tagName.toLowerCase();
      out.push({ name, left: Math.round(l * 10) / 10, right: Math.round(rt * 10) / 10 });
    }
    return out;
  }, selector);
}

// A phone held sideways puts its notch at the left or right edge: the board
// keeps clear of it (viewport-fit=cover, and .app padded by the safe-area
// insets), as do the timeline's full-screen sheet and a card's Drawer.
// Chromium's DevTools protocol stands in a notch's insets.
test('held sideways, the phone board keeps clear of a notch on either side, as do the timeline and a card\'s menu', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'a touch screen');
  const [width, height] = [678, 466];
  await page.setViewportSize({ width, height });
  await expect.poll(() => layoutOf(page), '678×466').toBe('phone-sideways');
  // Full Benches, the widest rows (fillBenches reloads, so before the
  // insets are set).
  await fillBenches(page);
  await expect.poll(() => layoutOf(page), '678×466 after the reload').toBe('phone-sideways');

  const cdp = await page.context().newCDPSession(page);
  // Every field is set: one left out is cleared, not kept.
  const notch = (left, right) => cdp.send('Emulation.setSafeAreaInsetsOverride', { insets: { top: 0, bottom: 0, left, right } });
  // The insets the page sees, from a probe padded by them: the override
  // must take, or the checks below would pass with no notch at all.
  const insets = () =>
    page.evaluate(() => {
      const probe = document.createElement('div');
      probe.style.cssText = 'position:fixed;padding-left:env(safe-area-inset-left);padding-right:env(safe-area-inset-right)';
      document.body.append(probe);
      const s = getComputedStyle(probe);
      const got = [parseFloat(s.paddingLeft), parseFloat(s.paddingRight)];
      probe.remove();
      return got;
    });
  const board = 'main button, main [role="button"], main .card, header';
  const into = (boxes, ok) => boxes.filter((b) => !ok(b)).map((b) => `${b.name} ${b.left}–${b.right}`);

  await notch(50, 0);
  await expect.poll(insets, 'the notch on the left').toEqual([50, 0]);
  await expect.poll(async () => into(await shownBoxes(page, board), (b) => b.left >= 50), 'the board clear of a notch on the left').toEqual([]);

  await notch(0, 50);
  await expect.poll(insets, 'the notch on the right').toEqual([0, 50]);
  await expect.poll(async () => into(await shownBoxes(page, board), (b) => b.right <= width - 50), 'the board clear of a notch on the right').toEqual([]);

  // The timeline, from ☰: a full-screen sheet whose buttons keep clear of
  // the notch.
  await page.getByRole('button', { name: 'Menu', exact: true }).tap();
  await (await timelineItem(page, 'Show timeline')).tap();
  const timeline = page.locator('aside.sheet');
  await expect(timeline).toBeVisible();
  await settle(page);
  expect(await timeline.boundingBox(), 'the timeline fills the screen').toEqual({ x: 0, y: 0, width, height });
  const close = timeline.getByRole('button', { name: 'Close the timeline' });
  await expect(close).toBeVisible();
  const c = await close.boundingBox();
  expect(c.x + c.width, 'the timeline\'s close clear of the notch').toBeLessThanOrEqual(width - 50);
  expect(into(await shownBoxes(page, 'aside.sheet button, aside.sheet [role="button"]'), (b) => b.right <= width - 50), 'the timeline\'s buttons clear of the notch').toEqual([]);
  await close.tap();
  await expect(timeline).toHaveCount(0);

  // A card's menu: the Drawer, its buttons and items clear of the notch.
  await page.getByRole('region', { name: 'p1 Active', exact: true }).locator('.card').first().tap();
  const drawer = page.locator('[data-mode="phone"]');
  await expect(drawer).toBeVisible();
  await settle(page); // the Drawer slides up as it opens
  const items = '[data-mode="phone"] button, [data-mode="phone"] [role="button"], [data-mode="phone"] [role="menuitem"]';
  const shown = await shownBoxes(page, items);
  expect(shown.length, 'the Drawer\'s buttons').toBeGreaterThan(0);
  expect(into(shown, (b) => b.right <= width - 50), 'the Drawer\'s buttons clear of the notch').toEqual([]);
});
