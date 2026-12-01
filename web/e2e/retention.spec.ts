import {test,expect,devices,type Page} from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import {randomUUID} from 'node:crypto';
const key=()=>`v1_1_synthetic_nur_pv_${randomUUID().replaceAll('-','')}`;
async function login(page:Page,value:string){await page.goto('/app/anmelden');await page.locator('#api-key').fill(value);await page.getByRole('button',{name:'Anmelden',exact:true}).click();await expect(page.locator('.live-age')).toBeVisible();}
async function signOut(page:Page){await page.goto('/app/mehr');await page.getByRole('button',{name:'Abmelden',exact:true}).click();await expect(page).toHaveURL(/anmelden/);}
for(const [name,profile] of [['360',{viewport:{width:360,height:800}}],['768',{viewport:{width:768,height:1024}}],['1280',{viewport:{width:1280,height:900}}],['iphone',devices['iPhone 13']],['pixel',devices['Pixel 7']]] as const){
 test(`S11 and key pages mobile, keyboard, axe ${name}`,async({browser},info)=>{
 const context=await browser.newContext({...profile,locale:'de-DE',ignoreHTTPSErrors:true,reducedMotion:'reduce',extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});const page=await context.newPage();await login(page,key());
 for(const path of ['aufbewahren','schluessel']){
 await page.goto(`/app/${path}`);await expect(page.locator('.money-page h1')).toBeVisible();
 if(path==='aufbewahren'){await expect(page.getByRole('button',{name:'Aufbewahren starten',exact:true})).toBeDisabled();await expect(page.getByRole('checkbox',{name:'Ich bin einverstanden'})).not.toBeChecked();await expect(page.locator('.retention-terms')).toContainText('60');}
 for(const theme of ['light','dark'] as const){await page.emulateMedia({colorScheme:theme});for(const scale of [100,200]){await page.addStyleTag({content:`html{font-size:${scale}%}`});expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);expect((await new AxeBuilder({page}).analyze()).violations).toEqual([]);await page.screenshot({path:info.outputPath(`${path}-${theme}-${scale}.png`),fullPage:true});}await page.addStyleTag({content:'html{font-size:100%}'});}
 }
 await context.close();
 });
}
test('F5 second login, real consent, month progress, logout keeps job, stop deletes and fences API storage',async({browser})=>{
 test.setTimeout(90000);
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});const page=await context.newPage(),owner=key();await login(page,owner);
 await expect(page.locator('.retention-offer')).toHaveCount(0);await signOut(page);await login(page,owner);await expect(page.locator('.retention-offer')).toBeVisible();await page.locator('.retention-offer').getByRole('link',{name:'Ansehen',exact:true}).click();
 await page.getByRole('checkbox',{name:'Ich bin einverstanden'}).check();await page.getByRole('button',{name:'Aufbewahren starten',exact:true}).click();await expect(page.getByText('Wir holen Ihre bisherigen Daten ab. Sie können die Seite schließen.',{exact:true})).toBeVisible();await expect(page.locator('main')).toContainText('Monate');
 await expect.poll(async()=>{const r=await page.request.get('/v1/__e2e/storage');return (await r.json()).readings as number;},{timeout:30000}).toBeGreaterThan(0);
 await page.goto('/app/mehr');await expect(page.getByText('Das Aufbewahren läuft weiter. Beenden können Sie es unter „Daten für mich aufbewahren“.')).toBeVisible();await signOut(page);
 // No active browser session. The real worker and persisted credential remain independent.
 await page.waitForTimeout(1500);await login(page,owner);
 const stored=await (await page.request.get('/v1/__e2e/storage')).json();expect(stored.credentials).toBe(1);expect(stored.jobs).toBeGreaterThan(0);
 const active=await (await page.request.get('/v1/sync-consent')).json();expect(active.enabled).toBe(true);
 await page.goto('/app/aufbewahren');await page.getByRole('button',{name:'Beenden',exact:true}).click();await expect(page.getByRole('checkbox',{name:'Gespeicherte Daten auch löschen'})).toBeChecked();await page.getByRole('button',{name:'Aufbewahren beenden',exact:true}).click();await expect(page.getByText('Ihr gespeicherter Schlüssel und Ihre aufbewahrten Messwerte sind gelöscht. Weitere Abrufe sind beendet.',{exact:true})).toBeVisible();
 for(let i=0;i<2;i++){const proof=await (await page.request.get('/v1/__e2e/storage')).json();expect(proof).toEqual({readings:0,credentials:0,jobs:0});await page.waitForTimeout(1100);}
 expect((await (await page.request.get('/v1/sync-status')).json()).state).toBe('disabled');expect((await (await page.request.get('/v1/sync-consent')).json()).enabled).toBe(false);await context.close();
});
test('refusal suppresses offers for 90 days across logins and stale preference writes',async({browser})=>{
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});const page=await context.newPage(),owner=key();await login(page,owner);await signOut(page);await login(page,owner);
 const stale=await (await page.request.get('/v1/preferences')).json();await page.locator('.retention-offer').getByRole('button',{name:'Nein danke',exact:true}).click();await expect(page.locator('.retention-offer')).toHaveCount(0);
 const prefs=await (await page.request.get('/v1/preferences')).json();expect(Date.parse(prefs.offerDeclinedUntil)-Date.now()).toBeGreaterThan(89*86400000);
 await page.request.put('/v1/preferences',{headers:{Origin:'https://127.0.0.1:18443','X-CSRF-Protection':'1'},data:stale});await signOut(page);await login(page,owner);await expect(page.locator('.retention-offer')).toHaveCount(0);
 await page.clock.setFixedTime(new Date(Date.parse(prefs.offerDeclinedUntil)-1000));await page.reload();await expect(page.locator('.live-age')).toBeVisible();await expect(page.locator('.retention-offer')).toHaveCount(0);
 await page.clock.setFixedTime(new Date(Date.parse(prefs.offerDeclinedUntil)+1000));await page.reload();await expect(page.locator('.retention-offer')).toBeVisible();await context.close();
});
test('confirmed key change rejects a foreign account and retains owner session',async({browser})=>{
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});const page=await context.newPage();await login(page,key());const before=await(await page.request.get('/v1/me')).json();
 await page.goto('/app/schluessel');await page.locator('#replacement-key').fill(key());await page.getByRole('button',{name:'Neuen Schlüssel einfügen',exact:true}).click();await expect(page.getByRole('alert')).toHaveText('Dieser Schlüssel gehört zu einem anderen Konto.');await expect(page.locator('#replacement-key')).toHaveValue('');expect((await(await page.request.get('/v1/me')).json()).account).toEqual(before.account);await context.close();
});
test('pause and expiry bands link to in-session replacement; English consent text',async({browser})=>{
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});const page=await context.newPage();await login(page,key());
 await page.route('**/v1/sync-status',async route=>{const r=await route.fetch();const body=await r.json();await route.fulfill({json:{...body,state:'paused',reason:'key_invalid'}});});
 await page.route('**/v1/sync-consent',async route=>{const r=await route.fetch();const body=await r.json();await route.fulfill({json:{...body,enabled:true}});});
 await page.route('**/v1/me',async route=>{const r=await route.fetch();const body=await r.json();await route.fulfill({json:{...body,validUntil:new Date(Date.now()+13*86400000).toISOString()}});});
 await page.goto('/app/mehr');await expect(page.locator('.retention-band')).toContainText('Aufbewahren pausiert');await expect(page.locator('.retention-band')).toContainText('Ihr Schlüssel läuft');await page.locator('.retention-band').getByRole('link').click();await expect(page.locator('#replacement-key')).toBeVisible();
 await page.unroute('**/v1/sync-consent');await page.goto('/app/mehr');await page.locator('#account-language').selectOption('en');await Promise.all([page.waitForResponse(r=>r.url().endsWith('/v1/preferences')&&r.request().method()==='PUT'&&r.status()===200),page.locator('section').last().getByRole('button',{name:'Save',exact:true}).click()]);await page.goto('/app/aufbewahren');await expect(page.locator('.retention-terms')).toContainText('We store');await context.close();
});

test('matching confirmed replacement keeps account and consent; longer observations require retention',async({browser})=>{
 const context=await browser.newContext({locale:'de-DE',ignoreHTTPSErrors:true,extraHTTPHeaders:{'X-E2E-Context':randomUUID()}});const page=await context.newPage(),owner=key().replace('nur_pv_','');await login(page,owner);
 const before=await(await page.request.get('/v1/me')).json();await page.goto('/app/aufbewahren');await page.getByRole('checkbox',{name:'Ich bin einverstanden'}).check();await page.getByRole('button',{name:'Aufbewahren starten',exact:true}).click();await expect(page.getByText('Wir holen Ihre bisherigen Daten ab. Sie können die Seite schließen.',{exact:true})).toBeVisible();
 const consent=await(await page.request.get('/v1/sync-consent')).json();await page.goto('/app/schluessel');await page.locator('#replacement-key').fill(owner+'_rotated');await page.getByRole('button',{name:'Neuen Schlüssel einfügen',exact:true}).click();await expect(page).toHaveURL(/app\/mehr$/);expect((await(await page.request.get('/v1/me')).json()).account).toEqual(before.account);
 const after=await(await page.request.get('/v1/sync-consent')).json();expect(after.enabled).toBe(true);expect(after.generation).toBe(consent.generation+1);expect(after.terms).toEqual(consent.terms);
 await page.goto('/app/jetzt');await page.getByText('Startseite anpassen',{exact:true}).click();await page.locator('#display-mode').selectOption('detailed');await expect(page.getByText('Beobachtetes Einspeisefenster ansehen',{exact:true})).toBeVisible();await page.getByText('Batterie-Beobachtungen ansehen',{exact:true}).click();await expect(page.getByRole('button',{name:'Voriger Monat',exact:true})).toBeVisible();await page.getByRole('button',{name:'Voriger Monat',exact:true}).click();await page.getByText('Beobachtetes Einspeisefenster ansehen',{exact:true}).click();await expect(page.getByText('Es liegt noch kein ausreichend belegtes Einspeisemuster vor.',{exact:true})).toBeVisible();
 await page.request.put('/v1/sync-consent',{headers:{Origin:'https://127.0.0.1:18443','X-CSRF-Protection':'1'},data:{enabled:false,deleteMeasurements:true}});await page.reload();await expect(page.getByText('Beobachtetes Einspeisefenster ansehen',{exact:true})).toHaveCount(0);await expect(page.getByRole('button',{name:'Voriger Monat',exact:true})).toHaveCount(0);await context.close();
});
