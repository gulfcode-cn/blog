import { test, expect } from '@playwright/test'

const origin = 'http://127.0.0.1:' + (process.env.PLAYWRIGHT_API_PORT || '5174')
const site = { name: '纸船日志', url: 'https://paper.example/', icon_url: null }

async function visitFriends(page, sites = [site]) {
  await page.route('**/api/friends', route => route.fulfill({ json: sites }))
  const context = page.context()
  await context.route(site.url, route => route.fulfill({ contentType: 'text/html', body: site.name }))
  await page.goto(origin + '/friend')
}

test('drag leaves a wake without repelling text or visiting the site, then the card opens at the edge', async ({ page, context }) => {
  await visitFriends(page)
  const water = page.locator('.wk-friend-water canvas')
  const card = page.locator('.wk-friend-card')
  const icon = card.locator('.wk-friend-icon')
  await expect(water).toBeVisible()
  const area = await water.boundingBox()
  const frame = () => water.evaluate(canvas => canvas.toDataURL())
  const still = await frame()
  const atRest = () => expect.poll(async () => await frame() === still)
  const avatar = await icon.boundingBox()
  const x = avatar.x + avatar.width / 2, y = avatar.y + avatar.height / 2
  await page.mouse.move(x, y)
  await expect.poll(async () => (await card.boundingBox()).width).toBeGreaterThan(200)
  await atRest().toBe(false)
  await page.mouse.down()
  // 拖动刚越过阈值、第一圈尾波出现前，头像周围的字符就应该回到原位。
  await page.mouse.move(x + 12, y)
  await atRest().toBe(true)
  await page.mouse.move(area.x + area.width - 8, y, { steps: 16 })
  await atRest().toBe(false)
  await atRest().toBe(true)
  await page.mouse.up()
  await atRest().toBe(false)
  await atRest().toBe(true)
  expect(context.pages()).toHaveLength(1)
  await page.mouse.move(area.x + area.width / 3, y)
  await atRest().toBe(false)

  const moved = await icon.boundingBox()
  expect(moved.x).toBeGreaterThan(area.x + area.width * .75)
  await page.mouse.move(moved.x + moved.width / 2, moved.y + moved.height / 2)
  await expect.poll(async () => (await card.boundingBox()).width).toBeGreaterThan(200)
  const edge = await card.boundingBox()
  expect(edge.x + edge.width).toBeLessThanOrEqual(area.x + area.width)
  const [popup] = await Promise.all([page.waitForEvent('popup'), card.click()])
  await expect(popup).toHaveURL(site.url)
  expect(await popup.evaluate(() => window.opener)).toBeNull()
  await expect(page).toHaveURL(origin + '/friend')
})

test('narrow screens keep the original list and the directory still opens the card after resizing', async ({ page }) => {
  await visitFriends(page)
  const water = page.locator('.wk-friend-water canvas')
  const card = page.locator('.wk-friend-card')
  await expect(water).toBeVisible()
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(water).toHaveCount(0)
  await expect(page.locator('.wk-friends .wk-friend-info bdi')).toHaveText(site.name)
  await expect(card).toHaveAttribute('href', site.url)
  await expect(page.getByRole('button', { name: '申请友链', exact: true })).toBeVisible()
  await page.setViewportSize({ width: 1360, height: 850 })
  await expect(water).toBeVisible()
  await page.locator('.wk-tree').getByRole('button', { name: site.name }).click()
  await expect(card).toBeFocused()
  await expect(page.locator('.wk-tree [aria-current="true"]')).toHaveText(site.name)
  await expect.poll(async () => (await card.boundingBox()).width).toBeGreaterThan(200)
})

test('reduced motion keeps multiple avatars accessible and Escape cancels a drag without leaving Friend', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  const others = Array.from({ length: 7 }, (_, i) => ({ ...site, name: 'Lab ' + i, url: `https://lab${i}.example/` }))
  await visitFriends(page, [site, ...others])
  const icons = page.locator('.wk-friend-icon')
  await expect(icons).toHaveCount(8)
  const centers = () => icons.evaluateAll(items => items.map(el => {
    const box = el.getBoundingClientRect()
    return [box.x + box.width / 2, box.y + box.height / 2]
  }))
  const points = await centers()
  for (const [i, [x, y]] of points.entries()) {
    for (const [a, b] of points.slice(i + 1)) expect(Math.hypot(a - x, b - y)).toBeGreaterThan(70)
  }
  const frame = () => page.locator('.wk-friend-water canvas').evaluate(el => el.toDataURL())
  const still = await frame()
  await page.mouse.move(...points[0])
  await page.mouse.down()
  await page.mouse.move(...points[1], { steps: 8 })
  await expect.poll(async () => (await centers())[0]).toEqual(points[1])
  await page.keyboard.press('Escape')
  await page.mouse.up()
  await expect.poll(centers).toEqual(points)
  expect(await frame() === still).toBe(true)
  await expect(page).toHaveURL(origin + '/friend')
  const first = page.locator('.wk-friend-card').first()
  await first.focus()
  const [popup] = await Promise.all([page.waitForEvent('popup'), first.press('Enter')])
  await expect(popup).toHaveURL(site.url)
})

test.describe('touch without hover', () => {
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 844, height: 390 } })
  test('landscape phones keep a tappable list', async ({ page }) => {
    await visitFriends(page)
    const card = page.locator('.wk-friends .wk-friend-card')
    await expect(card).toBeVisible()
    await expect(page.locator('.wk-friend-water canvas')).toHaveCount(0)
    const [popup] = await Promise.all([page.waitForEvent('popup'), card.tap()])
    await expect(popup).toHaveURL(site.url)
  })
})
