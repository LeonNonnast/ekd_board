import { test as base, expect, devices, type Page } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { randomUUID } from 'node:crypto';
const test = base.extend({
  extraHTTPHeaders: async ({ baseURL }, use) => { await use({ 'X-E2E-Context': `${baseURL}-${randomUUID()}` }); },
});
// Synthetic credentials only; never read the live test-key file.
const fakeKey = (scenario = 'single') => ['v1', '1', 'synthetic', scenario, randomUUID().replaceAll('-', '')].join('_');
async function open(page: Page) {
  await page.goto('/app/anmelden');
  await expect(page.locator('#api-key')).toBeVisible();
  // Wait for the attempted resumption so it cannot hide an implementation race.
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeEnabled();
}
async function submit(page: Page, scenario = 'single') {
  const key = fakeKey(scenario);
  await page.locator('#api-key').fill(key);
  await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
  return key;
}
test('F1 phone help → paste → one installation, with no tutorial or consent', async ({ browser }) => {
  const context = await browser.newContext({ ...devices['Pixel 7'], ignoreHTTPSErrors: true, locale: 'de-DE', extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
  const page = await context.newPage();
  await page.goto('/');
  await page.getByRole('link', { name: 'Anlage verbinden' }).click();
  await page.getByRole('button', { name: 'Hilfe zur Anmeldung' }).click();
  const sheet = page.getByRole('dialog');
  await expect(sheet).toBeVisible();
  await sheet.getByRole('button', { name: 'Ja, auf diesem Gerät', exact: true }).click();
  await expect(sheet.locator('.key-steps')).toContainText('Mehr → Konfiguration API-Zugang');
  await sheet.getByRole('button', { name: 'Ich habe den Schlüssel kopiert' }).click();
  await expect(sheet).not.toBeVisible();
  const key = fakeKey();
  await page.evaluate(value => { Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { readText: async () => value } }); }, key);
  await page.getByRole('button', { name: 'Einfügen', exact: true }).click();
  await expect(page.locator('#api-key')).toHaveValue(key);
  await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
  await expect(page).toHaveURL(/\/app\/jetzt$/);
  await expect(page.getByRole('heading', { name: 'Anlage 1', exact: true })).toBeVisible();
  await expect(page.getByRole('checkbox')).toHaveCount(0);
  await context.close();
});
test('F1b password-manager fields and autofill-compatible native submission', async ({ page }) => {
  await open(page);
  await expect(page.locator('[autocomplete="username"]')).toHaveValue('EKD AMPERE.IQ');
  await expect(page.locator('#api-key')).toHaveAttribute('autocomplete', 'current-password');
  await expect(page.locator('#api-key')).toHaveAttribute('type', 'password');
  const key = fakeKey();
  // Simulate native autofill changing the DOM without Vue input events.
  await page.locator('#api-key').evaluate((node, value) => { (node as HTMLInputElement).value = value; }, key);
  await page.locator('#api-key').press('Enter');
  await expect(page).toHaveURL(/\/app\/jetzt$/);
});
test('F2 desktop QR contains only the fixed public URL; Escape restores focus', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await open(page);
  const trigger = page.getByRole('button', { name: 'Hilfe zur Anmeldung' });
  await trigger.click();
  await expect(page.getByRole('img', { name: 'QR-Code zur öffentlichen Anmeldeseite, ohne persönliche Daten.' })).toBeVisible();
  const url = page.locator('.public-login-url');
  await expect(url).toHaveAttribute('href', 'https://energy-dashboard.nonnast.dev/app/anmelden');
  await page.keyboard.press('Escape');
  await expect(trigger).toBeFocused();
});
test('multiple installations require selection', async ({ page }) => {
  await open(page);
  await submit(page, 'multiple');
  await expect(page).toHaveURL(/\/app\/anlagen$/);
  await expect(page.locator('.installation-card')).toHaveCount(2);
  await page.locator('.installation-card').nth(1).click();
  await expect(page).toHaveURL(/\/app\/jetzt$/);
  await expect(page.locator('main')).toContainText('Anlage 2');
  await page.getByRole('link', { name: 'Anlage wechseln' }).click();
  await page.locator('.installation-card').first().click();
  await expect(page.locator('main')).toContainText('Anlage 1');
  await page.reload();
  await expect(page.locator('main')).toContainText('Anlage 1');
});
test('auth-key-no-client-persistence: key only in POST login body', async ({ page, context }) => {
  const key = fakeKey();
  const requests: { url: string; method: string; body: string; headers: string }[] = [];
  page.on('request', request => requests.push({ url: request.url(), method: request.method(), body: request.postData() ?? '', headers: JSON.stringify(request.headers()) }));
  await open(page);
  await page.locator('#api-key').fill(` ${key}\n `);
  await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
  await expect(page).toHaveURL(/\/app\/jetzt$/);
  expect(JSON.stringify(await page.evaluate(() => ({ local: { ...localStorage }, session: { ...sessionStorage }, history: history.state, url: location.href })))).not.toContain(key);
  const cookies = await context.cookies();
  expect(cookies.find(cookie => cookie.name === '__Host-energy_session')).toMatchObject({ secure: true, httpOnly: true, sameSite: 'Lax' });
  expect(JSON.stringify(cookies)).not.toContain(key);
  expect(requests.filter(request => JSON.stringify(request).includes(key))).toEqual([
    expect.objectContaining({ url: 'https://127.0.0.1:18443/v1/auth/login', method: 'POST', body: JSON.stringify({ apiKey: key, confirmKeyChange: false }) }),
  ]);
  expect(requests.every(request => !request.url.includes(key) && !request.headers.includes(key))).toBe(true);
  await page.goto('/app/anmelden');
  await expect(page).toHaveURL(/\/app\/jetzt$/);
});
for (const [scenario, text] of [
  ['invalid', 'Dieser Schlüssel funktioniert leider nicht.'],
  ['forbidden', 'Ihr Schlüssel darf diese Daten nicht lesen.'],
  ['empty', 'Mit diesem Schlüssel ist keine Anlage verknüpft.'],
  ['rate', 'EKD begrenzt die Abfragen.'],
  ['unavailable', 'Die Server von EKD antworten gerade nicht.'],
]) {
  test(`F3 simulator ${scenario}: focused error, no raw codes, input cleared`, async ({ page }) => {
    await open(page);
    await submit(page, scenario);
    await expect(page.getByRole('alert')).toContainText(text);
    await expect(page.getByRole('alert')).toBeFocused();
    await expect(page.locator('#api-key')).toHaveValue('');
    await expect(page.getByRole('alert').locator('p').first()).not.toContainText(/key_invalid|no_installation|provider_|503|401|429/);
    if (scenario === 'rate') await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeDisabled();
  });
}
test('F3 real login limit is translated and cannot be bypassed by retry', async ({ page }) => {
  await open(page);
  for (let i = 0; i < 6; i++) {
    const response = page.waitForResponse('/v1/auth/login');
    await submit(page, 'invalid');
    await response;
    await expect(page.getByRole('alert')).toBeVisible();
  }
  await expect(page.getByRole('alert')).toContainText('Zum Schutz vor Missbrauch');
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeDisabled();
});
test('F3 slow request: 3s and 15s stages, cancellation and no late navigation', async ({ page }) => {
  test.setTimeout(40000);
  await open(page);
  await submit(page, 'slow');
  await expect(page.locator('#api-key')).toHaveValue('');
  await expect(page.getByRole('status')).toContainText('Die Prüfung bei EKD dauert noch.', { timeout: 6000 });
  await expect(page.getByRole('status')).toContainText('EKD antwortet weiterhin nicht.', { timeout: 16000 });
  await page.getByRole('button', { name: 'Abbrechen', exact: true }).click();
  await expect(page.getByRole('status')).toContainText('Anmeldung abgebrochen.');
  await expect(page.locator('#api-key')).toBeFocused();
  await submit(page);
  await expect(page).toHaveURL(/\/app\/jetzt$/);
});
test('clipboard denial, eye toggle, malformed key and offline recovery', async ({ page, context }) => {
  await open(page);
  await page.evaluate(() => { Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { readText: async () => { throw new Error('denied'); } } }); });
  await page.getByRole('button', { name: 'Einfügen', exact: true }).click();
  await expect(page.getByRole('status')).toContainText('Tippen Sie lange');
  await page.getByRole('button', { name: 'Schlüssel anzeigen' }).click();
  await expect(page.locator('#api-key')).toHaveAttribute('type', 'text');
  await page.getByRole('button', { name: 'Schlüssel verbergen' }).click();
  let posts = 0;
  page.on('request', req => { if (req.method() === 'POST') posts++; });
  await page.locator('#api-key').fill('https://example.test/');
  await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
  await expect(page.getByRole('alert')).toContainText('Das sieht noch nicht wie ein Schlüssel aus.');
  expect(posts).toBe(0);
  await context.setOffline(true);
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeDisabled();
  await context.setOffline(false);
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeEnabled();
});
test('U14 expired protected route shows welcome and password-manager tip', async ({ page }) => {
  await page.goto('/app/jetzt');
  await expect(page).toHaveURL(/\/app\/anmelden\?reason=expired$/);
  await expect(page.locator('main')).toContainText('Bitte melden Sie sich erneut an.');
  await expect(page.locator('main')).toContainText('Ihr Passwort-Manager kann den Schlüssel');
});
for (const [name, profile] of [
  ['320', { viewport: { width: 320, height: 780 } }],
  ['360', { viewport: { width: 360, height: 800 } }],
  ['768', { viewport: { width: 768, height: 1024 } }],
  ['1280', { viewport: { width: 1280, height: 900 } }],
  ['iphone', devices['iPhone 13']], ['pixel', devices['Pixel 7']],
] as const) {
  test(`auth layout, accessibility and screenshots ${name}`, async ({ browser }, testInfo) => {
    const context = await browser.newContext({ ...profile, ignoreHTTPSErrors: true, locale: 'de-DE', reducedMotion: 'reduce', extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
    const page = await context.newPage();
    for (const scheme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme: scheme });
      await open(page);
      if (scheme === 'light') {
        await page.locator('#language').selectOption('en');
        await expect(page.getByRole('button', { name: 'Sign in', exact: true })).toBeVisible();
        await page.locator('#language').selectOption('de');
      }
      for (const screen of ['login', 'help', 'selection', 'connected']) {
        if (screen === 'help') await page.getByRole('button', { name: 'Hilfe zur Anmeldung' }).click();
        if (screen === 'selection') {
          await page.keyboard.press('Escape');
          await submit(page, 'multiple');
          await expect(page).toHaveURL(/\/app\/anlagen$/);
        }
        if (screen === 'connected') {
          await page.locator('.installation-card').first().click();
          await expect(page.getByRole('heading', { name: 'Anlage 1', exact: true })).toBeVisible();
        }
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
        const targets = await page.locator('button:visible, select:visible, main a:visible, summary:visible').evaluateAll(nodes => nodes.map(node => ({ width: node.getBoundingClientRect().width, height: node.getBoundingClientRect().height })));
        expect(targets.every(target => target.height >= 48 && target.width >= 48)).toBe(true);
        const result = await new AxeBuilder({ page }).analyze();
        expect(result.violations.filter(item => item.impact === 'critical' || item.impact === 'serious')).toEqual([]);
        await page.screenshot({ path: testInfo.outputPath(`${scheme}-${screen}.png`), fullPage: true });
      }
      // Log out using the real endpoint, without leaking any credential.
      await page.evaluate(async () => { await fetch('/v1/auth/logout', { method: 'POST', headers: { 'X-CSRF-Protection': '1' } }); });
      await page.goto('/');
    }
    await context.close();
  });
}

test('provider labels render as text and support details stay collapsed', async ({ page }) => {
  const label = '<img src=x onerror="window.__xss=true">';
  await page.route('**/v1/installations', async route => {
    const response = await route.fetch();
    const items = await response.json();
    if (response.ok() && Array.isArray(items)) {
      items[0].name = label;
      await route.fulfill({ response, json: items });
    } else await route.fulfill({ response });
  });
  await open(page);
  await submit(page, 'multiple');
  await expect(page.locator('.installation-card').first()).toContainText(label);
  await expect(page.locator('main img')).toHaveCount(0);
  await page.evaluate(async () => { await fetch('/v1/auth/logout', { method: 'POST', headers: { 'X-CSRF-Protection': '1' } }); });
  await page.goto('/app/anmelden');
  await submit(page, 'invalid');
  const details = page.locator('.support-details');
  await expect(details).not.toHaveAttribute('open');
  await details.getByText('Details für den Support').click();
  await expect(details).toContainText('key_invalid');
  await expect(details.locator('dd').nth(1)).toHaveText(/^[a-f0-9]{32}$/);
});
test('320px with 200 percent text preserves form and sheet reflow', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await open(page);
  await page.addStyleTag({ content: 'html { font-size: 200%; }' });
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.getByRole('button', { name: 'Hilfe zur Anmeldung' }).click();
  expect(await page.getByRole('dialog').evaluate(node => node.scrollWidth <= node.clientWidth)).toBe(true);
  await page.keyboard.press('Escape');
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeVisible();
});

test('login error and expanded support details pass axe in light and dark', async ({ page }) => {
  await open(page);
  await submit(page, 'invalid');
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme });
    const result = await new AxeBuilder({ page }).analyze();
    expect(result.violations.filter(item => item.impact === 'critical' || item.impact === 'serious')).toEqual([]);
  }
  await page.locator('.support-details summary').click();
  const result = await new AxeBuilder({ page }).analyze();
  expect(result.violations.filter(item => item.impact === 'critical' || item.impact === 'serious')).toEqual([]);
});

test('service recovery has its own DE/EN message and countdown', async ({ page }, testInfo) => {
  await open(page);
  await page.route('**/v1/auth/login', route => route.fulfill({
    status: 429, contentType: 'application/json', headers: { 'Retry-After': '180' },
    body: JSON.stringify({ code: 'service_starting', requestId: 'synthetic-recovery', retryAfterSeconds: 180 }),
  }));
  await submit(page);
  await expect(page.getByRole('alert')).toContainText('Der Dienst startet gerade. Bitte in 3 Minuten erneut versuchen.');
  await expect(page.getByRole('alert')).not.toContainText('EKD');
  for (const width of [360, 768, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await page.screenshot({ path: testInfo.outputPath(`recovery-${width}.png`), fullPage: true });
  }
  await page.locator('#language').selectOption('en');
  await expect(page.getByRole('alert')).toContainText('The service is starting. Please try again in 3 minutes.');
  await expect(page.getByRole('button', { name: 'Sign in', exact: true })).toBeDisabled();
  await page.locator('#language').selectOption('de');
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeDisabled();
});
