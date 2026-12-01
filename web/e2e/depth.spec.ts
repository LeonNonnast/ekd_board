import {readingDate} from './clock';
import {test, expect, devices, type Page} from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import {randomUUID} from 'node:crypto';
async function login(page:Page, key:string) {
 await page.clock.setFixedTime(readingDate());
 await page.goto('/app/anmelden');await page.locator('#api-key').fill(key);
 await page.getByRole('button',{name:'Anmelden',exact:true}).click();
 await expect(page.locator('.live-age')).toContainText('Abgerufen');
}
const synthetic=()=>`v1_1_synthetic_pv_batterie_${randomUUID().replaceAll('-','')}`;
const save = (page:Page) => page.waitForResponse(r=>r.url().endsWith('/v1/preferences')&&r.request().method()==='PUT'&&r.status()===200);
test('keyboard ordering, drag ordering, reset and layout survive logout with tenant isolation',async({browser})=>{
 const context=await browser.newContext({ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
 const page=await context.newPage(), owner=synthetic();await login(page,owner);
 await page.getByText('Startseite anpassen',{exact:true}).click();
 const row=page.locator('[data-layout-card="battery"]');
 const up=row.getByRole('button',{name:'Batterie: Nach oben',exact:true});
 await up.focus();await Promise.all([save(page),page.keyboard.press('Enter')]);
 await expect(up).toBeFocused();
 await expect(page.locator('[data-layout-card]').nth(1)).toHaveAttribute('data-layout-card','battery');
 await Promise.all([save(page),row.getByRole('checkbox').uncheck()]);
 await expect(page.getByRole('heading',{name:'Batterie',exact:true})).toHaveCount(0);
 const source=page.locator('[data-layout-card="month"]'), target=page.locator('[data-layout-card="today"]');
 await Promise.all([save(page),source.dragTo(target)]);
 await expect(page.locator('[data-layout-card]').first()).toHaveAttribute('data-layout-card','month');
 await expect(page.locator('.dashboard > section.dashboard-card > h2').first()).toHaveText('Dieser Monat');
 await page.getByRole('link',{name:'Mehr',exact:true}).click();await page.getByRole('button',{name:'Abmelden',exact:true}).click();await expect(page).toHaveURL(/\/app\/anmelden/);
 await login(page,owner);await expect(page.getByRole('heading',{name:'Batterie',exact:true})).toHaveCount(0);
 await page.getByText('Startseite anpassen',{exact:true}).click();
 await expect(page.locator('[data-layout-card]').first()).toHaveAttribute('data-layout-card','month');
 await Promise.all([save(page),page.getByRole('button',{name:'Auf Standard zurücksetzen',exact:true}).click()]);
 await expect(page.locator('[data-layout-card]').first()).toHaveAttribute('data-layout-card','today');
 await expect(page.getByRole('heading',{name:'Batterie',exact:true})).toBeVisible();
 await page.getByRole('link',{name:'Mehr',exact:true}).click();await page.getByRole('button',{name:'Abmelden',exact:true}).click();await expect(page).toHaveURL(/\/app\/anmelden/);
 await login(page,`v1_1_synthetic_nur_pv_${randomUUID().replaceAll('-','')}`);
 await page.getByText('Startseite anpassen',{exact:true}).click();
 await expect(page.locator('[data-layout-card="battery"] input')).toBeDisabled();
 await expect(page.locator('[data-layout-card="battery"]')).toContainText('keine Messwerte');
 await expect(page.getByRole('heading',{name:'Batterie',exact:true})).toHaveCount(0);
 await context.close();
});
for(const [name,profile] of [['360',{viewport:{width:360,height:800}}],['768',{viewport:{width:768,height:1024}}],['1280',{viewport:{width:1280,height:900}}],['iphone',devices['iPhone 13']],['pixel',devices['Pixel 7']]] as const) {
 test(`depth layout, battery, thresholds and axe ${name}`,async({browser},info)=>{
  const context=await browser.newContext({...profile,ignoreHTTPSErrors:true,reducedMotion:'reduce',extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page=await context.newPage();await login(page,synthetic());
  await page.getByText('Startseite anpassen',{exact:true}).click();
  await Promise.all([save(page),page.getByRole('checkbox',{name:'Passt meine Batterie?',exact:true}).check()]);
  await expect(page.locator('.battery-observation')).toBeVisible();
  const historyRequests:string[]=[];
  page.on('request',r=>{if(r.url().includes('/kpis?')&&r.url().includes('B05'))historyRequests.push(r.url());});
  await page.getByText('Batterie-Beobachtungen ansehen',{exact:true}).click();
  await expect(page.locator('.battery-calendar')).toBeVisible();
  expect(historyRequests).toHaveLength(1);expect(historyRequests[0]).toContain('period=month');
  await page.getByText('Tage als Tabelle anzeigen',{exact:true}).click();
  await expect(page.locator('.battery-observation table')).toBeVisible();
  for(const theme of ['light','dark'] as const) {
   await page.emulateMedia({colorScheme:theme});
   expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
   expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
   await page.screenshot({path:info.outputPath(`layout-battery-${theme}.png`),fullPage:true});
  }
  await page.getByRole('link',{name:'Mehr',exact:true}).click();await page.getByText('Erweitert',{exact:true}).click();
  await expect(page.locator('#battery-empty')).toHaveValue('5');await expect(page.locator('#night-start')).toHaveValue('22:00');
  await page.locator('#battery-empty').fill('10');await page.locator('#night-start').fill('21:00');
  await page.locator('details').filter({has:page.locator('#battery-empty')}).getByRole('button',{name:'Speichern',exact:true}).click();
  await expect(page.getByText('Gespeichert.',{exact:true})).toBeVisible();
  await page.reload();await page.getByText('Erweitert',{exact:true}).click();await expect(page.locator('#battery-empty')).toHaveValue('10');await expect(page.locator('#night-start')).toHaveValue('21:00');
  for(const theme of ['light','dark'] as const) {
   await page.emulateMedia({colorScheme:theme});expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
   expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
   await page.screenshot({path:info.outputPath(`advanced-${theme}.png`),fullPage:true});
  }
  await page.getByRole('link',{name:'Verlauf',exact:true}).click();
  await expect(page.locator('.battery-observation')).toBeVisible();
  await context.close();
 });
}

test('failed layout save keeps the last confirmed layout', async({browser})=>{
 const context=await browser.newContext({ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
 const page=await context.newPage();await login(page,synthetic());await page.getByText('Startseite anpassen',{exact:true}).click();
 await page.route('**/v1/preferences',route=>route.request().method()==='PUT'?route.fulfill({status:503,contentType:'application/json',body:JSON.stringify({code:'provider_unavailable'})}):route.continue());
 const battery=page.locator('[data-layout-card="battery"] input');
 await battery.click();await expect(battery).toBeEnabled();await expect(battery).toBeChecked();
 await expect(page.getByRole('heading',{name:'Batterie',exact:true})).toBeVisible();
 await page.locator('#display-mode').selectOption('analysis');await expect(page.locator('#display-mode')).toBeEnabled();await expect(page.locator('#display-mode')).toHaveValue('simple');
 await context.close();
});
