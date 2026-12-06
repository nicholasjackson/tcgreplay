// Tailwind CSS v4 in the board (spec
// 20261206125626-af9039a7-shadcn-board-and-duo-layouts): its colours come
// only from the shadcn roles generated from the design tokens
// (internal/design/shadcn.css). Tailwind's own palette is cleared, so a
// palette class written by hand paints nothing, and Studio's own names
// keep their values where Tailwind's theme shares them.
// This file is among the sources Tailwind scans, so the classes named
// here are generated if Tailwind knows them: a role class proves the scan
// reaches this file, which is what makes the palette checks meaningful.
import { test, expect } from './fixtures.js';

// probe adds a span with the given classes inside an element with known
// colours and returns the span's colour and background, and its parent's.
async function probe(page, classes) {
  return page.evaluate((classes) => {
    const host = document.createElement('div');
    host.style.color = 'var(--ink)';
    host.style.background = 'var(--panel)';
    const span = document.createElement('span');
    span.className = classes;
    span.textContent = 'probe';
    host.append(span);
    document.body.append(host);
    const s = getComputedStyle(span);
    const h = getComputedStyle(host);
    const out = { color: s.color, background: s.backgroundColor, hostColor: h.color };
    host.remove();
    return out;
  }, classes);
}

// resolved is a design token's colour as the browser computes it.
async function resolved(page, token) {
  return page.evaluate((token) => {
    const el = document.createElement('span');
    el.style.color = `var(--${token})`;
    document.body.append(el);
    const c = getComputedStyle(el).color;
    el.remove();
    return c;
  }, token);
}

test('a shadcn role class paints the Studio colour it is generated from', async ({ page }) => {
  const role = await probe(page, 'text-destructive bg-muted');
  expect(role.color).toBe(await resolved(page, 'danger'));
  expect(role.background).toBe(await resolved(page, 'panel-sunk'));
});

test('a Tailwind palette class produces no style', async ({ page }) => {
  for (const classes of ['text-white', 'text-black', 'text-red-500', 'bg-black/50', 'bg-white', 'bg-slate-900']) {
    const p = await probe(page, classes);
    expect(p.color, `${classes} leaves the text colour alone`).toBe(p.hostColor);
    expect(p.background, `${classes} paints no background`).toBe('rgba(0, 0, 0, 0)');
  }
});

test('Studio keeps its own values where Tailwind\'s theme shares a name', async ({ page }) => {
  const vals = await page.evaluate(() => {
    const s = getComputedStyle(document.documentElement);
    return ['--radius-xs', '--radius-xl', '--font-sans', '--font-mono', '--muted', '--accent', '--primary'].map((n) => s.getPropertyValue(n).trim());
  });
  const [xs, xl, sans, mono, muted, accent, primary] = vals;
  expect(xs).toBe('4px');
  expect(xl).toBe('16px');
  expect(sans).toMatch(/^"IBM Plex Sans"/);
  expect(mono).toMatch(/^"IBM Plex Mono"/);
  // The light interface's Studio colours, unchanged by shadcn's roles.
  expect(muted.toUpperCase()).toBe('#5B6370');
  expect(accent.toUpperCase()).toBe('#38BDF8');
  expect(primary.toUpperCase()).toBe('#13285C');
});

// The shadcn controls' touch size (lib/components/ui: Button, the Tabs and
// Select triggers carry these classes): under a coarse pointer a control
// shadcn draws 32px tall grows to the 44px touch target, and an icon
// button to 44×44; a mouse keeps shadcn's 32px. A span stands in for the
// control, so the board's own global button minimum plays no part.
test('the shadcn touch size applies under a coarse pointer only', async ({ page }, testInfo) => {
  const box = await page.evaluate(() => {
    const el = document.createElement('span');
    el.className = 'inline-flex size-8 pointer-coarse:min-h-(--touch-target) pointer-coarse:min-w-(--touch-target)';
    document.body.append(el);
    const r = el.getBoundingClientRect();
    el.remove();
    return { w: r.width, h: r.height };
  });
  if (testInfo.project.use.hasTouch) {
    expect(box.w).toBeGreaterThanOrEqual(44);
    expect(box.h).toBeGreaterThanOrEqual(44);
  } else {
    expect(box).toEqual({ w: 32, h: 32 });
  }
});
