<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { getAdminSession, loginAdmin, logoutAdmin } from '../lib/api.js'
import { useLanguage } from '../composables/useLanguage.js'
import AppIcon from './AppIcon.vue'

const { t } = useLanguage()
const props = defineProps({ blocked: Boolean })
const emit = defineEmits(['state', 'busy'])
const status = ref('unknown')
const pending = ref('')
const error = ref('')
const password = ref('')
const passwordInput = ref(null)
const logoutButton = ref(null)
let disposed = false
watch(status, value => emit('state', value), { immediate: true, flush: 'sync' })
watch(pending, value => emit('busy', !!value), { flush: 'sync' })

// 登录状态只来自 Go 响应；Cookie 由浏览器管理，不把凭证存入页面存储。
async function checkSession() {
  if (pending.value || disposed) return
  pending.value = 'check'
  error.value = ''
  try {
    status.value = await getAdminSession() ? 'authenticated' : 'guest'
    if (status.value === 'authenticated') password.value = ''
  } catch (cause) {
    status.value = 'unknown'
    error.value = cause.code || 'network_error'
  } finally {
    pending.value = ''
  }
}

async function submitLogin() {
  if (props.blocked || pending.value || !password.value) return
  pending.value = 'login'
  error.value = ''
  try {
    await loginAdmin(password.value)
    status.value = 'authenticated'
  } catch (cause) {
    status.value = cause.status === 401 ? 'guest' : 'unknown'
    error.value = cause.status === 401 ? 'adminWrongPassword' : cause.code || 'network_error'
  } finally {
    password.value = ''
    pending.value = ''
    await nextTick()
    if (!disposed) (status.value === 'authenticated' ? logoutButton : passwordInput).value?.focus()
  }
}

async function submitLogout() {
  if (props.blocked || pending.value) return
  pending.value = 'logout'
  error.value = ''
  try {
    await logoutAdmin()
    status.value = 'guest'
  } catch (cause) {
    // 请求失败时不能宣称已经退出，重新查询才知道服务端的实际状态。
    status.value = 'unknown'
    error.value = cause.code || 'network_error'
  } finally {
    pending.value = ''
    await nextTick()
    if (!disposed) passwordInput.value?.focus()
  }
}

onMounted(() => {
  checkSession()
  window.addEventListener('focus', checkSession)
})
onUnmounted(() => {
  disposed = true
  password.value = ''
  window.removeEventListener('focus', checkSession)
})
defineExpose({ checkSession })
</script>

<template>
  <section class="studio-auth" aria-labelledby="admin-heading" :aria-busy="!!pending">
    <div class="studio-auth-heading"><AppIcon name="settings" :size="24" /><h2 id="admin-heading">{{ t('adminAccount') }}</h2></div>
    <p class="studio-auth-status" role="status">
      <template v-if="pending === 'check'">{{ t('adminChecking') }}</template>
      <template v-else>{{ t(status === 'authenticated' ? 'adminSignedIn' : status === 'guest' ? 'adminSignedOut' : 'adminUnknown') }}</template>
    </p>
    <p v-if="error" id="admin-error" class="notice notice-error" role="alert">{{ t(error) }}</p>
    <form v-if="status === 'guest'" class="studio-auth-form" @submit.prevent="submitLogin">
      <label for="admin-password">{{ t('adminPassword') }}</label>
      <input id="admin-password" ref="passwordInput" v-model="password" type="password" name="password" autocomplete="current-password" required :disabled="!!pending" :aria-invalid="error === 'adminWrongPassword' ? 'true' : undefined" :aria-describedby="error ? 'admin-error' : undefined" />
      <button class="button button-primary" type="submit" :disabled="blocked || !!pending || !password">{{ t(pending === 'login' ? 'adminSigningIn' : 'adminSignIn') }}<AppIcon name="arrow" :size="17" /></button>
    </form>
    <div v-else-if="status === 'authenticated'" class="studio-auth-actions">
      <button ref="logoutButton" class="button button-secondary" :disabled="blocked || !!pending" @click="submitLogout">{{ t(pending === 'logout' ? 'adminSigningOut' : 'adminSignOut') }}</button>
    </div>
    <button v-else-if="!pending" class="button button-secondary" @click="checkSession">{{ t('retry') }}</button>
    <p class="studio-auth-note">{{ t('adminEditingPending') }}</p>
  </section>
</template>
