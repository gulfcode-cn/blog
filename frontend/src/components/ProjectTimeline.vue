<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { site } from '../config/site.js'
import { useLanguage } from '../composables/useLanguage.js'

const props = defineProps({ projects: Array })
const emit = defineEmits(['readme', 'ripple'])
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const controlsHint = computed(() => ui('拖动水面 · 滚轮缩放 · 方向键选择 · Enter 打开', 'Drag to pan · Scroll to zoom · Arrows to select · Enter to open'))
const viewport = ref(null), width = ref(600), zoom = ref(1), pan = ref(0), vertical = ref(0)
const phase = ref(0), reduced = ref(false), dragging = ref(false), pulses = ref([])
const surfaceHeight = 166
const waterline = 76
const nodeGap = 205
let observer, frame, media, drag, bounce, moved = false
const origin = computed(() => props.projects.length === 1
  ? Math.min(220, width.value * .46)
  : Math.min(232, width.value * .46))
const pointX = index => origin.value + index * nodeGap * zoom.value + pan.value
const waveY = x => waterline + Math.max(0, Math.min(1, (x - 48) / 90)) * (vertical.value + Math.sin(x / 105 + phase.value) * 3 + Math.sin(x / 61 - phase.value * .7) * 1.5 + pulses.value.reduce((sum, pulse) => {
  const age = phase.value - pulse.time
  return sum + Math.sin(age * 14 - Math.abs(x - pulse.x) / 40) * 9 * Math.exp(-age * 2.8) * Math.exp(-Math.abs(x - pulse.x) / 180)
}, 0))
const water = computed(() => {
  const points = []
  for (let x = 0; x <= width.value + 16; x += 16) points.push(`${x},${waveY(x).toFixed(2)}`)
  return `M${points.join(' L')}`
})
function clampPan() {
  const length = origin.value + 100 + Math.max(0, props.projects.length - 1) * nodeGap * zoom.value
  pan.value = Math.min(120, Math.max(Math.min(-160, width.value - length), pan.value))
  vertical.value = Math.min(20, Math.max(-20, vertical.value))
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
watch(() => props.projects, () => { bounce?.cancel(); reset() })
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
  <section class="wk-project-canvas" aria-describedby="timeline-controls-hint" :aria-label="ui('项目时间轴', 'Project timeline')">
    <p id="timeline-controls-hint" class="visually-hidden">{{ controlsHint }}</p>
    <div class="wk-timeline-tools">
      <header><h3>{{ ui('仓库时间轴', 'Repository timeline') }}</h3><span>{{ ui('按创建日期', 'By creation date') }}</span></header>
      <div><button :aria-label="ui('缩小时间轴', 'Zoom out timeline')" :disabled="zoom <= .55" @click="changeZoom(zoom / 1.2)">−</button><output :aria-label="ui('时间轴缩放', 'Timeline zoom')">{{ Math.round(zoom * 100) }}%</output><button :aria-label="ui('放大时间轴', 'Zoom in timeline')" :disabled="zoom >= 2.5" @click="changeZoom(zoom * 1.2)">+</button><button @click="reset">{{ ui('复位', 'Reset') }}</button></div>
    </div>
    <div class="wk-timeline" :style="{ '--waterline': `${waterline}px` }">
      <a class="wk-timeline-profile" :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer" :aria-label="ui('GitHub 主页', 'GitHub profile')"><img :src="site.avatarUrl" alt="" /></a>
      <div ref="viewport" class="wk-timeline-viewport" :title="controlsHint" :class="{ dragging }" :style="{ height: `${surfaceHeight}px`, '--water-offset': `${vertical}px` }" @wheel="wheel" @pointerdown="start" @pointermove="move" @pointerup="end" @pointercancel="end" @lostpointercapture="end">
        <svg class="wk-timeline-water" :viewBox="`0 0 ${width} ${surfaceHeight}`" preserveAspectRatio="none" aria-hidden="true">
          <path class="wk-water-fill" :d="`${water} L${width + 16},${surfaceHeight} L0,${surfaceHeight} Z`" />
          <path id="wk-water-surface" class="wk-water-line" :d="water" />
          <g class="wk-water-contours"><use v-for="n in 11" :key="n" href="#wk-water-surface" :transform="`translate(0 ${n * 8 - waterline * n * .12}) scale(1 ${1 + n * .12})`" /></g>
        </svg>
        <button v-for="(repo, index) in projects" :key="repo.id" class="wk-timeline-node" :class="{ 'caption-below': index % 2 === 0 }" :data-project-id="repo.id" :style="{ left: `${pointX(index)}px`, top: `${waterline + vertical}px` }" :title="repo.name" aria-haspopup="dialog" @click="press(repo, index, $event)" @keydown="nodeKeys(index, $event)">
          <span class="wk-node-caption"><strong>{{ repo.name }}</strong><time :datetime="repo.date">{{ repo.date }}</time></span>
          <span class="wk-node-float" :style="{ transform: `translateY(${waveY(pointX(index)) - waterline - vertical}px)` }"><span class="wk-node-spring"><span class="wk-node-dot" aria-hidden="true"></span></span></span>
        </button>
      </div>
    </div>
  </section>
</template>
