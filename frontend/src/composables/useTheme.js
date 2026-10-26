import { nextTick, ref, watch } from 'vue'

// index.html restores the saved preference before the first paint.
const theme = ref(document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light')
let transitionCleanup
let activeTransition
let changeId = 0
let desiredTheme = theme.value

function fadeTheme(value) {
  const root = document.documentElement
  clearTimeout(transitionCleanup)
  // Only animate deliberate changes, never initial restoration or page reload.
  root.classList.add('theme-transition')
  // Commit the transition rules before changing the colors in the same event.
  getComputedStyle(root).backgroundColor
  theme.value = value
  transitionCleanup = setTimeout(() => root.classList.remove('theme-transition'), 600)
}

// The new workspace uses continuous color interpolation, without a page snapshot.
// Its CSS owns the individual color and icon transitions, including interruption.
function toggleSoftTheme() {
  ++changeId
  activeTransition?.skipTransition()
  clearTimeout(transitionCleanup)
  document.documentElement.classList.remove('theme-reveal', 'theme-transition')
  desiredTheme = theme.value === 'light' ? 'dark' : 'light'
  theme.value = desiredTheme
}

async function toggleTheme(event) {
  const root = document.documentElement
  const id = ++changeId
  desiredTheme = desiredTheme === 'light' ? 'dark' : 'light'
  const target = desiredTheme
  activeTransition?.skipTransition()
  clearTimeout(transitionCleanup)
  root.classList.remove('theme-transition')
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    root.classList.remove('theme-reveal')
    theme.value = target
    return
  }
  if (!document.startViewTransition) {
    fadeTheme(target)
    return
  }
  // Keyboard activation uses the button center too, rather than the viewport corner.
  const bounds = (event?.currentTarget || document.querySelector('.theme-button'))?.getBoundingClientRect()
  const x = Math.max(0, Math.min(innerWidth, bounds ? bounds.left + bounds.width / 2 : innerWidth / 2))
  const y = Math.max(0, Math.min(innerHeight, bounds ? bounds.top + bounds.height / 2 : 0))
  const radius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y))
  root.classList.add('theme-reveal')
  try {
    const transition = document.startViewTransition(async () => {
      if (id !== changeId) return
      theme.value = target
      await nextTick()
    })
    activeTransition = transition
    // Handle both promises even if a rapid second click skips this snapshot.
    const finished = transition.finished.catch(() => {})
    await transition.ready
    if (id !== changeId) return
    root.animate({ clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] }, {
      duration: 620, easing: 'cubic-bezier(.22, 1, .36, 1)', pseudoElement: '::view-transition-new(root)',
    })
    await finished
  } catch {
    if (id === changeId) theme.value = target
  } finally {
    if (id === changeId) { root.classList.remove('theme-reveal'); activeTransition = undefined }
  }
}

watch(theme, (value) => {
  document.documentElement.dataset.theme = value
  const workspace = document.documentElement.hasAttribute('data-workspace')
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', workspace
    ? (value === 'dark' ? '#101a1d' : '#eaf0ef')
    : (value === 'dark' ? '#101114' : '#f5f5f7'))
  try { localStorage.setItem('gulfcode-theme', value) } catch { /* Toggling still works when storage is unavailable. */ }
}, { immediate: true, flush: 'sync' })

export function useTheme() {
  return { theme, toggleTheme, toggleSoftTheme, finishThemeReveal: () => {
    activeTransition?.skipTransition()
    document.documentElement.classList.remove('theme-reveal')
  } }
}
