import { test, expect, devices, type Page } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { randomUUID } from 'node:crypto';
const key = () => `v1_1_synthetic_nur_pv_${randomUUID().replaceAll('-', '')}`;
async function login(page: Page, value = key()) {
  await page.goto('/app/anmelden');
  await page.locator('#api-key').fill(value);
  await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
  await expect(page.locator('.live-age')).toBeVisible();
  await page.goto('/app/mehr');
}
for (const [name, profile] of [['320', { viewport: { width: 320, height: 780 } }], ['360', { viewport: { width: 360, height: 800 } }], ['768', { viewport: { width: 768, height: 1024 } }], ['1280', { viewport: { width: 1280, height: 900 } }], ['iphone', devices['iPhone 13']], ['pixel', devices['Pixel 7']]] as const) {
  test(`S12 export and deletion with axe ${name}`, async ({ browser }, info) => {
    test.setTimeout(90000);
    const context = await browser.newContext({ ...profile, locale: 'de-DE', ignoreHTTPSErrors: true, reducedMotion: 'reduce', extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
    const page = await context.newPage();
    await login(page);
    await page.getByRole('button', { name: 'Daten herunterladen', exact: true }).click();
    const link = page.getByRole('link', { name: 'Fertig – Datei herunterladen', exact: true });
    await expect(link).toBeVisible();
    const response = await page.request.get((await link.getAttribute('href'))!);
    expect(response.status()).toBe(200);
    expect(response.headers()['cache-control']).toBe('no-store');
    expect(response.headers()['content-type']).toBe('application/zip');
    expect((await response.body()).subarray(0, 2).toString()).toBe('PK');
    const download = page.waitForEvent('download');
    await link.click();
    expect((await download).suggestedFilename()).toBe('energy-data.zip');
    for (const theme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme: theme });
      for (const scale of [100, 200]) {
        await page.addStyleTag({ content: `html {font-size:${scale}%}` });
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
        expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
        await page.screenshot({ path: info.outputPath(`mehr-${theme}-${scale}.png`), fullPage: true });
      }
      await page.addStyleTag({ content: 'html {font-size:100%}' });
    }
    await page.getByRole('button', { name: 'Alles löschen', exact: true }).click();
    const sheet = page.getByRole('dialog');
    await expect(sheet).toContainText('Aufbewahrte Messwerte und Einwilligungen');
    await expect(sheet.getByRole('button', { name: 'Konto endgültig löschen', exact: true })).toHaveCount(0);
    await page.screenshot({ path: info.outputPath('delete-review.png'), fullPage: true });
    await sheet.getByRole('button', { name: 'Weiter zur Bestätigung', exact: true }).focus();
    await page.keyboard.press('Enter');
    await expect(sheet.getByRole('checkbox')).toBeFocused();
    const final = sheet.getByRole('button', { name: 'Konto endgültig löschen', exact: true });
    await expect(final).toBeDisabled();
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
    await sheet.getByRole('checkbox').check();
    await page.screenshot({ path: info.outputPath('delete-confirm.png'), fullPage: true });
    await final.click();
    await expect(page).toHaveURL(/reason=deleted/);
    await expect(page.getByRole('status')).toContainText('Ihr Konto wurde gelöscht.');
    await expect(page.getByRole('status')).toContainText('Sicherungskopien');
    expect((await page.request.get('/v1/me')).status()).toBe(401);
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
    await page.screenshot({ path: info.outputPath('deleted.png'), fullPage: true });
    await context.close();
  });
}

test('export error stays inline and English controls remain translated', async ({ browser }) => {
  const context = await browser.newContext({ locale: 'de-DE', ignoreHTTPSErrors: true, extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
  const page = await context.newPage(); await login(page);
  await page.route('**/v1/export', route => route.fulfill({ status: 503, json: { code: 'provider_unavailable', requestId: '' } }));
  await page.getByRole('button', { name: 'Daten herunterladen', exact: true }).click();
  await expect(page.locator('.my-data [role=alert]')).toBeVisible();
  await page.locator('#account-language').selectOption('en');
  await expect(page.getByRole('button', { name: 'Download my data', exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Delete everything', exact: true }).click();
  await expect(page.getByRole('dialog')).toContainText('Your installation and data at EKD remain available.');
  await page.getByRole('dialog').getByRole('button', { name: 'Close', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Delete everything', exact: true })).toBeFocused();
  await context.close();
});


test('export and delete an account with active retention; signing in again starts empty', async ({ browser }) => {
  test.setTimeout(60000);
  const context = await browser.newContext({ locale: 'de-DE', ignoreHTTPSErrors: true, extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
  const page = await context.newPage(), owner = key();
  await login(page, owner);
  const before = await (await page.request.get('/v1/me')).json();
  await page.goto('/app/aufbewahren');
  await page.getByRole('checkbox', { name: 'Ich bin einverstanden', exact: true }).check();
  await page.getByRole('button', { name: 'Aufbewahren starten', exact: true }).click();
  await expect.poll(async () => (await (await page.request.get('/v1/__e2e/storage')).json()).readings as number, { timeout: 30000 }).toBeGreaterThan(0);
  await page.goto('/app/mehr');
  await page.getByRole('button', { name: 'Daten herunterladen', exact: true }).click();
  await expect(page.getByRole('link', { name: 'Fertig – Datei herunterladen', exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Alles löschen', exact: true }).click();
  await page.getByRole('button', { name: 'Weiter zur Bestätigung', exact: true }).click();
  await page.getByRole('dialog').getByRole('checkbox').check();
  await page.getByRole('button', { name: 'Konto endgültig löschen', exact: true }).click();
  await expect(page).toHaveURL(/reason=deleted/);
  await login(page, owner);
  expect((await (await page.request.get('/v1/me')).json()).account.id).not.toBe(before.account.id);
  expect(await (await page.request.get('/v1/__e2e/storage')).json()).toEqual({ readings: 0, credentials: 0, jobs: 0 });
  await context.close();
});
