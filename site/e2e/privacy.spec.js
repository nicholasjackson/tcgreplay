// The privacy page at /privacy: what the hosted playmat collects at
// sign-in, keeps while playing, what visitor counting and diagnostics
// record, how long, which outside services, and what it never collects.
// Its idle time follows the App Platform definition, and its diagnostics
// retention the observability runbook (docs/observability.md).
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { parse } from 'yaml';
import { test, expect } from './fixtures.js';

// idleFromAppSpec reads TCGREPLAY_IDLE_TIMEOUT from .do/app.yaml and renders
// it as the playmat does for people (minutes under two hours, else hours).
function idleFromAppSpec() {
  const spec = parse(readFileSync(join(process.cwd(), '..', '.do', 'app.yaml'), 'utf8'));
  const env = spec.envs.find((e) => e.key === 'TCGREPLAY_IDLE_TIMEOUT');
  const m = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/.exec(env.value);
  expect(m, `TCGREPLAY_IDLE_TIMEOUT ${env.value}`).not.toBeNull();
  const secs = (Number(m[1] ?? 0) * 60 + Number(m[2] ?? 0)) * 60 + Number(m[3] ?? 0);
  const plural = (n, unit) => (n === 1 ? `1 ${unit}` : `${n} ${unit}s`);
  if (secs < 60) return plural(secs, 'second');
  if (secs < 7200) return plural(Math.floor(secs / 60), 'minute');
  return plural(Math.floor(secs / 3600), 'hour');
}

test('the privacy page is at /privacy and linked from every page', async ({ page, request }) => {
  const resp = await request.get('/privacy');
  expect(resp.status()).toBe(200);
  await page.goto('/');
  await expect(page.locator('footer').getByRole('navigation', { name: 'Project' }).getByRole('link', { name: 'Privacy' })).toHaveAttribute('href', '/privacy');
});

test('it says what is collected at sign-in, kept while playing, for how long, by whom, and never', async ({ page }) => {
  await page.goto('/privacy');
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Privacy');
  const section = (name) => page.getByRole('region', { name });
  const signIn = section('When you sign in');
  await expect(signIn).toContainText('Google account ID');
  await expect(signIn).toContainText('email address');
  await expect(signIn).toContainText('verified');
  await expect(signIn).toContainText('tcgreplay_session');
  const playing = section('While you play');
  await expect(playing).toContainText("held in the playmat's memory");
  await expect(playing).toContainText('saved games');
  await expect(playing).not.toContainText('never written to disk');
  const howLong = section('How long it is kept');
  await expect(howLong).toContainText('30 days');
  await expect(howLong).toContainText('updated or restarted');
  const outside = section('Outside services');
  for (const name of ['Google', 'TCGdex', 'DigitalOcean', 'Cloudflare']) await expect(outside).toContainText(name);
  const never = section('What it never collects');
  for (const word of ['password', 'name', 'photo']) await expect(never).toContainText(word);
  // Visitor counting is described below, so the old "no analytics" promise is gone.
  await expect(never).not.toContainText('Analytics');
  await expect(never).toContainText('Advertising or cross-site tracking data');
  await expect(never).toContainText('anything that identifies you in visitor counts');
});

test('it describes visitor counting: Cloudflare Web Analytics, what it records, no cookies, not linked to accounts, how long', async ({ page }) => {
  await page.goto('/privacy');
  const counting = page.getByRole('region', { name: 'Visitor counting' });
  await expect(counting).toContainText('Cloudflare Web Analytics');
  for (const word of ['the page', 'referrer', 'country', 'device', 'browser', 'operating system', 'how quickly the page loaded']) {
    await expect(counting, word).toContainText(word);
  }
  await expect(counting).toContainText('sets no cookies and stores nothing in your browser');
  await expect(counting).toContainText('never linked to your Google account');
  await expect(counting.locator('[data-retention="visits"]')).toHaveText(/\S/);
  await expect(counting).toContainText('Cloudflare keeps the counts for');
});

test('it describes diagnostics: DigitalOcean metrics, usage and error records and traces by player ID in Grafana Cloud, never-list and retention', async ({ page }) => {
  await page.goto('/privacy');
  const diag = page.getByRole('region', { name: 'Diagnostics' });
  await expect(diag).toContainText('DigitalOcean');
  await expect(diag).toContainText('request and performance metrics');
  await expect(diag).toContainText('usage and error records');
  for (const word of ['sign-ins', 'refused sign-ins', 'which tool', 'imports and new games', 'limits reached', 'games expiring', 'accounts removed', "another player's board", 'admin checks', 'errors']) {
    await expect(diag, word).toContainText(word);
  }
  await expect(diag).toContainText('player ID');
  await expect(diag).toContainText('cannot be turned back into your email address');
  const never = diag.locator('p', { hasText: 'never contain' });
  // The runbook's "What is never recorded" list.
  for (const word of ['email address', 'name', 'Google tokens', "the playmat's own tokens and cookies", 'battle logs', 'decklists', 'card data']) {
    await expect(never, word).toContainText(word);
  }
  // Kept in Grafana Cloud, in Germany, no longer in DigitalOcean's Insights.
  await expect(diag).toContainText('Grafana Cloud');
  await expect(diag).toContainText('Germany');
  await expect(diag).toContainText('request traces');
  await expect(diag).not.toContainText('Insights');
  for (const kind of ['logs', 'traces', 'totals', 'metrics']) {
    await expect(diag.locator(`[data-retention="${kind}"]`), kind).toBeVisible();
  }
  await expect(diag.locator('[data-retention="logs"]')).toHaveText('14 days');
  await expect(diag.locator('[data-retention="traces"]')).toHaveText('14 days');
  await expect(diag.locator('[data-retention="totals"]')).toHaveText('six weeks');
});

test('it describes import reports: sent only with agreement, names replaced, private, deleted after 14 days', async ({ page }) => {
  await page.goto('/privacy');
  const reports = page.getByRole('region', { name: 'Import reports' });
  for (const words of ['fails to import', 'Nothing is sent unless you say yes', 'player ID', '"Player 1" and "Player 2"', 'no email address', 'privately', 'only by the maintainer']) {
    await expect(reports, words).toContainText(words);
  }
  await expect(reports.locator('[data-retention="reports"]')).toHaveText('14 days');
  await expect(page.getByRole('region', { name: 'While you play' })).toContainText('import reports');
});

test('it describes saved games: what is kept, when, private to the player, 12 months, how to delete, the desktop', async ({ page }) => {
  await page.goto('/privacy');
  const saved = page.getByRole('region', { name: 'Saved games' });
  for (const words of ['records a finding', 'ask it to save', 'both decklists and hands', 'practice lines', 'findings', '"Opponent"', 'no email', 'privately', 'player ID', 'Only you can open them', 'admin page has no view', 'delete', 'all of them', 'own computer', 'never deleted automatically']) {
    await expect(saved, words).toContainText(words);
  }
  await expect(saved.locator('[data-retention="saved"]')).toHaveText('12 months');
  await expect(page.getByRole('region', { name: 'How long it is kept' })).toContainText('Saved games');
  await expect(page.getByRole('region', { name: 'Outside services' }).locator('li', { hasText: 'hosts the playmat' })).toContainText('saved games');
  await expect(page.getByRole('region', { name: 'Removing your data' })).toContainText('delete your saved games');
  await expect(page.locator('main')).not.toContainText('nothing is kept beyond your sign-ins');
  await expect(page.locator('main')).not.toContainText('ask your assistant for its record and save it yourself');
});

test('its outside services name Grafana Cloud for diagnostics and DigitalOcean for hosting', async ({ page }) => {
  await page.goto('/privacy');
  const services = page.getByRole('region', { name: 'Outside services' });
  const grafana = services.locator('li', { hasText: 'Grafana Cloud (Grafana Labs)' });
  await expect(grafana).toContainText('Germany');
  for (const word of ['player ID', 'never your email address', 'tokens', 'battle logs', 'decklists', 'card text']) {
    await expect(grafana, word).toContainText(word);
  }
  const digitalocean = services.locator('li', { hasText: 'hosts the playmat' });
  await expect(digitalocean).toContainText('DigitalOcean');
  await expect(digitalocean).toContainText('request and performance metrics');
  await expect(digitalocean).not.toContainText('Insights');
});

// retentionSection is the observability runbook's Retention section: from
// its heading to the next heading of the same level.
function retentionSection() {
  const text = readFileSync(join(process.cwd(), '..', 'docs', 'observability.md'), 'utf8');
  const m = /^(#+) Retention\s*$/m.exec(text);
  expect(m, 'docs/observability.md has a Retention heading').not.toBeNull();
  const rest = text.slice(m.index + m[0].length);
  const next = new RegExp(`^${m[1]} `, 'm').exec(rest);
  return next ? rest.slice(0, next.index) : rest;
}

test('its retention figures appear in the observability runbook\'s Retention section', async ({ page }) => {
  const section = retentionSection();
  await page.goto('/privacy');
  const kinds = await page.locator('[data-retention]').evaluateAll((els) => els.map((el) => el.getAttribute('data-retention')));
  expect(kinds.sort(), 'every retention figure on the page is checked').toEqual(['logs', 'metrics', 'reports', 'saved', 'totals', 'traces', 'visits']);
  for (const kind of kinds) {
    const figure = (await page.locator(`[data-retention="${kind}"]`).textContent()).trim();
    expect(figure, `${kind} retention`).not.toBe('');
    expect(section, `the runbook's Retention section states the ${kind} figure "${figure}"`).toContain(figure);
  }
});

test('its older statements match the playmat: sign-ins, disconnecting, card images, logs, browser settings', async ({ page }) => {
  await page.goto('/privacy');
  const main = page.locator('main');
  // False statements are gone.
  await expect(main).not.toContainText('loads nothing from other sites');
  await expect(main).not.toContainText('writes your email address');
  await expect(main).not.toContainText('kept encrypted, in the playmat');
  await expect(main).not.toContainText('the playmat forgets you');

  const section = (name) => page.getByRole('region', { name });
  const signIn = section('When you sign in');
  await expect(signIn).toContainText('keeps your sign-ins in its memory');
  await expect(signIn).toContainText('encrypted');
  await expect(signIn).toContainText('stay signed in when the playmat is updated');
  await expect(signIn).toContainText('six display settings');
  for (const word of ['replay speed', 'autoplay', 'where the panel sits', 'prize reminders', 'the interface theme', 'the mat']) await expect(signIn, word).toContainText(word);
  // The pile views' key is gone, and with it the setting that showed it.
  await expect(signIn).not.toContainText('the key to the action buttons');

  const howLong = section('How long it is kept');
  await expect(howLong).toContainText('does not tell the playmat');
  await expect(howLong).toContainText('within those 30 days');
  await expect(howLong).toContainText('hold no email address');
  await expect(section('Removing your data')).toContainText('within 30 days');

  const outside = section('Outside services');
  await expect(outside).toContainText('fetches them from TCGdex and malie.io');
  await expect(outside).toContainText('DigitalOcean Spaces');
  await expect(outside).toContainText('Cloudflare Web Analytics');
  // The typeface comes from Google Fonts, on the website and the board.
  await expect(outside).toContainText('Google Fonts serves the typeface the website and the board use (IBM Plex)');
  await expect(outside).toContainText('no cookies are sent');
  await expect(outside).toContainText('The playmat sends nothing about you to TCGdex or malie.io');
  await expect(outside).toContainText('when your browser loads an image from them, they see that request');
  // The assistant is given the Google account ID (get_account), never the email.
  await expect(outside.locator('[data-assistant-id]')).toHaveText(
    'Google account ID (never your email address), so it can tell your accounts apart',
  );
});

test('its cookie statement names whose cookies they are, and the only outside loads', async ({ page }) => {
  await page.goto('/privacy');
  const intro = page.locator('main article > p', { hasText: '__cf_bm' });
  await expect(intro).toContainText('sets no cookies on this website');
  await expect(intro).toContainText('two sign-in cookies');
  await expect(intro).toContainText('short-lived bot-protection cookie');
  await expect(intro).toContainText('not used for visitor counting and is not tied to your account');
  await expect(intro).toContainText('The only things this website and the board load from other sites are their typeface, IBM Plex, from Google Fonts');
  await expect(intro).toContainText("and Cloudflare's visitor-counting script");
  await expect(intro).not.toContainText('only thing this website may load');
});

test('it shows a last-updated date and links to the GitHub issues for questions', async ({ page }) => {
  const shared = JSON.parse(readFileSync(join(process.cwd(), '..', 'internal', 'notice', 'notice.json'), 'utf8'));
  await page.goto('/privacy');
  await expect(page.locator('main [data-updated]')).toHaveText(/^Last updated \d{1,2} [A-Z][a-z]+ \d{4}\.$/);
  await expect(page.getByRole('region', { name: 'Questions' }).getByRole('link')).toHaveAttribute('href', shared.help.url);
  expect(new URL(shared.help.url).pathname.endsWith('/issues')).toBe(true);
});

test('its idle time is the one in the App Platform definition', async ({ page }) => {
  const want = idleFromAppSpec();
  await page.goto('/privacy');
  await expect(page.locator('[data-idle]')).toHaveText(want);
  await expect(page.getByRole('region', { name: 'How long it is kept' })).toContainText(`after ${want} without activity`);
});

test('it keeps the space before its inline code and figures', async ({ page }) => {
  await page.goto('/privacy');
  const section = (name) => page.getByRole('region', { name });
  await expect(section('When you sign in')).toContainText('the openid and email permissions');
  await expect(section('Diagnostics')).toContainText('the records for 14 days and the traces for 14 days');
  await expect(section('Diagnostics')).toContainText('metrics for 7 days');
  await expect(section('Outside services')).toContainText('The playmat tells it your Google account ID');
});

test('an On this page card lists every section, in order, linking to it', async ({ page }) => {
  const sections = ['When you sign in', 'While you play', 'Saved games', 'Visitor counting', 'Diagnostics', 'How long it is kept', 'Outside services', 'What it never collects', 'Removing your data', 'Questions'];
  await page.goto('/privacy');
  const toc = page.getByRole('navigation', { name: 'On this page' });
  await expect(toc).toBeVisible();
  await expect(toc.getByRole('listitem')).toHaveText(sections);
  for (const name of sections) {
    const href = await toc.getByRole('link', { name, exact: true }).getAttribute('href');
    expect(href, name).toMatch(/^#/);
    await expect(page.locator(`main ${href}`).getByRole('heading', { level: 2 }), `${href} is the ${name} section`).toHaveText(name);
  }
  await expect(toc.getByRole('link', { name: /Terms of service/ })).toHaveAttribute('href', '/terms');
  // A card: its own white surface, apart from the text column.
  expect(await toc.evaluate((el) => getComputedStyle(el).backgroundColor)).not.toBe('rgba(0, 0, 0, 0)');
});
