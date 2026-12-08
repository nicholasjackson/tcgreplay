// Shared setup for the browser suite: every test starts from the board
// test server's fixed position, and any browser dialog fails it.
import { test as base, expect } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { basename, join } from 'node:path';

// fonts is the local copy of IBM Plex (testdata/fonts) the tests serve in
// place of Google Fonts, so they never reach Google and render the same
// every run.
const fonts = fileURLToPath(new URL('../../testdata/fonts/', import.meta.url));

// serveFonts answers the board's Google Fonts requests from testdata/fonts.
export async function serveFonts(context) {
  await context.route('https://fonts.googleapis.com/**', (route) =>
    route.fulfill({ path: join(fonts, 'css2.css'), contentType: 'text/css' }),
  );
  await context.route('https://fonts.gstatic.com/**', (route) =>
    route.fulfill({
      path: join(fonts, basename(new URL(route.request().url()).pathname)),
      contentType: 'font/woff2',
      headers: { 'Access-Control-Allow-Origin': '*' },
    }),
  );
}

export const test = base.extend({
  page: async ({ page, request }, use) => {
    await serveFonts(page.context());
    const reset = await request.post('/test/reset');
    expect(reset.ok(), 'reset the board test server').toBeTruthy();
    const dialogs = [];
    page.on('dialog', (d) => {
      dialogs.push(`${d.type()}: ${d.message()}`);
      // The failure is reported after the test; dismissing only unblocks
      // the page, and may race the page closing.
      d.dismiss().catch(() => {});
    });
    await page.goto('/');
    await expect(page.locator('header .dot.on')).toBeVisible();
    await use(page);
    expect(dialogs, 'no browser dialog opens').toEqual([]);
  },
});

export { expect };

// settle parks the pointer clear of the board, waits for every finite
// animation to finish (gotcha board-boxes-settle-before-comparing), and
// waits for the timeline's smooth scroll to the newest line to stop:
// animations: 'disabled' does not stop smooth scrolling, and a capture
// mid-scroll shifts the timeline's text by a pixel.
export async function settle(page) {
  await page.mouse.move(1, 1);
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().endTime !== Infinity)
        .map((a) => a.finished.catch(() => {})),
    ),
  );
  await page.evaluate(
    () =>
      new Promise((resolve) => {
        const list = document.querySelector('.timeline');
        // Smooth scrolling can come to rest a pixel either side of the end,
        // so the capture pins the timeline to its very bottom.
        if (list) list.scrollTop = list.scrollHeight;
        let last = list?.scrollTop;
        let still = 0;
        const tick = () => {
          const now = list?.scrollTop;
          still = now === last ? still + 1 : 0;
          last = now;
          if (still >= 10) resolve();
          else requestAnimationFrame(tick);
        };
        requestAnimationFrame(tick);
      }),
  );
}

// isTouch reports whether the test runs in a touch profile.
export function isTouch(testInfo) {
  return !!testInfo.project.use.hasTouch;
}

// card finds a face-up card by its name (its title is "Name (iid)").
export function card(scope, name) {
  return scope.locator(`.card[title^="${name} ("]`).first();
}

// tapCard taps (touch) or clicks (mouse) a card by name.
export async function tapCard(page, name, testInfo) {
  const c = card(page, name);
  if (isTouch(testInfo)) await c.tap();
  else await c.click();
}

function centre(box) {
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

// point is a locator's centre, or a point given as {x, y}, scrolled into
// view first so a finger or the mouse can reach it.
async function point(target) {
  if (!target.boundingBox) return target;
  await target.scrollIntoViewIfNeeded();
  return centre(await target.boundingBox());
}

// lerp walks from a to b in steps, calling step at each point.
async function lerp(a, b, steps, step) {
  for (let i = 1; i <= steps; i++) {
    await step({ x: a.x + ((b.x - a.x) * i) / steps, y: a.y + ((b.y - a.y) * i) / steps });
  }
}

// touchStart puts a finger down on a locator (or point) with real touch
// input through the DevTools protocol, so the browser applies
// touch-action and scrolls natively, as on a device. It returns the
// finger: move it to a locator or point, then lift it.
export async function touchStart(page, at) {
  const cdp = await page.context().newCDPSession(page);
  let p = await point(at);
  const touch = (type, q) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: q ? [{ x: q.x, y: q.y, id: 1 }] : [] });
  await touch('touchStart', p);
  return {
    async move(to, { steps = 12 } = {}) {
      const b = to.boundingBox ? centre(await to.boundingBox()) : to;
      await lerp(p, b, steps, (q) => touch('touchMove', q));
      p = b;
    },
    async end() {
      await touch('touchEnd');
      await cdp.detach();
    },
  };
}

// mouseStart presses the mouse on a locator (or point), returning the
// same handle as touchStart.
export async function mouseStart(page, at) {
  const p = await point(at);
  await page.mouse.move(p.x, p.y);
  await page.mouse.down();
  return {
    async move(to, { steps = 12 } = {}) {
      const b = to.boundingBox ? centre(await to.boundingBox()) : to;
      await page.mouse.move(b.x, b.y, { steps });
    },
    async end() {
      await page.mouse.up();
    },
  };
}

// LIFT is how far a drag first moves up from the card: in the hand only
// a mostly upward move lifts a card. The target is found after the lift,
// so it can be the play area, which shows only while a card is dragged.
const LIFT = 30;

// dragWith lifts a card with a pointer handle, then takes it to a target.
async function dragWith(start, page, from, to, steps) {
  const h = await start(page, from);
  const a = centre(await from.boundingBox());
  await h.move({ x: a.x, y: a.y - LIFT }, { steps: 4 });
  await h.move(to, { steps });
  await h.end();
}

// touchDrag drags from one locator to another with a finger.
export async function touchDrag(page, from, to, { steps = 12 } = {}) {
  await dragWith(touchStart, page, from, to, steps);
}

// mouseDrag drags from one locator to another with the mouse.
export async function mouseDrag(page, from, to, { steps = 12 } = {}) {
  await dragWith(mouseStart, page, from, to, steps);
}

// drag drags by touch in the touch profiles and by mouse on the desktop.
export async function drag(page, from, to, testInfo) {
  if (isTouch(testInfo)) await touchDrag(page, from, to);
  else await mouseDrag(page, from, to);
}

// press puts a finger down (touch profiles) or presses the mouse
// (desktop) on a locator or point, returning a handle to move and end.
export function press(page, at, testInfo) {
  return isTouch(testInfo) ? touchStart(page, at) : mouseStart(page, at);
}

// act sends a board verb over the page's own websocket, as the board does.
export async function act(page, verb, args) {
  return page.evaluate(
    ({ verb, args }) =>
      new Promise((resolve, reject) => {
        const ws = new WebSocket(`ws://${location.host}/ws`);
        ws.onopen = () => ws.send(JSON.stringify({ id: 1, verb, args }));
        ws.onmessage = (ev) => {
          const msg = JSON.parse(ev.data);
          if (msg.type === 'result') {
            ws.close();
            msg.ok ? resolve(msg) : reject(new Error(msg.error));
          }
        };
      }),
    { verb, args },
  );
}

// timelineLines returns the timeline's lines, oldest first. On a phone
// the timeline is a sheet behind ☰, so while it is closed the lines come
// from the board's own state, the log the timeline shows.
export async function timelineLines(page) {
  const shown = page.locator('.line .text');
  if (await shown.count()) return shown.allInnerTexts();
  return page.evaluate(
    () =>
      new Promise((resolve) => {
        const ws = new WebSocket(`ws://${location.host}/ws`);
        ws.onmessage = (ev) => {
          const msg = JSON.parse(ev.data);
          if (msg.type !== 'state' || !msg.snapshot) return;
          ws.close();
          resolve((msg.snapshot.log || []).filter((l) => !/^turn \d+ start/.test(l.text)).map((l) => l.text));
        };
      }),
  );
}

// pile finds a seat's deck, discard or Lost Zone by name ("Deck"): its
// chip in the player block on today's mat, its pile on the landscape mat,
// or on a phone its counter chip. pileLabel is the text that counts it
// ("Discard 1").
export function pile(page, name, seat = 'p1') {
  const re = new RegExp(`^${name} `);
  const mat = page.getByRole('region', { name: `${seat} side` }).locator('.pile', { has: page.locator('.label', { hasText: re }) });
  const chip = page.getByRole('group', { name: `${seat} counters` }).getByRole('button', { name: re });
  return mat.or(chip);
}
export function pileLabel(page, name, seat = 'p1') {
  const re = new RegExp(`^${name} `);
  const mat = page.getByRole('region', { name: `${seat} side` }).locator('.pile .label', { hasText: re });
  const chip = page.getByRole('group', { name: `${seat} counters` }).getByRole('button', { name: re });
  return mat.or(chip);
}

// isPhone reports whether the test runs at phone size.
export function isPhone(testInfo) {
  return testInfo.project.name === 'phone';
}

// isWide reports whether the test runs on the big-monitor profile, whose
// board is the landscape mat.
export function isWide(testInfo) {
  return testInfo.project.name === 'wide';
}

// isLandscape reports whether the test runs on a profile whose default
// size gives the landscape mat: the big monitor, and the tablet held
// sideways (1024×768 touch, 640px tall or more). isWide stays for the
// checks that need a mouse.
export function isLandscape(testInfo) {
  return ['wide', 'tablet'].includes(testInfo.project.name);
}

// discardTop finds where a seat's top discard card lies on the mat: the
// "Top of discard" block on today's mat, the pile on the landscape mat.
export function discardTop(page, seat = 'p1') {
  return page.getByRole('region', { name: `${seat} side` }).locator('.discard-top').or(pile(page, 'Discard', seat));
}

// A phone draws no attached Energy or Tools (its design shows the Energy as
// dots under the card): each is listed in its Pokémon's sheet instead, in
// the Attached group, and opens its own menu from there.

// stackOf names the Pokémon a region holds as a seat and a slot:
// "p1 bench 2" is p1's bench:1, "p2 Active" p2's active.
function stackOf(regionName) {
  const [seat, where, n] = regionName.split(' ');
  return { seat, slot: where === 'Active' ? 'active' : `bench:${Number(n) - 1}` };
}

// attachedTitles lists the titles ("Fighting Energy (p1-15)") of the
// cards attached to the Pokémon in a region, from the board's own state.
export async function attachedTitles(page, regionName) {
  const { seat, slot } = stackOf(regionName);
  return page.evaluate(
    ({ seat, slot }) =>
      new Promise((resolve) => {
        const ws = new WebSocket(`ws://${location.host}/ws`);
        ws.onmessage = (ev) => {
          const msg = JSON.parse(ev.data);
          if (msg.type !== 'state' || !msg.snapshot) return;
          ws.close();
          const side = msg.snapshot.board.sides[seat];
          const st = slot === 'active' ? side.active : side.bench[Number(slot.split(':')[1])];
          resolve([...(st?.tools || []), ...(st?.energy || [])].map((c) => `${c.name} (${c.iid})`));
        };
      }),
    { seat, slot },
  );
}

// BASIC_ENERGY matches a Basic Energy's title ("Fighting Energy (p1-15)"):
// the board draws no card for one, only a dot.
const BASIC_ENERGY = /^(Grass|Fire|Water|Lightning|Psychic|Fighting|Darkness|Metal) Energy \(/;

// expectAttached checks a card is attached to the Pokémon in a region: a
// Tool or Special Energy tucked behind it on the mat; a Basic Energy (a dot
// only) or anything on a phone (no tucked cards), in the board's state.
export async function expectAttached(page, regionName, title, testInfo) {
  const region = page.getByRole('region', { name: regionName, exact: true });
  if (isPhone(testInfo) || BASIC_ENERGY.test(title)) await expect.poll(() => attachedTitles(page, regionName)).toContain(title);
  else await expect(region.locator(`.tuck .card[title="${title}"]`)).toBeVisible();
}

// tucked finds a tucked card's strip in a region (the box of what shows of
// the card; a click at its centre lands on the card).
export function tucked(page, regionName, title) {
  return page.getByRole('region', { name: regionName, exact: true }).locator('.tuck').filter({ has: page.locator(`.card[title="${title}"]`) });
}

// attached finds what opens an attached card's view (the zoom with its
// actions) when tapped or clicked: with a mouse, a tucked card's strip; a
// Basic Energy, or anything on a touch screen, through the Pokémon's
// sheet, which this opens to show the card's row in its Attached list.
export async function attached(page, regionName, title, testInfo) {
  if (!isTouch(testInfo) && !BASIC_ENERGY.test(title)) return tucked(page, regionName, title);
  const region = page.getByRole('region', { name: regionName, exact: true });
  const pokemon = region.locator('.main > .card');
  if (isTouch(testInfo)) await pokemon.tap();
  else await pokemon.click({ button: 'right' });
  const name = title.replace(/ \([^)]*\)$/, '');
  return page.locator('[data-mode] section[aria-label="Attached"]').getByRole('button', { name: new RegExp(`^${name}`) }).first();
}

// menuOf is ☰'s open menu (the DropdownMenu's content; a submenu is a
// second menu).
export function menuOf(page) {
  return page.getByRole('menu').first();
}

// timelineItem returns one of ☰'s timeline items by name ("Hide
// timeline", "Move timeline below the board"), opening the Timeline
// submenu first where there is one (a phone's Show timeline is a plain
// item). ☰ must be open.
export async function timelineItem(page, name) {
  await expect(menuOf(page)).toBeVisible();
  const sub = page.getByRole('menuitem', { name: 'Timeline', exact: true });
  if (await sub.count()) await sub.click();
  const item = page.getByRole('menuitem', { name, exact: true });
  await expect(item).toBeVisible();
  return item;
}

// isTablet reports whether the test runs in the touch tablet profile,
// whose timeline is a sheet sliding in over the board from the right.
export function isTablet(testInfo) {
  return testInfo.project.name === 'tablet';
}

// timelineSheet is a touch tablet's timeline sheet: a dialog named
// "Timeline" holding the timeline's aside.
export function timelineSheet(page) {
  return page.getByRole('dialog', { name: 'Timeline' });
}

// showTimeline opens the timeline where it waits behind a control: a
// phone's full-screen sheet (☰ → Show timeline) or a touch tablet's sheet
// over the board (the header's Show timeline button), waiting for the
// tablet's to finish sliding in. With a mouse the timeline is already
// beside the board (or wherever the test put it), so nothing is done.
export async function showTimeline(page, testInfo) {
  if (isPhone(testInfo)) {
    await page.getByRole('button', { name: 'Menu' }).tap();
    await page.getByRole('menuitem', { name: 'Show timeline' }).tap();
    await expect(page.locator('aside.sheet')).toBeVisible();
  } else if (isTouch(testInfo)) {
    await page.locator('header').getByRole('button', { name: 'Show timeline', exact: true }).tap();
    await expect(timelineSheet(page).getByRole('complementary', { name: 'Timeline' })).toBeVisible();
    await settleSheet(page);
  }
}

// settleSheet waits for a tablet's timeline sheet to finish sliding in or
// out (its animations, and its scrim's).
export async function settleSheet(page) {
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.target?.closest?.('[data-slot^="sheet-"]') && a.effect.getComputedTiming().endTime !== Infinity)
        .map((a) => a.finished.catch(() => {})),
    ),
  );
}

// branchItems opens ☰'s Branch submenu on a phone (☰ must be open) and
// returns its radio items, one per branch ("main · #12").
export async function branchItems(page) {
  await expect(menuOf(page)).toBeVisible();
  await page.getByRole('menuitem', { name: 'Branch', exact: true }).click();
  await expect(page.getByRole('menu')).toHaveCount(2);
  const items = page.getByRole('menu').last().getByRole('menuitemradio');
  await expect(items.first()).toBeVisible();
  return items;
}
