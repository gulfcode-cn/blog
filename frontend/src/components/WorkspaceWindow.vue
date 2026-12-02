<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import { useLanguage } from '../composables/useLanguage.js'
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const props = defineProps({ id: String, title: String, shown: Boolean, z: Number, dock: Object, width: { type: Number, default: 640 }, height: { type: Number, default: 470 } })
const emit = defineEmits(['close', 'minimize', 'activate'])
const panel = ref(null)
const x = ref(0), y = ref(0), vw = ref(innerWidth), vh = ref(innerHeight)
const dragging = ref(false)
let drag, initialized = false
const width = computed(() => Math.min(props.width, vw.value - 24))
const height = computed(() => Math.max(170, Math.min(props.height, vh.value - 140)))
const style = computed(() => ({
  left: `${x.value}px`, top: `${y.value}px`, width: `${width.value}px`, height: `${height.value}px`, zIndex: props.z,
  '--dock-x': `${(props.dock?.x ?? vw.value / 2) - x.value - width.value / 2}px`,
  '--dock-y': `${(props.dock?.y ?? vh.value - 40) - y.value - height.value / 2}px`,
}))
function clamp() {
  x.value = Math.max(12, Math.min(vw.value - width.value - 12, x.value))
  y.value = Math.max(12, Math.min(vh.value - height.value - (vw.value < 761 ? 140 : 88), y.value))
}
function resize() {
  vw.value = innerWidth; vh.value = innerHeight
  if (!initialized) {
    const area = props.id === 'readme' && vw.value > 760 ? document.querySelector('.wk-content-surface')?.getBoundingClientRect() : null
    const center = area ? area.left + area.width / 2 : vw.value / 2
    x.value = center - width.value / 2 + (props.id === 'mail' ? -90 : 0)
    y.value = (vh.value - height.value) / 2 + 6
    initialized = true
  }
  clamp()
}
function startDrag(event) {
  if (event.button !== 0) return
  emit('activate')
  event.currentTarget.setPointerCapture(event.pointerId)
  drag = { x: event.clientX, y: event.clientY, left: x.value, top: y.value }
  dragging.value = true
}
function moveDrag(event) {
  if (!drag) return
  x.value = drag.left + event.clientX - drag.x; y.value = drag.top + event.clientY - drag.y
  clamp()
}
function endDrag() { dragging.value = false; drag = null }
function moveKeyboard(event) {
  if (!event.altKey || !['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(event.key)) return
  event.preventDefault(); event.stopPropagation()
  x.value += event.key === 'ArrowLeft' ? -24 : event.key === 'ArrowRight' ? 24 : 0
  y.value += event.key === 'ArrowUp' ? -24 : event.key === 'ArrowDown' ? 24 : 0
  clamp()
}
watch(() => props.shown, async shown => {
  if (shown) { await nextTick(); (panel.value?.querySelector('[data-window-focus]') || panel.value?.querySelector('button, a, input'))?.focus({ preventScroll: true }) }
}, { immediate: true })
onMounted(() => { resize(); window.addEventListener('resize', resize) })
watch([width, height], clamp)
onBeforeUnmount(() => window.removeEventListener('resize', resize))
</script>
<template>
  <Transition name="wk-window-motion" appear>
    <section v-show="shown" ref="panel" class="wk-window wk-panel" :class="{ 'is-dragging': dragging, 'has-dock': !!dock }" :style="style" :inert="!shown" role="dialog" :aria-labelledby="`window-title-${id}`" :data-window="id" @pointerdown="emit('activate')" @focusin="emit('activate')">
      <header class="wk-window-titlebar">
        <button class="wk-window-grip" :aria-label="`${title} · ${ui('拖动标题栏，或 Alt 加方向键移动', 'Drag the title bar or use Alt + arrow keys to move')}`" @pointerdown="startDrag" @pointermove="moveDrag" @pointerup="endDrag" @pointercancel="endDrag" @lostpointercapture="endDrag" @keydown="moveKeyboard"><AppIcon :name="id === 'about' ? 'about' : id === 'terminal' ? 'terminal' : id === 'mail' ? 'mail' : 'file'" :size="17" /><span :id="`window-title-${id}`">{{ title }}</span></button>
        <button class="wk-window-control" :aria-label="`${ui('最小化', 'Minimize')} ${title}`" @click="emit('minimize')"><AppIcon name="minus" :size="18" /></button>
        <button class="wk-window-control" :aria-label="`${ui('关闭', 'Close')} ${title}`" @click="emit('close')"><AppIcon name="close" :size="18" /></button>
      </header>
      <div class="wk-window-body"><slot /></div>
    </section>
  </Transition>
</template>
