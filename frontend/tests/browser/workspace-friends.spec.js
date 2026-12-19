import { test, expect } from '@playwright/test'

const origin = 'http://127.0.0.1:' + (process.env.PLAYWRIGHT_API_PORT || '5174')
const paper = { name: '纸船日志', url: 'https://Paper.example:443/博客/', icon_url: 'https://cdn.example/missing.png' }
const lab = { name: 'Tiny Lab', url: 'https://lab.example/', icon_url: null }

test('one public read feeds the cards, directory, count and search, including safe icon fallback', async ({ page }) => {
  let reads = 0, rows = [paper, lab, { ...lab, name: '<img src=x>', url: 'https://html.example' }]
  await page.route('**/api/friends', route => {
    expect(route.request().method()).toBe('GET')
    reads++
    return route.fulfill({ json: rows })
  })
  await page.route(paper.icon_url, route => {
    expect(route.request().headers().referer).toBeUndefined()
    return route.abort()
  })
  const icon = 'https://cdn.example/avatar.png'
  await page.route(icon, route => route.fulfill({ path: 'public/avatar.png' }))
  await page.goto(origin + '/friend')
  const cards = page.locator('.wk-friend-card')
  const count = page.locator('.wk-count')
  const tree = page.locator('.wk-tree')
  await expect(count).toHaveText('3 个站点')
  await expect(cards.locator('bdi')).toHaveText(rows.map(row => row.name))
  await expect(tree.getByRole('button')).toHaveText(rows.map(row => row.name))
  await expect(cards.locator('img')).toHaveCount(0)
  await expect(cards.first().locator('.wk-friend-icon')).toHaveText('纸')
  await expect(cards.first()).toHaveAttribute('href', paper.url)
  await expect(cards.first()).toHaveAttribute('rel', 'noopener noreferrer')
  await expect(cards.first()).toHaveAttribute('target', '_blank')
  await tree.getByRole('button', { name: lab.name }).click()
  await expect(cards.nth(1)).toBeFocused()
  const search = page.getByRole('searchbox')
  await search.fill('纸船 PAPER.example')
  await expect(cards).toHaveCount(1)
  await expect(count).toHaveText('1 个站点')
  await expect(page.locator('[data-result-type="friend"]')).toContainText(paper.url)
  await search.press('Enter')
  await expect(cards.first()).toBeFocused()
  expect(reads).toBe(1)
  await page.locator('.wk-section-nav [data-section="blog"]').click()
  rows = [{ ...lab, icon_url: icon }]
  await page.locator('.wk-section-nav [data-section="friend"]').click()
  await expect(page.locator('.wk-friend-content')).toContainText('没有匹配')
  await expect(cards).toHaveCount(0)
  await expect(page.locator('.wk-search-results')).not.toContainText(paper.name)
  await search.clear()
  await expect(tree.getByRole('button')).toHaveText([lab.name])
  await expect(cards).toHaveCount(1)
  await expect(cards.locator('img')).toHaveAttribute('referrerpolicy', 'no-referrer')
  await expect.poll(() => cards.locator('img').evaluate(image => image.naturalWidth)).toBeGreaterThan(0)
  await page.locator('.wk-language').click()
  await expect(count).toHaveText('1 site')
  await page.getByRole('button', { name: 'Open Mail' }).click()
  await expect(page.getByRole('dialog', { name: 'contact' })).toBeVisible()
  expect(reads).toBe(2)
})

test('waiting, failure, an invalid response, a search miss and an empty public list are distinct', async ({ page }) => {
  let release
  const waiting = new Promise(resolve => { release = resolve })
  let response = { status: 500, json: { error: 'internal_error' } }
  await page.route('**/api/friends', async route => {
    await waiting
    await route.fulfill(response)
  })
  await page.goto(origin + '/friend')
  const main = page.locator('.wk-friend-content')
  await expect(main.locator('.spinner')).toBeVisible()
  await expect(main.locator('.wk-count')).toHaveCount(0)
  await page.getByRole('searchbox').fill('test')
  release()
  await expect(main.getByRole('alert')).toContainText('暂时无法读取')
  await expect(main).not.toContainText('暂无友链')
  const results = page.locator('.wk-search-results')
  await expect(results.getByRole('alert')).toContainText('结果不完整')
  await expect(results).not.toContainText('0 条结果')
  response = { json: [{ ...lab, status: 'disabled' }] }
  await results.getByRole('button', { name: '重试' }).click()
  await expect(main.getByRole('alert')).toContainText('返回的数据')
  response = { json: [] }
  await main.getByRole('button', { name: '重试' }).click()
  await expect(main).toContainText('没有匹配')
  await page.getByRole('searchbox').clear()
  await expect(main).toContainText('暂无友链')
  await expect(main.locator('.wk-count')).toHaveText('0 个站点')
  await expect(page.getByTestId('island-stage')).toBeVisible()
})

test('phone directory focuses long names, a background refresh keeps focus and removes hidden cards', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 700 })
  let rows = Array.from({ length: 15 }, (_, i) => ({ ...lab, name: 'X'.repeat(27) + i, url: lab.url + 'a'.repeat(100) + i }))
  await page.route('**/api/friends', route => route.fulfill({ json: rows }))
  await page.goto(origin + '/friend')
  await page.locator('.wk-drawer-toggle').click()
  await page.locator('.wk-tree button').last().click()
  const last = page.locator('.wk-friend-card').last()
  await expect(last).toBeFocused()
  await expect(last).toBeInViewport()
  await expect(page.locator('.wk-drawer-toggle')).toHaveAttribute('aria-expanded', 'false')
  const refresh = async () => {
    const read = page.waitForResponse('**/api/friends')
    await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
    await (await read).finished()
  }
  await refresh()
  await expect(last).toBeFocused()
  await expect(last).toBeInViewport()
  expect(await page.locator('.wk-content-surface').evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true)
  rows = []
  await refresh()
  await expect(page.locator('.wk-count')).toHaveText('0 个站点')
  await expect(page.locator('.wk-friend-card, .wk-tree button')).toHaveCount(0)
})
