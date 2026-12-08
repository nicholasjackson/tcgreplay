// Every control of a kind looks the same wherever it appears: the same
// height, corner radius, colours and focus ring on the board, in ☰, in a
// card's menu, in a pile view and in the timeline (spec
// 20261206135504-8c5d0aa4-interface-restyle). A kind is the library
// component (a Button's variant and size, a select, a toggle, a tab, a
// menu item or a menu row) and the board's own class naming its part (a
// counter chip, a pile view cell, a playback step …), inside or outside
// the mat's scope, whose colours are the mat's by design. A control in a
// state of its own (pressed, chosen, open, disabled, highlighted) is left
// out of the colour comparison, as is the corner radius of a button inside
// a button group, whose inner corners are square by design, and the height
// of a control whose words run onto a second line (a timeline line). Menu
// items show focus by their highlight, not a ring, alike everywhere.
import { test, expect, isTouch, isPhone, isTablet, pile, settle, showTimeline } from './fixtures.js';

const CONTROLS = [
  '[data-slot=button]',
  '[data-slot=menu-row]',
  '[data-slot=select-trigger]',
  '[data-slot=toggle]',
  '[data-slot=toggle-group-item]',
  '[role=tab]',
  '[role=menuitem]',
  '[role=menuitemradio]',
  '[role=menuitemcheckbox]',
].join(', ');

// measure reads every visible control: its kind, and what the criterion
// compares. It runs in the page.
function measure([sel, where]) {
  // A Tailwind utility, not a class the board gives the control.
  const utility = /[:[\]()/.]|^(text|bg|border|rounded|font|inline|flex|shrink|grow|items|justify|whitespace|transition|outline|select|underline|h|w|size|gap|p|px|py|pl|pr|pt|pb|m|mx|my|ml|mr|mt|mb|min|max|order|shadow|ring|cursor|overflow|leading|tracking|z|opacity|truncate|sr|relative|absolute|isolate|self|place|group|peer|svelte)(-|$)/;
  const stateful = (e) =>
    e.disabled ||
    e.getAttribute('aria-disabled') === 'true' ||
    ['active', 'on', 'checked', 'open'].includes(e.dataset.state) ||
    ['aria-checked', 'aria-pressed', 'aria-expanded', 'aria-selected'].some((a) => e.getAttribute(a) === 'true') ||
    e.hasAttribute('data-highlighted');
  const kindOf = (e) => {
    const slot = e.dataset.slot;
    const lib = slot === 'button' ? `button ${e.dataset.variant}/${e.dataset.size}` : slot || e.getAttribute('role');
    const own = [...e.classList].filter((c) => !utility.test(c)).sort().join('.');
    return `${lib}${own ? ' .' + own : ''} (${e.closest('[data-scope=mat]') ? 'mat' : 'interface'})`;
  };
  // lines counts the lines a control's words take.
  const lines = (e) => {
    const range = document.createRange();
    range.selectNodeContents(e);
    return new Set([...range.getClientRects()].filter((r) => r.width > 0).map((r) => Math.round(r.bottom))).size;
  };
  return [...document.querySelectorAll(sel)]
    .filter((e) => {
      const r = e.getBoundingClientRect();
      return r.width > 0 && r.height > 0 && e.checkVisibility({ opacityProperty: true, visibilityProperty: true });
    })
    .map((e) => {
      const cs = getComputedStyle(e);
      const radii = [cs.borderTopLeftRadius, cs.borderTopRightRadius, cs.borderBottomRightRadius, cs.borderBottomLeftRadius].map(parseFloat);
      return {
        kind: kindOf(e),
        at: `${where}: ${(e.getAttribute('aria-label') || e.textContent).trim().replace(/\s+/g, ' ').slice(0, 30)}`,
        height: lines(e) > 1 ? null : Math.round(e.getBoundingClientRect().height * 10) / 10,
        radius: e.closest('[data-slot=button-group]') ? null : Math.max(...radii),
        colours: stateful(e) ? null : `${cs.backgroundColor} / ${cs.color} / ${cs.borderTopColor}`,
      };
    });
}

// rings focuses each control as the keyboard would and reads its focus
// ring. A tab is focused only when chosen, as focusing another chooses it.
async function rings(page, where) {
  await page.keyboard.press('Shift'); // a keyboard interaction: focus() now shows the ring
  return page.evaluate(
    ([sel, where]) => {
      const utility = /[:[\]()/.]|^(text|bg|border|rounded|font|inline|flex|shrink|grow|items|justify|whitespace|transition|outline|select|underline|h|w|size|gap|p|px|py|pl|pr|pt|pb|m|mx|my|ml|mr|mt|mb|min|max|order|shadow|ring|cursor|overflow|leading|tracking|z|opacity|truncate|sr|relative|absolute|isolate|self|place|group|peer|svelte)(-|$)/;
      const out = [];
      for (const e of document.querySelectorAll(sel)) {
        const r = e.getBoundingClientRect();
        if (!r.width || !r.height || !e.checkVisibility({ opacityProperty: true, visibilityProperty: true }) || e.disabled) continue;
        if (e.getAttribute('role') === 'tab' && e.getAttribute('aria-selected') !== 'true') continue;
        e.focus({ preventScroll: true });
        if (document.activeElement !== e || !e.matches(':focus-visible')) continue;
        const cs = getComputedStyle(e);
        const slot = e.dataset.slot;
        const lib = slot === 'button' ? `button ${e.dataset.variant}/${e.dataset.size}` : slot || e.getAttribute('role');
        const own = [...e.classList].filter((c) => !utility.test(c)).sort().join('.');
        out.push({
          kind: `${lib}${own ? ' .' + own : ''} (${e.closest('[data-scope=mat]') ? 'mat' : 'interface'})`,
          at: `${where}: ${(e.getAttribute('aria-label') || e.textContent).trim().replace(/\s+/g, ' ').slice(0, 30)}`,
          ring: `${cs.outlineStyle} ${cs.outlineWidth} ${cs.outlineColor} | ${cs.boxShadow}`,
        });
        e.blur();
      }
      return out;
    },
    [CONTROLS, where],
  );
}

// differences lists every instance whose value differs from the first of
// its kind.
function differences(list, key) {
  const first = {};
  const out = [];
  for (const m of list) {
    if (m[key] === null || m[key] === undefined) continue;
    if (!(m.kind in first)) first[m.kind] = m;
    else if (first[m.kind][key] !== m[key]) out.push(`${m.kind} ${key}: ${m.at} is ${m[key]}, ${first[m.kind].at} is ${first[m.kind][key]}`);
  }
  return out;
}

async function tap(target, testInfo) {
  await (isTouch(testInfo) ? target.tap() : target.click());
}

// containers opens each part in turn — the board alone, ☰, a card's menu,
// a pile view and, on a phone or a tablet, the timeline's sheet — calling look on each,
// and closes it again.
async function containers(page, testInfo, look) {
  const still = async () => {
    await page.mouse.move(1, 1);
    await settle(page);
  };
  await still();
  await look('board');
  await tap(page.getByRole('button', { name: 'Menu' }), testInfo);
  await expect(page.getByRole('menu').first()).toBeVisible();
  await still();
  await look('☰');
  await page.keyboard.press('Escape');
  await expect(page.getByRole('menu')).toHaveCount(0);
  // A card's menu opens on a tap, or with a mouse on a right click.
  const makuhita = page.getByRole('region', { name: 'p1 Active', exact: true }).locator('.card[title="Makuhita (p1-5)"]');
  if (isTouch(testInfo)) await makuhita.tap();
  else await makuhita.click({ button: 'right' });
  await expect(page.locator('[data-mode]')).toBeVisible();
  await still();
  await look('card menu');
  await page.keyboard.press('Escape');
  await expect(page.locator('[data-mode]')).toHaveCount(0);
  await tap(pile(page, 'Discard'), testInfo);
  await expect(page.locator('[data-kind]')).toBeVisible();
  await still();
  await look('pile view');
  await page.keyboard.press('Escape');
  await expect(page.locator('[data-kind]')).toHaveCount(0);
  // A phone's timeline is a full-screen sheet behind ☰, a touch tablet's a
  // sheet over the board behind the header's button.
  if (isPhone(testInfo) || isTablet(testInfo)) {
    await showTimeline(page, testInfo);
    await still();
    await look('timeline');
  }
}

test('every control of a kind has the same height, corners and colours wherever it appears', async ({ page }, testInfo) => {
  const all = [];
  await containers(page, testInfo, async (where) => all.push(...(await page.evaluate(measure, [CONTROLS, where]))));
  expect(new Set(all.map((m) => m.kind)).size).toBeGreaterThan(8);
  expect([...differences(all, 'height'), ...differences(all, 'radius'), ...differences(all, 'colours')]).toEqual([]);
});

test('every control of a kind shows the same focus ring wherever it appears', async ({ page }, testInfo) => {
  const all = [];
  await containers(page, testInfo, async (where) => all.push(...(await rings(page, where))));
  expect(all.length).toBeGreaterThan(10);
  // A ring is drawn, an outline or a box shadow, on all but menu items.
  const ringless = all.filter((m) => !/^dropdown-menu|^menuitem/.test(m.kind) && m.ring.startsWith('none') && m.ring.endsWith('| none'));
  expect(ringless.map((m) => `${m.kind}: ${m.at} has no ring`)).toEqual([]);
  expect(differences(all, 'ring')).toEqual([]);
});
