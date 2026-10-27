<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { site } from '../config/site.js'
import { isDemo } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { contributionYear, demoContributions } from '../lib/contributions.js'
import AppIcon from './AppIcon.vue'
import '../styles/workspace-contributions.css'
const { locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
// A visual preview uses the visitor's current UTC date. A future server snapshot
// must supply its own explicit range and verified counts instead of this fixture.
const range = contributionYear(new Date().toISOString().slice(0, 10))
const days = isDemo ? demoContributions(range.dates) : []
const total = days.reduce((sum, day) => sum + day.count, 0)
const columns = Math.ceil((range.offset + days.length) / 7)
const active = ref(days.length - 1), selected = ref(null), surface = ref(null), glint = ref(null)
const months = computed(() => days.flatMap((day, index) => {
  if (day.date.slice(-2) !== '01') return []
  const column = Math.floor((range.offset + index) / 7) + 1
  return [{ column, label: new Intl.DateTimeFormat(locale.value === 'zh' ? 'zh-CN' : 'en', { month: 'short', timeZone: 'UTC' }).format(new Date(`${day.date}T00:00:00Z`)) }]
}))
const description = day => `${day.date} · ${day.count} ${ui('次贡献（样例）', 'contributions (sample)')}`
const inspected = computed(() => selected.value === null ? null : days[selected.value])
function inspect(index) { selected.value = index; active.value = index }
const tooltip = ref(null), tip = ref(null), tipPosition = ref({ x: 0, y: 0 }), tipReady = ref(false)
function hideTip() { tip.value = null; tipReady.value = false }
async function positionTip() {
  await nextTick()
  if (!tip.value || !tooltip.value) return
  const { width, height } = tooltip.value.getBoundingClientRect()
  let { x, y } = tip.value
  if (tip.value.mode === 'focus') {
    const node = surface.value?.querySelector(`[data-date="${days[tip.value.index].date}"]`)
    const box = node?.getBoundingClientRect()
    if (!box || box.bottom < 0 || box.top > innerHeight) { hideTip(); return }
    x = box.x + box.width / 2; y = box.bottom
  }
  const gap = 14, edge = 8
  // Prefer below/right of the pointer; flip before clamping at viewport edges.
  const left = x + gap + width <= innerWidth - edge ? x + gap : x - width - gap
  const top = y + gap + height <= innerHeight - edge ? y + gap : y - height - gap
  tipPosition.value = { x: Math.max(edge, Math.min(innerWidth - width - edge, left)), y: Math.max(edge, Math.min(innerHeight - height - edge, top)) }
  tipReady.value = true
}
function showTip(index, event) {
  if (event.type.startsWith('pointer') && event.pointerType === 'touch') return
  inspect(index)
  const mode = event.type === 'focus' || event.pointerType === 'touch' || (event.type === 'click' && event.detail === 0) ? 'focus' : 'pointer'
  tip.value = { index, mode, x: event.clientX || 0, y: event.clientY || 0 }
  positionTip()
}
function leaveTip() { if (tip.value?.mode === 'pointer') hideTip() }
function viewportChanged() {
  if (tip.value?.mode === 'focus') positionTip()
  else hideTip()
}
watch(locale, positionTip)
function keys(index, event) {
  if (event.altKey || event.metaKey || event.ctrlKey || event.isComposing) return
  const deltas = { h: -7, ArrowLeft: -7, l: 7, ArrowRight: 7, k: -1, ArrowUp: -1, j: 1, ArrowDown: 1 }
  let next
  if (event.key in deltas) next = Math.max(0, Math.min(days.length - 1, index + deltas[event.key]))
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = days.length - 1
  else return
  event.preventDefault(); event.stopPropagation(); inspect(next)
  surface.value.querySelector(`[data-date="${days[next].date}"]`)?.focus({ preventScroll: true })
  surface.value.querySelector(`[data-date="${days[next].date}"]`)?.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
}
let animation, media
function ripple(clientX) {
  if (!glint.value || media?.matches) return
  animation?.cancel()
  const box = surface.value.getBoundingClientRect(), x = Math.max(0, Math.min(box.width, clientX - box.x))
  glint.value.style.left = `${x}px`
  animation = glint.value.animate([
    { transform: 'translate(-50%, -65%) scale(.15)', opacity: 0 },
    { transform: 'translate(-50%, -45%) scale(.55)', opacity: .26, offset: .28 },
    { transform: 'translate(-50%, 0%) scale(1.25)', opacity: 0 },
  ], { duration: 1400, easing: 'cubic-bezier(.2, .7, .3, 1)' })
}
function motionChanged() { if (media.matches) animation?.cancel() }
onMounted(() => { media = matchMedia('(prefers-reduced-motion: reduce)'); media.addEventListener('change', motionChanged); window.addEventListener('scroll', viewportChanged, true); window.addEventListener('resize', viewportChanged) })
onBeforeUnmount(() => { animation?.cancel(); media?.removeEventListener('change', motionChanged); window.removeEventListener('scroll', viewportChanged, true); window.removeEventListener('resize', viewportChanged) })
defineExpose({ ripple })
</script>
<template>
  <section ref="surface" class="wk-contributions" :aria-label="ui('GitHub 贡献图', 'GitHub contributions')" :data-source="isDemo ? 'sample' : 'unavailable'">
    <header class="wk-contribution-heading"><h3>contributions<span> / {{ site.githubUsername }}</span></h3><span class="wk-contribution-state">{{ isDemo ? ui('视觉样例 · 非账户数据', 'Visual sample · not account data') : ui('尚未同步', 'Not synced') }}</span></header>
    <template v-if="isDemo">
      <div class="wk-contribution-scroll" :aria-label="ui('最近一年贡献，可横向滚动', 'Last year, horizontally scrollable')">
        <div class="wk-contribution-months" :style="{ '--weeks': columns }" aria-hidden="true"><span v-for="month in months" :key="month.column" :style="{ gridColumn: `${month.column} / span 3` }">{{ month.label }}</span></div>
        <div class="wk-contribution-grid" :style="{ '--weeks': columns }" role="group" :aria-label="ui('逐日样例贡献，方向键或 hjkl 移动，Home / End 到首尾', 'Daily sample contributions. Arrows or hjkl to move, Home / End for first / last day')">
          <span v-for="n in range.offset" :key="`pad-${n}`" aria-hidden="true"></span>
          <button v-for="(day, index) in days" :key="day.date" class="wk-contribution-day" :data-date="day.date" :data-level="day.level" :tabindex="active === index ? 0 : -1" :aria-label="description(day)" :aria-describedby="tip?.index === index ? 'contribution-tooltip' : inspected?.date === day.date ? 'contribution-detail' : undefined" @pointerenter="showTip(index, $event)" @pointermove="showTip(index, $event)" @pointerleave="leaveTip" @focus="showTip(index, $event)" @blur="hideTip" @click="showTip(index, $event)" @keydown="keys(index, $event)"></button>
        </div>
      </div>
      <div class="wk-contribution-info"><p id="contribution-detail" aria-live="polite" aria-atomic="true">{{ inspected ? description(inspected) : ui('悬停、点击或键盘选中查看日期', 'Hover, tap or focus a day to inspect') }}</p><span class="wk-contribution-legend" aria-hidden="true">{{ ui('少', 'Less') }}<i v-for="level in 5" :key="level" :data-level="level - 1"></i>{{ ui('多', 'More') }}</span></div>
      <p class="wk-contribution-summary">{{ range.start }} — {{ range.end }} · {{ ui('样例总计', 'Sample total') }} {{ total }} · {{ ui('真实 GitHub 同步尚未接入', 'GitHub sync is not connected') }}</p>
    </template>
    <div v-else class="wk-contribution-empty"><p>{{ ui('还没有贡献快照', 'No contribution snapshot yet') }}</p><span>{{ ui('接入每日同步后，这里将展示最近一年的贡献。', 'Once daily sync is connected, the last year will appear here.') }}</span><a :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer">{{ ui('前往 GitHub 查看', 'View on GitHub') }}<AppIcon name="external" :size="14" /></a></div>
    <div class="wk-contribution-refraction" aria-hidden="true"><span ref="glint" class="wk-contribution-glint"></span></div>
    <Teleport to="body"><Transition name="wk-contribution-tip"><div v-if="tip" id="contribution-tooltip" ref="tooltip" role="tooltip" class="wk-contribution-tooltip" :style="{ left: `${tipPosition.x}px`, top: `${tipPosition.y}px`, visibility: tipReady ? 'visible' : 'hidden' }"><strong>{{ days[tip.index].date }}</strong><span>{{ days[tip.index].count }} {{ ui('次贡献（样例）', 'contributions (sample)') }}</span></div></Transition></Teleport>
  </section>
</template>
