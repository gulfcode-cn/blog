<script setup>
import { useLanguage } from '../composables/useLanguage.js'
const { t } = useLanguage()
</script>

<template>
  <span class="outdated-badge" :title="t('outdatedHint')">{{ t('outdated') }}</span>
</template>

<style scoped>
.outdated-badge {
  display: inline-block;
  width: fit-content;
  margin-inline-start: 6px;
  padding: 1px 6px;
  border: 1px solid currentColor;
  border-radius: 4px;
  color: var(--wk-muted, var(--muted));
  font-size: 11px;
  font-weight: 400;
  line-height: 1.5;
  white-space: nowrap;
  vertical-align: middle;
}
</style>
