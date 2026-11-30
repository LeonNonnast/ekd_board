import { test, expect, devices } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
const profiles = [
  { name: '320', viewport: { width: 320, height: 800 } },
  { name: '360', viewport: { width: 360, height: 800 } },
  { name: '768', viewport: { width: 768, height: 1024 } },
  { name: '1280', viewport: { width: 1280, height: 900 } },
  { name: 'iphone', ...devices['iPhone 13'], defaultBrowserType: undefined },
  { name: 'pixel', ...devices['Pixel 7'], defaultBrowserType: undefined },
];
for (const profile of profiles) {
  test(`components: reflow, themes, focus and axe ${profile.name}`, async ({ browser }, testInfo) => {
    const context = await browser.newContext({ ...profile, reducedMotion: 'reduce', locale: 'de-DE', ignoreHTTPSErrors: true });
    const page = await context.newPage();
    await page.goto('/app/_bausteine');
    const theme = page.locator('.app-actions select');
    for (const locale of ['de', 'en']) {
      await page.locator('#language').selectOption(locale);
      for (const mode of ['light', 'dark', 'auto']) {
        await theme.selectOption(mode);
        if (mode === 'auto') await page.emulateMedia({ colorScheme: 'dark' });
        await page.evaluate(() => { document.documentElement.style.fontSize = '100%'; });
        await page.screenshot({ path: testInfo.outputPath(`${locale}-${mode}-100.png`), fullPage: true });
        await page.evaluate(() => { document.documentElement.style.fontSize = '200%'; });
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
        const nav = page.getByRole('navigation', { name: locale === 'de' ? 'Hauptnavigation' : 'Main navigation' });
        for (const link of await nav.getByRole('link').all()) {
          const box = (await link.boundingBox())!; expect(box.width).toBeGreaterThanOrEqual(48); expect(box.height).toBeGreaterThanOrEqual(48);
        }
        expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
        await page.screenshot({ path: testInfo.outputPath(`${locale}-${mode}-200.png`), fullPage: true });
        const trigger = page.getByRole('button', { name: locale === 'de' ? 'Wie wird das berechnet?' : 'How is this calculated?', exact: true }).first();
        await trigger.click();
        const dialog = page.getByRole('dialog');
        await expect(dialog).toBeVisible();
        const close = dialog.getByRole('button', { name: locale === 'de' ? 'Schließen' : 'Close', exact: true });
        await expect(close).toBeFocused();
        await page.keyboard.press('Tab');
        expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
        await page.keyboard.press('Shift+Tab');
        expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
        expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
        expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
        await page.screenshot({ path: testInfo.outputPath(`${locale}-${mode}-sheet-200.png`), fullPage: true });
        await page.keyboard.press('Escape');
        await expect(dialog).not.toBeVisible(); await expect(trigger).toBeFocused();
      }
    }
    await context.setOffline(true);
    await expect(page.getByRole('complementary')).toContainText('You are offline');
    await context.setOffline(false);
    await expect(page.getByRole('complementary')).toHaveCount(0);
    await context.close();
  });
}
