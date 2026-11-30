import { test, expect, devices } from '@playwright/test'

const forbidden = /kostenlos|werbefrei|\bfree\b|ad-free|entwicklung|development|folgt|coming soon|geplant|planned|\bbeta\b|entwurf|draft|\[|kein tracking|no tracking/i

test('landing, language, legal content and login redirect', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/')
  for (const locale of ['de', 'en']) {
    await page.locator('#language').selectOption(locale)
    await expect(page.locator('html')).toHaveAttribute('lang', locale)
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(locale === 'de' ? 'Ihre Solaranlage. Verständlich.' : 'Your solar system. Made clear.')
    await expect(page.locator('a[href="/app/login"]')).toHaveCount(0)
    expect(await page.locator('body').innerText()).not.toMatch(forbidden)
    expect(await page.title()).not.toMatch(forbidden)
    expect(await page.locator('meta[name="description"]').getAttribute('content')).not.toMatch(forbidden)
    await expect(page.locator('main article h3')).toHaveText(locale === 'de' ? ['Jetzt', 'Verlauf', 'Batterie', 'Geld'] : ['Now', 'History', 'Battery', 'Money'])
    for (const route of ['/impressum', '/datenschutz']) {
      await page.locator(`footer a[href="${route}"]`).click()
      await expect(page.locator('main')).toContainText('Leon Nonnast')
      await expect(page.locator('main')).toContainText('Kreuzweg 3')
      await expect(page.locator('main')).toContainText('27798 Hude')
      await expect(page.locator('main')).toContainText('moin(at)nonnast(dot)dev')
      expect(await page.locator('body').innerText()).not.toMatch(forbidden)
      if (route === '/datenschutz') {
        await expect(page.locator('main')).toContainText('Railway Corporation')
        await expect(page.locator('main')).toContainText('6')
        await expect(page.locator('main a[href="https://railway.com/legal/dpa"]')).toBeVisible()
      }
    }
    await page.locator('header a').click()
  }
  await page.goto('/app/login')
  await expect(page).toHaveURL('/')
  await expect(page.locator('input')).toHaveCount(0)
  expect(errors).toEqual([])
})

test('reduced motion, dark mobile, local assets and no API requests', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce', colorScheme: 'dark' })
  await page.setViewportSize({ width: 360, height: 800 })
  const requests: string[] = []
  page.on('request', request => requests.push(request.url()))
  for (const route of ['/', '/impressum', '/datenschutz']) {
    await page.goto(route)
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await page.getByRole('contentinfo').scrollIntoViewIfNeeded()
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  }
  expect(requests.every(url => url.startsWith('http://127.0.0.1:18080/'))).toBe(true)
  expect(requests.some(url => /\/v1\/|gsap-|ScrollTrigger-|animation-/.test(url))).toBe(false)
  expect(await page.context().cookies()).toEqual([])
})

for (const profile of ['iPhone 13', 'Pixel 7']) {
  test.describe(profile, () => {
    const device = devices[profile]
    test.use({ viewport: device.viewport, userAgent: device.userAgent, deviceScaleFactor: device.deviceScaleFactor, isMobile: device.isMobile, hasTouch: device.hasTouch, reducedMotion: 'reduce' })
    test('public pages support touch and fit the screen', async ({ page }, testInfo) => {
      for (const locale of ['de', 'en']) {
        for (const route of ['/', '/impressum', '/datenschutz']) {
          await page.goto(route)
          await page.locator('#language').selectOption(locale)
          await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
          await page.getByRole('contentinfo').scrollIntoViewIfNeeded()
          expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
          for (const target of await page.locator('footer a, footer select, header a, .button').all()) {
            const box = await target.boundingBox()
            expect(box?.height).toBeGreaterThanOrEqual(48)
          }
          await page.screenshot({ path: testInfo.outputPath(`${locale}-${route.replaceAll('/', '') || 'landing'}.png`), fullPage: true })
        }
      }
    })
  })
}

for (const width of [360, 768, 1280]) {
  test(`layout screenshots at ${width}px`, async ({ page }, testInfo) => {
    await page.setViewportSize({ width, height: 900 })
    // Keep all content visible for deterministic full-page visual inspection.
    await page.emulateMedia({ reducedMotion: 'reduce' })
    for (const route of ['/', '/impressum', '/datenschutz']) {
      await page.goto(route)
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: testInfo.outputPath(`${route.replaceAll('/', '') || 'landing'}.png`), fullPage: true })
    }
  })
}
