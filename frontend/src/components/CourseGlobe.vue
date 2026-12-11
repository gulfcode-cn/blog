<script setup>
import { onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { useLanguage } from '../composables/useLanguage.js'
import artwork from '../assets/course-network.svg?raw'
import { globeDiameter, globeProjection, initialLongitude, originalSurface, prepareCourseGlobe, svgPoint, visibleGlobeLine, wrapLongitude } from '../lib/course-globe.js'

const { locale } = useLanguage()
const stage = ref(null)
const motion = ref('idle')
const announcement = ref('')
const preference = window.matchMedia('(prefers-reduced-motion: reduce)')
const drawing = artwork.replaceAll('iv-plate-grid', `course-grid-${useId()}`).replace('xMidYMid slice', 'xMidYMid meet')
const velocityWindowMs = 90
let longitude = initialLongitude
let target = longitude
let gesture
let paintFrame = 0
let motionFrame = 0
let grid, land, cables, markers, geometry, originalPaths

function paint() {
  if (!geometry) return
  const project = globeProjection(longitude)
  const current = wrapLongitude(longitude)
  stage.value.dataset.longitude = current.toFixed(2)

  if (current === initialLongitude) {
    for (const [layer, path] of originalPaths) layer.setAttribute('d', path)
  } else {
    grid.setAttribute('d', geometry.grid.map(row => visibleGlobeLine(row, project)).join(''))
    cables.setAttribute('d', geometry.cables.map(cable => visibleGlobeLine(cable, project)).join(''))
    let dots = ''
    for (const point of geometry.dots) {
      const projected = project(point)
      if (projected[2] >= 0) dots += 'M' + svgPoint(projected) + 'h.2'
    }
    land.setAttribute('d', dots)
  }

  for (const { node, point } of markers) {
    const [x, y, depth] = project(point)
    node.style.display = depth >= 0 ? '' : 'none'
    node.setAttribute('cx', x.toFixed(1))
    node.setAttribute('cy', y.toFixed(1))
  }
}

function announceLongitude() {
  const angle = Math.round(wrapLongitude(longitude))
  const value = Math.abs(angle) + '°'
  if (locale.value === 'zh') {
    const direction = angle < 0 ? '西经 ' : '东经 '
    announcement.value = '中央经线：' + (angle === 0 || Math.abs(angle) === 180 ? value : direction + value)
  } else {
    const direction = angle < 0 ? ' W' : ' E'
    announcement.value = 'Central meridian: ' + (angle === 0 || Math.abs(angle) === 180 ? value : value + direction)
  }
}

function stopMotion() {
  cancelAnimationFrame(motionFrame)
  motionFrame = 0
  motion.value = 'idle'
}

function moveTo(next, phase, duration, ease) {
  stopMotion()
  const from = longitude
  target = next
  announcement.value = ''
  if (preference.matches || from === next) {
    longitude = next
    paint()
    announceLongitude()
    return
  }

  motion.value = phase
  const start = performance.now()
  function frame(now) {
    const elapsed = Math.min(1, (now - start) / duration)
    longitude = elapsed < 1 ? from + (next - from) * ease(elapsed) : next
    paint()
    if (elapsed < 1) motionFrame = requestAnimationFrame(frame)
    else {
      stopMotion()
      announceLongitude()
    }
  }
  motionFrame = requestAnimationFrame(frame)
}

function step(event) {
  if (event.altKey || event.ctrlKey || event.metaKey || event.isComposing) return
  if (!['ArrowLeft', 'ArrowRight', 'Home'].includes(event.key)) return
  event.preventDefault()
  event.stopPropagation()
  if (gesture) return

  const base = motion.value === 'step' ? target : longitude
  const next = event.key === 'Home'
    ? longitude + wrapLongitude(initialLongitude - longitude)
    : base + (event.key === 'ArrowLeft' ? -15 : 15)
  moveTo(next, 'step', 180, t => 1 - (1 - t) ** 2)
}

function startDrag(event) {
  if (!event.isPrimary || event.button !== 0 || gesture) return
  const wasMoving = motion.value !== 'idle'
  stopMotion()
  target = longitude
  if (wasMoving) announceLongitude()

  const { width, height } = stage.value.getBoundingClientRect()
  const diameter = globeDiameter * Math.min(width / 440, height / 270)
  gesture = {
    id: event.pointerId,
    originX: event.clientX,
    originY: event.clientY,
    from: longitude,
    degreesPerPixel: 140 / Math.max(1, diameter),
    engaged: false,
    lastMove: event.timeStamp,
    samples: [{ angle: longitude, time: event.timeStamp }],
  }
  stage.value.setPointerCapture(event.pointerId)
}

function sampleDrag(drag, event) {
  const angle = drag.from - (event.clientX - drag.originX) * drag.degreesPerPixel
  const time = event.timeStamp
  const samples = drag.samples
  const previous = samples.at(-1)
  if (time < previous.time) return
  if (angle !== previous.angle) drag.lastMove = time
  if (time === previous.time) previous.angle = angle
  else samples.push({ angle, time })
  // Keep one sample at or before the boundary to measure motion across slow frames.
  while (samples.length > 1 && samples[1].time <= time - velocityWindowMs) samples.shift()
}

function releaseSpeed(samples) {
  const first = samples[0]
  const last = samples.at(-1)
  const elapsed = last.time - first.time
  if (elapsed < 8) return 0
  if (elapsed <= velocityWindowMs) return (last.angle - first.angle) / elapsed

  // Interpolate the unwrapped angle at the start of the final 90 ms.
  const second = samples[1]
  const fraction = (last.time - velocityWindowMs - first.time) / (second.time - first.time)
  const startAngle = first.angle + (second.angle - first.angle) * fraction
  return (last.angle - startAngle) / velocityWindowMs
}

function endGesture() {
  const drag = gesture
  gesture = null
  if (drag && stage.value.hasPointerCapture(drag.id)) stage.value.releasePointerCapture(drag.id)
  return drag
}

function drag(event) {
  if (gesture?.id !== event.pointerId) return
  const dx = Math.abs(event.clientX - gesture.originX)
  const dy = Math.abs(event.clientY - gesture.originY)
  if (!gesture.engaged) {
    if (dy > 6 && dy > dx * 1.2) {
      endGesture()
      return
    }
    if (dx < 6 || dx <= dy * 1.2) return
    gesture.engaged = true
    motion.value = 'dragging'
    announcement.value = ''
  }

  for (const point of event.getCoalescedEvents?.() ?? []) sampleDrag(gesture, point)
  sampleDrag(gesture, event)
  longitude = gesture.samples.at(-1).angle
  if (!paintFrame) paintFrame = requestAnimationFrame(() => {
    paintFrame = 0
    paint()
  })
}

function finishDrag(event) {
  if (gesture?.id !== event.pointerId) return
  const drag = endGesture()
  if (!drag.engaged) return

  cancelAnimationFrame(paintFrame)
  paintFrame = 0
  if (event.type === 'pointerup') {
    sampleDrag(drag, event)
    longitude = drag.samples.at(-1).angle
  }
  paint()
  stopMotion()

  const speed = releaseSpeed(drag.samples)
  if (event.type === 'pointerup' && !preference.matches && event.timeStamp - drag.lastMove < 65 && Math.abs(speed) >= .024) {
    const capped = Math.min(.21, Math.abs(speed))
    const duration = 180 + 150 * capped / .21
    moveTo(longitude + Math.sign(speed) * capped * duration / 3, 'inertia', duration, t => 1 - (1 - t) ** 3)
    return
  }
  target = longitude
  announceLongitude()
}

function preferenceChanged() {
  if (!preference.matches || !motionFrame) return
  if (motion.value === 'step') longitude = target
  stopMotion()
  target = longitude
  paint()
  announceLongitude()
}

function pause() {
  endGesture()
  stopMotion()
  cancelAnimationFrame(paintFrame)
  paintFrame = 0
  target = longitude
}

function visibilityChanged() {
  if (document.hidden) pause()
  else paint()
}

onMounted(() => {
  const svg = stage.value.querySelector('svg')
  ;[, grid, land, cables] = Array.from(svg.children).filter(node => node.localName === 'path')
  originalPaths = [grid, land, cables].map(layer => [layer, layer.getAttribute('d')])
  markers = Array.from(svg.children).filter(node => node.localName === 'circle').map(node => ({
    node,
    point: originalSurface(Number(node.getAttribute('cx')), Number(node.getAttribute('cy'))),
  }))
  geometry = prepareCourseGlobe(land.getAttribute('d'), cables.getAttribute('d'))
  preference.addEventListener('change', preferenceChanged)
  document.addEventListener('visibilitychange', visibilityChanged)
})

onBeforeUnmount(() => {
  pause()
  preference.removeEventListener('change', preferenceChanged)
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>

<template>
  <div
    ref="stage"
    class="course-plate course-globe"
    role="group"
    tabindex="0"
    aria-keyshortcuts="ArrowLeft ArrowRight Home"
    :aria-label="locale === 'zh'
      ? '课程网络地球。左右拖动或使用左右方向键旋转。按 Home 回到大西洋。'
      : 'Course network globe. Drag horizontally or use the left and right arrow keys to rotate. Press Home for the Atlantic view.'"
    data-testid="globe-stage"
    data-longitude="-34.00"
    :data-motion="motion"
    @keydown="step"
    @pointerdown="startDrag"
    @pointermove="drag"
    @pointerup="finishDrag"
    @pointercancel="finishDrag"
    @lostpointercapture="finishDrag"
  >
    <div class="course-globe-art" aria-hidden="true" v-html="drawing"></div>
    <span class="visually-hidden" role="status">{{ announcement }}</span>
  </div>
</template>

<style scoped>
.course-globe {
  position: relative;
  min-width: 0;
  background: #acccae;
  cursor: grab;
  touch-action: pan-y pinch-zoom;
  user-select: none;
}
.course-globe[data-motion="dragging"] { cursor: grabbing; }
.course-globe:focus-visible {
  outline: none;
}
.course-globe:focus-visible::after {
  content: '';
  position: absolute;
  inset: 3px;
  border: 2px solid #154a3c;
  pointer-events: none;
}
.course-globe-art {
  position: absolute;
  inset: 0;
  pointer-events: none;
}
.course-globe-art :deep(svg) {
  display: block;
  width: 100%;
  height: 100%;
}
</style>
