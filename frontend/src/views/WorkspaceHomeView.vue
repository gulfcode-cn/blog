<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink, isNavigationFailure, useRoute, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import WorkspaceAbout from '../components/WorkspaceAbout.vue'
import WorkspaceIdentity from '../components/WorkspaceIdentity.vue'
import WorkspaceDepth from '../components/WorkspaceDepth.vue'
import WorkspaceWindow from '../components/WorkspaceWindow.vue'
import WorkspaceContent from '../components/WorkspaceContent.vue'
import WorkspaceFriendApplication from '../components/WorkspaceFriendApplication.vue'
import WorkspaceDirectory from '../components/WorkspaceDirectory.vue'
import WorkspaceSearchResults from '../components/WorkspaceSearchResults.vue'
import { useWorkspaceSearch } from '../composables/useWorkspaceSearch.js'
import WorkspaceReadme from '../components/WorkspaceReadme.vue'
import { useBlog } from '../composables/useBlog.js'
import TerminalCommandLine from '../components/TerminalCommandLine.vue'
import { site } from '../config/site.js'
import { useLanguage } from '../composables/useLanguage.js'
import { useTheme } from '../composables/useTheme.js'
import filingBadge from '../assets/public-security-filing.png'
import sidebarArtText from '../assets/sidebar-braille.txt?raw'
import '../styles/workspace.css'
import '../styles/workspace-interactions.css'
import '../styles/workspace-profile.css'
const sidebarArt = sidebarArtText.trimEnd()
const route = useRoute(), router = useRouter()
const { locale, t, toggleLanguage } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const { theme, toggleSoftTheme } = useTheme()
const { state, isDemo, loadProjects, loadFriends } = useBlog()
const content = ref(null)
const section = computed(() => route.params.section || 'home')
const isHome = computed(() => section.value === 'home')
const sections = ['home', 'project', 'blog', 'learning', 'friend']
const destinations = [{ name: 'project', icon: 'code' }, { name: 'blog', icon: 'file' }, { name: 'learning', icon: 'book' }, { name: 'friend', icon: 'friends' }]
const pathFor = name => name === 'home' ? '/' : `/${name}`
const shell = ref(null), desktop = ref(null), homeAnchor = ref(null), compactAnchor = ref(null), composition = ref(null), welcome = ref(null), topNav = ref(null), directory = ref(null)
const inputMethod = ref('mouse'), hovered = ref(''), focusedEntry = ref('')
const highlighted = computed(() => inputMethod.value === 'keyboard' ? focusedEntry.value : hovered.value)
const stem = ref(''), paths = ref([]), marker = ref({ x: 0, width: 0 }), identity = ref({ x: 0, y: 0, width: 280, height: 280 })
const orderedPaths = computed(() => [...paths.value].sort((a, b) => Number(a.name === highlighted.value) - Number(b.name === highlighted.value)))
const identityReady = ref(false), sidebarOpen = ref(true), treeOpen = ref(true)
const sidebarLabel = computed(() => sidebarOpen.value ? ui('收起侧栏', 'Close sidebar') : ui('展开侧栏', 'Open sidebar'))
const activeFriend = ref(null)
const queries = reactive({ project: '', learning: '', blog: '', friend: '' })
const query = computed({ get: () => queries[section.value] || '', set: value => { queries[section.value] = value } })
const now = ref(new Date()), copied = ref('')
let clockTimer, observer, resizeFrame, lastPointer, z = 50
let drawerFeedback = []
const returnFocus = new Map()
const windows = reactive({ mail: null, about: null, readme: null, terminal: null, apply: null })
const sendingApplication = ref(false)
const windowIcons = { mail: 'mail', about: 'about', readme: 'file', terminal: 'terminal', apply: 'friends' }
const bioRevealed = ref(false)
const readme = ref(null), command = ref(''), terminalLines = ref([])
const commandMode = computed(() => !!windows.terminal)
const clock = computed(() => new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone: 'Asia/Shanghai' }).format(now.value))
const date = computed(() => new Intl.DateTimeFormat(locale.value === 'zh' ? 'zh-CN' : 'en-GB', { month: '2-digit', day: '2-digit', weekday: 'short', timeZone: 'Asia/Shanghai' }).format(now.value))
function windowTitle(id) {
  if (id === 'apply') return ui('申请友链', 'Apply for a link')
  if (id === 'mail') return 'contact'
  if (id === 'terminal') return 'Command'
  if (id === 'about') return 'about'
  const project = readme.value?.name || 'project'
  return isDemo ? `${project} / README` : project
}
const available = id => id !== 'readme' || (section.value === 'project' && state.projectsState === 'ready')
const activeWindows = computed(() => Object.entries(windows).filter(([id, win]) => win && (id !== 'terminal' || win.minimized)))
const titleOnlyReadme = computed(() => {
  const repo = readme.value
  return isDemo && repo?.files?.length === 1 && repo.files[0].name === 'README.md' && repo.readme?.trim() === `# ${repo.name}`
})
const windowSizes = computed(() => ({
  about: { width: 760, height: 600 },
  mail: { width: 460, height: 430 },
  terminal: { width: 610, height: 186 },
  readme: { width: 610, height: titleOnlyReadme.value ? 244 : 410 },
  apply: { width: 584, height: 680 },
}))
const {
  projects: matchingRepos, courses: matchingCourses, friends: matchingFriends,
  results: searchResults, searching, loading: searchLoading, incomplete: searchIncomplete, retry: retrySearch,
} = useWorkspaceSearch(section, query)
async function chooseCourse(id, kind, itemId, focus = true) {
  if (section.value !== 'learning') return
  if (route.query.course) await router.replace('/learning')
  await nextTick()
  if (focus) {
    treeOpen.value = true
    directory.value?.reveal(id, kind)
  }
  await content.value?.chooseCourse(id, kind, itemId, focus)
  if (focus && innerWidth < 761) sidebarOpen.value = false
}
async function chooseProject(id, event) {
  const repo = state.projects.find(project => project.id === id)
  if (!repo) return
  const trigger = event?.currentTarget || document.activeElement
  await content.value?.chooseProject(id)
  await showReadme(repo, { currentTarget: trigger })
  if (innerWidth < 761) sidebarOpen.value = false
}
function chooseFriend(url) {
  content.value?.chooseFriend(url)
  if (innerWidth < 761) sidebarOpen.value = false
}
function selectSearchResult(result, event) {
  if (!result) return
  if (result.type === 'project') return chooseProject(result.projectId, event)
  if (result.type === 'friend') return chooseFriend(result.key)
  return chooseCourse(result.courseId, result.kind, result.itemId)
}
function searchEnter(event) {
  if (event.isComposing) return
  event.preventDefault(); selectSearchResult(searchResults.value[0], event)
}

function measure() {
  if (!desktop.value) return
  const frame = desktop.value.getBoundingClientRect()
  const anchor = isHome.value ? homeAnchor.value : compactAnchor.value
  if (!anchor) return
  const box = anchor.getBoundingClientRect()
  identity.value = { x: box.x - frame.x, y: box.y - frame.y, width: box.width, height: box.height }
  if (isHome.value && homeAnchor.value) {
    const group = composition.value.getBoundingClientRect(), greeting = welcome.value.getBoundingClientRect()
    const center = box.x + box.width / 2 - group.x
    const orbitBottom = box.top - group.y + box.height * 265 / 280
    stem.value = `M${center},${orbitBottom} V${greeting.top - group.y}`
    paths.value = [...composition.value.querySelectorAll('[data-entry]')].map(el => {
      const target = el.getBoundingClientRect(), endX = target.x + target.width / 2 - group.x, endY = target.y - group.y
      const topRow = el.parentElement.getBoundingClientRect().top - group.y
      const branchY = endY > topRow + 30 ? endY - 4 : topRow - 18
      return { name: el.dataset.entry, endX, endY, d: `M${center},${greeting.bottom - group.y + 2} V${branchY} H${endX} V${endY}` }
    })
  }
  const current = topNav.value?.querySelector(`[data-section="${section.value}"]`)
  if (current) { const box = current.getBoundingClientRect(), nav = topNav.value.getBoundingClientRect(); marker.value = { x: box.x - nav.x, width: box.width } }
}
function scheduleMeasure() { cancelAnimationFrame(resizeFrame); resizeFrame = requestAnimationFrame(measure) }
function trackPointer(event) {
  if (event.type === 'pointermove' && lastPointer?.x === event.clientX && lastPointer?.y === event.clientY) return
  lastPointer = { x: event.clientX, y: event.clientY }; inputMethod.value = 'mouse'
  hovered.value = event.target.closest('[data-entry]')?.dataset.entry || ''
}
function focusChanged(event) { focusedEntry.value = event.target.closest('[data-entry]')?.dataset.entry || '' }
function visibleControls() {
  return [...shell.value.querySelectorAll('a[href], button:not(:disabled), input, select, summary, [tabindex="0"]')].filter(el => {
    if (el.closest('[inert]') || !el.getClientRects().length) return false
    const r = el.getBoundingClientRect(), css = getComputedStyle(el)
    if (css.visibility === 'hidden' || r.width === 0 || r.bottom < 0 || r.top > innerHeight) return false
    const top = document.elementFromPoint(Math.min(innerWidth - 1, r.x + r.width / 2), Math.min(innerHeight - 1, r.y + r.height / 2))
    return top && (el.contains(top) || top.contains(el))
  })
}
function markKeyboard(event) {
  if (!event.isComposing && !['Shift', 'Control', 'Alt', 'Meta'].includes(event.key)) inputMethod.value = 'keyboard'
}
async function clearSearch() { query.value = ''; await nextTick(); shell.value.querySelector('.wk-search input')?.focus() }
function keyboard(event) {
  if (event.isComposing) return
  if (!['Shift', 'Control', 'Alt', 'Meta'].includes(event.key)) inputMethod.value = 'keyboard'
  const target = event.target
  if (event.key === 'Escape' && !event.altKey && !event.ctrlKey && !event.metaKey) {
    event.preventDefault()
    if (event.repeat) return
    if (target.closest?.('[data-window="apply"]')) return minimizeWindow('apply')
    const previous = router.options.history.state.back
    // Only use app history: a directly opened tab must not jump to an external site.
    if (typeof previous === 'string' && previous.startsWith('/') && !previous.startsWith('//')) router.back()
    else if (route.fullPath !== '/') router.replace('/')
    return
  }
  if (target.matches?.('input, textarea, select, [contenteditable="true"]')) return
  if (event.altKey || event.ctrlKey || event.metaKey || !'hjkl'.includes(event.key) || event.key.length !== 1) return
  const controls = visibleControls(); if (!controls.length) return
  event.preventDefault()
  const current = controls.includes(document.activeElement) ? document.activeElement : null
  if (!current) { controls[0].focus(); return }
  const box = current.getBoundingClientRect(), x = box.x + box.width / 2, y = box.y + box.height / 2
  const horizontal = event.key === 'h' || event.key === 'l', direction = event.key === 'h' || event.key === 'k' ? -1 : 1
  const candidates = controls.filter(el => el !== current).map(el => {
    const r = el.getBoundingClientRect(), dx = r.x + r.width / 2 - x, dy = r.y + r.height / 2 - y
    const primary = (horizontal ? dx : dy) * direction, secondary = Math.abs(horizontal ? dy : dx)
    return { el, primary, score: primary + secondary * 2.5 }
  }).filter(item => item.primary > 5).sort((a, b) => a.score - b.score)
  candidates[0]?.el.focus({ preventScroll: true })
}
async function navigate(name) {
  const result = await router.push(pathFor(name))
  return !isNavigationFailure(result) || section.value === name
}
function toggleSidebar(event) {
  const button = event.currentTarget
  sidebarOpen.value = !sidebarOpen.value
  button.focus({ preventScroll: true })
  drawerFeedback.forEach(animation => animation.cancel())
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return

  const easing = 'cubic-bezier(.22, 1, .36, 1)'
  drawerFeedback = [
    button.animate([
      { translate: '0 0', scale: .94 },
      { translate: '0 -6px', scale: 1.04, boxShadow: '0 0 0 4px var(--wk-focus-halo)', offset: .36 },
      { translate: '0 0', scale: 1 },
    ], { duration: 340, easing }),
  ]
}
function treeKeyboard(event) {
  if (!event.target.closest('.wk-tree-root, .wk-tree') || event.altKey || event.ctrlKey || event.metaKey || event.isComposing) return
  inputMethod.value = 'keyboard'
  const buttons = [...event.currentTarget.querySelectorAll('.wk-tree-root, .wk-tree button')].filter(el => el.getClientRects().length)
  if (['j', 'k'].includes(event.key)) {
    event.preventDefault(); event.stopPropagation()
    buttons[Math.max(0, Math.min(buttons.length - 1, buttons.indexOf(event.target) + (event.key === 'j' ? 1 : -1)))]?.focus()
    return
  }
  if (!event.target.closest('.wk-tree-root')) {
    if (event.key === 'h') { event.preventDefault(); event.stopPropagation(); buttons[0]?.focus() }
    return
  }
  if (event.key === 'h' && treeOpen.value) { treeOpen.value = false; event.preventDefault(); event.stopPropagation(); shell.value.querySelector('.wk-tree-root')?.focus() }
  else if (event.key === 'l' && !treeOpen.value) { treeOpen.value = true; event.preventDefault(); event.stopPropagation() }
  else if (event.key === 'l') { event.preventDefault(); event.stopPropagation(); buttons[1]?.focus() }
}
function activateWindow(id) { if (windows[id]) windows[id].z = ++z }
async function openWindow(id, event) {
  if (id === 'readme' && section.value !== 'project') await router.push('/project')
  if (!windows[id]) { returnFocus.set(id, event?.currentTarget || document.activeElement); windows[id] = { minimized: false, z: ++z, dock: null } }
  else { windows[id].minimized = false; activateWindow(id) }
  await nextTick()
  const panel = shell.value.querySelector(`[data-window="${id}"]`)
  const focusTarget = panel?.querySelector('[data-window-focus]') || panel?.querySelector('.wk-window-grip')
  focusTarget?.focus({ preventScroll: true })
}
async function closeWindow(id, focus = true) {
  // 请求进行中保留窗口和结果，避免关闭重开后重复提交。
  if (id === 'apply' && sendingApplication.value) return minimizeWindow(id)
  windows[id] = null; await nextTick()
  const previous = returnFocus.get(id)
  if (focus) {
    const fallback = previous?.closest('.wk-sidebar') ? '.wk-drawer-toggle' : '.wk-mode'
    ;(visibleControls().includes(previous) ? previous : shell.value.querySelector(fallback))?.focus({ preventScroll: true })
  }
  returnFocus.delete(id)
}
async function minimizeWindow(id) {
  windows[id].minimized = true; await nextTick()
  const tab = shell.value.querySelector(`[data-dock="${id}"]`), box = tab?.getBoundingClientRect()
  if (box) windows[id].dock = { x: box.x + box.width / 2, y: box.y + box.height / 2 }
  tab?.focus({ preventScroll: true })
}
async function showReadme(repo, event) {
  const changed = readme.value?.id !== repo.id
  const opener = event?.currentTarget
  readme.value = repo; await openWindow('readme', event)
  if (opener) returnFocus.set('readme', opener)
  if (changed) { const body = shell.value.querySelector('[data-window="readme"] .wk-window-body'); if (body) body.scrollTop = 0 }
}
function modeToggle(event) { if (commandMode.value) closeWindow('terminal'); else openWindow('terminal', event) }
async function copyEmail() {
  try { await navigator.clipboard.writeText(site.email); copied.value = locale.value === 'zh' ? '已复制' : 'Copied' }
  catch { copied.value = locale.value === 'zh' ? '请选中邮箱地址复制' : 'Select the address to copy' }
}
function terminalPrint(value) { terminalLines.value = [...terminalLines.value, value].slice(-40) }
async function runCommand() {
  const value = command.value.trim(); completion = null; if (!value) return
  terminalPrint(`gulfcode:~/${section.value} > ${value}`)
  if (value === 'exit') { command.value = ''; closeWindow('terminal'); return }
  const parts = value.split(/\s+/)
  if (parts[0] !== 'cd' || parts.length !== 2) { terminalPrint('cd <home | project | blog | learning | friend>  ·  exit'); return }
  const name = parts[1].replace(/^\//, '')
  if (!sections.includes(name)) { terminalPrint(`${ui('目录不存在', 'Directory not found')}: ${parts[1]}`); return }
  try {
    if (await navigate(name)) { command.value = ''; await closeWindow('terminal', false) }
    else terminalPrint(ui('跳转未完成，请重试。', 'Navigation did not finish. Try again.'))
  }
  catch { terminalPrint(ui('跳转未完成，请重试。', 'Navigation did not finish. Try again.')) }
}
let completion = null
function completeCommand() {
  if (completion && command.value === completion.value) {
    completion.index = (completion.index + 1) % completion.options.length
  } else {
    const value = command.value.trimStart(), cd = /^cd\s+/.test(value), prefix = cd ? value.replace(/^cd\s+/, '') : value
    const options = (cd ? sections.map(name => prefix.startsWith('/') ? `/${name}` : name) : ['cd', 'exit']).filter(name => name.startsWith(prefix))
    if (!options.length) { terminalPrint(ui('没有匹配项。', 'No matches.')); completion = null; return }
    completion = { options, index: 0, cd, value: '' }
  }
  const match = completion.options[completion.index]
  command.value = completion.cd ? `cd ${match}` : `${match}${match === 'cd' ? ' ' : ''}`
  completion.value = command.value
  // After completing the cd command itself, the next Tab starts completing its path.
  if (!completion.cd && match === 'cd') completion = null
}

watch(section, name => {
  if (name === 'project') loadProjects()
  if (name === 'friend') loadFriends()
}, { immediate: true })
function refreshVisibleFriends() {
  if (section.value === 'friend' && !document.hidden) loadFriends({ background: true })
}
watch(() => state.projectsState, status => {
  if (isDemo || status === 'loading' || !windows.readme) return
  const updated = state.projects.find(project => project.id === readme.value?.id)
  if (updated) readme.value = updated
  else closeWindow('readme', false)
})
watch(section, async () => { hovered.value = ''; focusedEntry.value = ''; if (innerWidth < 761) sidebarOpen.value = false; await nextTick(); measure() })
watch(() => route.query.course, async () => { await nextTick(); shell.value.querySelector('main')?.focus({ preventScroll: true }) })
onMounted(async () => {
  sidebarOpen.value = innerWidth > 760; await nextTick(); measure()
  requestAnimationFrame(() => { identityReady.value = true })
  observer = new ResizeObserver(scheduleMeasure); observer.observe(desktop.value); observer.observe(composition.value)
  window.addEventListener('resize', scheduleMeasure); document.addEventListener('keydown', keyboard)
  document.addEventListener('visibilitychange', refreshVisibleFriends)
  clockTimer = setInterval(() => { now.value = new Date() }, 1000)
})
onBeforeUnmount(() => {
  drawerFeedback.forEach(animation => animation.cancel())
  clearInterval(clockTimer)
  cancelAnimationFrame(resizeFrame)
  observer?.disconnect()
  window.removeEventListener('resize', scheduleMeasure)
  document.removeEventListener('keydown', keyboard)
  document.removeEventListener('visibilitychange', refreshVisibleFriends)
})
</script>

<template>
  <div ref="shell" class="workspace-home" :class="{ 'wk-inner': !isHome }" :data-input="inputMethod" @pointermove="trackPointer" @pointerdown="trackPointer" @focusin="focusChanged" @keydown.capture="markKeyboard">
    <a class="wk-skip" href="#workspace-content">{{ t('skip') }}</a>
    <div ref="desktop" class="wk-desktop">
      <WorkspaceIdentity :compact="!isHome" :box="identity" :ready="identityReady" :input-method="inputMethod" @activate="isHome ? openWindow('about', $event) : navigate('home')" @mail="openWindow('mail', $event)" />
      <header class="wk-topbar">
        <div v-show="!isHome" ref="compactAnchor" class="wk-compact-anchor" aria-hidden="true"></div>
        <div v-show="isHome" class="wk-location"><span class="wk-mark" aria-hidden="true"><i></i><i></i><i></i><i></i></span><span class="wk-slash">/</span><span>home</span></div>
        <nav v-show="!isHome" ref="topNav" class="wk-section-nav" :aria-label="ui('栏目', 'Sections')"><RouterLink v-for="name in sections" :key="name" :to="pathFor(name)" :data-section="name" :aria-current="section === name ? 'page' : undefined">{{ name }}</RouterLink><span class="wk-section-marker" :style="{ transform: `translateX(${marker.x}px)`, width: `${marker.width}px` }" aria-hidden="true"></span></nav>
        <div class="wk-utilities"><a :href="`https://github.com/${site.githubUsername}`" class="wk-icon-control" target="_blank" rel="noopener noreferrer" :aria-label="`${site.githubUsername} · GitHub`"><AppIcon name="github" :size="19" /></a><span class="wk-utility-divider" aria-hidden="true"></span><button class="wk-language" :aria-label="t('language')" @click="toggleLanguage"><span :class="{ 'is-current': locale === 'zh' }">中</span><span class="wk-slash">/</span><span :class="{ 'is-current': locale === 'en' }">EN</span></button></div>
      </header>
      <main id="workspace-content" class="wk-work-area" tabindex="-1">
        <Transition name="wk-scene"><div v-show="isHome" class="wk-stage wk-home-layout" @scroll="scheduleMeasure" :inert="!isHome" aria-labelledby="workspace-name">
          <WorkspaceDepth :active="isHome" />
          <svg class="wk-compass" viewBox="0 0 20 44" aria-hidden="true" focusable="false"><text x="10" y="10" text-anchor="middle">N</text><path d="M10 16 17 36 10 30 3 36Z" fill="none" stroke="currentColor"/><path d="m10 16 7 20-7-6Z" fill="currentColor"/></svg>
          <div ref="composition" class="wk-composition">
            <div ref="homeAnchor" class="wk-identity" aria-hidden="true"></div>
            <div ref="welcome" class="wk-welcome"><p>welcome<span class="wk-welcome-dot">.</span></p></div>
            <svg class="wk-route-lines" aria-hidden="true"><path class="wk-route-stem" :d="stem" /><g v-for="item in orderedPaths" :key="item.name"><path :data-path="item.name" :d="item.d" :class="{ 'is-highlighted': highlighted === item.name }" /><circle :cx="item.endX" :cy="item.endY" r="2.4" /></g></svg>
            <nav class="wk-destinations" :aria-label="ui('首页入口', 'Home destinations')"><RouterLink v-for="item in destinations" :key="item.name" :to="pathFor(item.name)" class="wk-destination wk-panel" :data-entry="item.name"><span class="wk-destination-icon"><AppIcon :name="item.icon" :size="22" /></span><AppIcon class="wk-destination-arrow" name="arrow" :size="16" /><span class="wk-destination-name">{{ item.name }}</span></RouterLink></nav>
            <div class="wk-secondary-entries"><button aria-label="mail" aria-haspopup="dialog" @click="openWindow('mail', $event)"><AppIcon name="mail" :size="22" /><span>Mail</span></button><button aria-label="about me" aria-haspopup="dialog" @click="openWindow('about', $event)"><AppIcon name="about" :size="22" /><span>About me</span></button></div>
            <a class="wk-bilibili wk-panel" :href="site.bilibiliUrl" target="_blank" rel="noopener noreferrer" aria-label="Bilibili · gulfcode" referrerpolicy="no-referrer"><AppIcon name="bilibili" :size="19" /></a>
          </div>
        </div></Transition>
        <Transition name="wk-scene"><div v-show="!isHome" class="wk-inner-layout" :class="{ 'drawer-open': sidebarOpen }" :data-section="section" :inert="isHome">
          <button type="button" class="wk-drawer-toggle" aria-controls="wk-sidebar" :aria-expanded="sidebarOpen" :aria-label="sidebarLabel" :title="sidebarLabel" @click="toggleSidebar"><AppIcon class="wk-desktop-handle" name="doubleChevron" :size="15" /><AppIcon class="wk-mobile-handle" name="sidebar" :size="18" /></button>
          <div class="wk-sidebar-slot"><aside id="wk-sidebar" class="wk-sidebar wk-panel" :inert="!sidebarOpen" :aria-hidden="!sidebarOpen" @keydown="treeKeyboard">
            <div class="wk-explorer-heading">{{ ui('目录', 'Explorer') }}</div>
            <label class="wk-search"><AppIcon name="search" :size="17" /><input v-model="query" :placeholder="ui('搜索本栏', 'Search this section')" :aria-label="`${ui('搜索', 'Search')} ${section}`" type="search" @keydown.enter="searchEnter" /><button v-if="query" type="button" class="wk-search-clear" :aria-label="ui('清空搜索', 'Clear search')" @click="clearSearch"><AppIcon name="close" :size="14" /></button></label>
            <button v-show="!searching" class="wk-tree-root" :aria-expanded="treeOpen" @click="treeOpen = !treeOpen"><AppIcon name="chevron" :size="14" :class="{ folded: !treeOpen }" />~/{{ section }}</button>
            <WorkspaceSearchResults v-if="searching" :results="searchResults" :loading="searchLoading" :incomplete="searchIncomplete" @select="selectSearchResult" @retry="retrySearch" />
            <WorkspaceDirectory ref="directory" :active-project="windows.readme && readme?.id" v-show="treeOpen && !searching"
              :section="section" :courses="matchingCourses" :projects="matchingRepos" :friends="matchingFriends" :active-friend="activeFriend"
              @project="chooseProject" @course="chooseCourse" @friend="chooseFriend" />
            <pre class="wk-sidebar-art" aria-hidden="true" v-text="sidebarArt"></pre>
            <span class="wk-sidebar-caption">~/{{ section }}</span>
          </aside></div>
          <div class="wk-content-surface"><Transition name="wk-page" mode="out-in">
            <WorkspaceContent :key="section" ref="content" :section="section" :query="query" :projects="matchingRepos"
              :courses="matchingCourses" :friends="matchingFriends" :search-loading="searchLoading" :search-incomplete="searchIncomplete"
              @friend-highlight="activeFriend = $event" @readme="showReadme" @mail="openWindow('mail', $event)" @apply="openWindow('apply', $event)" />
          </Transition></div>
        </div></Transition>
      </main>
    </div>
    <footer class="wk-footer">
      <div class="wk-statusbar" role="group" :aria-label="ui('状态与外观', 'Status and appearance')">
        <div class="wk-status-left"><button class="wk-mode wk-panel" :class="{ 'is-command': commandMode }" :aria-label="commandMode ? ui('退出 Command 模式', 'Exit Command mode') : ui('进入 Command 模式', 'Open Command mode')" :aria-pressed="commandMode" @click="modeToggle"><span class="wk-mode-base"><span class="wk-mode-dot"></span>Normal</span><span class="wk-mode-cover"><AppIcon name="terminal" :size="15" />Command</span></button><div class="wk-input-method"><AppIcon :name="inputMethod" :size="16" /><span>{{ inputMethod }}</span></div><span class="wk-back-hint"><kbd>Esc</kbd> {{ ui('返回', 'Back') }}</span></div>
        <div class="wk-window-dock" :aria-label="ui('窗口', 'Windows')">
          <button v-for="[id, win] in activeWindows" :key="id" class="wk-dock-tab wk-panel" :data-dock="id"
            :aria-label="`${win.minimized ? ui('恢复', 'Restore') : ui('聚焦', 'Focus')} ${windowTitle(id)}`" @click="openWindow(id)">
            <AppIcon :name="windowIcons[id]" :size="15" />
            <span>{{ id === 'readme' ? readme?.name : id === 'apply' ? windowTitle(id) : id }}</span>
            <i :class="{ minimized: win.minimized }"></i>
          </button>
        </div>
        <div class="wk-status-right"><button class="wk-theme wk-panel" :aria-label="t(theme === 'light' ? 'switchDark' : 'switchLight')" @click="toggleSoftTheme"><span class="wk-theme-icons" aria-hidden="true"><AppIcon class="wk-sun" name="sun" :size="22" /><AppIcon class="wk-moon" name="moon" :size="22" /></span></button><div class="wk-clock wk-panel" :title="ui('北京时间 · UTC+8', 'Beijing time · UTC+8')"><time :datetime="now.toISOString()">{{ clock }}</time><span>{{ date }}</span></div></div>
      </div>
      <nav class="wk-filings" :aria-label="ui('网站备案', 'Website filings')">
        <span lang="zh-CN">{{ site.filing.siteName }}</span>
        <a lang="zh-CN" href="https://beian.miit.gov.cn/" target="_blank" rel="noopener noreferrer">{{ site.filing.icp }}</a>
        <a lang="zh-CN" :href="`https://beian.mps.gov.cn/#/query/webSearch?code=${site.filing.publicSecurityNumber}`" target="_blank" rel="noopener noreferrer">
          <img :src="filingBadge" alt="" width="62" height="67" />赣公网安备{{ site.filing.publicSecurityNumber }}号
        </a>
      </nav>
    </footer>
    <template v-for="(win, id) in windows" :key="id">
      <WorkspaceWindow v-if="win" :id="id" :icon="windowIcons[id]" :title="windowTitle(id)" :shown="!win.minimized && available(id)"
        :z="win.z" :dock="win.dock" v-bind="windowSizes[id]" @activate="activateWindow(id)" @close="closeWindow(id)" @minimize="minimizeWindow(id)">
        <div v-if="id === 'mail'" class="wk-mail-content"><div class="wk-mail-art" aria-hidden="true"><AppIcon name="mail" :size="62" /></div><h2>say hello<span>.</span></h2><p>{{ locale === 'zh' ? '通过邮箱联系我。' : 'The best way to reach me is by email.' }}</p><a class="wk-mail-address" :href="`mailto:${site.email}`">{{ site.email }}</a><div class="wk-mail-actions"><a class="wk-action" :href="`mailto:${site.email}`">{{ locale === 'zh' ? '写邮件' : 'Write an email' }}<AppIcon name="arrow" :size="16" /></a><button class="wk-quiet-action" @click="copyEmail">{{ locale === 'zh' ? '复制地址' : 'Copy address' }}</button></div><p class="wk-inline-status" role="status">{{ copied }}</p></div>
        <div v-else-if="id === 'terminal'" class="wk-terminal"><div class="wk-terminal-output" role="log"><p v-for="(line, index) in terminalLines" :key="index">{{ line }}</p></div><form class="wk-terminal-prompt" @submit.prevent="runCommand"><label for="wk-command">gulfcode<span class="wk-prompt-path">:~/{{ section }}</span> &gt;</label><TerminalCommandLine v-model="command" :label="ui('终端命令', 'Terminal command')" @complete="completeCommand" /></form><p class="wk-terminal-hint"><kbd>Tab</kbd> {{ ui('补全', 'Complete') }} <span aria-hidden="true">·</span> <kbd>Enter</kbd> {{ ui('执行', 'Run') }}</p></div>
        <WorkspaceFriendApplication v-else-if="id === 'apply'" @sending="sendingApplication = $event"
          @mail="openWindow('mail', $event)" @done="closeWindow('apply')" />
        <WorkspaceAbout v-else-if="id === 'about'" v-model:revealed="bioRevealed" />
        <WorkspaceReadme v-else-if="readme" :repo="readme" :only-title="titleOnlyReadme" />
      </WorkspaceWindow>
    </template>
  </div>
</template>
