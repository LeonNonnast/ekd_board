import { readingDate } from "./clock";
import { test, expect, devices, type Page } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { randomUUID } from 'node:crypto';
async function login(page: Page, profile='pv_batterie_wallbox_waermepumpe', connected?: () => void) {
  await page.clock.setFixedTime(readingDate());
  await page.goto('/app/anmelden');
  await expect(page.getByRole('button',{name:'Anmelden',exact:true})).toBeEnabled();
  await page.locator('#api-key').fill(`v1_1_synthetic_${profile}_${randomUUID().replaceAll('-','')}`);
  await page.getByRole('button',{name:'Anmelden',exact:true}).click();
  await expect(page.locator('.live-age')).toBeVisible();
  connected?.();
  await page.getByRole('link',{name:'Verlauf',exact:true}).click();
  await expect(page.locator('.history-chart')).toBeVisible();
}
for (const [name, profile] of [
  ['320',{viewport:{width:320,height:780}}], ['360',{viewport:{width:360,height:800}}],
  ['768',{viewport:{width:768,height:1024}}], ['1280',{viewport:{width:1280,height:900}}],
  ['iphone',devices['iPhone 13']], ['pixel',devices['Pixel 7']],
] as const) test(`history reflow axe ${name}`,async ({browser}, info) => {
  const context=await browser.newContext({...profile,ignoreHTTPSErrors:true,reducedMotion:'reduce',extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page=await context.newPage();
  const assets:string[]=[];page.on('request',r=>assets.push(r.url()));
  await login(page);
  await expect(page).toHaveURL(/\/app\/verlauf\?period=day&date=\d{4}-\d{2}-\d{2}$/);
  await expect(page.getByRole('button',{name:'Weiter',exact:true}).first()).toBeDisabled();
  await page.screenshot({path:info.outputPath('overview.png'),fullPage:false});
  await page.getByRole('button',{name:'Als Tabelle anzeigen'}).focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('.history-table table')).toBeVisible();
  for(const theme of ['light','dark'] as const) {
    await page.emulateMedia({colorScheme:theme});
    for(const scale of [100,200]) {
      await page.addStyleTag({content:`html {font-size:${scale}%}`});
      expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
      expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
      await page.screenshot({path:info.outputPath(`${theme}-${scale}.png`),fullPage:true});
    }
  }
  await page.getByRole('button',{name:/2026|2027/}).first().click();
  await expect(page.getByRole('dialog')).toBeVisible();
  expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
  await page.screenshot({path:info.outputPath('calendar.png'),fullPage:false});
  await page.keyboard.press('Escape');
  await expect(page.locator('.history-switch > button').nth(1)).toBeFocused();
  expect(assets.some(url=>/History-.*\.js/.test(url))).toBe(true);
  await context.close();
});
test('history gap, DST, comparison sequence, details, calendar and English',async ({browser})=>{
  const context=await browser.newContext({ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page=await context.newPage();await login(page,'luecke');
  await page.goto('/app/verlauf?period=day&date=2026-03-29');
  await expect(page.locator('.history-chart')).toBeVisible();
  await expect(page.locator('.history-page')).toContainText('mindestens');
  await page.getByRole('button',{name:'Als Tabelle anzeigen'}).click();
  await expect(page.locator('.history-table')).toContainText('kein Messwert');
  await expect(page.locator('.history-table')).toContainText('GMT+1');
  await expect(page.locator('.history-table')).toContainText('GMT+2');
  const sequential: string[]=[];
  page.on('request',r=>{if(r.url().includes('/series?'))sequential.push('request');});
  page.on('response',r=>{if(r.url().includes('/series?'))sequential.push('response');});
  await page.locator('.history-compare select').selectOption('previous');
  await expect(page.locator('.history-page')).toContainText('eingeschränkt aussagekräftig');
  expect(sequential).toEqual(['request','response']);
  await page.getByText('Genauer ansehen',{exact:true}).click();
  await expect(page.locator('details .dashboard-card').first()).toBeVisible();
  await page.locator('details .icon-button').first().click();
  await expect(page.getByRole('dialog')).toContainText('Berechnung');
  await page.keyboard.press('Escape');
  await Promise.all([page.waitForResponse(response=>response.url().endsWith('/v1/preferences')&&response.request().method()==='PUT'&&response.status()===200),page.locator('#language').selectOption('en')]);
  await expect(page.locator('.history-page')).toContainText('at least');
  for (const period of ['week','month','year']) {
    await page.goto(`/app/verlauf?period=${period}&date=2025-11-01`);
    await expect(page.locator('.history-chart')).toBeVisible({timeout:30000});
  }
  await page.goto('/app/verlauf?period=day&date=2026-10-25');
  await expect(page.locator('.history-chart')).toBeVisible();
  await page.getByRole('button',{name:'Show as a table'}).click();
  await expect(page.locator('.history-table')).toContainText('GMT+1');
  await expect(page.locator('.history-table')).toContainText('GMT+2');
  await context.close();
});
test('empty historical day and private bundle split',async ({browser})=>{
  const context=await browser.newContext({ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page=await context.newPage();
  const assets:string[]=[];page.on('request',r=>assets.push(r.url()));
  await page.goto('/');
  expect(await (await page.request.get('/sw.js')).text()).not.toMatch(/assets\/History-/);
  expect(assets.some(url=>/History-|echarts/i.test(url))).toBe(false);
  await login(page,'historyblank',()=>expect(assets.some(url=>/History-|echarts/i.test(url))).toBe(false));
  await page.locator('.history-compare select').selectOption('previous');
  await expect(page.locator('.history-page')).toContainText('Vergleichszeitraum:');
  await expect(page.getByText('Im Vergleichszeitraum fehlen Messwerte.',{exact:false})).toHaveCount(0);
  await page.goto('/app/verlauf?period=day&date=2026-01-02');
  await expect(page.locator('.history-page')).toContainText('Für diesen Zeitraum liegen keine Daten vor.');
  await page.getByRole('button',{name:'Zum letzten Tag mit Daten'}).click();
  await expect(page.locator('.history-chart')).toBeVisible();
  await page.goto('/app/verlauf?period=unknown&date=2099-01-01&unused=remove');
  await expect(page).toHaveURL(/\?period=day&date=2026-/);
  expect(new URL(page.url()).searchParams.has('unused')).toBe(false);
  await context.close();
});

test('history authorization failure clears private readings',async ({browser})=>{
  const context=await browser.newContext({ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page=await context.newPage();await login(page);
  await page.route('**/v1/installations/*/series?**',route=>route.fulfill({status:403,contentType:'application/json',body:JSON.stringify({code:'scope_revoked',retryAfterSeconds:0,requestId:'a'.repeat(32)})}));
  await page.getByRole('button',{name:'Zurück',exact:true}).first().click();
  await expect(page).toHaveURL(/app\/anmelden/);
  await expect(page.locator('.history-chart')).toHaveCount(0);
  await context.close();
});

for (const device of ['iPhone 13', 'Pixel 7']) test(`history chart touch drag preserves period ${device}`, async ({browser}) => {
  const context = await browser.newContext({...devices[device], ignoreHTTPSErrors:true, reducedMotion:'reduce', extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page = await context.newPage();
  await login(page);
  const url = page.url();
  const requests: string[] = [];
  page.on('request', request => { if (request.url().includes('/series?')) requests.push(request.url()); });
  const session = await context.newCDPSession(page);
  async function drag(x: number, y: number, distance: number) {
    await session.send('Input.dispatchTouchEvent', {type:'touchStart', touchPoints:[{x,y}]});
    for (let step=1; step<=10; step++) {
      await session.send('Input.dispatchTouchEvent', {type:'touchMove', touchPoints:[{x:x+distance*step/10,y}]});
    }
    await session.send('Input.dispatchTouchEvent', {type:'touchEnd', touchPoints:[]});
  }
  const slider = page.locator('#history-point');
  await slider.scrollIntoViewIfNeeded();
  const range = (await slider.boundingBox())!;
  await drag(range.x+8, range.y+range.height/2, range.width-24);
  await expect(slider).not.toHaveValue('0');
  await expect(page).toHaveURL(url);
  // Exercise ECharts' slider and inside-panning regions with native touch events.
  const plot = page.locator('.history-plot');
  await plot.scrollIntoViewIfNeeded();
  const chart = (await plot.boundingBox())!;
  await drag(chart.x+chart.width-24, chart.y+chart.height-32, -110);
  await drag(chart.x+chart.width-24, chart.y+chart.height/2, -110);
  await expect(page).toHaveURL(url);
  expect(requests).toEqual([]);
  // A subsequent gesture outside the chart still changes the period.
  const heading = page.locator('.history-page h1');
  await heading.scrollIntoViewIfNeeded();
  const title = (await heading.boundingBox())!;
  await drag(title.x+16, title.y+title.height/2, 120);
  await expect(page).not.toHaveURL(url);
  await expect(page.locator('.history-chart')).toBeVisible();
  await context.close();
});
