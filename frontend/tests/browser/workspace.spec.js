import { test, expect } from '@playwright/test'

test('public routes use the workspace and old preview and course links redirect', async ({ page }) => {
  for (const path of ['/', '/project', '/learning', '/blog', '/friend']) {
    await page.goto(path)
    await expect(page.locator('.workspace-home')).toBeVisible()
    await expect(page.locator('.site-header, .site-explorer, .hero')).toHaveCount(0)
    await page.reload()
    await expect(page.locator('.workspace-home')).toBeVisible()
  }
  for (const [oldPath, current] of [
    ['/preview', '/'], ['/preview/project', '/project'],
    ['/preview/learning?course=1', '/learning?course=1'], ['/courses/1', '/learning?course=1'],
  ]) {
    await page.goto(oldPath)
    await expect(page).toHaveURL(current)
    await expect(page.locator('.workspace-home')).toBeVisible()
  }
  await expect(page.locator('.wk-course-detail')).toContainText('CS168')
})

test('workspace preview preserves the composition and existing content entry points', async ({ page }) => {
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'gulf code' })).toBeAttached()
  await expect(page.locator('.site-header')).toHaveCount(0)
  expect(await page.locator('.wk-avatar img').evaluate(img => img.complete && img.naturalWidth > 0)).toBe(true)
  await expect(page.locator('.wk-clock time')).toHaveText(/^\d{2}:\d{2}$/)
  await expect(page.getByRole('link', { name: 'blog', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'mail', exact: true })).toBeEnabled()
  await page.locator('.wk-language').click()
  await expect(page.locator('html')).toHaveAttribute('lang', 'en')
  await page.getByRole('link', { name: 'learning', exact: true }).click()
  await expect(page).toHaveURL('/learning')
  await expect(page.locator('.site-header')).toHaveCount(0)
  await expect(page.locator('.wk-learning-list')).toBeVisible()
  await page.goBack()
  await expect(page.locator('.wk-stage')).toBeVisible()
  await expect(page.locator('.wk-language .is-current')).toHaveText('EN')
  expect(errors).toEqual([])
})

test('workspace themes interpolate without geometry changes and reverse to the last choice', async ({ page }) => {
  await page.goto('/')
  const bodyColor = () => page.locator('.workspace-home').evaluate(el => getComputedStyle(el).backgroundColor)
  const start = await bodyColor()
  const identity = await page.locator('.wk-identity').boundingBox()
  await page.locator('.wk-theme').click()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  const samples = await page.locator('.workspace-home').evaluate(el => new Promise(resolve => {
    const values = [], started = performance.now()
    function sample() {
      const value = getComputedStyle(el).backgroundColor
      values.push(value)
      if (value === 'rgb(12, 25, 27)' || performance.now() - started > 1500) resolve(values)
      else requestAnimationFrame(sample)
    }
    sample()
  }))
  expect(samples.some(value => value !== start && value !== 'rgb(12, 25, 27)')).toBe(true)
  await expect.poll(bodyColor).toBe('rgb(12, 25, 27)')
  // Differently colored descendants must finish with the surface, not restart
  // their transitions on each animated color inherited from a parent.
  await page.waitForTimeout(80)
  expect(await page.locator('.wk-clock').evaluate(el => getComputedStyle(el).color)).toBe('rgb(199, 181, 228)')
  expect(await page.locator('.wk-welcome p').evaluate(el => getComputedStyle(el).color)).toBe('rgb(237, 244, 233)')
  expect(await page.locator('.wk-identity').boundingBox()).toEqual(identity)
  await expect(page.locator('html')).not.toHaveClass(/theme-reveal/)
  // An interrupted light transition followed by dark must never replay the old choice.
  await page.locator('.wk-theme').click()
  await page.waitForTimeout(60)
  await page.locator('.wk-theme').click()
  await expect.poll(bodyColor).toBe('rgb(12, 25, 27)')
  expect(await page.evaluate(() => localStorage.getItem('gulfcode-theme'))).toBe('dark')
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  // Existing pages share the preference, so their next toggle must also be correct.
  await page.goto('/studio')
  await page.locator('.theme-button').click()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
})

test('workspace theme restores before Vue and works without storage or motion', async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem('gulfcode-theme', 'dark'))
  await page.route('**/src/main.js*', route => route.abort())
  await page.goto('/')
  await expect(page.locator('html')).toHaveAttribute('data-workspace', '')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  expect(await page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor)).toBe('rgb(12, 25, 27)')
  await page.unroute('**/src/main.js*')
  await page.addInitScript(() => {
    Object.defineProperty(window, 'localStorage', { get() { throw new Error('Storage disabled') } })
  })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.reload()
  await page.locator('.wk-theme').focus()
  await page.keyboard.press('Enter')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await expect(page.locator('.workspace-home')).toHaveAttribute('data-input', 'keyboard')
  expect(await page.locator('.workspace-home').evaluate(el => getComputedStyle(el).transitionDuration.split(',').every(value => parseFloat(value) < .01))).toBe(true)
  await page.mouse.move(120, 100)
  await expect(page.locator('.workspace-home')).toHaveAttribute('data-input', 'mouse')
  await page.locator('.wk-theme').click()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  const contourOpacity = () => page.locator('.wk-stage').evaluate(el => getComputedStyle(el, '::before').opacity)
  await expect.poll(contourOpacity).toBe('0')
  await page.locator('.wk-theme').click()
  await expect.poll(contourOpacity).toBe('1')
})

test('the Blog empty state leads to Project and Friend returns focus after Mail closes', async ({ page }) => {
  await page.goto('/blog')
  await page.getByRole('link', { name: '浏览项目' }).click()
  await expect(page).toHaveURL('/project')
  await page.locator('.wk-section-nav [data-section=friend]').click()
  const contact = page.getByRole('button', { name: '打开 Mail' })
  await contact.press('Enter')
  const dialog = page.getByRole('dialog')
  await expect(dialog.locator('.wk-mail-address')).toHaveAttribute('href', 'mailto:hi@gulfcodecn.com')
  await dialog.getByRole('button', { name: '关闭 contact' }).press('Enter')
  await expect(contact).toBeFocused()
  await expect(page).toHaveURL('/friend')
})

async function expectSynchronizedTheme(page, targets) {
  const result = await page.evaluate(async targets => {
    const regions = targets.map(([selector, property, pseudo, owner]) => ({
      name: `${selector}${pseudo || ''}`,
      element: document.querySelector(selector),
      target: document.querySelector(owner || selector),
      property,
      pseudo,
    }))
    // Complete selection/hover feedback before measuring a separate theme change.
    for (const { target } of regions) {
      for (const track of target.getAnimations()) if (track instanceof CSSTransition) track.finish()
    }
    await new Promise(requestAnimationFrame)
    const colors = () => regions.map(({ element, pseudo, property }) => getComputedStyle(element, pseudo).getPropertyValue(property))
    const before = colors()
    document.querySelector('.wk-theme').click()
    await new Promise(requestAnimationFrame)
    const transitions = document.getAnimations()
    const tracks = regions.map(region => transitions.find(track =>
      track.effect.target === region.target && (track.effect.pseudoElement ?? null) === (region.pseudo ?? null)
      && track.transitionProperty === region.property))
    const missing = regions.filter((_, index) => !tracks[index]).map(region => region.name)
    if (missing.length) return { missing }
    await Promise.all(tracks.map(track => track.ready))
    const starts = tracks.map(track => track.startTime)
    const durations = [...new Set(tracks.map(track => track.effect.getTiming().duration))]
    const curves = [...new Set(tracks.map(track => track.effect.getKeyframes()[0].easing))]
    for (const track of tracks) {
      track.pause()
      track.currentTime = 210
    }
    await new Promise(requestAnimationFrame)
    const middle = colors()
    for (const track of tracks) track.finish()
    await new Promise(requestAnimationFrame)
    const after = colors()
    const staticRegions = regions.flatMap(({ name }, index) => middle[index] === before[index] || middle[index] === after[index]
      ? [{ name, before: before[index], middle: middle[index], after: after[index] }]
      : [])
    return { missing, durations, curves, staticRegions, startOffset: Math.max(...starts) - Math.min(...starts),
      starts: Object.fromEntries(regions.map((region, i) => [region.name + ' ' + region.property, starts[i]])) }
  }, targets)
  expect(result.missing).toEqual([])
  expect(result.durations).toEqual([420])
  expect(result.curves).toHaveLength(1)
  expect(result.staticRegions).toEqual([])
  expect(result.startOffset, JSON.stringify(result.starts)).toBeLessThan(17)
}

test('Project sidebar, glass, timeline, text and heatmap share one theme transition', async ({ page }) => {
  await page.goto('/project')
  await expect(page.locator('.wk-timeline-node')).toHaveCount(3)
  await expectSynchronizedTheme(page, [
    ['html', 'background-color'],
    ['.workspace-home', 'background-color'],
    ['.wk-sidebar', 'background-color'],
    ['.wk-content-surface', 'background-color'],
    ['.wk-project-scene', 'background-color'],
    ['.wk-water-fill', 'fill'],
    ['.wk-page-heading h2', 'color'],
    ['.wk-section-nav [aria-current="page"]', 'color'],
    ['.wk-water-line', 'stroke'],
    ['.wk-node-dot', 'background-color'],
    ['.wk-contribution-day[data-level="0"]', 'background-color'],
    ['.wk-clock', 'background-color'],
  ])
})

test('Learning cards, expanded checklist and details match the sidebar theme transition', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 960 })
  await page.goto('/learning')
  const card = page.locator('.course-card')
  await expect(card).toHaveCount(1)
  const sidebar = page.locator('.wk-sidebar')
  await sidebar.getByRole('button', { name: /CS168/ }).click()
  await sidebar.getByRole('button', { name: '课程学习', exact: true }).click()
  await sidebar.getByRole('button', { name: /Lecture 2/ }).click()
  await expect(card.locator('.is-current-item')).toBeVisible()
  await expectSynchronizedTheme(page, [
    ['.wk-sidebar', 'background-color'],
    ['.wk-content-surface', 'background-color'],
    ['.wk-page-heading h2', 'color'],
    ['.wk-sample', 'border-top-color'],
    ['.course-card', 'background-color'],
    ['.course-meta', 'color'],
    ['.checklist-toggle', 'background-color'],
    ['.checklist', 'background-color'],
    ['.checklist', 'border-top-color'],
    ['.item-list li', 'border-bottom-color'],
    ['.item-list .is-current-item', 'background-color'],
    ['.checklist .status-badge.completed', 'color'],
    ['.checklist .status-badge.in_progress', 'color'],
    ['.checklist .status-badge.not_started', 'color'],
    ['.course-progress strong', 'color'],
    ['.course-progress .status-badge', 'color'],
  ])

  await card.getByRole('link', { name: 'CS168' }).click()
  const detail = page.locator('.wk-course-detail')
  await expect(detail).toBeVisible()
  await expectSynchronizedTheme(page, [
    ['.wk-sidebar', 'background-color'],
    ['.wk-course-detail .wk-action', 'background-color'],
    ['.wk-course-detail .content-state', 'border-top-color'],
    ['.wk-course-detail .content-state p', 'color'],
  ])
})

test('the homepage shows the filed site name and both keyboard-accessible filing links', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/')
  await expect(page).toHaveTitle('代码海湾')
  const filings = page.locator('.wk-filings')
  await expect(filings.getByText('代码海湾')).toBeVisible()
  const icp = filings.getByRole('link', { name: '赣ICP备2026033795号-1' })
  const publicSecurity = filings.getByRole('link', { name: '赣公网安备36092302020162号' })
  await expect(icp).toHaveAttribute('href', 'https://beian.miit.gov.cn/')
  await expect(publicSecurity).toHaveAttribute('href', 'https://beian.mps.gov.cn/#/query/webSearch?code=36092302020162')
  await expect(publicSecurity).toBeInViewport()
  await expect(publicSecurity.locator('img')).toHaveJSProperty('naturalWidth', 62)
  await icp.focus()
  await page.keyboard.press('Tab')
  await expect(publicSecurity).toBeFocused()
})

test('workspace light and dark layouts fit narrow screens and avatar errors preserve the identity slot', async ({ page }, testInfo) => {
  await page.goto('/')
  for (const width of [320, 390, 768, 1440]) {
    await page.setViewportSize({ width, height: width > 800 ? 960 : 844 })
    for (const theme of ['light', 'dark']) {
      if (await page.locator('html').getAttribute('data-theme') !== theme) await page.locator('.wk-theme').click()
      await page.waitForTimeout(450)
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      const footer = await page.locator('.wk-statusbar').boundingBox()
      const panel = await page.locator('.wk-desktop').boundingBox()
      expect(footer.y).toBeGreaterThanOrEqual(panel.y + panel.height)
      for (const selector of ['.wk-theme', '.wk-clock', '.wk-mode', '.wk-identity']) {
        const bounds = await page.locator(selector).boundingBox()
        expect(bounds.x).toBeGreaterThanOrEqual(0)
        expect(bounds.x + bounds.width).toBeLessThanOrEqual(width)
      }
      await page.screenshot({ path: testInfo.outputPath(`workspace-${theme}-${width}.png`), fullPage: true })
    }
  }
  await page.route('**/avatar.png', route => route.abort())
  await page.reload()
  await expect(page.locator('.wk-avatar')).toHaveText('g.')
  expect((await page.locator('.wk-avatar').boundingBox()).width).toBeGreaterThan(100)
})
