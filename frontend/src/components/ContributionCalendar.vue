<script setup>
import { computed, nextTick, ref } from 'vue'
import { useLanguage } from '../composables/useLanguage.js'
import { makeDemoCalendar } from '../data/demo.js'
const { t, locale, dateLabel } = useLanguage()
const days = makeDemoCalendar()
const first = days[0].date
const last = days.at(-1).date
const padding = new Date(`${first}T00:00:00Z`).getUTCDay()
const cells = [...Array(padding).fill(null), ...days]
const weekCount = Math.ceil(cells.length / 7)
const total = days.reduce((sum, day) => sum + day.count, 0)
const chosen = ref(last)
const hovered = ref(null)
const activeIndex = ref(days.length - 1)
const buttons = []
const selectedDay = computed(() => days.find((day) => day.date === chosen.value))
const currentDay = computed(() => hovered.value || selectedDay.value)
const months = computed(() => {
  const result = []
  days.forEach((day, index) => {
    const date = new Date(`${day.date}T00:00:00Z`)
    if ((index === 0 && date.getUTCDate() <= 15) || date.getUTCDate() === 1) {
      result.push({ key: day.date, column: Math.ceil((padding + index) / 7) + 1,
        label: new Intl.DateTimeFormat(locale.value === 'zh' ? 'zh-CN' : 'en', { month: 'short', timeZone: 'UTC' }).format(date) })
    }
  })
  return result
})
const level = (count) => count === 0 ? 0 : count <= 3 ? 1 : count <= 6 ? 2 : count <= 9 ? 3 : 4
const label = (day) => t('contributionDay', { date: dateLabel(day.date), count: day.count })
function choose(day) {
  chosen.value = day.date
  activeIndex.value = days.findIndex((item) => item.date === day.date)
}
async function keyboard(event, index) {
  const changes = { ArrowLeft: -7, ArrowRight: 7, ArrowUp: -1, ArrowDown: 1 }
  let target
  if (event.key === 'Home') target = 0
  else if (event.key === 'End') target = days.length - 1
  else if (event.key in changes) target = Math.max(0, Math.min(days.length - 1, index + changes[event.key]))
  else return
  event.preventDefault()
  choose(days[target])
  await nextTick()
  buttons[target]?.focus()
}
function dateChanged() {
  if (selectedDay.value) activeIndex.value = days.findIndex((day) => day.date === chosen.value)
}
</script>

<template>
  <div class="calendar-card">
    <div class="calendar-heading"><div><strong>{{ t('contributionTotal', { count: total }) }}</strong><span class="muted small">{{ dateLabel(first) }} — {{ dateLabel(last) }}</span></div><span class="tag">{{ t('demoShort') }}</span></div>
    <p class="small muted calendar-disclaimer">{{ t('demoCalendar') }}</p>
    <div class="calendar-scroll" role="group" :aria-label="t('demoCalendar')">
      <div class="calendar-inner" :style="{ '--weeks': weekCount }">
        <div class="month-labels" aria-hidden="true"><span v-for="month in months" :key="month.key" :style="{ gridColumn: month.column }">{{ month.label }}</span></div>
        <div class="weekday-labels" aria-hidden="true"><span>{{ locale === 'zh' ? '一' : 'Mon' }}</span><span>{{ locale === 'zh' ? '三' : 'Wed' }}</span><span>{{ locale === 'zh' ? '五' : 'Fri' }}</span></div>
        <div class="contribution-grid">
          <template v-for="(day, cellIndex) in cells" :key="day?.date || `blank-${cellIndex}`">
            <span v-if="!day" class="contribution-cell blank" />
            <button v-else :ref="el => { buttons[cellIndex - padding] = el }" class="contribution-cell" :class="[`level-${level(day.count)}`, { chosen: chosen === day.date }]" :aria-label="label(day)" :aria-pressed="chosen === day.date" :tabindex="activeIndex === cellIndex - padding ? 0 : -1" :title="label(day)" @mouseenter="hovered = day" @mouseleave="hovered = null" @focus="choose(day)" @click="choose(day)" @keydown="keyboard($event, cellIndex - padding)" />
          </template>
        </div>
      </div>
    </div>
    <div class="calendar-bottom">
      <p class="day-detail" aria-live="polite">{{ currentDay ? label(currentDay) : t('dateOutside') }}</p>
      <div class="calendar-legend" aria-hidden="true"><span>{{ t('fewer') }}</span><i v-for="n in 5" :key="n" :class="`level-${n - 1}`" /><span>{{ t('more') }}</span></div>
    </div>
    <details class="date-lookup"><summary>{{ t('pickDate') }}</summary><div><label for="contribution-date">{{ t('pickDate') }}</label><input id="contribution-date" v-model="chosen" type="date" :min="first" :max="last" @change="dateChanged" /><p class="small muted">{{ t('dateHint') }}</p></div></details>
  </div>
</template>
