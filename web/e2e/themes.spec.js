// The interface theme (light or dark) and the mat (slate, felt or navy),
// chosen from ☰: light and slate on a first visit, any of the six pairs on
// request, colours only (nothing moves), remembered across a reload, and
// the defaults when the browser's storage is unavailable. The board's text
// is set in IBM Plex, served here from testdata/fonts in place of Google
// Fonts, with system fonts standing in when Google Fonts cannot be reached.
import { test, expect, isTouch, isTablet, pile, showTimeline } from './fixtures.js';

const menu = (page) => page.getByRole('button', { name: 'Menu' });

// root reads the attributes and resolved colours that a theme sets, with
// short hex (the build minifies #FFFFFF to #FFF) written out in full.
function root(page) {
  return page.evaluate(() => {
    const css = getComputedStyle(document.documentElement);
    const hex = (name) => {
      const v = css.getPropertyValue(name).trim().toUpperCase();
      return /^#[0-9A-F]{3}$/.test(v) ? '#' + [...v.slice(1)].map((c) => c + c).join('') : v;
    };
    return {
      theme: document.documentElement.dataset.theme,
      mat: document.documentElement.dataset.mat,
      panel: hex('--panel'),
      surface: hex('--mat-surface'),
    };
  });
}

// plexLoaded reports whether the page has loaded an IBM Plex Sans face
// (document.fonts.check answers true for a family nothing declared).
function plexLoaded(page) {
  return page.evaluate(async () => {
    await document.fonts.ready;
    return [...document.fonts].some((f) => f.family.replace(/"/g, '') === 'IBM Plex Sans' && f.status === 'loaded');
  });
}

// choose opens ☰ and picks a radio by its name, then closes the menu.
async function choose(page, name) {
  await menu(page).click();
  const item = page.getByRole('menuitemradio', { name, exact: true });
  await item.click();
  await expect(item).toHaveAttribute('aria-checked', 'true');
  await page.keyboard.press('Escape');
  await expect(page.getByRole('menu')).toHaveCount(0);
}

// boxes records where the board's cards and controls are, settled (gotcha
// board-boxes-settle-before-comparing).
async function boxes(page) {
  await page.mouse.move(1, 1);
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().endTime !== Infinity)
        .map((a) => a.finished.catch(() => {})),
    ),
  );
  // The board's cards and controls, and those of whatever is open: ☰, a
  // card's menu, a pile view, the timeline's controls (not its lines,
  // which scroll).
  const open = '[role=menu] [role^=menuitem], [data-mode] :is(button, [role=menuitem], input), [data-kind] :is(button, input, .card), aside :is(button, [role=slider], [data-slot=select-trigger])';
  return page.locator(`header, main .card, .strip button, aside, ${open}`).evaluateAll((els) =>
    els.filter((e) => !e.closest('.timeline')).map((e) => {
      const r = e.getBoundingClientRect();
      return [e.tagName, e.getAttribute('title'), Math.round(r.x), Math.round(r.y), Math.round(r.width), Math.round(r.height)];
    }),
  );
}

test('a first visit shows the light interface with the slate mat', async ({ page }) => {
  expect(await root(page)).toEqual({ theme: 'light', mat: 'slate', panel: '#FFFFFF', surface: '#252A33' });
  await menu(page).click();
  await expect(page.getByRole('menuitemradio', { name: 'Light', exact: true })).toHaveAttribute('aria-checked', 'true');
  await expect(page.getByRole('menuitemradio', { name: 'Slate', exact: true })).toHaveAttribute('aria-checked', 'true');
});

test('each of the six interface-and-mat pairs can be chosen from ☰ and survives a reload', async ({ page }) => {
  const panel = { Light: '#FFFFFF', Dark: '#171B22' };
  const surface = { Slate: '#252A33', Felt: '#1D4430', Navy: '#14244A' };
  for (const theme of ['Light', 'Dark']) {
    for (const mat of ['Slate', 'Felt', 'Navy']) {
      await choose(page, theme);
      await choose(page, mat);
      const want = { theme: theme.toLowerCase(), mat: mat.toLowerCase(), panel: panel[theme], surface: surface[mat] };
      expect(await root(page), `${theme} with ${mat}`).toEqual(want);
      await page.reload();
      await expect(page.locator('header .dot.on')).toBeVisible();
      expect(await root(page), `${theme} with ${mat} after a reload`).toEqual(want);
    }
  }
});

test('changing the theme and the mat changes colours only: every element keeps its place and size', async ({ page }) => {
  const before = await boxes(page);
  expect(before.length).toBeGreaterThan(10);
  await choose(page, 'Dark');
  await choose(page, 'Navy');
  await expect.poll(() => boxes(page)).toEqual(before);
});

// PARTS opens each part of the board in turn: none, ☰, a card's menu (a
// tap, or with a mouse a right click), a pile view and a tablet's
// timeline sheet.
const PARTS = {
  board: async () => {},
  '☰': async (page) => {
    await menu(page).click();
    await expect(page.getByRole('menu').first()).toBeVisible();
  },
  'a card menu': async (page, testInfo) => {
    const makuhita = page.getByRole('region', { name: 'p1 Active', exact: true }).locator('.card[title="Makuhita (p1-5)"]');
    if (isTouch(testInfo)) await makuhita.tap();
    else await makuhita.click({ button: 'right' });
    await expect(page.locator('[data-mode]')).toBeVisible();
  },
  'a pile view': async (page) => {
    await pile(page, 'Discard').click();
    await expect(page.locator('[data-kind]')).toBeVisible();
  },
  // A touch tablet's timeline is a sheet over the board, closed at load:
  // open it so its colours are checked too (elsewhere the timeline is
  // already in the board part, or a phone's sheet).
  'the timeline sheet': async (page, testInfo) => {
    if (isTablet(testInfo)) await showTimeline(page, testInfo);
  },
};

// SAMPLES are controls and containers whose colours are a role's, read at
// the element so the mat's scope applies: [selector, background role,
// text role].
const SAMPLES = [
  ['[data-slot=button][data-variant=default]:not(:disabled)', '--ui-primary', '--ui-primary-foreground'],
  ['[data-slot=button][data-variant=secondary]:not(:disabled)', '--ui-secondary', '--ui-secondary-foreground'],
  ['[data-slot=button][data-variant=outline]:not(:disabled)', null, '--ui-foreground'],
  ['[role=tab][aria-selected=true]', '--ui-primary', '--ui-primary-foreground'],
  ['[data-slot=select-trigger]', null, '--ui-foreground'],
  ['[data-slot=dropdown-menu-content]', '--ui-popover', '--ui-popover-foreground'],
  ['[data-mode]', '--ui-popover', '--ui-popover-foreground'],
  ['[data-slot=dialog-content]', '--ui-popover', '--ui-popover-foreground'],
  ['aside', '--ui-sidebar', '--ui-sidebar-foreground'],
];

// offColour lists every sampled element whose painted colours are not its
// roles' for the theme and mat showing.
function offColour(page) {
  return page.evaluate((samples) => {
    const out = [];
    let n = 0;
    for (const [sel, bg, fg] of samples) {
      for (const e of document.querySelectorAll(sel)) {
        if (!e.checkVisibility({ opacityProperty: true })) continue;
        const probe = (v) => {
          const i = document.createElement('i');
          i.style.color = `var(${v})`;
          e.append(i);
          const c = getComputedStyle(i).color;
          i.remove();
          return c;
        };
        const cs = getComputedStyle(e);
        const name = `${sel} "${(e.getAttribute('aria-label') || e.textContent).trim().slice(0, 20)}"`;
        n++;
        if (bg && cs.backgroundColor !== probe(bg)) out.push(`${name}: background ${cs.backgroundColor}, ${bg} is ${probe(bg)}`);
        if (fg && cs.color !== probe(fg)) out.push(`${name}: text ${cs.color}, ${fg} is ${probe(fg)}`);
      }
    }
    return { out, n };
  }, SAMPLES);
}

test('for each theme and mat, with ☰, a card menu and a pile view open in turn, nothing moves and the controls take that pair\'s colours', async ({ page }, testInfo) => {
  for (const [part, open] of Object.entries(PARTS)) {
    let before;
    for (const theme of ['light', 'dark']) {
      for (const mat of ['slate', 'felt', 'navy']) {
        await page.evaluate(([t, m]) => (localStorage.setItem('theme', t), localStorage.setItem('mat', m)), [theme, mat]);
        await page.reload();
        await expect(page.locator('header .dot.on')).toBeVisible();
        await expect(page.locator('html')).toHaveAttribute('data-mat', mat);
        await open(page, testInfo);
        const now = await boxes(page);
        if (!before) {
          before = now;
          expect(before.length, part).toBeGreaterThan(10);
        } else expect(now, `${part}, ${theme} with ${mat}`).toEqual(before);
        const { out, n } = await offColour(page);
        expect(n, `${part}: colours sampled`).toBeGreaterThan(3);
        expect(out, `${part}, ${theme} with ${mat}`).toEqual([]);
      }
    }
  }
});

test('with the browser storage unavailable the board shows the defaults and still switches for the visit', async ({ page }) => {
  await page.addInitScript(() => {
    const deny = () => {
      throw new Error('storage disabled');
    };
    Object.defineProperty(window, 'localStorage', { get: deny });
  });
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
  expect(await root(page)).toMatchObject({ theme: 'light', mat: 'slate' });
  await choose(page, 'Felt');
  expect(await root(page)).toMatchObject({ mat: 'felt', surface: '#1D4430' });
});

test('the board is set in IBM Plex, and falls back to system fonts when Google Fonts cannot be reached', async ({ page }) => {
  expect(await plexLoaded(page)).toBe(true);
  expect(await page.evaluate(() => getComputedStyle(document.body).fontFamily)).toMatch(/^"IBM Plex Sans", system-ui/);

  await page.context().route('https://fonts.googleapis.com/**', (route) => route.abort('blockedbyclient'));
  await page.context().route('https://fonts.gstatic.com/**', (route) => route.abort('blockedbyclient'));
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
  expect(await plexLoaded(page)).toBe(false);
  // The stack names system fonts after Plex, so the board still reads.
  expect(await page.evaluate(() => getComputedStyle(document.body).fontFamily)).toContain('system-ui');
  await expect(page.getByRole('list', { name: 'p1 hand' })).toBeVisible();
});
