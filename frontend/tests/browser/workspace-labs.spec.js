import { test, expect } from '@playwright/test'

const origin = `http://127.0.0.1:${process.env.PLAYWRIGHT_API_PORT || '5174'}`
const course = { id: 8, course_name: 'Lab layout sample', edition_label: 'Example', source_url: 'https://example.org/course' }
const sampleItems = () => ['lecture', 'lab', 'homework', 'project'].map((kind, index) => ({
  id: 81 + index, edition_id: 8, kind, title: kind === 'lab' ? 'Lab 1 · Debugging' : `Example ${kind}`,
  status: 'not_started', position: index,
}))

async function mockCourse(page, items) {
  await page.route('**/api/course-editions', route => route.fulfill({ json: [course] }))
  await page.route('**/api/course-editions/8/items', route => route.fulfill({ json: items }))
}

test('labs have their own column, searchable items and keyboard-accessible directory', async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 1440, height: 960 })
  await mockCourse(page, sampleItems())
  await page.goto(`${origin}/learning`)
  const sidebar = page.locator('.wk-sidebar')
  await sidebar.getByRole('button', { name: /Lab layout sample/ }).click()
  await expect(page.locator('.checklist .item-group')).toHaveCount(4)
  const rects = await page.locator('.checklist .item-group').evaluateAll(nodes => nodes.map(node => ({ kind: node.dataset.kind, x: node.getBoundingClientRect().x, y: node.getBoundingClientRect().y })))
  expect(rects.map(rect => rect.kind)).toEqual(['lecture', 'lab', 'homework', 'project'])
  expect(rects.every(rect => Math.abs(rect.y - rects[0].y) < 2)).toBe(true)
  expect(rects.every((rect, index) => !index || rect.x > rects[index - 1].x)).toBe(true)
  const folder = sidebar.getByRole('button', { name: '实验', exact: true })
  await folder.press('l')
  await folder.press('l')
  const leaf = sidebar.getByRole('button', { name: 'Lab 1 · Debugging', exact: true })
  await expect(leaf).toBeFocused()
  await leaf.press('Enter')
  await expect(page.locator('[data-item-id="82"]')).toBeFocused()
  // The CI image lacks CJK fonts; capture readable English previews after testing Chinese controls.
  await page.getByRole('button', { name: '切换到英文', exact: true }).click()
  await expect(page.locator('[data-kind="lab"] h4')).toContainText('Labs')
  await page.screenshot({ path: testInfo.outputPath('labs-desktop.png') })
  await page.getByRole('button', { name: 'Switch to Chinese', exact: true }).click()
  const search = page.getByRole('searchbox')
  for (const query of ['labs', '实验', 'Debugging']) {
    await search.fill(query)
    await expect(page.locator('.wk-search-results').getByRole('button', { name: /Lab 1 · Debugging/ })).toBeVisible()
  }
  await search.press('Enter')
  await expect(page.locator('[data-item-id="82"]')).toBeFocused()
  await search.fill('')
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByRole('button', { name: '收起侧栏', exact: true }).click()
  await expect.poll(() => page.locator('.wk-sidebar-slot').evaluate(node => node.getBoundingClientRect().width)).toBeLessThan(1)
  await page.getByRole('button', { name: '切换到英文', exact: true }).click()
  await page.locator('[data-item-id="82"]').scrollIntoViewIfNeeded()
  await page.locator('[data-item-id="82"]').focus()
  await expect(page.locator('[data-item-id="82"]')).toBeInViewport()
  expect(await page.locator('.course-summary').evaluate(node => node.getBoundingClientRect().width)).toBeGreaterThan(170)
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true)
  await page.screenshot({ path: testInfo.outputPath('labs-mobile.png') })
})

test('courses without labs omit the optional column and directory folder', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 960 })
  await mockCourse(page, sampleItems().filter(item => item.kind !== 'lab'))
  await page.goto(`${origin}/learning`)
  await page.locator('.wk-sidebar').getByRole('button', { name: /Lab layout sample/ }).click()
  await expect(page.locator('.checklist .item-group')).toHaveCount(3)
  await expect(page.locator('[data-kind="lab"], [data-folder="lab"]')).toHaveCount(0)
})

test('learning item links open their own resources while directory and search locate the checklist', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 960 })
  const labUrl = 'https://example.org/resources/debugging?edition=8#setup'
  const projectUrl = 'https://example.org/resources/project/'
  const sourceUrls = ['', labUrl, 'javascript:alert(1)', projectUrl]
  await mockCourse(page, sampleItems().map((item, index) => ({ ...item, source_url: sourceUrls[index] })))
  await page.context().route('https://example.org/resources/**', route => route.fulfill({ body: 'Course resource' }))
  await page.goto(`${origin}/learning`)

  const sidebar = page.locator('.wk-sidebar')
  const checklist = page.locator('.checklist')
  const labRow = checklist.locator('[data-item-id="82"]')
  await sidebar.getByRole('button', { name: /Lab layout sample/ }).click()
  await sidebar.getByRole('button', { name: '实验', exact: true }).click()
  await sidebar.getByRole('button', { name: 'Lab 1 · Debugging', exact: true }).click()
  await expect(labRow).toHaveClass(/is-current-item/)
  await expect(labRow.getByRole('link')).toBeFocused()
  const search = page.getByRole('searchbox')
  await search.fill('Example project')
  await page.locator('.wk-search-results').getByRole('button', { name: /Example project/ }).click()
  const projectRow = checklist.locator('[data-item-id="84"]')
  await expect(projectRow).toHaveClass(/is-current-item/)
  await expect(projectRow.getByRole('link')).toBeFocused()
  await expect(page).toHaveURL(`${origin}/learning`)
  expect(page.context().pages()).toHaveLength(1)
  await search.fill('')

  const lab = labRow.getByRole('link', { name: /Lab 1 · Debugging/ })
  const project = projectRow.getByRole('link', { name: /Example project/ })
  for (const [link, url] of [[lab, labUrl], [project, projectUrl]]) {
    await expect(link).toHaveAttribute('href', url)
    await expect(link).toHaveAttribute('target', '_blank')
    await expect(link).toHaveAttribute('rel', /\bnoopener\b/)
  }
  for (const [id, title] of [[81, 'Example lecture'], [83, 'Example homework']]) {
    const row = checklist.locator(`[data-item-id="${id}"]`)
    await expect(row.getByText(title)).toBeVisible()
    await expect(row.getByRole('link')).toHaveCount(0)
  }

  const [labPage] = await Promise.all([page.waitForEvent('popup'), lab.press('Enter')])
  await expect(labPage).toHaveURL(labUrl)
  expect(await labPage.evaluate(() => window.opener)).toBeNull()
  await labPage.close()
  const [projectPage] = await Promise.all([page.waitForEvent('popup'), project.click()])
  await expect(projectPage).toHaveURL(projectUrl)
  await expect(page).toHaveURL(`${origin}/learning`)
})

test('admin can save a lab status and the public checklist reads it back', async ({ page }) => {
  const items = sampleItems().filter(item => item.kind === 'lab')
  await mockCourse(page, items)
  await page.route('**/api/admin/session', route => route.fulfill({ json: { authenticated: true } }))
  let writes = 0
  await page.route('**/api/learning-items/82/status', route => {
    expect(route.request().method()).toBe('PATCH')
    expect(route.request().postDataJSON()).toEqual({ status: 'completed' })
    writes++
    items[0].status = 'completed'
    return route.fulfill({ json: { status: 'completed' } })
  })
  await page.goto(`${origin}/studio/progress`)
  const row = page.getByRole('group', { name: 'Lab 1 · Debugging', exact: true })
  await expect(page.getByRole('heading', { name: '实验', exact: true })).toBeVisible()
  await row.getByRole('combobox').selectOption('completed')
  await row.getByRole('button', { name: '保存', exact: true }).click()
  await expect(row.getByRole('status')).toHaveText('已保存')
  expect(writes).toBe(1)
  await page.goto(`${origin}/learning`)
  await page.getByRole('button', { name: '展开学习清单' }).click()
  await expect(page.locator('[data-kind="lab"]')).toContainText('已完成')
})

test('mock import preview counts labs and exposes the lab type in its editor', async ({ page }) => {
  await page.goto('/studio/import')
  await page.locator('input[type="file"]').setInputFiles({ name: 'lab-example.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify({
    format_version: 1, course_name: 'Lab example', edition_label: 'Example', source_url: 'https://example.org/labs', groups: [], review_notes: [],
    items: [{ key: 'lab-1', kind: 'lab', title: 'Example lab', source_url: 'https://example.org/lab/1', group_key: '' }],
  })) })
  await expect(page.locator('.import-summary')).toContainText('实验 1')
  await expect(page.locator('.import-items select').first()).toHaveValue('lab')
})
