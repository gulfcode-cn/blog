<script setup>
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useLanguage } from '../composables/useLanguage.js'
import { useFriendForm } from '../composables/useFriendForm.js'
import { addFriend, changeFriendStatus, deleteFriend, getAdminFriends } from '../lib/friends.js'
import AppIcon from './AppIcon.vue'
import ContentState from './ContentState.vue'

const props = defineProps({ authenticated: Boolean, locked: Boolean })
const emit = defineEmits(['dirty', 'saving', 'unauthorized'])
const { t, locale } = useLanguage()
const { fields, draft, input, dirty, checks, valid: canPublish, reset } = useFriendForm()
const rows = ref([])
const statuses = ['all', 'approved', 'disabled', 'pending', 'rejected']
const filter = ref('all')
const visible = computed(() => rows.value.filter(row => filter.value === 'all' || row.status === filter.value))
const pendingCount = computed(() => rows.value.filter(row => row.status === 'pending').length)
const review = ref(null)
const reviewLabels = {
  approve: { hint: 'friendApproveHint', confirm: 'friendConfirmApprove' },
  reject: { hint: 'friendRejectHint', confirm: 'friendConfirmReject' },
  delete: { hint: 'friendDeleteHint', confirm: 'friendConfirmDelete' },
}
const savedMessages = { approve: 'friendApproved', reject: 'friendRejected', disable: 'friendHidden', restore: 'friendRestored' }
const listState = ref('idle')
const readError = ref('')
const sessionExpired = ref(false)
const pending = ref(null)
const disabled = computed(() => !props.authenticated || props.locked || !!pending.value || listState.value !== 'ready')
const notice = ref(null)
const success = ref('')
const error = ref('')
const invalidField = ref('')
let request = 0

function clearNotice() {
  success.value = ''
  error.value = ''
  invalidField.value = ''
}

function resetDraft() {
  reset()
  clearNotice()
}

// 仅提示站长核实归属。浏览器会统一主机名大小写和国际化域名写法。
function hostname(url) {
  return new URL(url).hostname.replace(/\.$/, '')
}

async function startReview(link, action, trigger) {
  if (disabled.value) return
  clearNotice()
  review.value = { link, action, trigger, ...reviewLabels[action] }
  // 窄屏上操作按钮可能在视口最下方，展开后把确认区带入视野。
  await nextTick()
  const panel = document.getElementById(`friend-review-${link.id}`)
  panel?.scrollIntoView({ block: 'nearest' })
  panel?.focus({ preventScroll: true })
}

function cancelReview() {
  review.value?.trigger.focus()
  review.value = null
}

function checkSession() {
  sessionExpired.value = true
  emit('unauthorized')
}

async function readList() {
  if (!props.authenticated) return
  review.value = null
  const current = ++request
  listState.value = 'loading'
  try {
    const links = await getAdminFriends()
    if (current !== request) return
    sessionExpired.value = false
    rows.value = links
    listState.value = 'ready'
  } catch (cause) {
    if (current !== request) return
    listState.value = 'error'
    readError.value = cause.status === 404 ? 'request_failed' : cause.code
    if (cause.status === 401) checkSession()
  }
}

function writeError(cause, link) {
  switch (cause.status) {
    case 400:
      invalidField.value = fields.find(field => field.key === cause.field)?.label
      return 'friendInvalid'
    case 401:
      checkSession()
      return 'adminSessionExpired'
    case 403: return 'friendOrigin'
    case 404: return 'friendMissing'
    case 409:
      if (cause.reason === 'site_already_exists') return 'friendDuplicate'
      return link?.status === 'pending' ? 'friendReviewConflict' : 'friendConflict'
    case 413: return 'friendTooLarge'
    case 415: return 'friendMediaType'
    default: return 'friendUnconfirmed'
  }
}

async function save(link, action) {
  if (disabled.value || (!link && !canPublish.value)) return
  clearNotice()
  review.value = null
  pending.value = link?.id ?? 'publish'
  emit('saving', true)
  try {
    if (action === 'delete') {
      await deleteFriend(link)
      rows.value = rows.value.filter(row => row.id !== link.id)
      success.value = 'friendDeleted'
    } else if (link) {
      const updated = await changeFriendStatus(link, action)
      success.value = savedMessages[action]
      // 恢复还会清理过期记录，要重读整个列表。其余操作只更新这一行。
      if (action === 'restore') await readList()
      else rows.value = rows.value.map(row => row.id === updated.id ? updated : row)
    } else {
      await addFriend(input.value)
      resetDraft()
      filter.value = 'all'
      success.value = 'friendPublished'
      await readList()
    }
  } catch (cause) {
    error.value = writeError(cause, link)
    // 记录变化或写入结果不明时只重读，核对后由站长决定是否再次操作。
    if ([404, 409].includes(cause.status) || error.value === 'friendUnconfirmed') await readList()
  } finally {
    pending.value = null
    emit('saving', false)
    // 确认区已经收起，删除成功时原按钮也会消失。
    if (action === 'delete') {
      await nextTick()
      notice.value?.focus()
    }
  }
}

watch(dirty, value => emit('dirty', value), { flush: 'sync' })
watch(filter, () => { review.value = null })
watch(() => props.authenticated, signedIn => {
  clearNotice()
  if (signedIn) readList()
  else {
    // 登录失效时隐藏私有资料，保留本页输入。旧请求不得覆盖重新登录后读到的列表。
    request++
    review.value = null
    rows.value = []
    listState.value = 'idle'
  }
}, { immediate: true })
onBeforeUnmount(() => { request++; emit('dirty', false) })
</script>

<template>
  <p v-if="!authenticated && (sessionExpired || dirty)" class="notice notice-error" role="alert">
    {{ sessionExpired ? t('friendSession') : '' }} {{ dirty ? t('adminEditorLocked') : '' }}
  </p>
  <section v-if="authenticated" class="studio-friends" aria-labelledby="friends-heading">
    <div class="panel-heading">
      <h2 id="friends-heading">{{ t('friendAdd') }}</h2>
      <p>{{ t('friendIntro') }}</p>
    </div>
    <form class="friend-form" @submit.prevent="save()" @input="clearNotice">
      <div class="friend-fields">
        <div v-for="field in checks" :key="field.key">
          <div class="friend-label">
            <label :for="'friend-' + field.key">{{ t(field.label) }}{{ field.required ? '' : t('friendOptional') }}</label>
            <small :id="'limit-' + field.key" :class="field.length > field.limit ? 'notice-error' : 'muted'">
              {{ field.length }}/{{ field.limit }} {{ field.key === 'name' ? '' : t('friendBytes') }}
            </small>
          </div>
          <input :id="'friend-' + field.key" v-model="draft[field.key]" :name="field.key" :required="field.required"
            :disabled="!!pending" :aria-invalid="field.invalid || invalidField === field.label"
            :aria-describedby="'limit-' + field.key + (field.hint ? ' hint-' + field.key : '')"
            :inputmode="field.key === 'name' ? 'text' : 'url'" :placeholder="field.key === 'name' ? '' : 'https://'" />
          <small v-if="field.hint" :id="'hint-' + field.key" class="notice-error">{{ t(field.hint) }}</small>
        </div>
      </div>
      <div class="friend-preview">
        <h3>{{ t('friendPreview') }}</h3>
        <strong>{{ input.name || t('friendName') }}</strong>
        <p>{{ input.url || t('friendHome') }}</p>
        <p v-if="input.icon_url" class="small muted">{{ t('friendIcon') }} · {{ input.icon_url }}</p>
        <p class="small muted">{{ t('friendIconHint') }}</p>
        <div class="friend-actions">
          <button type="button" class="button button-secondary" :disabled="!dirty || !!pending" @click="resetDraft">{{ t('discardItem') }}</button>
          <button type="submit" class="button button-primary" :disabled="disabled || !canPublish">{{ t(pending === 'publish' ? 'savingItem' : 'friendPublish') }}</button>
        </div>
      </div>
    </form>
    <p v-if="error" ref="notice" tabindex="-1" role="alert" class="notice-error">{{ invalidField ? t(invalidField) + ' · ' : '' }}{{ t(error) }}</p>
    <p v-else-if="success" ref="notice" tabindex="-1" role="status" class="notice-success">{{ t(success) }}</p>
    <div class="friend-toolbar">
      <div class="friend-list-heading">
        <h2>{{ t('friendList') }}</h2>
        <button v-if="listState === 'ready'" type="button" class="friend-queue" :aria-pressed="filter === 'pending'"
          :disabled="disabled" @click="filter = filter === 'pending' ? 'all' : 'pending'">
          <AppIcon name="clock" :size="15" />{{ t('friend_pending') }} {{ pendingCount }}
        </button>
      </div>
      <a class="text-link" href="/friend" target="_blank" rel="noopener noreferrer">{{ t('friendView') }} <AppIcon name="external" :size="15" /></a>
      <template v-if="listState === 'ready'">
        <select v-model="filter" :aria-label="t('friendFilter')" :disabled="disabled">
          <option v-for="status in statuses" :key="status" :value="status">{{ t('friend_' + status) }} · {{ status === 'all' ? rows.length : rows.filter(row => row.status === status).length }}</option>
        </select>
        <button type="button" class="button button-secondary" :disabled="disabled" @click="readList">{{ t('friendRefresh') }}</button>
      </template>
    </div>
    <ContentState v-if="listState !== 'ready'" :state="listState" :error="readError" @retry="readList" />
    <ContentState v-else-if="!visible.length" icon="friends" :title="t(rows.length ? 'friendNoMatch' : 'friendEmpty')" />
    <ul v-else class="friend-records">
      <li v-for="link in visible" :key="link.id">
        <div>
          <div class="friend-summary">
            <strong><bdi>{{ link.name }}</bdi></strong>
            <span class="tag" :class="link.status">{{ t('friend_' + link.status) }}</span>
            <small class="muted">{{ t('friend_' + link.source) }} · #{{ link.id }} · v{{ link.version }}</small>
          </div>
          <a :href="link.url" dir="ltr" target="_blank" rel="noopener noreferrer">{{ link.url }}</a>
          <p v-if="link.friend_url">{{ t('friendPage') }} · <a :href="link.friend_url" dir="ltr" target="_blank" rel="noopener noreferrer">{{ link.friend_url }}</a></p>
          <p v-if="link.icon_url">{{ t('friendIcon') }} · <bdi dir="ltr">{{ link.icon_url }}</bdi></p>
          <p v-if="link.expires_at">{{ t('friendDeadline') }} · <time :datetime="link.expires_at">{{ new Date(link.expires_at).toLocaleString(locale) }}</time></p>
          <p v-if="link.status === 'pending' && hostname(link.url) !== hostname(link.friend_url)" class="friend-host-warning">
            <AppIcon name="info" :size="16" /> {{ t('friendCheckHosts') }}
          </p>
        </div>
        <span v-if="pending === link.id" role="status" class="muted">{{ t('savingItem') }}</span>
        <div v-else-if="link.status === 'pending'" class="friend-review-actions" role="group" :aria-label="link.name">
          <button type="button" class="button button-secondary" :disabled="disabled"
            :aria-expanded="review?.link === link && review.action === 'reject'" @click="startReview(link, 'reject', $event.currentTarget)">{{ t('friendReject') }}</button>
          <button type="button" class="button button-primary" :disabled="disabled"
            :aria-expanded="review?.link === link && review.action === 'approve'" @click="startReview(link, 'approve', $event.currentTarget)">{{ t('friendApprove') }}</button>
        </div>
        <button v-else-if="link.status === 'approved'" type="button" class="button button-secondary" :disabled="disabled"
          @click="save(link, 'disable')">
          {{ t('friendDisable') }}
        </button>
        <div v-else-if="link.status === 'disabled'" class="friend-review-actions" role="group" :aria-label="link.name">
          <button type="button" class="button button-secondary" :disabled="disabled" @click="save(link, 'restore')">{{ t('friendRestore') }}</button>
          <button type="button" class="button button-secondary friend-delete" :disabled="disabled"
            :aria-expanded="review?.link === link" @click="startReview(link, 'delete', $event.currentTarget)">{{ t('friendDelete') }}</button>
        </div>
        <div v-if="review?.link === link" :id="'friend-review-' + link.id" class="friend-review-confirm" role="group"
          :aria-label="link.name" aria-describedby="friend-review-note" tabindex="-1" @keydown.esc="cancelReview">
          <span id="friend-review-note">
            {{ t(review.hint, { id: link.id }) }}
            <bdi v-if="review.action === 'delete'" dir="ltr" class="friend-delete-url">{{ link.url }}</bdi>
          </span>
          <div class="friend-review-actions">
            <button type="button" class="button button-secondary" @click="cancelReview">{{ t('friendCancel') }}</button>
            <button type="button" class="button" :class="review.action === 'approve' ? 'button-primary' : 'friend-danger'"
              :disabled="disabled" @click="save(link, review.action)">
              {{ t(review.confirm) }}
            </button>
          </div>
        </div>
      </li>
    </ul>
  </section>
</template>
