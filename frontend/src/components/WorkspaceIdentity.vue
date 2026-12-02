<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import { useLanguage } from '../composables/useLanguage.js'
import { site } from '../config/site.js'
const props = defineProps({ compact: Boolean, box: Object, ready: Boolean, inputMethod: String })
const emit = defineEmits(['activate', 'mail'])
const { locale } = useLanguage()
const failed = ref(false)
const letters = 'gulf code'.split('')
const glyphs = computed(() => letters.map((letter, index) => {
  const angle = (index - 4) * 11
  const radians = angle * Math.PI / 180
  return {
    letter,
    style: props.compact
      ? { transform: `translate(${40 + index * 11}px, 10px) rotate(0deg)`, fontSize: '19px' }
      : { transform: `translate(${140 + 111 * Math.sin(radians) - 13}px, ${146 - 111 * Math.cos(radians) - 22}px) rotate(${angle}deg)`, fontSize: '32px' },
  }
}))
// Integrate angles instead of changing animation-duration: speed changes never jump phase.
const arc = ref(null), satellite = ref(null), avatarHover = ref(false), avatarFocus = ref(false)
const dotHover = ref(false), dotFocus = ref(false), plunging = ref(false)
const engaged = computed(() => props.inputMethod === 'keyboard' ? dotFocus.value : dotHover.value)
let frame, media, lastTime = 0, arcAngle = 47, dotAngle = 37, speed = 1, plungeAnimation, restoreTimer
function paint() {
  arc.value?.setAttribute('transform', `rotate(${arcAngle} 140 146)`)
  const radians = dotAngle * Math.PI / 180
  if (satellite.value) {
    satellite.value.style.left = `${140 + 119 * Math.cos(radians)}px`
    satellite.value.style.top = `${146 + 119 * Math.sin(radians)}px`
  }
}
function tick(time) {
  const dt = Math.min((time - (lastTime || time)) / 1000, .05); lastTime = time
  const accelerated = props.inputMethod === 'keyboard' ? avatarFocus.value : avatarHover.value
  const target = accelerated ? 3 : 1
  speed += (target - speed) * (1 - Math.exp(-dt * 5))
  arcAngle = (arcAngle + dt * 4 * speed) % 360
  if (!engaged.value && !plunging.value) dotAngle = (dotAngle + dt * 7 * speed) % 360
  paint(); frame = requestAnimationFrame(tick)
}
function motionChanged() {
  cancelAnimationFrame(frame); lastTime = 0
  if (media?.matches) resetPlunge()
  if (!props.compact && !document.hidden && !media?.matches) frame = requestAnimationFrame(tick)
}
function resetPlunge() {
  clearTimeout(restoreTimer); plungeAnimation?.cancel(); plungeAnimation = null; plunging.value = false
}
function openMail(event) {
  if (plunging.value) return
  if (!media?.matches) {
    plunging.value = true
    const dx = 140 - parseFloat(satellite.value.style.left), dy = 146 - parseFloat(satellite.value.style.top)
    plungeAnimation = satellite.value.animate([
      { transform: 'translate(-50%, -50%) scale(1)', opacity: 1 },
      { transform: 'translate(-50%, -50%) scale(.22)', opacity: 1, offset: .2 },
      { transform: `translate(calc(-50% + ${dx}px), calc(-50% + ${dy}px)) scale(.08)`, opacity: 0, offset: .62 },
      { transform: 'translate(-50%, -50%) scale(.22)', opacity: 0, offset: .72 },
      { transform: 'translate(-50%, -50%) scale(1)', opacity: 1 },
    ], { duration: 900, easing: 'cubic-bezier(.4, 0, .2, 1)' })
    restoreTimer = setTimeout(resetPlunge, 900)
  }
  emit('mail', event)
}
watch(() => props.compact, () => { dotHover.value = false; avatarHover.value = false; resetPlunge(); motionChanged() })
onMounted(() => {
  media = matchMedia('(prefers-reduced-motion: reduce)'); media.addEventListener('change', motionChanged)
  document.addEventListener('visibilitychange', motionChanged); paint(); motionChanged()
})
onBeforeUnmount(() => { cancelAnimationFrame(frame); resetPlunge(); media?.removeEventListener('change', motionChanged); document.removeEventListener('visibilitychange', motionChanged) })
</script>
<template>
  <div class="wk-shared-identity" :class="{ 'is-compact': compact, 'is-ready': ready }" :style="{ left: `${box.x}px`, top: `${box.y}px`, width: `${box.width}px`, height: `${box.height}px`, '--identity-scale': compact ? 1 : box.width / 280 }">
    <h1 id="workspace-name" class="visually-hidden">gulf code</h1>
    <div class="wk-glyphs" aria-hidden="true"><span v-for="(glyph, index) in glyphs" :key="index" :style="glyph.style">{{ glyph.letter === ' ' ? '\u00a0' : glyph.letter }}</span></div>
    <svg class="wk-identity-orbit" viewBox="0 0 280 280" aria-hidden="true" focusable="false"><circle ref="arc" class="wk-orbit-line" cx="140" cy="146" r="119" stroke-dasharray="180 570" transform="rotate(47 140 146)" /></svg>
    <button class="wk-avatar-frame" :aria-label="compact ? (locale === 'zh' ? '返回 home' : 'Return home') : 'about me · gulf code'" :aria-haspopup="compact ? undefined : 'dialog'" @pointerenter="avatarHover = true" @pointerleave="avatarHover = false" @focus="avatarFocus = true" @blur="avatarFocus = false" @click="emit('activate', $event)"><span class="wk-avatar"><img v-if="!failed" :src="site.avatarUrl" alt="gulf code" width="168" height="168" @error="failed = true" /><span v-else>g.</span></span></button>
    <div class="wk-satellite-plane" :inert="compact" :aria-hidden="compact"><button ref="satellite" class="wk-satellite" :class="{ 'is-engaged': engaged, 'is-plunging': plunging }" aria-label="mail · orbit" aria-haspopup="dialog" @pointerenter="dotHover = true" @pointerleave="dotHover = false" @focus="dotFocus = true" @blur="dotFocus = false" @click.stop="openMail"><span class="wk-satellite-core"><AppIcon name="mail" :size="18" /></span></button></div>
  </div>
</template>
