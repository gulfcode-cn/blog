import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
async function fixture(page) {
  const items = [
    { id: 1, edition_id: 1, kind: 'lecture', title: 'Retained lecture', status: 'completed', position: 0, is_outdated: true },
    { id: 2, edition_id: 1, kind: 'lecture', title: 'Current lecture', status: 'not_started', position: 1, is_outdated: false },
  ]
  await page.route('**/api/**', async route => {
    const path = new URL(route.request().url()).pathname
    if (path === '/api/course-editions') return route.fulfill({ json: [{ id: 1, course_name: 'CS168', edition_label: 'Spring 2025', source_url: 'https://example.com/course' }] })
    if (path === '/api/course-editions/1/items') return route.fulfill({ json: items })
    if (path === '/api/admin/session') return route.fulfill({ json: { authenticated: true } })
    if (path === '/api/learning-items/1/status') {
      expect(route.request().method()).toBe('PATCH')
      const body = route.request().postDataJSON()
      expect(Object.keys(body)).toEqual(['status'])
      items[0].status = body.status
      return route.fulfill({ json: { status: body.status } })
    }
    throw new Error(`Unexpected request ${path}`)
  })
  return items
}

for (const [theme, width] of [['light', 1440], ['dark', 1440], ['dark', 390]]) {
  test(`outdated items remain visible in ${theme} at ${width}px`, async ({ page }, testInfo) => {
    await page.setViewportSize({ width, height: 960 })
    await page.addInitScript(theme => {
      localStorage.setItem('gulfcode-theme', theme)
      localStorage.setItem('gulfcode-language', 'en')
    }, theme)
    const items = await fixture(page)
    await page.goto(`${origin}/learning`)
    await page.getByRole('button', { name: 'Open checklist' }).click()
    const old = page.locator('.checklist [data-item-id="1"]')
    await expect(old.locator('.outdated-badge')).toHaveText('Outdated')
    await expect(old.locator('.status-badge')).toHaveText('Completed')
    await expect(page.locator('.checklist [data-item-id="2"] .outdated-badge')).toHaveCount(0)
    expect(await page.locator('.item-list li').evaluateAll(nodes => nodes.map(node => node.dataset.itemId))).toEqual(['1', '2'])
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
    await old.scrollIntoViewIfNeeded()
    await page.screenshot({ path: testInfo.outputPath(`outdated-${theme}-${width}.png`), fullPage: true })
    if (width > 600) {
      const sidebar = page.locator('.wk-sidebar')
      await sidebar.getByRole('button', { name: /CS168/ }).click()
      await sidebar.getByRole('button', { name: 'Lectures', exact: true }).click()
      const leaf = sidebar.locator('[data-learning-item="1"]')
      await expect(leaf.locator('.outdated-badge')).toHaveText('Outdated')
      await leaf.press('Enter')
      await expect(old).toBeFocused()
      const search = page.getByRole('searchbox')
      await search.fill('outdated')
      await expect(page.locator('.wk-search-results [data-result-type="item"]')).toHaveCount(1)
      await expect(page.locator('.wk-search-results .outdated-badge')).toHaveText('Outdated')
    }
    // Simulate the next successful reimport; a fresh GET must remove the label.
    items[0].is_outdated = false
    await page.goto(`${origin}/learning`)
    await page.getByRole('button', { name: 'Open checklist' }).click()
    await expect(old.locator('.outdated-badge')).toHaveCount(0)
    await expect(old.locator('.status-badge')).toHaveText('Completed')
  })
}

test('admin status edits preserve the outdated label in shared state and after reload', async ({ page }) => {
  await fixture(page)
  await page.goto(`${origin}/studio/progress`)
  const row = page.getByRole('group', { name: 'Retained lecture', exact: true })
  await expect(row.locator('.outdated-badge')).toHaveText('已过时')
  await row.getByRole('combobox').selectOption('in_progress')
  await row.getByRole('button', { name: '保存', exact: true }).click()
  await expect(row.getByRole('status')).toHaveText('已保存')
  await expect(row.locator('.outdated-badge')).toHaveText('已过时')
  await page.locator('a[href="/learning"]').first().click()
  await page.getByRole('button', { name: '展开学习清单' }).click()
  await expect(page.locator('[data-item-id="1"] .outdated-badge')).toHaveText('已过时')
  await expect(page.locator('[data-item-id="1"] .status-badge')).toHaveText('进行中')
  await page.goto(`${origin}/studio/progress`)
  await expect(row.getByRole('combobox')).toHaveValue('in_progress')
  await expect(row.locator('.outdated-badge')).toHaveText('已过时')
})
