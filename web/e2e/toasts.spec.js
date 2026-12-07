// The board's notices are Sonner toasts: an error in the board's danger
// colours, a warning in its warning colours, a plain notice in the
// interface theme that lets a tap through to the board under it. The
// server's answer to End turn is replaced here (page.routeWebSocket), so
// each kind can be shown on demand.
import { test, expect, isTouch } from './fixtures.js';

const toasts = (page) => page.locator('[data-sonner-toast]');
const endTurn = (page) => page.locator('.strip').getByRole('button', { name: 'End turn', exact: true });

// answerEndTurn routes the board's live connection through the test: an
// end_turn request gets the result `reply` builds; everything else goes to
// the server and back unchanged. The page reloads to connect through it.
async function answerEndTurn(page, reply) {
  await page.routeWebSocket(/\/ws$/, (ws) => {
    const server = ws.connectToServer();
    ws.onMessage((raw) => {
      const msg = JSON.parse(raw);
      if (msg.verb === 'end_turn') ws.send(JSON.stringify({ type: 'result', id: msg.id, ...reply }));
      else server.send(raw);
    });
  });
  await page.reload();
  await expect(page.locator('header .dot.on')).toBeVisible();
}

// colours reads a toast's painted colours, and the board's roles they
// should match, as rgb() strings.
async function colours(toast) {
  return toast.evaluate((el) => {
    const probe = (v) => {
      const p = document.createElement('i');
      p.style.color = `var(${v})`;
      document.body.append(p);
      const c = getComputedStyle(p).color;
      p.remove();
      return c;
    };
    const s = getComputedStyle(el);
    return {
      painted: { bg: s.backgroundColor, border: s.borderTopColor, text: s.color },
      danger: { bg: probe('--danger-bg'), border: probe('--danger-line'), text: probe('--danger') },
      warn: { bg: probe('--warn-bg'), border: probe('--warn-line'), text: probe('--warn-ink') },
      popover: { bg: probe('--ui-popover'), text: probe('--ui-popover-foreground') },
    };
  });
}

async function press(control, testInfo) {
  await (isTouch(testInfo) ? control.tap() : control.click());
}

test('a failed action shows one error toast in the danger colours', async ({ page }, testInfo) => {
  await answerEndTurn(page, { ok: false, error: 'The test refused that move.' });
  await press(endTurn(page), testInfo);
  const toast = toasts(page).filter({ hasText: 'The test refused that move.' });
  await expect(toast).toHaveCount(1);
  await expect(toast).toHaveAttribute('data-type', 'error');
  await expect(toasts(page)).toHaveCount(1);
  await page.waitForTimeout(450); // Sonner's fade-in
  const c = await colours(toast);
  expect(c.painted).toEqual(c.danger);
});

test('a warning shows a warning toast in the warning colours', async ({ page }, testInfo) => {
  await answerEndTurn(page, { ok: true, data: {}, warnings: ['The test has a warning for you.'] });
  await press(endTurn(page), testInfo);
  const toast = toasts(page).filter({ hasText: 'The test has a warning for you.' });
  await expect(toast).toHaveCount(1);
  await expect(toast).toHaveAttribute('data-type', 'warning');
  await page.waitForTimeout(450);
  const c = await colours(toast);
  expect(c.painted).toEqual(c.warn);
});

test('a plain notice follows the interface theme and lets a tap through', async ({ page }, testInfo) => {
  await answerEndTurn(page, { ok: true, data: { waiting: true } });
  await press(endTurn(page), testInfo);
  const toast = toasts(page).filter({ hasText: 'Turn ended.' });
  await expect(toast).toHaveCount(1);
  await page.waitForTimeout(450);
  // The light theme, then the dark one: the toast takes the theme's popover
  // colours either way.
  for (const theme of ['light', 'dark']) {
    await page.evaluate((t) => localStorage.setItem('theme', t), theme);
    if (theme === 'dark') {
      await page.reload();
      await expect(page.locator('header .dot.on')).toBeVisible();
      await press(endTurn(page), testInfo);
      await expect(toast).toHaveCount(1);
      await page.waitForTimeout(450);
    }
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
    await expect(page.locator('[data-sonner-toaster]')).toHaveAttribute('data-sonner-theme', theme);
    const c = await colours(toast);
    expect([c.painted.bg, c.painted.text], theme).toEqual([c.popover.bg, c.popover.text]);
  }
  // Nothing at the toast's centre belongs to it: a tap there reaches the
  // board.
  const inside = await toast.evaluate((el) => {
    const r = el.getBoundingClientRect();
    return el.contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2));
  });
  expect(inside).toBe(false);
});
