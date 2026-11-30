import { test, expect, devices } from '@playwright/test'

test('public pages and language switch expose sign-in', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Ihre Solaranlage. Verständlich.')
  await expect(page).toHaveTitle('Energy Dashboard – Ihre Solaranlage verständlich')
  await expect(page.locator('meta[name="description"]')).toHaveAttribute('content', 'Energy Dashboard – Ihre Solaranlage verständlich')
  await expect(page.locator('a[href="/app/anmelden"]')).toHaveCount(1)
  await page.getByRole('combobox', { name: 'Sprache' }).selectOption('en')
  await expect(page.locator('html')).toHaveAttribute('lang', 'en')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Your solar system. Made clear.')
  for (const [name, title] of [['Legal notice', 'Operator'], ['Privacy', 'Controller']]) {
    await page.getByRole('contentinfo').getByRole('link', { name, exact: true }).click()
    await expect(page.getByRole('heading', { name: title, exact: true })).toBeVisible()
    await expect(page.locator('main')).toContainText('moin(at)nonnast(dot)dev')
  }
  expect(errors).toEqual([])
})

const profiles = [
  { name: '360', viewport: { width: 360, height: 800 } },
  { name: '768', viewport: { width: 768, height: 1024 } },
  { name: '1280', viewport: { width: 1280, height: 900 } },
  { name: 'iphone', ...devices['iPhone 13'], defaultBrowserType: undefined },
  { name: 'pixel', ...devices['Pixel 7'], defaultBrowserType: undefined },
]
for (const profile of profiles) {
  test(`public pages layout ${profile.name}`, async ({ browser }, testInfo) => {
    const context = await browser.newContext({ ...profile, locale: 'de-DE', reducedMotion: 'reduce', ignoreHTTPSErrors: true })
    const page = await context.newPage()
    const requests: string[] = []
    page.on('request', request => requests.push(request.url()))
    for (const locale of ['de', 'en']) {
      for (const path of ['/', '/app/login', '/impressum', '/datenschutz']) {
        const requestStart = requests.length
        await page.goto(path)
        await page.locator('#language').selectOption(locale)
        await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
        if (path !== '/app/login') await expect(page.locator('form, input')).toHaveCount(0)
        const apiRequests = requests.slice(requestStart).filter(url => url.includes('/v1/'))
        if (path === '/app/login') expect(apiRequests.every(url => url.endsWith('/v1/me'))).toBe(true)
        else expect(apiRequests).toEqual([])
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
        const targets = await page.locator('header a:visible, select:visible, footer a:visible, .button:visible, .text-link:visible, main li a:visible').evaluateAll(nodes => nodes.map(node => node.getBoundingClientRect().height))
        expect(targets.every(height => height >= 48)).toBe(true)
        await page.screenshot({ path: testInfo.outputPath(`${locale}-${path.replaceAll('/', '_') || 'home'}.png`), fullPage: true })
      }
    }
    await page.emulateMedia({ colorScheme: 'dark' })
    await page.goto('/')
    await page.screenshot({ path: testInfo.outputPath('dark.png'), fullPage: true })
    expect(requests.every(url => url.startsWith('https://127.0.0.1:18443/'))).toBe(true)
    expect(requests.some(url => /gsap-|ScrollTrigger-|animation-/.test(url))).toBe(false)
    expect(await context.cookies()).toEqual([])
    await context.close()
  })
}
