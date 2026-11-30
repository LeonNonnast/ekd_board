import { test, expect, devices } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

test('demo works offline, has no API traffic or cookies, including night and gap', async ({ browser }) => {
 const context = await browser.newContext({ignoreHTTPSErrors:true});
 const page = await context.newPage();
 const api: string[] = [];
 page.on('request', r => {if (new URL(r.url()).pathname.startsWith('/v1')) api.push(r.url());});
 await page.goto('/beispiel');
 await expect(page.getByRole('heading', {level:1})).toHaveText('Beispiel-Anlage');
 await page.evaluate(async () => { await navigator.serviceWorker.ready; if (!navigator.serviceWorker.controller) await new Promise<void>(resolve => navigator.serviceWorker.addEventListener('controllerchange',()=>resolve(),{once:true})); });
 await context.setOffline(true);
 await page.reload();
 await expect(page.getByRole('heading', {level:1})).toHaveText('Beispiel-Anlage');
 await expect(page.locator('.demo-band')).toContainText('Beispiel – das ist nicht Ihre Anlage');
 await expect(page.locator('.day-timeline .missing')).not.toHaveCount(0);
 await page.getByRole('combobox', {name:'Beispiel auswählen'}).selectOption('1');
 await expect(page.locator('.live-sentence')).toContainText('keinen Strom');
 await page.goto('/hilfe');
 await expect(page.getByRole('heading', {name:'So finden Sie Ihren Schlüssel'})).toBeVisible();
 expect(api).toEqual([]);
 expect(await context.cookies()).toEqual([]);
 await context.close();
});

test('SW never intercepts or caches private paths or requests', async ({ browser }) => {
 const context = await browser.newContext({ignoreHTTPSErrors:true});
 const page = await context.newPage();
 await page.goto('/beispiel');
 await page.evaluate(async () => { await navigator.serviceWorker.ready; if (!navigator.serviceWorker.controller) await new Promise<void>(resolve => navigator.serviceWorker.addEventListener('controllerchange',()=>resolve(),{once:true})); });
 const seen: string[] = [];
 await context.route('**/v1/**', async route => { seen.push(route.request().url()); await route.fulfill({status:200,contentType:'application/json',headers:{'Cache-Control':'public, max-age=3600'},body:'{"private":"synthetic-only"}'}); });
 const paths = ['/v1/me','/v1/installations/demo/live/events','/v1/exports/example','/v1/auth/login'];
 for (const path of paths) await page.evaluate(async path => { await fetch(path, path.endsWith('login') ? {method:'POST',body:'synthetic-only'} : {}); },path);
 expect(seen).toHaveLength(paths.length);
 // Real no-store responses also bypass the SW.
 await context.unroute('**/v1/**');
 await page.evaluate(async () => { await fetch('/v1/me'); await fetch('/app/anmelden'); });
 const keys = await page.evaluate(async () => (await Promise.all((await caches.keys()).map(async name => (await (await caches.open(name)).keys()).map(r=>new URL(r.url).pathname+new URL(r.url).search)))).flat());
 expect(keys.length).toBeGreaterThan(3);
 expect(keys.every(path => path.startsWith('/assets/') || ['/', '/hilfe','/beispiel','/manifest.webmanifest'].includes(path))).toBe(true);
 await context.setOffline(true);
 expect(await page.evaluate(async () => {try { await fetch('/v1/me'); return false; } catch {return true;} })).toBe(true);
 expect(await context.cookies()).toEqual([]);
 await context.close();
});

const profiles = [
 {name:'360',viewport:{width:360,height:800}},
 {name:'768',viewport:{width:768,height:1024}},
 {name:'1280',viewport:{width:1280,height:900}},
 {name:'iphone',...devices['iPhone 13'],defaultBrowserType:undefined},
 {name:'pixel',...devices['Pixel 7'],defaultBrowserType:undefined},
];
for (const profile of profiles) test(`demo and help layout ${profile.name}`, async ({browser},testInfo) => {
 const context = await browser.newContext({...profile,ignoreHTTPSErrors:true,reducedMotion:'reduce'});
 const page = await context.newPage();
 for (const path of ['/beispiel','/hilfe']) for (const language of ['de','en']) {
  await page.goto(path);
  await page.locator('#language').selectOption(language);
  await expect(page.getByRole('heading',{level:1})).toBeVisible();
  expect(await page.evaluate(()=>document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
  if (path === '/beispiel') await page.locator('.app-navigation a').first().click({trial:true});
  await page.screenshot({path:testInfo.outputPath(`${path.slice(1)}-${language}.png`),fullPage:true});
 }
 await page.goto('/hilfe#schluessel');
 await page.emulateMedia({media:'print'});
 await page.screenshot({path:testInfo.outputPath('help-print.png'),fullPage:true});
 expect(await context.cookies()).toEqual([]);
 await context.close();
});
