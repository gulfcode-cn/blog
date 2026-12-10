<script setup>
import OutdatedBadge from './OutdatedBadge.vue'
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { safeExternalUrl } from '../lib/urls.js'
import { listedKinds } from '../lib/learning-kinds.js'
import CourseGlobe from './CourseGlobe.vue'
import AppIcon from './AppIcon.vue'
import StatusBadge from './StatusBadge.vue'
import ContentState from './ContentState.vue'
const props = defineProps({ course: { type: Object, required: true }, detailTo: String })
const { state, isDemo, loadItems, courseProgress } = useBlog()
const { t, locale } = useLanguage()
const expanded = ref(false)
const article = ref(null), selectedItem = ref(null)
const items = computed(() => (state.itemLists[props.course.id] || []).map(item => ({
  ...item, resourceUrl: safeExternalUrl(item.source_url),
})))
const progress = computed(() => courseProgress(props.course))
const progressText = computed(() => {
  if (!progress.value) return t(progress.value === null ? 'progressEmpty' : 'progressPending')
  const { percentage, status } = progress.value
  // Only a fully completed course should appear as 100% after rounding.
  const visiblePercentage = status === 'completed' ? percentage : Math.min(99.9, percentage)
  return new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 1 }).format(visiblePercentage / 100)
})
const source = computed(() => safeExternalUrl(props.course.source_url))
const isCS168 = computed(() => /\bcs\s?168\b/i.test(props.course.course_name) || (source.value && /(^|\.)cs168\.io$/.test(new URL(source.value).hostname)))
const visibleKinds = computed(() => state.itemLists[props.course.id] ? listedKinds(items.value) : isCS168.value ? ['lecture', 'project'] : [])
const icons = { lecture: 'book', lab: 'code', homework: 'file', project: 'folder' }
let highlightTimer
onBeforeUnmount(() => clearTimeout(highlightTimer))
async function toggle() {
  expanded.value = !expanded.value
  if (expanded.value) await loadItems(props.course.id)
}
async function reveal(kind, itemId, focus = true) {
  expanded.value = true
  await loadItems(props.course.id); await nextTick()
  selectedItem.value = itemId ?? null
  clearTimeout(highlightTimer)
  if (itemId != null) highlightTimer = setTimeout(() => { selectedItem.value = null }, 2000)
  const target = itemId != null ? article.value?.querySelector(`[data-item-id="${itemId}"]`) : kind ? article.value?.querySelector(`[data-kind="${kind}"]`) : article.value
  target?.scrollIntoView({ block: 'nearest', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })
  if (focus) {
    const resourceLink = itemId != null ? target?.querySelector('.learning-item-link') : null
    const focusTarget = resourceLink || target
    focusTarget?.focus({ preventScroll: true })
  }
}
defineExpose({ reveal })
</script>

<template>
  <article ref="article" tabindex="-1" class="course-card" :class="{ expanded }">
    <div class="course-main" :class="{ 'has-plate': isCS168 }">
      <div class="course-summary">
        <div class="course-meta"><span>{{ course.edition_label }}</span><span v-if="isDemo" class="wk-sample">{{ t('demoShort') }}</span></div>
        <h3><RouterLink :to="detailTo">{{ course.course_name }}</RouterLink></h3>
        <div class="course-kinds"><span v-for="kind in visibleKinds" :key="kind"><AppIcon :name="icons[kind]" :size="15" />{{ t(kind) }}</span></div>
      </div>
      <CourseGlobe v-if="isCS168" />
    </div>
    <div class="course-toolbar">
      <div class="course-progress">
        <span>{{ t('overall') }}</span>
        <template v-if="progress">
          <strong>{{ progressText }}</strong>
          <StatusBadge :status="progress.status" />
        </template>
        <span v-else>{{ progressText }}</span>
      </div>
      <a v-if="source" :href="source" target="_blank" rel="noopener noreferrer" class="text-link">{{ t('source') }}<AppIcon name="external" :size="14" /></a>
      <button class="checklist-toggle" :aria-expanded="expanded" :aria-controls="`checklist-${course.id}`" @click="toggle">{{ t(expanded ? 'collapse' : 'expand') }}<AppIcon name="chevron" :size="17" /></button>
    </div>
    <div v-if="expanded" :id="`checklist-${course.id}`" class="checklist" :style="{ '--checklist-columns': visibleKinds.length }" :aria-label="t('courseChecklist')">
      <ContentState v-if="state.itemStates[course.id] !== 'ready'" :state="state.itemStates[course.id]" :error="state.itemErrors[course.id]" @retry="loadItems(course.id, true)" />
      <ContentState v-else-if="!items.length" :title="t('noItems')" :note="t('noItemsNote')" />
      <template v-else>
        <section v-for="kind in visibleKinds" :key="kind" class="item-group" :data-kind="kind" tabindex="-1">
          <h4>{{ t(kind) }}<span>{{ items.filter(item => item.kind === kind).length }}</span></h4>
          <p v-if="!items.some(item => item.kind === kind)" class="muted small">{{ t('emptyKind') }}</p>
          <ul v-else class="item-list">
            <li v-for="item in items.filter(item => item.kind === kind)" :key="item.id" :data-item-id="item.id" :class="{ 'is-current-item': selectedItem === item.id, 'is-outdated': item.is_outdated }" tabindex="-1">
              <div>
                <small v-if="item._group" class="item-parent">{{ item._group }}</small>
                <a v-if="item.resourceUrl" :href="item.resourceUrl" target="_blank" rel="noopener noreferrer" class="learning-item-title learning-item-link">{{ item.title }}<AppIcon name="external" :size="13" /></a>
                <span v-else class="learning-item-title">{{ item.title }}</span>
                <OutdatedBadge v-if="item.is_outdated" />
              </div>
              <StatusBadge :status="item.status" />
            </li>
          </ul>
        </section>
      </template>
    </div>
  </article>
</template>
