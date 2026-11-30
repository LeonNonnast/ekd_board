import { readingDate } from "./clock";
import { test, expect, devices, type Page } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { randomUUID } from 'node:crypto';
async function login(page: Page, profile: string) {
  await page.clock.setFixedTime(readingDate());
  await page.goto('/app/anmelden');
  await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeEnabled();
  await page.locator('#api-key').fill(`v1_1_synthetic_${profile}_${randomUUID().replaceAll('-', '')}`);
  await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
  await expect(page).toHaveURL(/\/app\/jetzt$/);
  await expect(page.locator('.live-age')).toContainText('Abgerufen');
  await expect(page.locator('.dashboard p[role="status"]')).toHaveCount(0);
}
for (const profile of ['nur_pv', 'pv_batterie', 'pv_batterie_wallbox_waermepumpe', 'nacht', 'missing', 'stale', 'livepause']) {
  test(`live simulator ${profile}`, async ({ browser }) => {
    const context = await browser.newContext({ ignoreHTTPSErrors: true, extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
    const page = await context.newPage();
    const assets: string[] = [];
    page.on('request', request => assets.push(request.url()));
    if (profile === 'livepause') {
      await page.clock.install();
      await page.goto('/app/anmelden');
      await expect(page.getByRole('button', { name: 'Anmelden', exact: true })).toBeEnabled();
      await page.locator('#api-key').fill(`v1_1_synthetic_livepause_${randomUUID().replaceAll('-', '')}`);
      await page.getByRole('button', { name: 'Anmelden', exact: true }).click();
      await expect(page.locator('.app-status')).toContainText('Nächster Versuch');
      const retryAt = await page.locator('.app-status time').getAttribute('datetime');
      expect(retryAt).toBeTruthy();
      // Freeze between minute boundaries using the actual server retry deadline.
      await page.clock.pauseAt(new Date(Date.parse(retryAt!) - 150000));
      await expect(page.locator('.app-status')).toContainText('3 Minuten');
      await page.clock.runFor(60000);
      await expect(page.locator('.app-status')).toContainText('2 Minuten');
      await expect(page.getByRole('button', { name: 'Aktualisieren', exact: true })).toBeDisabled();
    } else {
      await login(page, profile);
      if (profile === 'nur_pv') {
        await expect(page.locator('.dashboard-card').filter({ has: page.getByRole('heading', { name: 'Batterie', exact: true }) })).toHaveCount(0);
        await expect(page.locator('.flow-devices')).toHaveCount(0);
      }
      if (profile === 'pv_batterie') await expect(page.getByText('50 % Füllstand')).toBeVisible();
      if (profile.includes('wallbox')) {
        await expect(page.locator('.dashboard .flow-devices')).toContainText('Wallbox');
        await expect(page.locator('.dashboard .flow-devices')).toContainText('Wärmepumpe');
      }
      if (profile === 'nacht') {
        await expect(page.locator('.live-sentence')).toContainText('keinen Strom');
        await page.getByRole('button', { name: 'Als Liste anzeigen' }).click();
        await expect(page.locator('.flow-list li').first()).toHaveText('Solarstrom: 0,0 kW');
      }
      if (profile === 'missing') {
        await page.getByRole('button', { name: 'Als Liste anzeigen' }).click();
        await expect(page.locator('.flow-list li').first()).toContainText('kein Messwert');
      }
      if (profile === 'stale') await expect(page.locator('.app-status')).toContainText('Werte');
      await expect(page.locator('.today-summary')).toBeVisible();
      await page.getByRole('button', { name: 'Verstanden', exact: true }).click();
      await expect(page.locator('.arrival')).toHaveCount(0);
      await page.reload();
      await expect(page.locator('.live-age')).toContainText('Abgerufen');
      await expect(page.locator('.arrival')).toHaveCount(0);
      await context.setOffline(true);
      await expect(page.locator('.app-status')).toContainText('offline');
      await context.setOffline(false);
    }
    expect(assets.some(url => /\/(?:gsap|ScrollTrigger)-/.test(url))).toBe(false);
    await context.close();
  });
}
test('visibility tears down demand; two tabs share one upstream request', async ({ browser }) => {
  const context = await browser.newContext({ ignoreHTTPSErrors: true, extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
  const page = await context.newPage();
  await login(page, 'pv_batterie');
  const stats = async () => (await context.request.get('/__e2e/stats')).json() as Promise<{ calls: number; active: number }>;
  await expect.poll(async () => (await stats()).active).toBe(1);
  const second = await context.newPage();
  await second.goto('/app/jetzt');
  await expect(second.locator('.live-age')).toContainText('Abgerufen');
  await expect.poll(async () => (await stats()).active).toBe(2);
  expect((await stats()).calls).toBe(1);
  for (const tab of [page, second]) await tab.evaluate(() => {
    Object.defineProperty(document, 'hidden', { configurable: true, value: true });
    document.dispatchEvent(new Event('visibilitychange'));
  });
  await expect.poll(async () => (await stats()).active).toBe(0);
  expect((await stats()).calls).toBe(1);
  await page.evaluate(() => {
    Object.defineProperty(document, 'hidden', { configurable: true, value: false });
    document.dispatchEvent(new Event('visibilitychange'));
  });
  await expect.poll(async () => (await stats()).active).toBe(1);
  expect((await stats()).calls).toBe(1);
  await context.close();
});
for (const [name, profile] of [
  ['320', { viewport: { width: 320, height: 780 } }],
  ['360', { viewport: { width: 360, height: 800 } }],
  ['768', { viewport: { width: 768, height: 1024 } }],
  ['1280', { viewport: { width: 1280, height: 900 } }],
  ['iphone', devices['iPhone 13']], ['pixel', devices['Pixel 7']],
] as const) test(`dashboard reflow and axe ${name}`, async ({ browser }, testInfo) => {
  const context = await browser.newContext({ ...profile, ignoreHTTPSErrors: true, reducedMotion: 'reduce', extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
  const page = await context.newPage();
  await login(page, 'pv_batterie_wallbox_waermepumpe');
  if ((page.viewportSize()?.width ?? 1280) < 768) {
    const refresh = await page.getByRole('button', { name: 'Aktualisieren', exact: true }).boundingBox();
    expect(refresh!.height).toBeGreaterThanOrEqual(48);
    expect(refresh!.y).toBeGreaterThan((page.viewportSize()?.height ?? 0) * 0.6);
  }
  for (const theme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme: theme });
    for (const scale of [100, 200]) {
      await page.addStyleTag({ content: `html { font-size: ${scale}%; }` });
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      const violations = (await new AxeBuilder({ page }).analyze()).violations;
      expect(violations).toEqual([]);
      await page.screenshot({ path: testInfo.outputPath(`${theme}-${scale}.png`), fullPage: true });
      await page.getByRole('button', { name: 'Energiefluss im Detail', exact: true }).click();
      await expect(page.getByRole('dialog')).toBeVisible();
      expect(await page.getByRole('dialog').evaluate(node => node.scrollWidth <= node.clientWidth)).toBe(true);
      expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
      await page.screenshot({ path: testInfo.outputPath(`${theme}-${scale}-detail.png`), fullPage: true });
      await page.keyboard.press('Escape');
      await expect(page.getByRole('button', { name: 'Energiefluss im Detail', exact: true })).toBeFocused();
    }
  }
  await context.close();
});
test('English readings, touch timeline and account display preferences', async ({ browser }) => {
  const context = await browser.newContext({ ...devices['Pixel 7'], ignoreHTTPSErrors: true, extraHTTPHeaders: { 'X-E2E-Context': randomUUID() } });
  const page = await context.newPage();
  await login(page, 'pv_batterie_wallbox_waermepumpe');
  await Promise.all([page.waitForResponse(response=>response.url().endsWith('/v1/preferences')&&response.request().method()==='PUT'&&response.status()===200),page.locator('#language').selectOption('en')]);
  await expect(page.locator('.today-summary')).toContainText('Today so far');
  await expect(page.getByRole('slider')).toBeVisible();
  await page.getByRole('slider').fill('2');
  await expect(page.locator('.day-timeline p')).toContainText('kWh');
  await page.getByText('Customize home', { exact: true }).click();
  await page.locator('#display-mode').selectOption('analysis');
  await expect(page.locator('#display-mode')).toBeEnabled();
  await expect(page.locator('.timeline table')).toBeVisible();
  await page.getByRole('checkbox', { name: 'Battery', exact: true }).uncheck();
  await expect(page.getByRole('heading', { name: 'Battery', exact: true })).toHaveCount(0);
  await page.reload();
  await expect(page.locator('.live-age')).toContainText('Retrieved');
  // Language and layout persist together across reloads.
  await expect(page.locator('.timeline table')).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Battery', exact: true })).toHaveCount(0);
  await context.close();
});
