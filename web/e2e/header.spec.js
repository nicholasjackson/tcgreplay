// The board's header, drawn from the shadcn components: the mark, the
// game's name in a breadcrumb, the branch select, the Play/Review tabs,
// the Reveal all switch in review, the Live badge, the warnings badge and
// its list, and the buttons at its end (the timeline button on a tablet,
// the theme button on a mouse layout 1200px wide or more, and ☰), each
// found by its role and accessible name. Its text is IBM Plex Sans, the
// branch in IBM Plex Mono, and on a touch screen every control is a
// fingertip wide and tall. A phone's header, a cell of the board beside
// the opponent's counters, is the dot and ☰ alone, the warnings counted on
// ☰. (Its height is header-height.spec.js's, the board
// below it below-header.spec.js's.)
import { test, expect, act, isTouch, isPhone, settle, settleSheet, timelineSheet } from './fixtures.js';
import { readFileSync } from 'node:fs';

// mark is the TCG Replay mark the header shows (the build may inline it
// as a data: URI rather than serve it as a file).
const mark = readFileSync(new URL('../../internal/design/mark.svg', import.meta.url), 'utf8');

const SANS = /^"IBM Plex Sans"/;
const MONO = /^"IBM Plex Mono"/;
// FINGERTIP is a touch target's smallest side, less half a pixel for
// rounding, as touch.spec.js allows.
const FINGERTIP = 43.5;

const header = (page) => page.locator('header');
const breadcrumb = (page) => header(page).getByRole('navigation', { name: 'Breadcrumb', exact: true });
const branch = (page) => header(page).getByRole('combobox', { name: 'branch' });
// branchValue is the branch select's shown value, "main · #12".
const branchValue = (page) => branch(page).locator('[data-slot="select-value"]');
const modeTabs = (page) => header(page).getByRole('tablist', { name: 'Mode' });
const tab = (page, name) => modeTabs(page).getByRole('tab', { name, exact: true });
const reveal = (page) => header(page).getByRole('switch', { name: 'Reveal all' });
const warningsButton = (page) => header(page).getByRole('button', { name: /^\d+ warnings?$/ });
const warningsList = (page) => page.getByRole('dialog', { name: 'Warnings' });
const timelineButton = (page) => header(page).getByRole('button', { name: /^(Hide|Show) timeline$/ });
const themeButton = (page) => header(page).getByRole('button', { name: /^Use the (dark|light) interface$/ });
const menuButton = (page) => header(page).getByRole('button', { name: 'Menu', exact: true });

// press taps (touch) or clicks (mouse) a locator.
async function press(locator, testInfo) {
  if (isTouch(testInfo)) await locator.tap();
  else await locator.click();
}

// makeWarnings plays a pair Stadium on its own, which the board warns
// about ("… is played as a pair").
async function makeWarnings(page) {
  await act(page, 'move', { iid: 'p1-59', to: 'hand' });
  await act(page, 'play_trainer', { iid: 'p1-59' });
}

// eventIds lists the ids of the game's events, oldest first, from the
// board's own state.
async function eventIds(page) {
  return page.evaluate(
    () =>
      new Promise((resolve) => {
        const ws = new WebSocket(`ws://${location.host}/ws`);
        ws.onmessage = (ev) => {
          const msg = JSON.parse(ev.data);
          if (msg.type !== 'state' || !msg.snapshot) return;
          ws.close();
          resolve((msg.snapshot.log || []).map((l) => l.id));
        };
      }),
  );
}

test('the header shows the mark and the word Live beside the connected dot', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's header has no mark or Live badge, only the dot");
  const img = header(page).locator('.brand img');
  await expect(img).toBeVisible();
  expect(await img.evaluate((el) => el.complete && el.naturalWidth > 0), 'the mark loads').toBe(true);
  const shown = await img.evaluate(async (el) => (await fetch(el.src)).text());
  expect(shown, 'the image is internal/design/mark.svg').toBe(mark);

  const conn = header(page).locator('.conn');
  await expect(conn).toHaveText('Live');
  await expect(conn.locator('.dot.on')).toBeVisible();
});

// The controls a mat's header holds, each by its role and name.
test("the header names the game, the branch, the mode tabs, Reveal all and ☰", async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's header holds these behind ☰ (phone.spec.js)");
  await expect(breadcrumb(page)).toBeVisible();
  await expect(breadcrumb(page)).toContainText('board-test');
  await expect(branch(page)).toBeVisible();
  await expect(branchValue(page)).toHaveText(/^main · #\d+$/);
  await expect(tab(page, 'Play')).toBeVisible();
  await expect(tab(page, 'Review')).toBeVisible();
  // The board test server's game is in review mode, so Reveal all shows.
  await expect(reveal(page)).toBeVisible();
  await expect(menuButton(page)).toBeVisible();
  await expect(menuButton(page)).toHaveAttribute('aria-haspopup', 'menu');
});

// "Games ›" before the name shows only on a mouse layout 1200px wide or
// more; a tablet shows the game's name alone.
test('the breadcrumb shows Games before the name only on a wide enough mouse layout', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'a phone has no breadcrumb');
  const games = breadcrumb(page).getByText('Games', { exact: true });
  if (testInfo.project.name === 'tablet') await expect(games).toBeHidden();
  else await expect(games).toBeVisible();
  await expect(breadcrumb(page).getByText('board-test', { exact: true })).toBeVisible();
});

test('choosing a branch in the branch select checks it out', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's branch is a select in ☰ (analytics.spec.js)");
  const ids = await eventIds(page);
  expect(ids.length).toBeGreaterThan(1);
  await act(page, 'rewind', { event: ids[0], name: 'other-line' });
  await expect(branchValue(page)).toHaveText(/^other-line · #\d+$/);

  await press(branch(page), testInfo);
  const list = page.getByRole('listbox');
  await expect(list).toBeVisible();
  await expect(list.getByRole('option')).toHaveCount(2);
  await expect(list.getByRole('option', { name: /^other-line · #/ })).toHaveAttribute('aria-selected', 'true');
  await press(list.getByRole('option', { name: /^main · #/ }), testInfo);
  await expect(list).toBeHidden();
  await expect(branchValue(page)).toHaveText(/^main · #\d+$/);
});

test('the Play and Review tabs show the mode and change it', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's mode is a checkbox in ☰ (phone.spec.js)");
  // The board test server's game is in review mode.
  await expect(tab(page, 'Review')).toHaveAttribute('aria-selected', 'true');
  await expect(tab(page, 'Play')).toHaveAttribute('aria-selected', 'false');
  await expect(reveal(page)).toBeVisible();

  await press(tab(page, 'Play'), testInfo);
  await expect(tab(page, 'Play')).toHaveAttribute('aria-selected', 'true');
  await expect(tab(page, 'Review')).toHaveAttribute('aria-selected', 'false');
  await expect(reveal(page)).toHaveCount(0);

  await press(tab(page, 'Review'), testInfo);
  await expect(tab(page, 'Review')).toHaveAttribute('aria-selected', 'true');
  await expect(tab(page, 'Play')).toHaveAttribute('aria-selected', 'false');
  await expect(reveal(page)).toBeVisible();
  // The board is still there and connected.
  await expect(page.getByRole('region', { name: 'p1 side' })).toBeVisible();
  await expect(header(page).locator('.conn .dot.on')).toBeVisible();
});

test('the Reveal all switch turns the reveal view on and off', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's Reveal all is a checkbox in ☰ (phone.spec.js)");
  const app = page.locator('.app');
  const banner = page.locator('.reveal-banner');
  await expect(reveal(page)).toHaveAttribute('aria-checked', 'false');
  await expect(app).not.toHaveClass(/\breveal\b/);
  await expect(banner).toHaveCount(0);

  await press(reveal(page), testInfo);
  await expect(reveal(page)).toHaveAttribute('aria-checked', 'true');
  await expect(app).toHaveClass(/\breveal\b/);
  await expect(banner).toBeVisible();

  // Its label turns it too.
  await press(header(page).getByText('Reveal all', { exact: true }), testInfo);
  await expect(reveal(page)).toHaveAttribute('aria-checked', 'false');
  await expect(app).not.toHaveClass(/\breveal\b/);
  await expect(banner).toHaveCount(0);
});

test('the warnings badge shows only with warnings, and opens and closes their list', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), 'a phone counts the warnings on ☰ and lists them inside it (phone.spec.js)');
  await expect(warningsButton(page)).toHaveCount(0);
  await makeWarnings(page);
  const button = warningsButton(page);
  await expect(button).toBeVisible();
  await expect(warningsList(page)).toHaveCount(0);

  await press(button, testInfo);
  await expect(warningsList(page)).toBeVisible();
  await expect(warningsList(page).locator('.warning', { hasText: 'is played as a pair' })).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(warningsList(page)).toHaveCount(0);

  await press(button, testInfo);
  await expect(warningsList(page)).toBeVisible();
  await press(button, testInfo);
  await expect(warningsList(page)).toHaveCount(0);
});

test('☰ opens the menu and closes it again', async ({ page }, testInfo) => {
  const menu = menuButton(page);
  await expect(menu).toHaveAttribute('aria-expanded', 'false');
  await press(menu, testInfo);
  await expect(menu).toHaveAttribute('aria-expanded', 'true');
  await expect(page.getByRole('menu')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(menu).toHaveAttribute('aria-expanded', 'false');
  await expect(page.getByRole('menu')).toHaveCount(0);
});

// The ☰ menu is the design's DropdownMenu: settings are checkable items
// that stay open and remember the choice, the interface and mat are radio
// choices, and the timeline items sit in a Timeline submenu (a phone's
// Show timeline is a plain item).
test('☰ holds checkable settings, radio choices and a Timeline submenu', async ({ page }, testInfo) => {
  await press(menuButton(page), testInfo);
  const menu = page.getByRole('menu').first();
  for (const name of ['Prize reminders', /^Autoplay /]) {
    const item = menu.getByRole('menuitemcheckbox', { name });
    await expect(item).toHaveAttribute('aria-checked', 'true');
    await press(item, testInfo);
    await expect(item, 'a setting keeps the menu open').toHaveAttribute('aria-checked', 'false');
  }
  expect(await page.evaluate(() => [localStorage.getItem('prizeReminders'), localStorage.getItem('autoplay')])).toEqual(['off', 'off']);
  await expect(menu.getByRole('menuitemradio')).toHaveText(['Light', 'Dark', 'Slate', 'Felt', 'Navy']);
  await expect(menu.getByRole('group', { name: 'Interface' }).getByRole('menuitemradio')).toHaveCount(2);
  await expect(menu.getByRole('group', { name: 'Mat' }).getByRole('menuitemradio')).toHaveCount(3);
  for (const name of ['Deck list', 'About tcgreplay']) await expect(menu.getByRole('menuitem', { name, exact: true })).toBeVisible();
  if (isPhone(testInfo)) {
    await expect(menu.getByRole('menuitem', { name: 'Show timeline', exact: true })).toBeVisible();
    await expect(menu.getByRole('menuitem', { name: 'Timeline', exact: true })).toHaveCount(0);
    return;
  }
  await expect(menu.getByRole('menuitem', { name: /^(Hide|Show) timeline$/ })).toHaveCount(0);
  const sub = menu.getByRole('menuitem', { name: 'Timeline', exact: true });
  await expect(sub).toHaveAttribute('aria-haspopup', 'menu');
  await press(sub, testInfo);
  const timeline = page.getByRole('menu').last();
  // On a touch tablet the timeline is a sheet over the board: it only
  // shows and hides, and never moves below the board.
  if (isTouch(testInfo)) await expect(timeline.getByRole('menuitem')).toHaveText(['Show timeline']);
  else await expect(timeline.getByRole('menuitem')).toHaveText(['Hide timeline', 'Move timeline below the board']);
});

test('every ☰ item, and every item of its submenus, is a fingertip tall on a touch screen', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await press(menuButton(page), testInfo);
  const items = page.locator('[role="menu"] :is([role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"])');
  const tall = async (where) => {
    await settle(page); // the menu zooms in as it opens
    const boxes = await items.evaluateAll((els) => els.map((e) => [e.textContent.trim(), e.getBoundingClientRect().height]));
    expect(boxes.length, where).toBeGreaterThan(5);
    for (const [name, h] of boxes) expect(h, `${where}: ${name}`).toBeGreaterThanOrEqual(FINGERTIP);
  };
  await tall('☰');
  const sub = page.getByRole('menuitem', { name: isPhone(testInfo) ? 'Branch' : 'Timeline', exact: true });
  await press(sub, testInfo);
  await expect(page.getByRole('menu')).toHaveCount(2);
  await tall('☰ and its submenu');
});

// On a touch tablet the timeline is a sheet sliding in from the right over
// the board, under the header: the header's button opens it and closes it
// again, and so do the sheet's ✕ and a tap on the board beside it.
test('on a tablet the header button slides the timeline sheet in over the board, and ✕, a tap on the board and the button close it', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'the header timeline button is for a tablet or touch PC');
  const sheet = timelineSheet(page);
  const aside = sheet.getByRole('complementary', { name: 'Timeline' });
  // Closed on every load.
  await expect(page.locator('aside')).toHaveCount(0);
  const show = header(page).getByRole('button', { name: 'Show timeline', exact: true });
  const hide = header(page).getByRole('button', { name: 'Hide timeline', exact: true });
  await expect(show).toHaveAttribute('aria-pressed', 'false');
  const box = await show.boundingBox();
  expect(box.width, 'the button is a fingertip wide').toBeGreaterThanOrEqual(FINGERTIP);
  expect(box.height, 'the button is a fingertip tall').toBeGreaterThanOrEqual(FINGERTIP);

  // open slides the sheet in with the button, and checks where it lies:
  // against the window's right edge, under the header, over the board,
  // which keeps its box.
  const board = await page.locator('main').boundingBox();
  const open = async () => {
    await header(page).getByRole('button', { name: 'Show timeline', exact: true }).tap();
    await expect(aside).toBeVisible();
    await expect(hide).toHaveAttribute('aria-pressed', 'true');
    await settleSheet(page);
    const [s, h, m] = [await sheet.boundingBox(), await header(page).boundingBox(), await page.locator('main').boundingBox()];
    const vw = page.viewportSize().width;
    expect(Math.round(s.x + s.width), 'the sheet meets the right edge').toBe(vw);
    expect(s.y, 'the sheet starts under the header').toBeGreaterThanOrEqual(h.y + h.height - 1);
    expect(s.x, 'the sheet lies over the board').toBeLessThan(m.x + m.width);
    expect(m, 'the board keeps its box').toEqual(board);
  };
  const closed = async (how) => {
    await expect(sheet, how).toHaveCount(0);
    await expect(page.locator('aside'), how).toHaveCount(0);
    await expect(show, how).toHaveAttribute('aria-pressed', 'false');
  };

  await open();
  await sheet.getByRole('button', { name: 'Close the timeline' }).tap();
  await closed('✕');

  await open();
  // A tap on the board left of the sheet and below the header: the scrim.
  const [s, m] = [await sheet.boundingBox(), await page.locator('main').boundingBox()];
  await page.touchscreen.tap(Math.max(m.x + 10, s.x / 2), m.y + m.height / 2);
  await closed('a tap on the board');

  await open();
  await hide.tap();
  await closed('the button again');
});

test('the desktop and the phone have no header timeline button', async ({ page }, testInfo) => {
  test.skip(!['desktop', 'wide', 'phone'].includes(testInfo.project.name), 'desktop, wide and phone only');
  await expect(menuButton(page)).toBeVisible();
  await expect(timelineButton(page)).toHaveCount(0);
});

// The theme button switches the interface between light and dark, as
// ☰'s Interface choice does, its name saying what a press does.
test('on a mouse layout the theme button switches between the light and dark interface', async ({ page }, testInfo) => {
  test.skip(isTouch(testInfo), 'the theme button is for a mouse layout 1200px wide or more');
  const theme = () => page.evaluate(() => document.documentElement.dataset.theme);
  const start = await theme();
  const other = start === 'dark' ? 'light' : 'dark';
  const button = themeButton(page);
  await expect(button).toBeVisible();
  await expect(button).toHaveAccessibleName(`Use the ${other} interface`);

  await button.click();
  await expect.poll(theme).toBe(other);
  await expect(button).toHaveAccessibleName(`Use the ${start} interface`);

  await button.click();
  await expect.poll(theme).toBe(start);
  await expect(button).toHaveAccessibleName(`Use the ${other} interface`);
});

// Below 1200px a mouse layout drops the theme button and "Games ›".
test('a mouse layout under 1200px wide has no theme button and shows the game name alone', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop', 'a desktop window narrowed below 1200px');
  await page.setViewportSize({ width: 1100, height: 900 });
  await expect(themeButton(page)).toBeHidden();
  await expect(breadcrumb(page).getByText('Games', { exact: true })).toBeHidden();
  await expect(breadcrumb(page).getByText('board-test', { exact: true })).toBeVisible();
  await expect(menuButton(page)).toBeVisible();
});

test('a tablet has no theme button', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'tablet', 'tablet only');
  await expect(themeButton(page)).toHaveCount(0);
});

test("the header's text is IBM Plex Sans and the branch is IBM Plex Mono", async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's header has no branch");
  const font = (locator) => locator.evaluate((el) => getComputedStyle(el).fontFamily);
  expect(await font(header(page))).toMatch(SANS);
  expect(await font(breadcrumb(page).getByText('board-test', { exact: true }))).toMatch(SANS);
  expect(await font(tab(page, 'Play'))).toMatch(SANS);
  expect(await font(header(page).getByText('Reveal all', { exact: true }))).toMatch(SANS);
  expect(await font(header(page).locator('.conn'))).toMatch(SANS);
  expect(await font(branchValue(page))).toMatch(MONO);
});

test("a phone's header is the dot and ☰ alone, the warnings counted on ☰, the turn in the strip", async ({ page }, testInfo) => {
  test.skip(!isPhone(testInfo), 'phone only');
  await makeWarnings(page);
  await expect(header(page).locator('.dot.on')).toBeVisible();
  await expect(menuButton(page)).toBeVisible();
  // The warnings are a count on ☰, its name the whole phrase; there is no
  // separate warnings button.
  await expect(menuButton(page).getByLabel(/^\d+ warnings$/)).toHaveText(/^\d+$/);
  await expect(warningsButton(page)).toHaveCount(0);
  // The turn is the strip's, not the header's.
  await expect(header(page).locator('.turn-tag, .whose')).toHaveCount(0);
  await expect(page.locator('.strip .turn')).toHaveText(/^T\d+\s*.*turn$/);
  // The rest is behind ☰.
  await expect(breadcrumb(page)).toHaveCount(0);
  await expect(branch(page)).toHaveCount(0);
  await expect(modeTabs(page)).toHaveCount(0);
  await expect(header(page).locator('.brand')).toHaveCount(0);
  await expect(themeButton(page)).toHaveCount(0);
});

// Every control in the header, with warnings showing, measures at least
// 44×44 on a touch screen.
test('on a touch screen every header control is at least a fingertip wide and tall', async ({ page }, testInfo) => {
  test.skip(!isTouch(testInfo), 'touch screens');
  await makeWarnings(page);
  // A phone counts the warnings on ☰; elsewhere they have their own button.
  if (isPhone(testInfo)) await expect(menuButton(page).getByLabel(/^\d+ warnings$/)).toBeVisible();
  else await expect(warningsButton(page)).toBeVisible();
  const controls = [header(page).getByRole('button'), header(page).getByRole('combobox'), header(page).getByRole('tab'), header(page).getByRole('switch')];
  const small = [];
  let seen = 0;
  for (const kind of controls) {
    for (const control of await kind.all()) {
      if (!(await control.isVisible())) continue;
      seen++;
      const box = await control.boundingBox();
      if (box.width < FINGERTIP || box.height < FINGERTIP) {
        const name = (await control.getAttribute('aria-label')) || (await control.innerText());
        small.push(`${name} ${Math.round(box.width)}×${Math.round(box.height)}`);
      }
    }
  }
  // A tablet: branch, two tabs, Reveal all, warnings, timeline, ☰; a phone:
  // ☰, the warnings counted on it.
  expect(seen).toBeGreaterThanOrEqual(isPhone(testInfo) ? 1 : 7);
  expect(small).toEqual([]);
});

// painted reads the header controls' colours and, beside each, the colour
// of the Studio token it should be (resolved through a probe element, so
// both sides come back in the same rgb() form and the test copies no hex).
function painted(page) {
  return page.evaluate(() => {
    const probe = document.createElement('i');
    document.body.append(probe);
    const token = (name) => {
      probe.style.color = `var(${name})`;
      return getComputedStyle(probe).color;
    };
    const css = (sel, prop) => {
      const el = document.querySelector(sel);
      return el ? getComputedStyle(el)[prop] : 'missing';
    };
    const tab = 'header [role="tablist"] [role="tab"][aria-selected="true"]';
    const trigger = 'header [role="combobox"][aria-label="branch"]';
    const got = {
      header: css('header', 'backgroundColor'),
      tab: css(tab, 'backgroundColor'),
      tabText: css(tab, 'color'),
      branchBorder: css(trigger, 'borderTopColor'),
      branchText: css(trigger, 'color'),
      crumb: css('header [data-slot="breadcrumb-list"]', 'color'),
      warn: css('header .warn', 'backgroundColor'),
      warnText: css('header .warn', 'color'),
    };
    const want = {
      header: token('--panel'),
      tab: token('--primary'),
      tabText: token('--on-primary'),
      branchBorder: token('--control-line'),
      branchText: token('--ink'),
      crumb: token('--muted'),
      warn: token('--warn-bg'),
      warnText: token('--warn-ink'),
    };
    probe.remove();
    return { got, want };
  });
}

test('the header is painted in the Studio colours in every interface and mat pair', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's header has none of these controls");
  await makeWarnings(page);
  for (const theme of ['light', 'dark']) {
    for (const mat of ['slate', 'felt', 'navy']) {
      await page.evaluate(({ theme, mat }) => {
        localStorage.setItem('theme', theme);
        localStorage.setItem('mat', mat);
      }, { theme, mat });
      await page.reload();
      await expect(header(page).locator('.dot.on')).toBeVisible();
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
      await expect(page.locator('html')).toHaveAttribute('data-mat', mat);
      await expect(warningsButton(page)).toBeVisible();
      const { got, want } = await painted(page);
      expect(got, `${theme} interface, ${mat} mat`).toEqual(want);
    }
  }
});

test('changing a Studio token on the page repaints the matching header control and nothing else, in every pair', async ({ page }, testInfo) => {
  test.skip(isPhone(testInfo), "a phone's header has no tabs");
  await makeWarnings(page);
  for (const theme of ['light', 'dark']) {
    for (const mat of ['slate', 'felt', 'navy']) {
      const pair = `${theme} interface, ${mat} mat`;
      await page.evaluate(({ theme, mat }) => {
        localStorage.setItem('theme', theme);
        localStorage.setItem('mat', mat);
      }, { theme, mat });
      await page.reload();
      await expect(header(page).locator('.dot.on')).toBeVisible();
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
      await expect(page.locator('html')).toHaveAttribute('data-mat', mat);
      await expect(warningsButton(page)).toBeVisible();
      const before = (await painted(page)).got;
      // The reload drops the style tag, so each pair starts from the
      // generated tokens.
      await page.addStyleTag({ content: ':root, [data-theme] { --primary: #123456 !important; --panel: #654321 !important; }' });
      await expect.poll(async () => (await painted(page)).got.tab, { message: `${pair}: the selected tab` }).toBe('rgb(18, 52, 86)');
      const after = (await painted(page)).got;
      expect(after.header, `${pair}: the header takes the new panel`).toBe('rgb(101, 67, 33)');
      // Everything not drawn from --primary or --panel is as it was.
      for (const key of ['tabText', 'branchBorder', 'branchText', 'crumb', 'warn', 'warnText']) expect(after[key], `${pair}: ${key}`).toBe(before[key]);
    }
  }
});

test("an element in the mat scope takes the current mat's colours for its roles", async ({ page }) => {
  for (const mat of ['slate', 'felt', 'navy']) {
    await page.evaluate((mat) => localStorage.setItem('mat', mat), mat);
    await page.reload();
    await expect(page.locator('html')).toHaveAttribute('data-mat', mat);
    const { got, want } = await page.evaluate(() => {
      const scoped = document.createElement('div');
      scoped.dataset.scope = 'mat';
      document.querySelector('main').append(scoped);
      const css = getComputedStyle(scoped);
      const v = (name) => css.getPropertyValue(name).trim();
      const got = { card: v('--ui-card'), secondary: v('--ui-secondary'), foreground: v('--ui-foreground'), primary: v('--ui-primary') };
      const want = { card: v('--mat-zone'), secondary: v('--mat-chip'), foreground: v('--mat-ink'), primary: v('--accent') };
      scoped.remove();
      return { got, want };
    });
    expect(got, `${mat} mat`).toEqual(want);
    // And the mat's colours differ from the interface's, so the scope
    // matters. The board's main is itself in the mat scope now, so the
    // interface's are read from the page root.
    await expect(page.locator('main')).toHaveAttribute('data-scope', 'mat');
    const iface = await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--ui-card').trim());
    expect(iface, `${mat} mat: the interface card is not the mat's`).not.toBe(got.card);
  }
});
