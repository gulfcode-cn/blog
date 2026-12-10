<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { site } from '../config/site.js'
import { isDemo } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { contributionYear, contributionYears, demoContributions, getContributionSnapshot, projectContributionSnapshot } from '../lib/contributions.js'
import AppIcon from './AppIcon.vue'
import '../styles/workspace-contributions.css'
const { locale, t } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const today = new Date().toISOString().slice(0, 10)
const thisYear = Number(today.slice(0, 4))
const year = ref(thisYear)
const snapshot = shallowRef(null)
const calendar = computed(() => snapshot.value?.calendar ?? null)
const years = computed(() => isDemo ? [thisYear, thisYear - 1] : contributionYears(calendar.value, today))
const range = computed(() => contributionYear(year.value, today))
const days = computed(() => {
  if (isDemo) return demoContributions(range.value.dates)
  return snapshot.value ? projectContributionSnapshot(snapshot.value, range.value.dates) : []
})
const source = ref(isDemo ? 'sample' : 'loading')
const errorCode = ref('')
async function loadSnapshot() {
  source.value = 'loading'
  try {
    snapshot.value = await getContributionSnapshot(site.githubUsername)
    source.value = calendar.value ? 'snapshot' : 'empty'
  } catch (error) {
    errorCode.value = error.code || 'network_error'
    source.value = 'error'
  }
}
onMounted(() => { if (!isDemo) loadSnapshot() })
const coveredDays = computed(() => days.value.filter(day => day.count !== null))
const total = computed(() => coveredDays.value.reduce((sum, day) => sum + day.count, 0))
const partial = computed(() => coveredDays.value.length < days.value.length)
const syncedAt = computed(() => calendar.value && new Date(calendar.value.syncedAt).toISOString().slice(0, 16).replace('T', ' ') + ' UTC')
const columns = computed(() => Math.ceil((range.value.offset + range.value.dates.length) / 7))
const active = ref(range.value.dates.length - 1), selected = ref(null), surface = ref(null), glint = ref(null)
const chartScroll = ref(null)
const months = computed(() => {
  const format = new Intl.DateTimeFormat(locale.value === 'zh' ? 'zh-CN' : 'en', { month: 'short', timeZone: 'UTC' })
  return range.value.dates.flatMap((date, index) => {
    if (date.slice(-2) !== '01') return []
    const column = Math.floor((range.value.offset + index) / 7) + 1
    return [{ column, label: format.format(new Date(`${date}T00:00:00Z`)) }]
  })
})
function dayCount(day) {
  if (day.count === null) return ui('尚未同步', 'Not synced')
  const unit = ui('次贡献', day.count === 1 ? 'contribution' : 'contributions')
  return `${day.count} ${unit}${isDemo ? ui('（样例）', ' (sample)') : ''}`
}
const description = day => `${day.date} · ${dayCount(day)}`
const inspected = computed(() => days.value[selected.value])
function inspect(index) { selected.value = index; active.value = index }
const tooltip = ref(null), tip = ref(null), tipPosition = ref({ x: 0, y: 0 }), tipReady = ref(false)
function hideTip() { tip.value = null; tipReady.value = false }
async function selectYear(value) {
  if (value === year.value) return
  hideTip()
  selected.value = null
  year.value = value
  active.value = range.value.dates.length - 1
  await nextTick()
  if (chartScroll.value) chartScroll.value.scrollLeft = 0
}
async function positionTip() {
  await nextTick()
  if (!tip.value || !tooltip.value) return
  const { width, height } = tooltip.value.getBoundingClientRect()
  let { x, y } = tip.value
  if (tip.value.mode === 'focus') {
    const node = surface.value?.querySelector(`[data-date="${days.value[tip.value.index].date}"]`)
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
  if (event.type.startsWith('pointer') && (event.pointerType === 'touch' ||
    (!event.movementX && !event.movementY && tip.value?.mode === 'focus' && surface.value.closest('[data-input="keyboard"]')))) return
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
  if (event.key in deltas) next = Math.max(0, Math.min(days.value.length - 1, index + deltas[event.key]))
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = days.value.length - 1
  else return
  event.preventDefault(); event.stopPropagation(); inspect(next)
  const node = surface.value.querySelector(`[data-date="${days.value[next].date}"]`)
  node?.focus({ preventScroll: true })
  node?.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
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
  <section ref="surface" class="wk-contributions" :aria-label="ui('GitHub 贡献图', 'GitHub contributions')" :data-source="source">
    <header class="wk-contribution-heading">
      <h3>{{ ui('贡献日历', 'Contributions') }}<span>{{ site.githubUsername }}</span></h3>
      <span v-if="isDemo" class="wk-contribution-state wk-contribution-state-sample">{{ ui('视觉样例 · 非账户数据', 'Visual sample · not account data') }}</span>
      <span v-else-if="calendar" class="wk-contribution-state">
        {{ ui('上次同步', 'Last synced') }} <time :datetime="calendar.syncedAt">{{ syncedAt }}</time>
      </span>
    </header>
    <div v-if="days.length" class="wk-contribution-body">
      <div class="wk-contribution-years" role="group" :aria-label="ui('年份', 'Year')">
        <button v-for="option in years" :key="option" type="button" :aria-pressed="year === option" @click="selectYear(option)">{{ option }}</button>
      </div>
      <div class="wk-contribution-main">
        <div class="wk-contribution-chart">
          <div class="wk-weekdays" aria-hidden="true"><span>{{ ui('一', 'Mon') }}</span><span>{{ ui('三', 'Wed') }}</span><span>{{ ui('五', 'Fri') }}</span></div>
          <div ref="chartScroll" class="wk-contribution-scroll">
            <div class="wk-contribution-months" :style="{ '--weeks': columns }" aria-hidden="true"><span v-for="month in months" :key="month.column" :style="{ gridColumn: month.column }">{{ month.label }}</span></div>
            <div class="wk-contribution-grid" :style="{ '--weeks': columns }" role="group" :aria-label="ui(`${year} 年逐日贡献，方向键或 hjkl 移动，Home / End 到首尾`, `${year} daily contributions. Arrows or hjkl to move, Home / End for first / last day`)">
              <span v-for="n in range.offset" :key="`pad-${n}`" aria-hidden="true"></span>
              <button v-for="(day, index) in days" :key="day.date" class="wk-contribution-day" :data-date="day.date" :data-level="day.level" :tabindex="active === index ? 0 : -1" :aria-label="description(day)" :aria-describedby="tip?.index === index ? 'contribution-tooltip' : inspected?.date === day.date ? 'contribution-detail' : undefined" @pointerenter="showTip(index, $event)" @pointermove="showTip(index, $event)" @pointerleave="leaveTip" @focus="showTip(index, $event)" @blur="hideTip" @click="showTip(index, $event)" @keydown="keys(index, $event)"></button>
            </div>
          </div>
        </div>
        <div class="wk-contribution-info">
          <p id="contribution-detail" aria-live="polite" aria-atomic="true">{{ inspected ? description(inspected) : ui('悬停、点击或键盘选中查看日期', 'Hover, tap or focus a day to inspect') }}</p>
          <span class="wk-contribution-legend" aria-hidden="true">
            <span v-if="partial" class="wk-contribution-unknown-key"><i data-level="unknown"></i>{{ ui('未同步', 'Not synced') }}</span>
            {{ ui('少', 'Less') }}<i v-for="level in 5" :key="level" :data-level="level - 1"></i>{{ ui('多', 'More') }}
          </span>
        </div>
        <p class="wk-contribution-summary" aria-live="polite" aria-atomic="true">
          {{ range.start }} — {{ range.end }} ·
          <template v-if="isDemo">{{ ui('样例总计', 'Sample total') }} {{ total }}</template>
          <template v-else-if="!coveredDays.length">{{ ui('此范围尚无已同步日期', 'No synced dates in this period') }}</template>
          <template v-else>{{ partial ? ui('已同步日期合计', 'Total for synced days') : ui('贡献总计', 'Total contributions') }} {{ total }}</template>
        </p>
      </div>
    </div>
    <div v-else-if="source === 'loading'" class="wk-contribution-empty" role="status">{{ t('loading') }}</div>
    <div v-else class="wk-contribution-empty">
      <template v-if="source === 'error'">
        <p role="alert">{{ t(errorCode === 'not_found' ? 'request_failed' : errorCode) }}</p>
        <button class="wk-action" @click="loadSnapshot">{{ t('retry') }}</button>
      </template>
      <p v-else role="status">{{ ui('还没有贡献快照', 'No contribution snapshot yet') }}</p>
      <a :href="`https://github.com/${site.githubUsername}`" target="_blank" rel="noopener noreferrer">{{ ui('前往 GitHub 查看', 'View on GitHub') }}<AppIcon name="external" :size="14" /></a>
    </div>
    <div class="wk-contribution-refraction" aria-hidden="true"><span ref="glint" class="wk-contribution-glint"></span></div>
    <Teleport to="body"><Transition name="wk-contribution-tip"><div v-if="tip" id="contribution-tooltip" ref="tooltip" role="tooltip" class="wk-contribution-tooltip" :style="{ left: `${tipPosition.x}px`, top: `${tipPosition.y}px`, visibility: tipReady ? 'visible' : 'hidden' }"><strong>{{ days[tip.index].date }}</strong><span>{{ dayCount(days[tip.index]) }}</span></div></Transition></Teleport>
  </section>
</template>
