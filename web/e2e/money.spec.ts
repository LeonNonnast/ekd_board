import { readingDate } from "./clock";
import { test, expect, devices, type Page } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { randomUUID } from 'node:crypto';
const key=()=>`v1_1_synthetic_nur_pv_${randomUUID().replaceAll('-','')}`;
async function login(page:Page,apiKey:string){
 await page.clock.setFixedTime(readingDate());
 await page.goto('/app/anmelden');await page.locator('#api-key').fill(apiKey);
 await page.getByRole('button',{name:'Anmelden',exact:true}).click();await expect(page.locator('.live-age')).toBeVisible();
}
async function enterPrices(page:Page){
 await page.getByRole('link',{name:'Strompreise eintragen',exact:true}).click();
 await expect(page.getByRole('heading',{name:'Strompreise',exact:true})).toBeVisible();
 await page.locator('#imported-0').fill('0,35');await page.locator('#exported-0').fill('8,2');
 await expect(page.locator('#imported-read-0')).toHaveText('35,00 ct/kWh');
 await page.locator('.tariff-form fieldset summary').click();await page.locator('#start-0').fill('2020-01-01');
}
for(const [name,profile] of [['360',{viewport:{width:360,height:800}}],['768',{viewport:{width:768,height:1024}}],['1280',{viewport:{width:1280,height:900}}],['iphone',devices['iPhone 13']],['pixel',devices['Pixel 7']]] as const){
 test(`money F6 and new pages ${name}`,async({browser},info)=>{
  const context=await browser.newContext({...profile,locale:'de-DE',ignoreHTTPSErrors:true,reducedMotion:'reduce',extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
  const page=await context.newPage();await login(page,key());
  await expect(page.locator('#month')).toBeVisible();
  await enterPrices(page);
  for(const theme of ['light','dark'] as const){await page.emulateMedia({colorScheme:theme});
   for(const scale of [100,200]) {
    await page.addStyleTag({content:`html{font-size:${scale}%}`});
    expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
    expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
    await page.screenshot({path:info.outputPath(`prices-${theme}-${scale}.png`),fullPage:true});
   }
   await page.addStyleTag({content:'html{font-size:100%}'});
  }
  await page.getByRole('button',{name:'Speichern',exact:true}).click();
  await expect(page).toHaveURL(/\/app\/jetzt#month$/);
  await expect(page.locator('#month')).toContainText('€');
  await expect(page.locator('#month')).toBeFocused();
  await expect(page.locator('#month')).toBeInViewport();
  await expect(page.locator('#month')).toContainText('Gespeichert.');
  await page.getByRole('link',{name:'Geld',exact:true}).first().click();
  await expect(page.locator('.money-headline').first()).toContainText('€');
  await expect(page.locator('.money-months')).toContainText('€');
  for(const scale of [100,200]){
   await page.addStyleTag({content:`html{font-size:${scale}%}`});
   expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
   expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
   await page.screenshot({path:info.outputPath(`money-${scale}.png`),fullPage:true});
  }
  await page.addStyleTag({content:'html{font-size:100%}'});
  await page.getByRole('button',{name:'Euro-Werte verstehen'}).click();await expect(page.getByRole('dialog')).toContainText('nicht verlässlich');await page.keyboard.press('Escape');
  await page.getByRole('link',{name:'Mehr',exact:true}).click();
  await page.getByText('Umbenennen',{exact:true}).click();
  await page.locator('#installation-name').fill('Dachgarten');
  await page.locator('details button').click();
  await expect(page.getByText('Anlagenname gespeichert.',{exact:true})).toBeVisible();
  for(const theme of ['light','dark'] as const) for(const scale of [100,200]) {
   await page.emulateMedia({colorScheme:theme});await page.addStyleTag({content:`html{font-size:${scale}%}`});
   expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);
   expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
   await page.screenshot({path:info.outputPath(`more-${theme}-${scale}.png`),fullPage:true});
  }
  await context.close();
 });
}
test('settings survive logout, another account is isolated, prices retain input on errors',async({browser})=>{
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
 const page=await context.newPage(),owner=key();await login(page,owner);
 await enterPrices(page);
 await page.locator('#imported-0').fill('wrong');await page.getByRole('button',{name:'Speichern',exact:true}).click();
 await expect(page.getByRole('alert')).toContainText('gültiges Datum');await expect(page.locator('#imported-0')).toHaveValue('wrong');
 await page.locator('#imported-0').fill('35,5');await page.getByRole('button',{name:'Speichern',exact:true}).click();await expect(page).toHaveURL(/#month$/);
 await page.getByRole('link',{name:'Mehr',exact:true}).click();await page.getByText('Umbenennen',{exact:true}).click();await page.locator('#installation-name').fill('Dachgarten');await page.locator('details button').click();await expect(page.getByText('Anlagenname gespeichert.',{exact:true})).toBeVisible();
 await page.getByRole('button',{name:'Abmelden',exact:true}).click();await expect(page).toHaveURL(/\/app\/anmelden/);await login(page,owner);await expect(page.getByRole('heading',{name:'Dachgarten',exact:true})).toBeVisible();await expect(page.locator('#month')).toContainText('€');
 await page.getByRole('link',{name:'Mehr',exact:true}).click();await page.getByRole('button',{name:'Abmelden',exact:true}).click();await expect(page).toHaveURL(/\/app\/anmelden/);await login(page,key());
 await expect(page.locator('#month')).toContainText('Strompreise eintragen');await expect(page.locator('#main')).not.toContainText('Dachgarten');
 await page.getByRole('link',{name:'Geld',exact:true}).first().click();await page.getByRole('link',{name:'Strompreise eintragen',exact:true}).click();await page.locator('#imported-0').fill('35');
 await page.locator('.tariff-form > details').click();await page.getByRole('button',{name:'Preis hat sich geändert? Weiteren Zeitraum hinzufügen'}).click();
 await page.locator('#start-1').fill('2026-01-01');await page.locator('#imported-1').fill('40');await page.getByRole('button',{name:'Speichern',exact:true}).click();await expect(page.getByRole('alert')).toContainText('überschneiden');
 await page.locator('.tariff-form fieldset summary').first().click();await page.locator('#start-0').fill('2020-01-01');await page.locator('#end-0').fill('2026-01-01');
 await page.getByRole('button',{name:'Speichern',exact:true}).click();await expect(page).toHaveURL(/\/app\/geld$/);await expect(page.locator('.money-headline').last()).toContainText('€');
 await page.getByRole('link',{name:'Mehr',exact:true}).click();await expect(page.locator('#account-theme')).toBeVisible();
 await page.locator('#account-language').selectOption('en');await page.locator('#account-theme').selectOption('dark');
 await Promise.all([page.waitForResponse(response=>response.url().endsWith('/v1/preferences')&&response.request().method()==='PUT'&&response.status()===200),page.locator('section').last().getByRole('button',{name:'Save',exact:true}).click()]);
 await page.goto('/app/jetzt');await expect(page.getByRole('link',{name:'Now',exact:true})).toBeVisible();await expect(page.locator('.app-shell')).toHaveAttribute('data-theme','dark');
 await context.close();
});

test('existing fractional-cent rates and intraday boundaries survive editing; server errors keep input',async({browser})=>{
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});
 const page=await context.newPage();await login(page,key());
 const installations:{id:string}[]=await (await page.request.get('/v1/installations')).json();
 const path=`/v1/installations/${installations[0]!.id}/tariffs`;
 const headers={Origin:'https://127.0.0.1:18443','X-CSRF-Protection':'1'};
 const response=await page.request.put(path,{headers,data:{timezone:'Europe/Berlin',tariffs:[{start:'2026-01-01T10:15:00Z',end:null,importRate:{value:'0.35',unit:'ct/kWh'}}]}});
 expect(response.status()).toBe(200);
 await page.goto('/app/strompreise');await expect(page.locator('#imported-read-0')).toHaveText('0,35 ct/kWh');
 await page.getByRole('button',{name:'Speichern',exact:true}).click();await expect(page).toHaveURL(/\/app\/geld$/);
 const saved:{tariffs:{start:string;importRate:{value:string}}[]}=await (await page.request.get(path)).json();
 expect(saved.tariffs[0]!.start).toBe('2026-01-01T10:15:00Z');expect(saved.tariffs[0]!.importRate.value).toBe('0.35');
 await page.goto('/app/strompreise');await page.locator('#imported-0').fill('40');
 await page.route(`**${path}`,route=>route.request().method()==='PUT'?route.fulfill({status:503,contentType:'application/json',body:JSON.stringify({code:'provider_unavailable'})}):route.continue());
 await page.getByRole('button',{name:'Speichern',exact:true}).click();await expect(page.getByRole('alert')).toBeVisible();await expect(page.locator('#imported-0')).toHaveValue('40');
 await context.close();
});
