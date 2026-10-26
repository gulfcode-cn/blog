<script setup>
import AppIcon from './AppIcon.vue'
import { useLanguage } from '../composables/useLanguage.js'
defineProps({ state: String, error: String, title: String, note: String, icon: { type: String, default: 'book' } })
defineEmits(['retry'])
const { t } = useLanguage()
</script>
<template>
  <div class="content-state" :class="{ compact: state === 'loading' }" :role="state === 'error' ? 'alert' : 'status'">
    <template v-if="state === 'loading'"><span class="spinner" aria-hidden="true" /><p>{{ t('loading') }}</p></template>
    <template v-else>
      <span class="empty-icon"><AppIcon :name="state === 'error' ? 'info' : icon" :size="25" /></span>
      <h3>{{ state === 'error' ? t('loadError') : title }}</h3>
      <p>{{ state === 'error' ? t(error || 'network_error') : note }}</p>
      <button v-if="state === 'error'" class="button button-secondary" @click="$emit('retry')">{{ t('retry') }}</button>
    </template>
  </div>
</template>
