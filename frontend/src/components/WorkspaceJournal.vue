<script setup>
import { computed, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { useLanguage } from '../composables/useLanguage.js'
import journal from '../assets/journal.svg'
import journalSource from '../assets/journal.svg?raw'

const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const id = useId()
const shadeId = `${id}-journal-shade`
const coverPath = 'M85 66L259 39L321 226L147 253Z'
const original = new DOMParser().parseFromString(journalSource, 'image/svg+xml')
const layers = [...original.documentElement.children]
const coverIndex = layers.findIndex(layer => layer.getAttribute('d')?.startsWith(coverPath.slice(0, -1)))
const stationaryLayers = layers.slice(0, coverIndex).map(layer => layer.outerHTML).join('')
const faceLayers = layers.slice(coverIndex).map(layer => layer.outerHTML).join('')
  .replaceAll('mask0_3_2', `${id}-journal-mask`)

const progress = ref(0)
const open = ref(false)
const moving = ref(false)
const announcement = ref('')
const state = computed(() => moving.value ? 'moving' : open.value ? 'open' : 'closed')
const angle = computed(() => 149 * progress.value)
const cover = computed(() => {
  const radians = angle.value * Math.PI / 180
  const cos = Math.cos(radians), sin = Math.sin(radians)

  // Preserve the spine vector and project the cover's width as it tilts about that axis.
  const x = 85, y = 66, spineX = 62, spineY = 187, widthX = 174, widthY = -27
  const area = widthX * spineY - widthY * spineX
  const dx = widthX * cos - .40 * spineX * sin
  const dy = widthY * cos - .40 * spineY * sin
  const a = (dx * spineY - spineX * widthY) / area
  const b = (dy * spineY - spineY * widthY) / area
  const c = spineX * (widthX - dx) / area
  const d = (spineY * widthX - dy * spineX) / area

  // Show the thin board edge as the cover starts to lift off the paper.
  const thickness = Math.min(1, sin * 6) * .016
  const edgeX = thickness * (widthX * sin + .40 * spineX * cos)
  const edgeY = thickness * (widthY * sin + .40 * spineY * cos)
  const shadowWidth = 8 + 29 * sin
  return {
    matrix: `matrix(${[a, b, c, d, x - a * x - c * y, y - b * x - d * y].map(n => n.toFixed(5)).join(' ')})`,
    edge: `M${x + dx} ${y + dy}l${edgeX} ${edgeY} ${spineX} ${spineY} ${-edgeX} ${-edgeY}Z M${x + spineX} ${y + spineY}l${dx} ${dy} ${edgeX} ${edgeY}Z`,
    front: cos >= 0,
    shadowX: x + shadowWidth * .949,
    shadowY: y - shadowWidth * .315,
    shadowOpacity: .20 + .25 * sin,
  }
})

const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)')
let frame = 0
let lastFrame = 0
let velocity = 0
const stiffness = 17

function settle(announce = true) {
  cancelAnimationFrame(frame)
  frame = 0
  progress.value = Number(open.value)
  velocity = 0
  moving.value = false
  if (announce) announcement.value = open.value
    ? ui('手记封面已打开', 'Journal cover opened.')
    : ui('手记封面已合上', 'Journal cover closed.')
}

function advance(now) {
  const elapsed = Math.max(0, (now - lastFrame) / 1000)
  lastFrame = now
  const target = Number(open.value)
  const offset = progress.value - target
  // The critically damped curve keeps angle and angular velocity when reversing in flight.
  const decay = Math.exp(-stiffness * elapsed)
  const term = velocity + stiffness * offset
  progress.value = target + (offset + term * elapsed) * decay
  velocity = (velocity - stiffness * term * elapsed) * decay
  if (Math.abs(progress.value - target) < .0016 && Math.abs(velocity) < .03) settle()
  else frame = requestAnimationFrame(advance)
}

function toggleCover() {
  open.value = !open.value
  announcement.value = ''
  if (reducedMotion.matches) {
    settle()
    return
  }
  moving.value = true
  if (!frame) {
    lastFrame = performance.now()
    frame = requestAnimationFrame(advance)
  }
}

function ignoreHeldKey(event) {
  if (event.repeat && (event.key === 'Enter' || event.key === ' ')) event.preventDefault()
}

function updateMotion(event) {
  if (event.matches && moving.value) settle()
}

function stopWhenHidden() {
  if (document.hidden && moving.value) settle(false)
}

onMounted(() => {
  reducedMotion.addEventListener('change', updateMotion)
  document.addEventListener('visibilitychange', stopWhenHidden)
})
onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  reducedMotion.removeEventListener('change', updateMotion)
  document.removeEventListener('visibilitychange', stopWhenHidden)
})
</script>

<template>
  <img v-if="coverIndex < 0" :src="journal" alt="" />
  <button
    v-else
    type="button"
    class="journal-button"
    data-testid="book-cover"
    :data-state="state"
    :data-angle="angle.toFixed(2)"
    :aria-label="open ? ui('合上手记封面', 'Close the journal cover') : ui('打开手记封面', 'Open the journal cover')"
    :aria-expanded="open"
    @click="toggleCover"
    @keydown="ignoreHeldKey"
  >
    <svg viewBox="-95 -44 594 389" fill="none" aria-hidden="true" focusable="false">
      <defs>
        <linearGradient :id="shadeId" gradientUnits="userSpaceOnUse" x1="85" y1="66" :x2="cover.shadowX" :y2="cover.shadowY">
          <stop offset="0" stop-color="#46564a" />
          <stop offset=".42" stop-color="#71806c" stop-opacity=".47" />
          <stop offset="1" stop-color="#9ca58d" stop-opacity="0" />
        </linearGradient>
      </defs>
      <!-- Both HTML fragments come from the bundled, trusted illustration. -->
      <g data-layer="paper-block" v-html="stationaryLayers"></g>
      <g v-show="progress > 0" data-layer="stationary-page">
        <path :d="coverPath" fill="#dee0cf" stroke="#7a8473" stroke-width=".85" />
        <path d="M88 67L258 41L318 224L148 251Z" fill="#eeeada" />
        <path d="M92 68L151 246" stroke="#b8bca7" stroke-width=".6" />
        <path :d="coverPath" :fill="`url(#${shadeId})`" :opacity="cover.shadowOpacity" pointer-events="none" />
      </g>
      <path
        v-show="progress > 0"
        data-layer="board-edge"
        :d="cover.edge"
        fill="#637364"
        stroke="#324d42"
        stroke-width=".55"
        stroke-linejoin="round"
      />
      <g data-layer="hinged-cover" :transform="cover.matrix">
        <g v-show="cover.front" data-side="front" v-html="faceLayers"></g>
        <g v-show="!cover.front" data-side="lining">
          <path :d="coverPath" fill="#294c42" stroke="#26473f" stroke-width="1.2" stroke-linejoin="round" />
          <path d="M91 69L256 44L315 222L150 248Z" fill="#c9d0bb" stroke="#909b85" stroke-width=".75" />
          <path d="M93 71L149 243" stroke="#97a58e" stroke-width=".95" />
        </g>
        <path :d="coverPath" class="journal-focus" vector-effect="non-scaling-stroke" />
      </g>
    </svg>
  </button>
  <span class="visually-hidden" role="status">{{ announcement }}</span>
</template>

<style scoped>
.journal-button {
  width: 100%;
  height: 100%;
  min-height: 0;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  pointer-events: none;
  touch-action: manipulation;
  -webkit-tap-highlight-color: transparent;
}
.journal-button svg {
  display: block;
  width: 100%;
  height: 100%;
}
.journal-button [data-layer] {
  pointer-events: visiblePainted;
  cursor: pointer;
}
.journal-focus {
  stroke: transparent;
  stroke-width: 2;
  pointer-events: none;
}
.journal-button:focus-visible { outline: none; }
.journal-button:focus-visible .journal-focus { stroke: var(--wk-focus); }
</style>
