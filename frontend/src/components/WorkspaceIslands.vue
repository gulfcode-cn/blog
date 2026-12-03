<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useLanguage } from '../composables/useLanguage.js'
import artwork from '../assets/empty-friend.svg?raw'

const islands = [
  { id: 'west', x: 110, y: 147, zh: '西岛', en: 'West island' },
  { id: 'east', x: 292, y: 91, zh: '东岛', en: 'East island' },
]
const crossingTime = 720
const replyTime = 240
const holdTime = 550

const route = useRoute()
const { locale } = useLanguage()
const artworkElement = ref(null)
const path = ref('')
const phase = ref('idle')
const origin = ref(null)
const pulse = ref(null)
const ripple = ref(null)
const announcement = ref(null)
let seaRoute, distance, motion, frame, timer, announcementId = 0

const isChinese = computed(() => locale.value === 'zh')
const liveText = computed(() => {
  if (!announcement.value) return ''
  const { from, complete } = announcement.value
  const sender = islands[from], receiver = islands[1 - from]
  if (isChinese.value) return complete ? `${sender.zh}已收到${receiver.zh}的回声` : `${sender.zh}发出光点`
  return complete ? `${sender.en} received an echo from the ${receiver.en.toLowerCase()}.` : `${sender.en} sent a pulse.`
})

function announce(from, complete) {
  announcement.value = { from, complete, id: ++announcementId }
}

function cancelPending() {
  cancelAnimationFrame(frame)
  clearTimeout(timer)
  pulse.value = null
  ripple.value = null
}

function reset() {
  cancelPending()
  phase.value = 'idle'
  origin.value = null
}

function complete(from) {
  cancelPending()
  phase.value = 'settled'
  announce(from, true)
  timer = setTimeout(reset, holdTime)
}

function echo(from) {
  if (route.params.section !== 'friend' || document.hidden) return
  cancelPending()
  origin.value = from
  if (motion?.matches || !seaRoute) {
    complete(from)
    return
  }

  phase.value = 'outbound'
  announce(from, false)
  const start = performance.now()
  const destination = islands[1 - from]

  function render(now) {
    const elapsed = Math.max(0, now - start)
    if (elapsed >= 2 * crossingTime + replyTime) {
      complete(from)
      return
    }

    if (elapsed < crossingTime) {
      const progress = elapsed / crossingTime
      pulse.value = seaRoute.getPointAtLength(distance * (from === 0 ? progress : 1 - progress))
    } else if (elapsed < crossingTime + replyTime) {
      phase.value = 'reply'
      pulse.value = null
      const progress = (elapsed - crossingTime) / replyTime
      ripple.value = { x: destination.x, y: destination.y, radius: 5 + 12 * progress, opacity: .68 * (1 - progress) }
    } else {
      phase.value = 'return'
      ripple.value = null
      const progress = (elapsed - crossingTime - replyTime) / crossingTime
      pulse.value = seaRoute.getPointAtLength(distance * (from === 0 ? 1 - progress : progress))
    }
    frame = requestAnimationFrame(render)
  }

  frame = requestAnimationFrame(render)
}

function motionChanged(event) {
  if (event.matches && origin.value !== null && phase.value !== 'settled') complete(origin.value)
}

function visibilityChanged() {
  if (document.hidden) reset()
}

function ignoreRepeat(event) {
  if (event.repeat && (event.key === 'Enter' || event.key === ' ')) event.preventDefault()
}

watch(() => route.params.section, section => { if (section !== 'friend') reset() })

onMounted(() => {
  seaRoute = artworkElement.value.querySelector('path')
  if (seaRoute) {
    distance = seaRoute.getTotalLength()
    path.value = seaRoute.getAttribute('d')
  }
  motion = matchMedia('(prefers-reduced-motion: reduce)')
  motion.addEventListener('change', motionChanged)
  document.addEventListener('visibilitychange', visibilityChanged)
})

onBeforeUnmount(() => {
  cancelPending()
  motion?.removeEventListener('change', motionChanged)
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>

<template>
  <div class="island-plate" data-testid="island-stage" :data-phase="phase">
    <!-- This inline SVG comes from the bundled illustration. -->
    <div ref="artworkElement" class="island-art" aria-hidden="true" v-html="artwork"></div>
    <svg class="island-effects" viewBox="0 0 400 260" aria-hidden="true" focusable="false">
      <path :d="path" class="island-trace" :class="{ lit: phase !== 'idle' }" />
      <circle v-if="pulse" class="island-pulse" :cx="pulse.x" :cy="pulse.y" r="2.35" />
      <circle v-if="ripple" class="island-ripple" :cx="ripple.x" :cy="ripple.y" :r="ripple.radius" :opacity="ripple.opacity" />
    </svg>
    <button
      v-for="(island, index) in islands"
      :key="island.id"
      type="button"
      class="island-target"
      :class="{ lit: phase !== 'idle' && (origin === index || phase !== 'outbound') }"
      :data-testid="`island-${island.id}`"
      :style="{ left: `${island.x / 4}%`, top: `${island.y / 2.6}%` }"
      :aria-label="isChinese ? `从${island.zh}发出回声` : `Send an echo from the ${island.en.toLowerCase()}`"
      @click="echo(index)"
      @keydown="ignoreRepeat"
    ></button>
    <span class="visually-hidden" role="status" aria-atomic="true"><span :key="announcement?.id">{{ liveText }}</span></span>
  </div>
</template>

<style scoped>
.island-plate {
  position: relative;
  width: min(72%, 380px);
  aspect-ratio: 400 / 260;
  color: var(--wk-accent);
  transition: color var(--wk-theme-timing);
}
.island-art, .island-effects {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}
.island-art :deep(svg) { display: block; width: 100%; height: 100%; }
.island-art :deep(g) { stroke: currentColor; opacity: .67; }
.island-art :deep(circle[fill]) { fill: currentColor; }
.island-trace {
  fill: none;
  stroke: currentColor;
  stroke-width: 1.45;
  opacity: 0;
  transition: opacity 160ms ease;
}
.island-trace.lit { opacity: .42; }
.island-pulse { fill: var(--wk-ink); stroke: currentColor; stroke-width: 1; transition: fill var(--wk-theme-timing); }
.island-ripple { fill: none; stroke: currentColor; stroke-width: .85; }
.island-target {
  position: absolute;
  display: grid;
  place-items: center;
  width: 50px;
  height: 50px;
  transform: translate(-50%, -50%);
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  cursor: pointer;
  touch-action: pan-y pinch-zoom;
}
.island-target::after {
  content: '';
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0;
  transition: opacity 160ms ease;
}
.island-target:focus-visible::after, .island-target.lit::after { opacity: .9; }
@media (hover: hover) {
  .island-target:hover::after { opacity: .9; }
}
@media (max-width: 760px) {
  .island-plate { width: min(74%, 295px); }
}
@media (prefers-reduced-motion: reduce) {
  .island-trace, .island-target::after { transition: none; }
}
</style>
