import { chromium, devices } from '@playwright/test';
const browser = await chromium.launch();
const out = {};
const errors = [];
async function ctx(opts) {
  const c = await browser.newContext(opts);
  const page = await c.newPage();
  page.on('pageerror', (e) => errors.push(String(e)));
  page.on('console', (m) => m.type() === 'error' && errors.push(m.text()));
  await page.goto('http://localhost:5199/check/index.html');
  await page.waitForSelector('#open-drawer');
  return { c, page };
}
const touch = { ...devices['iPhone 13'], viewport: { width: 390, height: 844 } };
{
  const { page } = await ctx(touch);
  const content = page.locator('[data-slot=drawer-content]');
  // 1: close button
  await page.tap('#open-drawer');
  await content.waitFor({ state: 'visible' });
  await page.waitForTimeout(700); out.box = await content.boundingBox();
  out.bodyTransform = await page.evaluate(() => getComputedStyle(document.body).transform + '|' + (document.querySelector('[data-vaul-drawer-wrapper]') ? 'wrapper' : 'nowrapper'));
  await page.tap('#drawer-close');
  await page.waitForTimeout(800);
  out.afterClose = await content.count(); out.c1 = await page.textContent('#closes');
  // 2: Escape
  await page.tap('#open-drawer');
  await content.waitFor({ state: 'visible' });
  await page.keyboard.press('Escape');
  await page.waitForTimeout(800);
  out.afterEscape = await content.count(); out.c2 = await page.textContent('#closes');
  // 3: swipe down on the header with CDP touch
  await page.tap('#open-drawer');
  await content.waitFor({ state: 'visible' });
  await page.waitForTimeout(600);
  out.c3pre = await page.textContent('#closes');
  const h = await page.locator('#drawer-head').boundingBox();
  const cdp = await page.context().newCDPSession(page);
  const x = h.x + h.width / 2; let y = h.y + h.height / 2;
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x, y, id: 1 }] });
  for (let i = 0; i < 20; i++) { y += 20; await cdp.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [{ x, y, id: 1 }] }); await page.waitForTimeout(10); }
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  await page.waitForTimeout(1000);
  out.afterSwipe = await content.count();
  out.closes = await page.textContent('#closes');
  // sizes under a coarse pointer
  await page.tap('#menu');
  await page.waitForTimeout(300);
  out.coarse = await page.evaluate(() => {
    const r = (s) => { const e = document.querySelector(s); if (!e) return null; const b = e.getBoundingClientRect(); return [Math.round(b.width), Math.round(b.height)]; };
    return { menuitem: r('[role=menuitem]'), checkbox: r('[role=menuitemcheckbox]'), radio: r('[role=menuitemradio]'), toggle: r('#toggle'), tgi: r('#tgi'), input: r('#input'), thumb: r('[data-slot=slider-thumb]'), sbtn: r('#sbtn'), sinput: r('#sinput') };
  });
  await page.keyboard.press('Escape'); await page.waitForTimeout(300);
  await page.tap('#open-drawer'); await page.waitForTimeout(800);
  out.coarse.drawerClose = await page.evaluate(() => { const b = document.querySelector('#drawer-close').getBoundingClientRect(); return [Math.round(b.width), Math.round(b.height)]; });
  await page.tap('#open-dialog').catch(() => {});
}
{
  const { page } = await ctx({ viewport: { width: 1200, height: 800 } });
  await page.click('#menu');
  await page.waitForTimeout(300);
  out.mouse = await page.evaluate(() => {
    const r = (s) => { const e = document.querySelector(s); if (!e) return null; const b = e.getBoundingClientRect(); return [Math.round(b.width), Math.round(b.height)]; };
    return { menuitem: r('[role=menuitem]'), toggle: r('#toggle'), input: r('#input'), thumb: r('[data-slot=slider-thumb]'), sbtn: r('#sbtn') };
  });
  await page.keyboard.press('Escape');
  await page.click('#open-dialog'); await page.waitForTimeout(400);
  out.dialogClose = await page.locator('[data-slot=dialog-close]').evaluate((e) => [e.getBoundingClientRect().width, e.getBoundingClientRect().height]);
  out.overlay = await page.locator('[data-slot=dialog-overlay]').evaluate((e) => getComputedStyle(e).backgroundColor);
  await page.keyboard.press('Escape');
  await page.evaluate(() => window.toastIt('hello'));
  await page.waitForTimeout(400);
  out.toastLight = await page.locator('[data-sonner-toast]').evaluate((e) => [getComputedStyle(e).backgroundColor, e.closest('[data-sonner-toaster]')?.getAttribute('data-sonner-theme')]);
  out.cookie = await page.evaluate(() => document.cookie);
  await page.evaluate(() => window.setTheme('dark')); await page.evaluate(() => window.toastIt('dark one')); await page.waitForTimeout(400);
  out.toastDark = await page.locator('[data-sonner-toast]').last().evaluate((e) => [getComputedStyle(e).backgroundColor, e.closest('[data-sonner-toaster]')?.getAttribute('data-sonner-theme')]);
}
console.log(JSON.stringify(out, null, 1));
console.log('errors', JSON.stringify(errors));
await browser.close();
