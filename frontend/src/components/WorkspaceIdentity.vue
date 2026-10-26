<script setup>
import { computed, ref } from 'vue'
import { site } from '../config/site.js'
const props = defineProps({ compact: Boolean, box: Object, ready: Boolean })
const failed = ref(false)
const letters = 'gulf code'.split('')
const glyphs = computed(() => letters.map((letter, index) => {
  const angle = (index - 4) * 9
  const radians = angle * Math.PI / 180
  return {
    letter,
    style: props.compact
      ? { transform: `translate(${75 + index * 12}px, 18px) rotate(0deg)`, fontSize: '20px' }
      : { transform: `translate(${140 + 103 * Math.sin(radians) - 13}px, ${146 - 103 * Math.cos(radians) - 22}px) rotate(${angle}deg)`, fontSize: '32px' },
  }
}))
</script>
<template>
  <div class="wk-shared-identity" :class="{ 'is-compact': compact, 'is-ready': ready }" :style="{ left: `${box.x}px`, top: `${box.y}px`, width: `${box.width}px`, height: `${box.height}px`, '--identity-scale': compact ? 1 : box.width / 280 }">
    <h1 id="workspace-name" class="visually-hidden">gulf code</h1>
    <div class="wk-glyphs" aria-hidden="true"><span v-for="(glyph, index) in glyphs" :key="index" :style="glyph.style">{{ glyph.letter === ' ' ? '\u00a0' : glyph.letter }}</span></div>
    <svg class="wk-identity-orbit" viewBox="0 0 280 280" aria-hidden="true"><circle class="wk-orbit-line" cx="140" cy="146" r="119" stroke-dasharray="180 570" transform="rotate(22 140 146)" /><circle class="wk-orbit-dot" cx="256" cy="122" r="3" /></svg>
    <div class="wk-avatar-frame"><div class="wk-avatar"><img v-if="!failed" :src="site.avatarUrl" alt="gulf code" width="168" height="168" @error="failed = true" /><span v-else>g.</span></div></div>
  </div>
</template>
