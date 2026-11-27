<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { site } from '../config/site.js'
import { useLanguage } from '../composables/useLanguage.js'

const props = defineProps({ projects: Array })
const emit = defineEmits(['readme', 'ripple'])
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const viewport = ref(null), width = ref(600), zoom = ref(1), pan = ref(0), vertical = ref(0)
const phase = ref(0), reduced = ref(false), dragging = ref(false), pulses = ref([])
const hovered = ref(null), focused = ref(null)
const surfaceHeight = 280
const nodeGap = 200
let observer, frame, media, drag, bounce, moved = false
const origin = computed(() => props.projects.length === 1
  ? Math.min(220, width.value * .46)
  : Math.min(138, width.value * .39))
const pointX = index => origin.value + index * nodeGap * zoom.value + pan.value
const waveY = x => 150 + Math.min(1, x / 90) * (vertical.value + (reduced.value ? 0 : Math.sin(x / 105 + phase.value) * 3 + Math.sin(x / 61 - phase.value * .7) * 1.5) + pulses.value.reduce((sum, pulse) => {
  const age = phase.value - pulse.time
  return sum + Math.sin(age * 14 - Math.abs(x - pulse.x) / 40) * 9 * Math.exp(-age * 2.8) * Math.exp(-Math.abs(x - pulse.x) / 180)
}, 0))
function waterPath(start, end, step) {
  const points = []
  for (let x = start; x <= end; x += step) points.push(`${x},${waveY(x).toFixed(2)}`)
  return `M${points.join(' L')}`
}
const water = computed(() => waterPath(0, width.value + 16, 16))
const highlightPaths = computed(() => {
  const localPath = index => {
    if (index === null || dragging.value) return ''
    const x = pointX(index)
    return waterPath(Math.round(x) - 56, Math.round(x) + 56, 4)
  }
  return { pointer: localPath(hovered.value), keyboard: localPath(focused.value) }
})
function clampPan() {
  const length = origin.value + 100 + Math.max(0, props.projects.length - 1) * nodeGap * zoom.value
  pan.value = Math.min(120, Math.max(Math.min(-160, width.value - length), pan.value))
  vertical.value = Math.min(42, Math.max(-42, vertical.value))
}
function changeZoom(value, anchor = width.value / 2) {
  const next = Math.min(2.5, Math.max(.55, value)), ratio = next / zoom.value
  pan.value = anchor - (anchor - pan.value - origin.value) * ratio - origin.value
  zoom.value = next; clampPan()
}
function wheel(event) {
  event.preventDefault()
  if (event.shiftKey || Math.abs(event.deltaX) > Math.abs(event.deltaY)) { pan.value -= event.deltaX || event.deltaY; clampPan() }
  else changeZoom(zoom.value * Math.exp(-event.deltaY * .0015), event.clientX - viewport.value.getBoundingClientRect().left)
}
function start(event) {
  if (event.button !== 0) return
  moved = false
  drag = { x: event.clientX, y: event.clientY, pan: pan.value, vertical: vertical.value, pointer: event.pointerId }
  // Capture on empty water only; a node must retain its click target.
  if (!event.target.closest('button')) viewport.value.setPointerCapture(event.pointerId)
}
function move(event) {
  if (!drag || event.pointerId !== drag.pointer) return
  const dx = event.clientX - drag.x, dy = event.clientY - drag.y
  if (Math.hypot(dx, dy) > 5) moved = true
  if (!moved) return
  if (!viewport.value.hasPointerCapture(event.pointerId)) viewport.value.setPointerCapture(event.pointerId)
  dragging.value = true; pan.value = drag.pan + dx; vertical.value = drag.vertical + dy; clampPan()
}
function end() { drag = null; dragging.value = false }
function press(repo, index, event) {
  if (moved && event.detail !== 0) { moved = false; return }
  const target = event.currentTarget
  const box = target.getBoundingClientRect()
  emit('ripple', box.x + box.width / 2)
  bounce?.cancel()
  if (reduced.value) { emit('readme', repo, event); return }

  const ball = target.querySelector('.wk-node-spring')
  const dip = ball.animate([
    { transform: 'translateY(0)' },
    { transform: 'translateY(14px)', offset: .38 },
    { transform: 'translateY(-9px)' },
  ], { duration: 340, easing: 'ease-out', fill: 'forwards' })
  bounce = dip
  pulses.value = [...pulses.value, { x: pointX(index), time: phase.value }].slice(-4)
  // Wait for the rendered rebound before the detail window overlaps the node.
  dip.onfinish = () => {
    if (bounce !== dip || !target.isConnected) return
    dip.cancel()
    if (!reduced.value) {
      bounce = ball.animate([
        { transform: 'translateY(-9px)' },
        { transform: 'translateY(3px)', offset: .5 },
        { transform: 'translateY(0)' },
      ], { duration: 280, easing: 'ease-out' })
    }
    emit('readme', repo, { currentTarget: target })
  }
}
async function focusProject(id) {
  const index = props.projects.findIndex(repo => repo.id === id)
  if (index < 0) return
  const x = pointX(index)
  if (x < 80 || x > width.value - 80) { pan.value += width.value / 2 - x; clampPan() }
  await nextTick()
  viewport.value.querySelector(`[data-project-id="${id}"]`)?.focus({ preventScroll: true })
}
function nodeKeys(index, event) {
  if (!['h', 'l', 'ArrowLeft', 'ArrowRight'].includes(event.key) || event.altKey || event.ctrlKey || event.metaKey) return
  event.preventDefault(); event.stopPropagation()
  const next = Math.max(0, Math.min(props.projects.length - 1, index + (['h', 'ArrowLeft'].includes(event.key) ? -1 : 1)))
  focusProject(props.projects[next].id)
}
function reset() { zoom.value = 1; pan.value = 0; vertical.value = 0; clampPan() }
function tick(now) {
  if (!document.hidden && !reduced.value) {
    phase.value = now / 1000
    pulses.value = pulses.value.filter(pulse => phase.value - pulse.time < 2.5)
  }
  frame = requestAnimationFrame(tick)
}
function motionChanged() {
  reduced.value = media.matches; pulses.value = []; cancelAnimationFrame(frame)
  if (reduced.value) {
    if (bounce?.playState === 'running') bounce.finish()
  } else frame = requestAnimationFrame(tick)
}
watch(() => props.projects, () => { bounce?.cancel(); hovered.value = null; focused.value = null; reset() })
onMounted(() => {
  observer = new ResizeObserver(() => { width.value = viewport.value.clientWidth; clampPan() }); observer.observe(viewport.value)
  media = matchMedia('(prefers-reduced-motion: reduce)'); media.addEventListener('change', motionChanged); motionChanged()
})
onBeforeUnmount(() => { bounce?.cancel(); observer?.disconnect(); cancelAnimationFrame(frame); media?.removeEventListener('change', motionChanged) })
defineExpose({
  focusProject(id) {
    bounce?.cancel()
    return focusProject(id)
  },
})
</script>

<template>
  <section class="wk-project-canvas" :aria-label="ui('项目时间轴', 'Project timeline')">
    <div class="wk-timeline-tools">
      <span>{{ ui('仓库创建日期', 'Repository created') }}</span>
      <div><button :aria-label="ui('缩小时间轴', 'Zoom out timeline')" :disabled="zoom <= .55" @click="changeZoom(zoom / 1.2)">−</button><output :aria-label="ui('时间轴缩放', 'Timeline zoom')">{{ Math.round(zoom * 100) }}%</output><button :aria-label="ui('放大时间轴', 'Zoom in timeline')" :disabled="zoom >= 2.5" @click="changeZoom(zoom * 1.2)">+</button><button @click="reset">{{ ui('复位', 'Reset') }}</button></div>
    </div>
    <div class="wk-timeline">
      <a class="wk-timeline-profile" :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer" :aria-label="ui('GitHub 主页', 'GitHub profile')"><img :src="site.avatarUrl" alt="GitHub avatar" /><span>{{ site.githubUsername }}</span></a>
      <div ref="viewport" class="wk-timeline-viewport" :class="{ dragging }" :style="{ height: `${surfaceHeight}px`, '--water-offset': `${vertical}px` }" @wheel="wheel" @pointerdown="start" @pointermove="move" @pointerup="end" @pointercancel="end" @lostpointercapture="end">
        <svg class="wk-timeline-water" :viewBox="`0 0 ${width} ${surfaceHeight}`" preserveAspectRatio="none" aria-hidden="true">
          <path class="wk-water-fill" :d="`${water} L${width + 16},${surfaceHeight} L0,${surfaceHeight} Z`" />
          <path class="wk-water-line" :d="water" />
          <path class="wk-water-glint wk-water-glint-pointer" :d="highlightPaths.pointer" />
          <path class="wk-water-glint wk-water-glint-keyboard" :d="highlightPaths.keyboard" />
        </svg>
        <button v-for="(repo, index) in projects" :key="repo.id" class="wk-timeline-node" :class="{ 'caption-below': index % 2 === 0 }" :data-project-id="repo.id" :style="{ left: `${pointX(index)}px`, top: `${150 + vertical}px` }" aria-haspopup="dialog" @pointerenter="hovered = index" @pointerleave="hovered = null" @focus="focused = index" @blur="focused = null" @click="press(repo, index, $event)" @keydown="nodeKeys(index, $event)">
          <span class="wk-node-caption"><strong>{{ repo.name }}</strong><time :datetime="repo.date">{{ repo.date }}</time></span>
          <span class="wk-node-float" :style="{ transform: `translateY(${waveY(pointX(index)) - 150 - vertical}px)` }"><span class="wk-node-spring"><span class="wk-node-dot" aria-hidden="true"></span></span></span>
        </button>
      </div>
    </div>
  </section>
</template>
