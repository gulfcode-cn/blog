<script setup>
import OutdatedBadge from './OutdatedBadge.vue'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useBlog } from '../composables/useBlog.js'
import { useLanguage } from '../composables/useLanguage.js'
import ContentState from './ContentState.vue'
import StatusBadge from './StatusBadge.vue'
import { LEARNING_KINDS } from '../lib/learning-kinds.js'

const props = defineProps({ authenticated: Boolean, locked: Boolean })
const emit = defineEmits(['dirty', 'saving', 'unauthorized'])
const { state, loadEditions, loadItems, saveItemStatus } = useBlog()
const { t } = useLanguage()
const editionId = ref(null)
const drafts = ref({})
const messages = ref({})
const savingId = ref(null)
const loading = ref(false)
const items = computed(() => state.itemLists[editionId.value] || [])
const changed = item => drafts.value[item.id] !== undefined && drafts.value[item.id] !== item.status
const dirty = computed(() => items.value.some(changed))
const disabled = computed(() => !props.authenticated || props.locked || savingId.value !== null || loading.value)
watch(dirty, value => emit('dirty', value), { immediate: true, flush: 'sync' })
onBeforeUnmount(() => emit('dirty', false))
watch(savingId, value => emit('saving', value !== null), { flush: 'sync' })

async function readItems(id) {
  loading.value = true
  await loadItems(id, true)
  drafts.value = Object.fromEntries(items.value.map(item => [item.id, item.status]))
  messages.value = {}
  loading.value = false
}

async function readCourses() {
  loading.value = true
  await loadEditions(true)
  if (state.editionsState === 'ready') {
    editionId.value = state.editions[0]?.id || null
    if (editionId.value) await readItems(editionId.value)
  }
  loading.value = false
}

async function changeCourse(event) {
  const nextId = Number(event.target.value)
  if (disabled.value || (dirty.value && !window.confirm(t('leaveConfirm')))) {
    event.target.value = editionId.value
    return
  }
  editionId.value = nextId
  drafts.value = {}
  messages.value = {}
  await readItems(nextId)
}

function discard(item) {
  drafts.value[item.id] = item.status
  delete messages.value[item.id]
}

async function save(item) {
  if (disabled.value || !changed(item)) return
  savingId.value = item.id
  delete messages.value[item.id]
  try {
    drafts.value[item.id] = await saveItemStatus(editionId.value, item.id, drafts.value[item.id])
    messages.value[item.id] = { kind: 'success', text: 'itemSaved' }
  } catch (cause) {
    messages.value[item.id] = { kind: 'error', text: cause.status === 401 ? 'adminSessionExpired' : cause.status === 404 ? 'itemMissing' : cause.status === 400 ? 'itemInvalidStatus' : 'itemSaveUnconfirmed' }
    if (cause.status === 401) emit('unauthorized')
  } finally {
    savingId.value = null
  }
}

// 重新登录后保留未保存草稿；首次打开才初始化编辑器。
watch(() => props.authenticated, authenticated => {
  if (authenticated && editionId.value === null && !loading.value) readCourses()
}, { immediate: true })
</script>

<template>
  <section class="studio-progress-live" aria-labelledby="live-progress-heading">
    <div class="panel-heading"><h2 id="live-progress-heading">{{ t('editProgress') }}</h2><p>{{ t('liveEditingHint') }}</p></div>
    <p v-if="!authenticated" class="notice notice-error" role="status">{{ t('adminEditorLocked') }}</p>
    <ContentState v-if="state.editionsState !== 'ready'" :state="state.editionsState === 'idle' ? 'loading' : state.editionsState" :error="state.editionsError" @retry="readCourses" />
    <ContentState v-else-if="!state.editions.length" :title="t('noCourses')" :note="t('noCoursesNote')" />
    <template v-else>
      <label class="course-select">{{ t('chooseCourse') }}<select :value="editionId" :disabled="disabled" @change="changeCourse"><option v-for="course in state.editions" :key="course.id" :value="course.id">{{ course.course_name }} · {{ course.edition_label }}</option></select></label>
      <ContentState v-if="loading || state.itemStates[editionId] !== 'ready'" :state="loading ? 'loading' : state.itemStates[editionId] || 'loading'" :error="state.itemErrors[editionId]" @retry="readItems(editionId)" />
      <ContentState v-else-if="!items.length" :title="t('noItems')" :note="t('noItemsNote')" />
      <div v-else class="live-item-groups">
        <section v-for="kind in LEARNING_KINDS.filter(kind => items.some(item => item.kind === kind))" :key="kind" class="edit-group" :aria-label="t(kind)">
          <h3>{{ t(kind) }}</h3>
          <div v-for="item in items.filter(item => item.kind === kind)" :key="item.id" class="live-edit-row" :class="{ 'is-outdated': item.is_outdated }" role="group" :aria-label="item.title">
            <div class="live-item-title"><label :for="`live-status-${item.id}`">{{ item.title }}<OutdatedBadge v-if="item.is_outdated" /></label><StatusBadge :status="item.status" /></div>
            <div class="live-edit-controls">
              <select :id="`live-status-${item.id}`" v-model="drafts[item.id]" :disabled="disabled" @change="delete messages[item.id]"><option v-for="status in ['not_started', 'in_progress', 'completed']" :key="status" :value="status">{{ t(status) }}</option></select>
              <button class="button button-secondary" :disabled="disabled || !changed(item)" @click="discard(item)">{{ t('discardItem') }}</button>
              <button class="button button-primary" :disabled="disabled || !changed(item)" @click="save(item)">{{ t(savingId === item.id ? 'savingItem' : 'saveItem') }}</button>
            </div>
            <p class="live-save-message" :class="messages[item.id]?.kind === 'error' ? 'notice-error' : 'notice-success'" :role="messages[item.id]?.kind === 'error' ? 'alert' : 'status'">{{ messages[item.id] ? t(messages[item.id].text) : changed(item) ? t('itemDraft') : '' }}</p>
          </div>
        </section>
      </div>
    </template>
  </section>
</template>
