<script setup>
import { computed, nextTick, ref } from 'vue'
import { useFriendForm } from '../composables/useFriendForm.js'
import { useLanguage } from '../composables/useLanguage.js'
import { site } from '../config/site.js'
import { submitFriendApplication } from '../lib/friends.js'
import AppIcon from './AppIcon.vue'

const emit = defineEmits(['mail', 'done', 'sending'])
const { t, locale } = useLanguage()
const ui = (zh, en) => locale.value === 'zh' ? zh : en
const { draft, input, checks, valid, reset } = useFriendForm({ requireFriendPage: true })
const placeholders = { url: 'https://blog.example/', friend_url: 'https://blog.example/links', icon_url: 'https://blog.example/avatar.png' }
const iconUrl = new URL(site.avatarUrl, site.homepage).href
const copied = ref('')
const pending = ref(false)
const received = ref(false)
const failure = ref(null)
const notice = ref(null)
const invalidField = computed(() => checks.value.find(field => field.key === failure.value?.field))
const message = computed(() => {
  const cause = failure.value
  if (!cause) return ''
  switch (cause.status) {
    case 400: return invalidField.value ? ui('请检查', 'Please check ') + t(invalidField.value.label) : t('friendInvalid')
    case 413: return t('friendTooLarge')
    case 415: return ui('提交格式有误，请刷新页面后重试。', 'The request format was rejected. Refresh the page and try again.')
    case 429:
      if (cause.reason === 'ip_pending') return ui(
        '本网络已有待审申请。刚提交过就无需重试，共用网络可通过 Mail 联系我。',
        'A request from this network is pending. No need to resubmit. On a shared network, contact me via Mail.')
      if (cause.retryAfter > 0) return ui(`请求过于频繁，请在 ${cause.retryAfter} 秒后再试。`, `Too many requests. Try again in ${cause.retryAfter} seconds.`)
      return ui('请求过于频繁，请稍后再试。', 'Too many requests. Please try again later.')
    case 503:
      // 限流表已满、待审名额已满和暂停申请共用同一个错误码。
      if (cause.reason === 'applications_unavailable') return ui(
        '服务繁忙、待审名额已满或申请暂停。请稍后再试，或通过 Mail 联系我。',
        'The service is busy, the queue is full, or requests are paused. Try again later or contact me via Mail.')
      return ui('友链服务暂时不可用，请稍后再试。', 'The link service is unavailable. Please try again later.')
    case 404: return ui('申请入口暂未开放，可通过 Mail 联系我。', 'Requests are closed for now. Please contact me via Mail.')
    default: return ui('暂时无法确认申请是否送达。请稍后查看友链页，或通过 Mail 联系我。',
      'Delivery is unconfirmed. Check the links page later or contact me via Mail.')
  }
})

async function copySite() {
  try {
    await navigator.clipboard.writeText([site.filing.siteName, site.homepage, iconUrl].join('\n'))
    copied.value = 'done'
  } catch {
    copied.value = 'manual'
  }
}

async function submit() {
  if (pending.value || received.value || !valid.value) return
  pending.value = true
  emit('sending', true)
  failure.value = null
  try {
    await submitFriendApplication(input.value)
    reset()
    received.value = true
  } catch (cause) {
    failure.value = cause
  } finally {
    pending.value = false
    emit('sending', false)
  }
  await nextTick()
  // 收起窗口或切换到 Mail 后，不抢回键盘焦点。
  if (notice.value?.closest('.wk-window')?.contains(document.activeElement) || document.activeElement === document.body) {
    notice.value?.focus()
  }
}
</script>

<template>
  <section v-if="received" class="wk-apply-done">
    <div ref="notice" role="status" tabindex="-1">
      <AppIcon name="check" :size="44" />
      <h2>{{ ui('申请已收到', 'Request received') }}</h2>
      <p>{{ ui('重复提交不会覆盖原资料。是否收录以友链页为准。', 'Submitting again won’t change existing details. Check the links page to see if your site is listed.') }}</p>
    </div>
    <button class="wk-action" data-window-focus @click="emit('done')">{{ ui('完成', 'Done') }}</button>
  </section>
  <form v-else class="wk-apply" :aria-busy="pending" @submit.prevent="submit" @input="failure = null">
    <p>{{ ui('请先在你的友链页添加本站，确认首页链接可用。', 'Add 代码海湾 to your links page and check that the link opens my homepage.') }}</p>
    <div class="wk-apply-site">
      <img :src="site.avatarUrl" width="46" height="46" alt="" />
      <div>
        <strong lang="zh-CN">{{ site.filing.siteName }}</strong>
        <span>{{ site.homepage }}</span>
        <span>{{ iconUrl }}</span>
      </div>
      <button type="button" class="wk-action" @click="copySite">
        <AppIcon :name="copied === 'done' ? 'check' : 'copy'" :size="16" />
        <span aria-live="polite">{{ copied === 'done' ? ui('已复制', 'Copied') : ui('复制本站信息', 'Copy site info') }}</span>
      </button>
      <small v-if="copied === 'manual'" role="status">{{ ui('请选中上方信息手动复制。', 'Select the details above to copy them manually.') }}</small>
    </div>
    <div v-for="field in checks" :key="field.key" class="wk-apply-field">
      <label :for="'apply-' + field.key">{{ t(field.label) }}{{ field.required ? '' : t('friendOptional') }}</label>
      <small :id="'apply-limit-' + field.key" :class="{ 'wk-apply-error': field.length > field.limit }">
        {{ field.length }}/{{ field.limit }} {{ field.key === 'name' ? '' : t('friendBytes') }}
      </small>
      <input :id="'apply-' + field.key" v-model="draft[field.key]" :name="field.key" :required="field.required"
        :disabled="pending" :aria-invalid="field.invalid || invalidField === field"
        :aria-describedby="'apply-limit-' + field.key + (field.hint ? ' apply-hint-' + field.key : '')"
        :inputmode="field.key === 'name' ? 'text' : 'url'" :spellcheck="false" autocapitalize="off"
        :placeholder="field.key === 'name' ? ui('纸船日志', 'Paper Boat') : placeholders[field.key]" />
      <small v-if="field.hint" :id="'apply-hint-' + field.key" class="wk-apply-error">{{ t(field.hint) }}</small>
    </div>
    <p>{{ ui('同一网络限一条待审申请。回链审核通过后公开，满 7 天未处理可重新申请。',
      'Each network can have one pending request. I’ll check the link before publishing. You can reapply after 7 days if it expires.') }}</p>
    <p v-if="failure" ref="notice" role="alert" tabindex="-1" class="wk-apply-error">{{ message }}</p>
    <div class="wk-apply-actions">
      <button type="button" class="wk-inline-link" aria-haspopup="dialog" @click="emit('mail', $event)">
        <AppIcon name="mail" :size="16" />{{ ui('通过 Mail 联系我', 'Email me') }}
      </button>
      <button class="wk-action" type="submit" :disabled="!valid || pending">
        {{ pending ? ui('提交中…', 'Sending…') : ui('提交申请', 'Submit request') }}<AppIcon name="arrow" :size="17" />
      </button>
    </div>
  </form>
</template>

<style scoped>
.wk-apply, .wk-apply-done {
  display: grid;
  gap: 11px;
  min-height: 100%;
  padding: 18px 26px 0;
  background-color: var(--wk-panel);
  font: 14px/1.55 var(--wk-sans);
  overflow-wrap: anywhere;
}
.wk-apply p, .wk-apply-done p { color: var(--wk-muted); font-size: 13px; line-height: 1.6; }
.wk-apply-site {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 10px;
  background-color: var(--wk-card);
}
.wk-apply-site img { border-radius: 50%; image-rendering: pixelated; }
.wk-apply-site div span { display: block; font: 12px/1.55 var(--wk-mono); user-select: all; color: var(--wk-muted); }
.wk-apply-site small { grid-column: 1 / -1; }
.wk-apply-site button { background: var(--wk-panel); }
.wk-apply-site button:hover { background: var(--wk-hover); }
.wk-apply-field { display: grid; align-items: baseline; grid-template-columns: 1fr auto; gap: 5px; }
.wk-apply-field label { font-weight: 600; }
.wk-apply-field label + small { color: var(--wk-muted); font: 11px/1.4 var(--wk-mono); }
.wk-apply-field input {
  width: 100%;
  min-width: 0;
  height: 40px;
  padding: 0 12px;
  color: var(--wk-ink);
  background-color: var(--wk-panel);
  border: 1px solid var(--wk-line);
  border-radius: 8px;
  grid-column: 1 / -1;
  scroll-margin-bottom: 78px;
}
.wk-apply-field input::placeholder { color: color-mix(in srgb, var(--wk-muted) 78%, transparent); }
.wk-apply-field input:focus { outline: 2px solid var(--wk-accent); outline-offset: 1px; }
.wk-apply-field input[aria-invalid="true"] { border-color: var(--error); }
.wk-apply p.wk-apply-error, .wk-apply-field small.wk-apply-error { color: var(--error); }
.wk-apply-field input + small { grid-column: 1 / -1; }
.wk-apply p.wk-apply-error { scroll-margin-bottom: 78px; }
.wk-apply-actions {
  position: sticky;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  padding-block: 10px 14px;
  border-top: 1px solid var(--wk-line);
  background-color: var(--wk-panel);
}
.wk-apply-actions button { min-height: 42px; font-size: 13px; }
.wk-apply-actions .wk-action, .wk-apply-done .wk-action {
  background: var(--wk-accent);
  color: var(--wk-page);
  font-weight: 600;
  padding-inline: 20px;
  border: none;
}
.wk-apply-done { align-content: center; justify-items: center; text-align: center; gap: 24px; padding: 24px; }
.wk-apply-done h2 { margin-block: 12px; font: 400 32px/1.3 var(--wk-serif); }
.wk-apply-done p { max-width: 38ch; }
.wk-apply-done svg { color: var(--wk-accent); }
@media (max-width: 540px) {
  .wk-apply { padding: 12px 16px 0; gap: 8px; }
  .wk-apply-field { gap: 3px; }
  .wk-apply-site { grid-template-columns: auto minmax(0, 1fr); padding: 10px; gap: 6px; }
  .wk-apply-site img { height: 34px; width: 34px; }
  .wk-apply-site button { grid-column: 1 / -1; justify-content: center; }
  .wk-apply-field input { font-size: 16px; }
  .wk-apply-site div span { font-size: 11px; }
  .wk-apply-actions { padding-block: 8px; }
  .wk-apply-actions button { font-size: 12px; gap: 6px; }
  .wk-apply-actions .wk-action { padding-inline: 12px; }
}
@media (max-height: 540px) {
  .wk-apply-actions { position: static; }
}
</style>
