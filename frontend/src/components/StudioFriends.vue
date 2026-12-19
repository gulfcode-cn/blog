<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useLanguage } from '../composables/useLanguage.js'
import { addFriend, changeFriendStatus, getAdminFriends, isFriendUrl } from '../lib/friends.js'
import AppIcon from './AppIcon.vue'
import ContentState from './ContentState.vue'

const props = defineProps({ authenticated: Boolean, locked: Boolean })
const emit = defineEmits(['dirty', 'saving', 'unauthorized'])
const { t, locale } = useLanguage()
const fields = [
  { key: 'name', label: 'friendName', required: true },
  { key: 'url', label: 'friendHome', required: true },
  { key: 'icon_url', label: 'friendIcon' },
  { key: 'friend_url', label: 'friendPage' },
]
const blank = () => ({ name: '', url: '', icon_url: '', friend_url: '' })
const draft = ref(blank())
const input = computed(() => Object.fromEntries(fields.map(({ key }) => [key, draft.value[key].trim()])))
const dirty = computed(() => Object.values(draft.value).some(Boolean))
const encoder = new TextEncoder()
const checks = computed(() => fields.map(field => {
  const value = input.value[field.key]
  const isName = field.key === 'name'
  const length = isName ? [...value].length : encoder.encode(value).length
  const limit = isName ? 30 : 2048
  let hint = ''
  if (!isName && value && !isFriendUrl(value)) hint = 'friendHttps'
  else if (field.key === 'url' && /[?#]/.test(value)) hint = 'friendHomeQuery'
  return { ...field, length, limit, hint, invalid: length > limit || !!hint }
}))
const canPublish = computed(() => checks.value.every(field => !field.invalid && (!field.required || field.length)))
const rows = ref([])
const statuses = ['all', 'approved', 'disabled', 'pending', 'rejected']
const filter = ref('all')
const visible = computed(() => rows.value.filter(row => filter.value === 'all' || row.status === filter.value))
const listState = ref('idle')
const readError = ref('')
const sessionExpired = ref(false)
const pending = ref(null)
const disabled = computed(() => !props.authenticated || props.locked || !!pending.value || listState.value !== 'ready')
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
  draft.value = blank()
  clearNotice()
}

function checkSession() {
  sessionExpired.value = true
  emit('unauthorized')
}

async function readList() {
  if (!props.authenticated) return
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

function writeError(cause) {
  switch (cause.status) {
    case 400:
      invalidField.value = fields.find(field => field.key === cause.field)?.label
      return 'friendInvalid'
    case 401:
      checkSession()
      return 'adminSessionExpired'
    case 403: return 'friendOrigin'
    case 404: return 'friendMissing'
    case 409: return cause.reason === 'site_already_exists' ? 'friendDuplicate' : 'friendConflict'
    case 413: return 'friendTooLarge'
    case 415: return 'friendMediaType'
    default: return 'friendUnconfirmed'
  }
}

async function save(link) {
  if (disabled.value || (!link && !canPublish.value)) return
  clearNotice()
  pending.value = link?.id ?? 'publish'
  emit('saving', true)
  try {
    if (link) {
      const action = link.status === 'approved' ? 'disable' : 'restore'
      const updated = await changeFriendStatus(link, action)
      success.value = action === 'disable' ? 'friendHidden' : 'friendRestored'
      // 恢复还会清理过期记录，要重读整个列表。下架只更新这一行。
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
    error.value = writeError(cause)
    // 记录变化或写入结果不明时只重读，核对后由站长决定是否再次操作。
    if ([404, 409].includes(cause.status) || error.value === 'friendUnconfirmed') await readList()
  } finally {
    pending.value = null
    emit('saving', false)
  }
}

watch(dirty, value => emit('dirty', value), { flush: 'sync' })
watch(() => props.authenticated, signedIn => {
  clearNotice()
  if (signedIn) readList()
  else {
    // 登录失效时隐藏私有资料，保留本页输入。旧请求不得覆盖重新登录后读到的列表。
    request++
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
    <p v-if="error" role="alert" class="notice-error">{{ invalidField ? t(invalidField) + ' · ' : '' }}{{ t(error) }}</p>
    <p v-else-if="success" role="status" class="notice-success">{{ t(success) }}</p>
    <div class="friend-toolbar">
      <h2>{{ t('friendList') }}</h2>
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
            <strong>{{ link.name }}</strong>
            <span class="tag" :class="link.status">{{ t('friend_' + link.status) }}</span>
            <small class="muted">{{ t('friend_' + link.source) }} · #{{ link.id }} · v{{ link.version }}</small>
          </div>
          <a :href="link.url" target="_blank" rel="noopener noreferrer">{{ link.url }}</a>
          <p v-if="link.friend_url">{{ t('friendPage') }} · <a :href="link.friend_url" target="_blank" rel="noopener noreferrer">{{ link.friend_url }}</a></p>
          <p v-if="link.icon_url">{{ t('friendIcon') }} · {{ link.icon_url }}</p>
          <p v-if="link.expires_at">{{ t('friendDeadline') }} · <time :datetime="link.expires_at">{{ new Date(link.expires_at).toLocaleString(locale) }}</time></p>
        </div>
        <button v-if="link.status === 'approved' || link.status === 'disabled'" class="button button-secondary" :disabled="disabled" @click="save(link)">
          {{ t(pending === link.id ? 'savingItem' : link.status === 'approved' ? 'friendDisable' : 'friendRestore') }}
        </button>
      </li>
    </ul>
  </section>
</template>
