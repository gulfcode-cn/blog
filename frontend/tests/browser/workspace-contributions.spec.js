import { test, expect } from '@playwright/test'

const projectUrl = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}/project`
const snapshotPath = '/api/github/contributions'
const reposPath = '/api/github/repositories/gulfcode-cn'
test.beforeEach(async ({ page }) => {
  // Keep the displayed period fixed while allowing Vue's event timestamps to advance.
  await page.clock.install({ time: new Date('2026-11-24T10:00:00Z') })
  await page.route(`**${reposPath}`, route => route.fulfill({ json: [{
    id: 1, name: 'timeline', html_url: 'https://github.com/gulfcode-cn/timeline',
    created_at: '2026-01-01T00:00:00Z', description: null, language: null,
  }] }))
})

test('sample year exposes date and counts to hover, keyboard and touch; grid stays fixed during timeline zoom', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  await page.goto('/project')
  const graph = page.locator('.wk-contributions'), days = graph.locator('.wk-contribution-day')
  await expect(graph).toHaveAttribute('data-source', 'sample')
  await expect(graph).toContainText('视觉样例 · 非账户数据')
  await expect(days).toHaveCount(328)
  await expect(days.first()).toHaveAttribute('data-date', '2026-01-01')
  await expect(days.last()).toHaveAttribute('data-date', '2026-11-24')
  const day = days.nth(100)
  await day.hover()
  await expect(graph.locator('#contribution-detail')).toHaveText(await day.getAttribute('aria-label'))
  await day.focus(); await page.keyboard.press('l')
  await expect(days.nth(107)).toBeFocused()
  await page.keyboard.press('j'); await expect(days.nth(108)).toBeFocused()
  const before = await days.nth(120).boundingBox(), avatar = await page.locator('.wk-timeline-profile').boundingBox()
  await page.getByRole('button', { name: '放大时间轴', exact: true }).click()
  expect(await days.nth(120).boundingBox()).toEqual(before)
  expect(await page.locator('.wk-timeline-profile').boundingBox()).toEqual(avatar)
  const water = await page.locator('.wk-timeline-viewport').boundingBox()
  await page.mouse.move(water.x + 40, water.y + 40); await page.mouse.down()
  await page.mouse.move(water.x + 120, water.y + 60, { steps: 6 }); await page.mouse.up()
  expect(await days.nth(120).boundingBox()).toEqual(before)
  await days.nth(120).click()
  await expect(graph.locator('#contribution-detail')).toHaveText(await days.nth(120).getAttribute('aria-label'))
})

test('project ripple lights the water below without moving contribution cells and respects reduced motion', async ({ page }) => {
  await page.goto('/project')
  const day = page.locator('.wk-contribution-day').nth(50), glint = page.locator('.wk-contribution-glint')
  const before = await day.boundingBox()
  await page.locator('.wk-timeline-node').first().click()
  await expect(page.locator('[data-window=readme]')).toBeVisible()
  await expect.poll(() => glint.evaluate(el => el.getAnimations().length)).toBe(1)
  expect(await day.boundingBox()).toEqual(before)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await expect.poll(() => glint.evaluate(el => el.getAnimations().length)).toBe(0)
  await page.locator('[data-window=readme]').getByRole('button', { name: /^关闭/ }).click()
  await page.locator('.wk-timeline-node').first().click()
  expect(await glint.evaluate(el => el.getAnimations().length)).toBe(0)
})

test('narrow graph scrolls locally, follows keyboard selection and has no page overflow', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 740 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/project')
  const graph = page.locator('.wk-contributions'), days = graph.locator('.wk-contribution-day')
  const scroll = graph.locator('.wk-contribution-scroll')
  await days.first().focus(); await page.keyboard.press('End')
  await expect(days.last()).toBeFocused()
  expect(await scroll.evaluate(el => el.scrollLeft)).toBeGreaterThan(0)
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)

  const previousYear = graph.getByRole('button', { name: '2025', exact: true })
  await previousYear.focus()
  await page.keyboard.press('Enter')
  await expect(previousYear).toBeFocused()
  await expect(previousYear).toHaveAttribute('aria-pressed', 'true')
  await expect(days.first()).toHaveAttribute('data-date', '2025-01-01')
  await expect.poll(() => scroll.evaluate(el => el.scrollLeft)).toBe(0)
  await page.keyboard.press('Tab')
  await expect(graph.locator('.wk-contribution-day[tabindex="0"]')).toBeFocused()
  await page.keyboard.press('Home'); await expect(days.first()).toBeFocused()
  await page.locator('.wk-theme').click()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})

test('an unsigned visitor reads only the local snapshot and can visit GitHub before the first sync', async ({ page }) => {
  const requests = []
  page.on('request', req => { if (/api\/|api\.github\.com|graphql/.test(req.url())) requests.push([req.method(), req.url()]) })
  await page.route(`**${snapshotPath}`, route => route.fulfill({ json: { calendar: null, days: [] } }))
  await page.goto(projectUrl)
  const graph = page.locator('.wk-contributions')
  await expect(graph).toHaveAttribute('data-source', 'empty')
  await expect(graph).toContainText('还没有贡献快照')
  await expect(graph.locator('.wk-contribution-day')).toHaveCount(0)
  await expect(graph.getByRole('link')).toHaveAttribute('href', 'https://github.com/gulfcode-cn')
  expect(requests.sort()).toEqual([snapshotPath, reposPath].sort().map(path => ['GET', new URL(path, projectUrl).href]))
})

test('a saved snapshot switches years with separate totals, coverage and one API read', async ({ page }) => {
  let reads = 0
  await page.route(`**${snapshotPath}`, route => {
    reads++
    return route.fulfill({ json: {
      calendar: { coveredFrom: '2024-02-28', coveredThrough: '2026-11-23', syncedAt: '2026-11-24T01:30:00+08:00' },
      days: [
        { date: '2026-11-22', contributionCount: 7, contributionLevel: 'FOURTH_QUARTILE' },
        { date: '2025-11-24', contributionCount: 20, contributionLevel: 'SECOND_QUARTILE' },
        { date: '2024-02-29', contributionCount: 11, contributionLevel: 'THIRD_QUARTILE' },
      ],
    } })
  })
  await page.goto(projectUrl)
  const graph = page.locator('.wk-contributions')
  const years = graph.getByRole('group', { name: '年份', exact: true })
  const year = label => years.getByRole('button', { name: label, exact: true })
  await expect(years.getByRole('button')).toHaveText(['2026', '2025', '2024'])
  await expect(year('2026')).toHaveAttribute('aria-pressed', 'true')
  await expect(graph.locator('time')).toHaveText('2026-11-23 17:30 UTC')
  await expect(graph.locator('.wk-contribution-summary')).toContainText('2026-01-01 — 2026-11-24 · 已同步日期合计 7')
  await expect(graph.locator('[data-date="2025-11-24"]')).toHaveCount(0)
  await expect(graph.locator('[data-date="2026-11-25"]')).toHaveCount(0)
  const day = graph.locator('[data-date="2026-11-22"]')
  await expect(day).toHaveAttribute('data-level', '4')
  await day.hover()
  await expect(page.getByRole('tooltip')).toContainText('7 次贡献')
  await day.focus()
  await page.keyboard.press('j')
  await expect(page.getByRole('tooltip')).toContainText('0 次贡献')
  await page.keyboard.press('End')
  await expect(graph.locator('[data-date="2026-11-24"]')).toBeFocused()
  await expect(page.getByRole('tooltip')).toContainText('尚未同步')

  await year('2025').click()
  await expect(year('2025')).toHaveAttribute('aria-pressed', 'true')
  await expect(year('2026')).toHaveAttribute('aria-pressed', 'false')
  await expect(page.getByRole('tooltip')).toHaveCount(0)
  await expect(graph.locator('#contribution-detail')).not.toContainText('2026-11-24')
  await expect(graph.locator('.wk-contribution-summary')).toContainText('2025-01-01 — 2025-12-31 · 贡献总计 20')
  const oldDay = graph.locator('[data-date="2025-11-24"]')
  await oldDay.hover()
  await expect(page.getByRole('tooltip')).toContainText('20 次贡献')

  await year('2024').click()
  await expect(graph.locator('.wk-contribution-day')).toHaveCount(366)
  await expect(graph.locator('[data-date="2024-01-01"]')).toHaveAttribute('data-level', 'unknown')
  await expect(graph.locator('[data-date="2024-02-29"]')).toHaveAttribute('data-level', '3')
  await expect(graph.locator('.wk-contribution-summary')).toContainText('2024-01-01 — 2024-12-31 · 已同步日期合计 11')

  await year('2026').click()
  await page.locator('.wk-theme').click()
  await page.locator('.wk-language').click()
  await expect(graph.locator('.wk-contribution-summary')).toContainText('Total for synced days 7')
  expect(reads).toBe(1)
})

test('failed and malformed reads can retry, and a synced all-zero year has a grid and a total', async ({ page }) => {
  const calendar = { coveredFrom: '2025-11-25', coveredThrough: '2026-11-24', syncedAt: '2026-11-24T00:00:00Z' }
  const responses = [
    { status: 500, json: { error: 'internal_error' } },
    { json: { calendar, days: null } },
    { json: { calendar, days: [] } },
  ]
  await page.route(`**${snapshotPath}`, route => route.fulfill(responses.shift()))
  await page.goto(projectUrl)
  const graph = page.locator('.wk-contributions')
  await expect(graph.getByRole('alert')).toContainText('服务暂时无法完成请求')
  await expect(page.locator('.wk-timeline-node').first()).toBeVisible()
  await graph.getByRole('button', { name: '重试' }).click()
  await expect(graph.getByRole('alert')).toContainText('返回的数据暂时无法显示')
  await expect(graph.locator('.wk-contribution-day')).toHaveCount(0)
  await graph.getByRole('button', { name: '重试' }).click()
  await expect(graph.locator('.wk-contribution-summary')).toContainText('贡献总计 0')
  await expect(graph.locator('.wk-contribution-day[data-level="0"]')).toHaveCount(328)
  await graph.getByRole('button', { name: '2025', exact: true }).click()
  await expect(graph.locator('.wk-contribution-summary')).toContainText('已同步日期合计 0')
  await expect(graph.locator('.wk-contribution-day[data-level="0"]')).toHaveCount(37)
})

test('hover tooltip follows the pointer, stays within the viewport and disappears on leave', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 })
  await page.goto('/project')
  const day = page.locator('.wk-contribution-day').nth(100), tip = page.getByRole('tooltip')
  await day.hover({ position: { x: 2, y: 2 } })
  await expect(tip).toBeVisible()
  await expect(tip).toContainText(await day.getAttribute('data-date'))
  await expect(tip).toContainText('次贡献（样例）')
  const cell = await day.boundingBox(), first = await tip.boundingBox()
  expect(first.x).toBeCloseTo(cell.x + 16, 0)
  expect(first.y).toBeCloseTo(cell.y + 16, 0)
  await day.hover({ position: { x: 7, y: 7 } })
  await expect.poll(async () => (await tip.boundingBox()).x).toBeCloseTo(first.x + 5, 0)
  expect(await tip.evaluate(el => getComputedStyle(el).pointerEvents)).toBe('none')
  expect(await day.boundingBox()).toEqual(cell)
  await page.locator('.wk-contribution-day').last().hover()
  const edge = await tip.boundingBox()
  expect(edge.x).toBeGreaterThanOrEqual(8)
  expect(edge.x + edge.width).toBeLessThanOrEqual(1432)
  expect(edge.y + edge.height).toBeLessThanOrEqual(992)
  await page.mouse.move(20, 20)
  await expect(tip).toHaveCount(0)
  await day.focus()
  await expect(tip).toBeVisible()
  await page.keyboard.press('l')
  await expect(tip).toContainText(await page.locator('.wk-contribution-day').nth(107).getAttribute('data-date'))
  await page.locator('.wk-theme').click()
  await expect(tip).toHaveCount(0)
  await day.hover()
  await expect(tip).toBeVisible()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
})

test.describe('touch contribution details', () => {
  test.use({ hasTouch: true, viewport: { width: 390, height: 844 } })
  test('tap switches years and shows an anchored tooltip without overflowing a narrow screen', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/project')
    await page.getByRole('button', { name: '2025', exact: true }).tap()
    const day = page.locator('.wk-contribution-day').last()
    await expect(day).toHaveAttribute('data-date', '2025-12-31')
    await day.tap()
    const tip = page.getByRole('tooltip')
    await expect(tip).toBeVisible()
    await expect(tip).toContainText(await day.getAttribute('data-date'))
    const box = await tip.boundingBox()
    expect(box.x).toBeGreaterThanOrEqual(8)
    expect(box.x + box.width).toBeLessThanOrEqual(382)
    expect(box.y + box.height).toBeLessThanOrEqual(836)
    await page.locator('.wk-theme').tap()
    await expect(tip).toHaveCount(0)
  })
})
