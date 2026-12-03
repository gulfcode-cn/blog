<script setup>
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useLanguage } from '../composables/useLanguage.js'
import { chartHeight, chartWidth, sampleDepth } from '../lib/bathymetry.js'

const props = defineProps({ active: Boolean })
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const map = ref(null), scrollTop = ref(0), live = ref('')
const probe = shallowRef(null), marker = shallowRef(null), progress = ref(0)
const phase = ref('idle')
const clamp = (value, min, max) => Math.min(max, Math.max(min, value))
const dot = [0, 3.25, 1.8, 3.25, 3.25, 1.8, 3.25, 0, 3.25, -1.8, 1.8, -3.25, 0, -3.25, -1.8, -3.25, -3.25, -1.8, -3.25, 0, -3.25, 1.8, -1.8, 3.25, 0, 3.25]
const drop = [0, 0, 1.9, -3.6, 8, -9.9, 8, -13.5, 8, -18.2, 4.6, -21.8, 0, -21.8, -4.6, -21.8, -8, -18.2, -8, -13.5, -8, -9.9, -1.9, -3.6, 0, 0]
const outline = computed(() => {
  const points = dot.map((coordinate, i) => (coordinate + (drop[i] - coordinate) * progress.value).toFixed(2))
  return `M${points.slice(0, 2).join(' ')}C${points.slice(2).join(' ')}Z`
})
const motion = matchMedia('(prefers-reduced-motion: reduce)')
const crop = matchMedia('(max-width: 720px)')
const directions = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }

let stage, observer, pin, frame = 0, sampleFrame = 0, pending, press, armed, usingKeys = false
const dimensions = shallowRef({ width: 0, height: 0, scale: 1, blockers: [] })

function measure() {
  const bounds = stage.getBoundingClientRect()
  const width = stage.clientWidth, height = stage.clientHeight
  const blockers = [...stage.querySelectorAll('.wk-identity, .wk-welcome, .wk-composition :is(a, button)'),
    ...stage.closest('.wk-desktop').querySelectorAll('.wk-shared-identity:not(.is-compact) :is(.wk-avatar-frame, .wk-satellite)')]
    .map(el => {
      const rect = el.getBoundingClientRect()
      return { left: rect.left - bounds.left - 5, top: rect.top - bounds.top - 5,
        right: rect.right - bounds.left + 5, bottom: rect.bottom - bounds.top + 5 }
    })
  dimensions.value = { width, height, scale: crop.matches ? 1.35 : 1, blockers }
  scrollTop.value = stage.scrollTop
}

function screenPoint(point) {
  const { width, height, scale } = dimensions.value
  return { x: width * (.5 + (point.x / chartWidth - .5) * scale), y: height * point.y / chartHeight }
}

function chartPoint(x, y) {
  const { width, height, scale } = dimensions.value
  return { x: chartWidth * (.5 + (x / width - .5) / scale), y: chartHeight * y / height }
}

function overlaps(x, y, width = 0, height = 0) {
  return dimensions.value.blockers.some(box =>
    x + width >= box.left && x <= box.right && y + height >= box.top && y <= box.bottom)
}

function position(point, above = 0) {
  if (!props.active || !point) return null
  const { x, y } = screenPoint(point)
  const { width, height } = dimensions.value
  return x >= 0 && x <= width && y >= 0 && y <= height && !overlaps(x - 7, y - above, 14, above + 5)
    ? { x, y } : null
}

const markerPosition = computed(() => position(marker.value, 22 * progress.value))
const reading = computed(() => {
  const local = position(probe.value)
  if (!local) return null
  const depth = sampleDepth(probe.value.x, probe.value.y)
  const { width, height } = dimensions.value
  const labelWidth = `${depth} m`.length * 8 + 2
  const options = [[local.x + 9, local.y - 22], [local.x - labelWidth - 9, local.y - 22],
    [local.x + 9, local.y + 8], [local.x - labelWidth - 9, local.y + 8]]
  for (const [left, top] of options) {
    const x = clamp(left, 4, width - labelWidth - 4), y = clamp(top, 4, height - 18)
    if (!overlaps(x, y, labelWidth, 16)) return { ...local, depth, tip: { x, y } }
  }
  return { ...local, depth, tip: null }
})

const styleAt = point => ({ left: `${point.x}px`, top: `${point.y}px` })
function describe(point) {
  const depth = sampleDepth(point.x, point.y)
  const coords = `X ${Math.round(point.x / chartWidth * 100)}, Y ${Math.round(point.y / chartHeight * 100)}`
  return ui(`示意水深 ${depth} 米，${coords}`, `Illustrative depth ${depth} metres, ${coords}`)
}

function snap() {
  cancelAnimationFrame(frame)
  frame = 0
  marker.value = pin
  progress.value = pin ? 1 : 0
  phase.value = pin ? 'set' : 'idle'
}

function animatePin() {
  cancelAnimationFrame(frame)
  if (motion.matches || document.hidden) return snap()
  const retracting = marker.value && marker.value !== pin
  if (!retracting && !pin) return snap()
  if (!marker.value) marker.value = pin
  const startValue = progress.value, end = retracting ? 0 : 1
  const duration = (retracting ? (pin ? 100 : 150) : 230) * Math.abs(startValue - end)
  const started = performance.now()
  phase.value = retracting ? 'retracting' : 'forming'
  function tick(now) {
    const time = duration ? clamp((now - started) / duration, 0, 1) : 1
    const eased = time ** 2 * (3 - 2 * time)
    progress.value = startValue + (end - startValue) * eased
    if (time < 1) frame = requestAnimationFrame(tick)
    else if (retracting && pin) {
      marker.value = pin
      animatePin()
    } else snap()
  }
  frame = requestAnimationFrame(tick)
}

function hitPin(point) {
  if (!markerPosition.value || !pin) return false
  const a = screenPoint(point), b = screenPoint(pin)
  const dx = a.x - b.x, dy = a.y - b.y
  return Math.hypot(dx, dy) < 13 || Math.hypot(dx, dy + 13) < 10
}

function mark(point) {
  if (!position(point)) return
  const retracting = hitPin(point)
  pin = retracting ? null : point
  armed = null
  probe.value = null
  animatePin()
  live.value = retracting ? ui('已撤除标记', 'Pin removed') : ui(`已落针。${describe(point)}`, `Pin placed. ${describe(point)}`)
}

function fromPointer(event) {
  const bounds = map.value.getBoundingClientRect()
  return chartPoint(event.clientX - bounds.left, event.clientY - bounds.top)
}

function clearProbe() {
  cancelAnimationFrame(sampleFrame)
  sampleFrame = 0
  probe.value = null
}

function hover(event) {
  if (event.pointerType === 'touch') return
  usingKeys = false
  armed = null
  pending = { x: event.clientX, y: event.clientY }
  if (!sampleFrame) sampleFrame = requestAnimationFrame(() => {
    sampleFrame = 0
    const bounds = map.value.getBoundingClientRect()
    const point = chartPoint(pending.x - bounds.left, pending.y - bounds.top)
    probe.value = position(point) ? point : null
  })
}

function down(event) {
  if (!event.isPrimary || event.button !== 0) return
  usingKeys = false
  press = { id: event.pointerId, x: event.clientX, y: event.clientY }
}

function up(event) {
  if (press?.id !== event.pointerId) return
  const moved = Math.hypot(event.clientX - press.x, event.clientY - press.y)
  press = null
  if (moved > 8) {
    armed = null
    return
  }
  clearProbe()
  const point = fromPointer(event)
  if (!position(point)) return
  if (event.pointerType === 'touch' && !hitPin(point)) {
    const local = screenPoint(point), previous = armed && screenPoint(armed)
    if (!previous || Math.hypot(local.x - previous.x, local.y - previous.y) >= 13) {
      probe.value = armed = point
      live.value = ui(`${describe(point)}。再次轻点落针。`, `${describe(point)}. Tap again to place the pin.`)
      return
    }
    mark(armed)
    return
  }
  mark(point)
}

function cancelGesture() {
  press = armed = null
  clearProbe()
}

function focusProbe() {
  if (!map.value.matches(':focus-visible')) return
  measure()
  usingKeys = true
  const point = keyboardPoint()
  probe.value = point
  if (point) live.value = describe(point)
}

function keyboardPoint() {
  const { width, height } = dimensions.value
  return [probe.value, pin, chartPoint(width * .2, height * .25), chartPoint(width * .8, height * .15)]
    .find(point => position(point))
}

function keyboard(event) {
  if (event.altKey || event.ctrlKey || event.metaKey || event.isComposing) return
  const direction = directions[event.key]
  if (!direction && !['Enter', ' ', 'Delete'].includes(event.key)) return
  event.preventDefault()
  usingKeys = true
  armed = null
  if (event.key === 'Delete') {
    if (!event.repeat && pin) {
      pin = null
      clearProbe()
      animatePin()
      live.value = ui('已撤除标记', 'Pin removed')
    }
  } else if (!direction) {
    if (!event.repeat) mark(keyboardPoint())
  } else {
    const point = keyboardPoint()
    if (!point) return
    const { width } = dimensions.value, step = event.shiftKey ? .05 : .01
    const [dx, dy] = direction
    const minX = chartPoint(0, 0).x, maxX = chartPoint(width, 0).x
    const next = { ...point }
    for (let i = 0; i < 100; i++) {
      next.x = clamp(next.x + dx * chartWidth * step, minX, maxX)
      next.y = clamp(next.y + dy * chartHeight * step, 0, chartHeight)
      if (position(next)) {
        probe.value = next
        live.value = describe(next)
        break
      }
    }
  }
}

function outside(event) {
  if (props.active && !map.value.contains(event.target)) cancelGesture()
}
function preferenceChanged() {
  if (motion.matches || document.hidden) snap()
}

watch(() => props.active, active => {
  if (active) measure()
  else {
    cancelGesture()
    snap()
    live.value = ''
  }
}, { flush: 'post' })

onMounted(() => {
  stage = map.value.parentElement
  observer = new ResizeObserver(measure)
  observer.observe(stage)
  observer.observe(stage.querySelector('.wk-composition'))
  stage.addEventListener('scroll', measure, { passive: true })
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('visibilitychange', preferenceChanged)
  motion.addEventListener('change', preferenceChanged)
  crop.addEventListener('change', measure)
  measure()
})
onBeforeUnmount(() => {
  cancelGesture()
  cancelAnimationFrame(frame)
  observer.disconnect()
  stage.removeEventListener('scroll', measure)
  document.removeEventListener('pointerdown', outside, true)
  document.removeEventListener('visibilitychange', preferenceChanged)
  motion.removeEventListener('change', preferenceChanged)
  crop.removeEventListener('change', measure)
})
</script>

<template>
  <div ref="map" class="depth-map" tabindex="0" role="group" data-testid="depth-map"
    aria-keyshortcuts="ArrowLeft ArrowRight ArrowUp ArrowDown Enter Space Delete"
    :aria-label="ui('示意等深图。方向键移动探针，回车或空格落针，Delete 撤针。', 'Illustrative depth chart. Use arrow keys to probe, Enter or Space to mark, and Delete to clear.')"
    :style="{ translate: `0 ${scrollTop}px` }" @focus="focusProbe" @blur="clearProbe"
    @keydown="keyboard" @click="!$event.detail && !$event.pointerType && mark(keyboardPoint())"
    @pointermove="hover" @pointerleave="!usingKeys && $event.pointerType !== 'touch' && cancelGesture()"
    @pointerdown="down" @pointerup="up" @pointercancel="cancelGesture">
    <span v-if="reading" class="depth-probe" :style="styleAt(reading)" aria-hidden="true"></span>
    <span v-if="reading?.tip" data-testid="depth-tip" class="depth-tip" :style="styleAt(reading.tip)" aria-hidden="true">{{ reading.depth }} m</span>
    <svg v-if="markerPosition" class="depth-pin" data-testid="depth-pin" :data-stage="phase" :data-progress="progress"
      :style="styleAt(markerPosition)" viewBox="-12 -24 24 28" aria-hidden="true">
      <path :d="outline" fill="currentColor" />
      <circle :cy="-13.5 * progress" :r="2.3 * clamp((progress - .26) / .74, 0, 1)" fill="var(--wk-panel)" />
    </svg>
    <span class="visually-hidden" role="status" aria-atomic="true">{{ live }}</span>
  </div>
</template>

<style scoped>
.depth-map { position: absolute; inset: 0; touch-action: pan-y pinch-zoom; }
.depth-map:focus-visible { outline: 2px solid var(--wk-focus); outline-offset: -4px; }
.depth-probe, .depth-pin, .depth-tip { position: absolute; pointer-events: none; }
.depth-probe { width: 6.5px; height: 6.5px; border-radius: 50%; translate: -50% -50%; background-color: var(--wk-accent); transition: background-color var(--wk-theme-timing); }
.depth-pin { width: 24px; height: 28px; margin: -24px 0 0 -12px; color: var(--wk-accent); transition: color var(--wk-theme-timing); }
.depth-pin circle { transition: fill var(--wk-theme-timing); }
.depth-tip { color: var(--wk-ink); font: 500 13px/1.2 var(--wk-mono); white-space: nowrap; text-shadow: 0 0 2px var(--wk-panel); transition: color var(--wk-theme-timing); }
</style>
