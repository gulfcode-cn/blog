<script setup>
import OutdatedBadge from './OutdatedBadge.vue'
import { computed, nextTick, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import { safeExternalUrl } from '../lib/urls.js'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'
import AppIcon from './AppIcon.vue'
import StatusBadge from './StatusBadge.vue'
import ContentState from './ContentState.vue'
const props = defineProps({ course: { type: Object, required: true }, index: { type: Number, default: 0 }, detailTo: String })
const { state, loadItems } = useBlog()
const { t } = useLanguage()
const expanded = ref(false)
const article = ref(null), selectedItem = ref(null)
const kinds = LEARNING_KINDS
const visibleKinds = computed(() => kinds.filter(kind =>
  (kind === 'lab' || (props.detailTo && kind === 'homework')) ? items.value.some(item => item.kind === kind) : true))
const items = computed(() => state.itemLists[props.course.id] || [])
const source = computed(() => safeExternalUrl(props.course.source_url))
async function toggle() {
  expanded.value = !expanded.value
  if (expanded.value) await loadItems(props.course.id)
}
async function reveal(kind, itemId, focus = true) {
  expanded.value = true
  await loadItems(props.course.id); await nextTick()
  selectedItem.value = itemId ?? null
  const target = itemId != null ? article.value?.querySelector(`[data-item-id="${itemId}"]`) : kind ? article.value?.querySelector(`[data-kind="${kind}"]`) : article.value
  target?.scrollIntoView({ block: 'nearest', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })
  if (focus) target?.focus({ preventScroll: true })
}
defineExpose({ reveal })
</script>

<template>
  <article ref="article" tabindex="-1" class="course-card" :class="{ expanded }">
    <div class="course-main">
      <div class="course-summary">
        <div class="course-meta"><span>{{ course.edition_label }}</span></div>
        <h3><RouterLink :to="detailTo || `/learning?course=${course.id}`">{{ course.course_name }}<AppIcon name="arrow" :size="18" /></RouterLink></h3>
        <div class="course-kinds"><span v-for="kind in visibleKinds" :key="kind">{{ t(kind) }}</span></div>
      </div>
      <div class="course-aside">
        <svg class="course-network" viewBox="0 0 280 140" fill="none" aria-hidden="true" focusable="false">
          <path class="network-wire" d="M44 70h80m32 0h80M140 54V23m0 63v31M60 24l66 38M60 116l66-38m30-16 66-38m-66 54 66 38" />
          <rect class="network-hub" x="119" y="49" width="42" height="42" rx="13" />
          <path class="network-core" d="M132 70h16m-8-8v16" />
          <g class="network-node"><circle cx="36" cy="70" r="9" /><circle cx="244" cy="70" r="9" /><circle cx="140" cy="15" r="7" /><circle cx="140" cy="125" r="7" /><circle cx="53" cy="20" r="7" /><circle cx="53" cy="120" r="7" /><circle cx="229" cy="20" r="7" /><circle cx="229" cy="120" r="7" /></g>
        </svg>
        <div class="course-progress"><span>{{ t('overall') }}</span><strong>—</strong></div>
      </div>
    </div>
    <div class="course-toolbar">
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
              <div><small v-if="item._group" class="item-parent">{{ item._group }}</small><span class="learning-item-title">{{ item.title }}</span><OutdatedBadge v-if="item.is_outdated" /></div>
              <StatusBadge :status="item.status" />
            </li>
          </ul>
        </section>
      </template>
    </div>
  </article>
</template>
