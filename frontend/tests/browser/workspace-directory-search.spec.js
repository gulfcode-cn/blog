import { test, expect } from '@playwright/test'

test.use({ viewport: { width: 1440, height: 960 } })
const apiOrigin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`

test('shared sidebar art follows the desktop directory and takes no space on mobile', async ({ page }) => {
  const sidebar = page.locator('.wk-sidebar')
  const art = sidebar.locator('.wk-sidebar-art')
  await page.goto('/project')
  await expect(art).toBeInViewport({ ratio: 1 })
  await expect(art).toHaveAttribute('aria-hidden', 'true')
  const portrait = await art.textContent()
  const rows = portrait.split('\n')
  expect(rows).toHaveLength(33)
  expect(rows.every(line => line.length === 45)).toBe(true)

  await page.route('**/api/course-editions', route => route.fulfill({ json: [
    { id: 8, course_name: 'Long course', edition_label: '2026', source_url: 'https://example.org/course' },
  ] }))
  await page.route('**/api/course-editions/8/items', route => route.fulfill({ json: Array.from({ length: 36 }, (_, index) => ({
    id: index + 1, edition_id: 8, kind: 'lecture', title: `Lecture ${index + 1}`, status: 'not_started',
  })) }))
  await page.goto(`${apiOrigin}/learning`)
  await sidebar.getByRole('button', { name: /Long course/ }).click()
  await sidebar.getByRole('button', { name: '课程学习', exact: true }).click()
  const lastItem = sidebar.getByRole('button', { name: 'Lecture 36', exact: true })
  await expect(lastItem).toHaveCount(1)
  await expect(art).not.toBeInViewport()
  expect(await art.textContent()).toBe(portrait)
  expect(await lastItem.evaluate((item, selector) => Boolean(
    item.compareDocumentPosition(document.querySelector(selector)) & Node.DOCUMENT_POSITION_FOLLOWING,
  ), '.wk-sidebar-art')).toBe(true)
  await sidebar.evaluate(el => { el.scrollTop = el.scrollHeight })
  await expect(art).toBeInViewport({ ratio: 1 })
  await expect(sidebar.locator('.wk-sidebar-caption')).toBeInViewport()

  await page.setViewportSize({ width: 390, height: 844 })
  for (const path of [`${apiOrigin}/learning`, '/project']) {
    await page.goto(path)
    await page.getByRole('button', { name: '展开侧栏', exact: true }).click()
    await expect(sidebar).toBeInViewport()
    await expect(art).toHaveCSS('display', 'none')
    await expect(sidebar.locator('.wk-sidebar-caption')).toBeInViewport()
  }
})

test('project sidebar opens the chosen README with mouse or Enter and restores focus', async ({ page }) => {
  await page.goto('/project')
  const file = page.locator('.wk-sidebar').getByRole('button', { name: 'cs168', exact: true })
  const readme = page.locator('[data-window="readme"]')
  await file.click()
  await expect(readme.getByRole('heading', { name: 'cs168', exact: true })).toBeVisible()
  await expect(readme.locator('.wk-repo-link')).toHaveAttribute('href', 'https://github.com/gulfcode-cn/cs168')
  await readme.getByRole('button', { name: /^关闭/ }).click()
  await expect(file).toBeFocused()
  await file.press('Enter')
  await expect(readme).toBeVisible()
  await readme.getByRole('button', { name: /^最小化/ }).click()
  await expect(readme).toBeHidden()
  await file.click()
  await expect(readme).toBeVisible()
})

test('learning categories are expandable folders containing actionable learning items', async ({ page }) => {
  await page.goto('/learning')
  const sidebar = page.locator('.wk-sidebar')
  await sidebar.getByRole('button', { name: /CS168/ }).click()
  const folder = sidebar.getByRole('button', { name: '课程学习', exact: true })
  await expect(folder).toHaveAttribute('aria-expanded', 'false')
  await folder.press('l')
  await expect(folder).toHaveAttribute('aria-expanded', 'true')
  await expect(folder).toBeFocused()
  await folder.press('l')
  await expect(sidebar.getByRole('button', { name: 'Lecture 1 · Introduction', exact: true })).toBeFocused()
  await page.keyboard.press('h')
  await expect(folder).toBeFocused()
  await folder.press('h')
  await expect(folder).toHaveAttribute('aria-expanded', 'false')
  await folder.click()
  await sidebar.getByRole('button', { name: 'Lecture 2 · Layers & Encapsulation', exact: true }).click()
  await expect(page.locator('.checklist [data-item-id="2"]')).toBeFocused()
  await expect(page.locator('.checklist [data-item-id="2"]')).toHaveClass(/is-current-item/)
  for (const name of ['作业', '项目实践']) {
    await sidebar.getByRole('button', { name, exact: true }).click()
    await expect(sidebar.getByRole('button', { name, exact: true })).toHaveAttribute('aria-expanded', 'true')
  }
  await expect(sidebar.getByRole('button', { name: 'HW 1', exact: true })).toBeVisible()
  await expect(sidebar.getByRole('button', { name: /Project 1A/ })).toBeVisible()
})

test('learning search finds collapsed checklist content and Enter opens the exact item', async ({ page }) => {
  await page.goto('/learning')
  const search = page.getByRole('searchbox', { name: '搜索 learning' })
  await search.fill('ＬＡＹＥＲＳ')
  const results = page.locator('.wk-search-results')
  await expect(results.getByRole('button', { name: /Lecture 2/ })).toBeVisible()
  await expect(results.locator('li')).toHaveCount(1)
  await expect(page.locator('.course-card')).toHaveCount(1)
  await search.press('Enter')
  await expect(page.locator('.checklist [data-item-id="2"]')).toBeFocused()
  await search.fill('definitely-no-match')
  await expect(results).toContainText('0 条结果')
  await expect(results).toContainText('没有匹配的内容')
  await page.getByRole('button', { name: '清空搜索', exact: true }).click()
  await expect(search).toHaveValue('')
  await expect(search).toBeFocused()
  await expect(results).toHaveCount(0)
  await expect(page.locator('.course-card')).toHaveCount(1)
})

test('project search covers file names, dates and README content within the current page', async ({ page }) => {
  await page.goto('/project')
  const search = page.getByRole('searchbox', { name: '搜索 project' })
  const results = page.locator('.wk-search-results')
  await search.fill('transport')
  await expect(results.locator('li')).toHaveCount(1)
  await expect(page.locator('.wk-timeline-node')).toHaveCount(1)
  await results.getByRole('button', { name: /cs168/ }).click()
  await expect(page.locator('.wk-readme h2')).toHaveText('cs168')
  await page.locator('[data-window="readme"]').getByRole('button', { name: /^关闭/ }).click()
  await expect(results.getByRole('button', { name: /cs168/ })).toBeFocused()
  await search.fill('2026-06-14')
  await expect(results).toContainText('cs61b-solutions')
  await expect(results.locator('li')).toHaveCount(1)
  await search.fill('# CS61B')
  await expect(results).toContainText('CS61B-sp21-lab4')
  await expect(results.locator('li')).toHaveCount(1)
  await page.locator('.wk-section-nav [data-section="blog"]').click()
  await page.getByRole('searchbox', { name: '搜索 blog' }).fill('cs168')
  await expect(results).toContainText('0 条结果')
  await expect(results.getByRole('button')).toHaveCount(0)
})

test('checklist search reports incomplete API results and retries without fabricating matches', async ({ page }) => {
  let failing = true
  const requests = []
  page.on('request', request => { if (request.url().includes('/api/')) requests.push(request.method()) })
  await page.route('**/api/course-editions', route => route.fulfill({ json: [{ id: 8, course_name: 'Search course', edition_label: '2026', source_url: 'https://example.org/course' }] }))
  await page.route('**/api/course-editions/8/items', route => route.fulfill(failing ? { status: 500, json: { error: 'internal_error' } } : { json: [{ id: 81, edition_id: 8, kind: 'lecture', title: 'Hidden routing lesson', status: 'not_started' }] }))
  await page.goto(`${apiOrigin}/learning`)
  await page.getByRole('searchbox').fill('routing')
  const results = page.locator('.wk-search-results')
  await expect(results.getByRole('alert')).toContainText('结果不完整')
  await expect(results).not.toContainText('没有匹配的内容')
  failing = false
  await results.getByRole('button', { name: '重试', exact: true }).click()
  await expect(results.getByRole('alert')).toHaveCount(0)
  await results.getByRole('button', { name: /Hidden routing lesson/ }).click()
  await expect(page.locator('.checklist [data-item-id="81"]')).toBeFocused()
  expect(requests.every(method => method === 'GET')).toBe(true)
})

test('mobile sidebar selection opens the README and returns focus to the drawer handle', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/project')
  await page.getByRole('button', { name: '展开侧栏', exact: true }).click()
  await page.locator('.wk-sidebar').getByRole('button', { name: 'cs168', exact: true }).click()
  await expect(page.locator('.wk-readme h2')).toHaveText('cs168')
  await page.locator('[data-window="readme"]').getByRole('button', { name: /^关闭/ }).click()
  await expect(page.getByRole('button', { name: '展开侧栏', exact: true })).toBeFocused()
})

test('searching and retrying a batch read at most three checklists at once', async ({ page }) => {
  const courses = Array.from({ length: 7 }, (_, i) => ({
    id: i + 1, course_name: 'Course ' + (i + 1), edition_label: '2026', source_url: 'https://example.org/course',
  }))
  await page.route('**/api/course-editions', route => route.fulfill({ json: courses }))
  let held = [], completed = 0, peak = 0, succeeds = false
  await page.route('**/api/course-editions/*/items', async route => {
    await new Promise(resolve => { held.push(resolve); peak = Math.max(peak, held.length) })
    await route.fulfill(succeeds ? { json: [] } : { status: 500, json: { error: 'internal_error' } })
    completed++
  })
  async function release(count) {
    await expect.poll(() => held.length).toBe(count)
    const batch = held
    held = []
    batch.forEach(resolve => resolve())
  }
  await page.goto(apiOrigin + '/learning')
  const input = page.getByRole('searchbox'), results = page.locator('.wk-search-results')
  await input.fill('first query')
  await expect.poll(() => held.length).toBe(3)
  await input.fill('latest query')
  for (const count of [3, 3, 1]) await release(count)
  await expect.poll(() => completed).toBe(7)
  await expect(results.getByRole('alert')).toBeVisible()
  succeeds = true
  await results.getByRole('button', { name: '重试' }).click()
  for (const count of [3, 3, 1]) await release(count)
  await expect(results.getByRole('alert')).toHaveCount(0)
  await expect(results).toContainText('没有匹配的内容')
  expect(completed).toBe(14)
  expect(peak).toBe(3)
})
