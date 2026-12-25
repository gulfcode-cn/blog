<script setup>
import { onBeforeUnmount, reactive, watch } from 'vue'
import { useFriendWater } from '../composables/useFriendWater.js'
import AppIcon from './AppIcon.vue'

const props = defineProps({ links: Array })
const emit = defineEmits(['highlight'])
const cards = new Map()
const { floating, stage, canvas, active, surfaceEvents, cardEvents } = useFriendWater(() => props.links, cards)
watch(active, url => emit('highlight', url))
onBeforeUnmount(() => emit('highlight', null))
const failedIcons = reactive(new Set())
const segments = typeof Intl.Segmenter === 'function' ? new Intl.Segmenter() : null

// 组合字符和多码点 emoji 要作为一个整体显示。
function initial(name) {
  const text = name.replace(/^[\s\p{Cf}]+/u, '')
  if (!text) return '?'
  return segments ? segments.segment(text).containing(0).segment : Array.from(text)[0]
}

function focusFriend(url) {
  const card = cards.get(url)
  card?.focus({ preventScroll: true })
  card?.scrollIntoView({ block: 'nearest' })
}
defineExpose({ focusFriend })
</script>

<template>
  <div ref="stage" :class="floating ? 'wk-friend-water' : 'wk-friend-list'" v-on="floating ? surfaceEvents : {}">
    <canvas v-if="floating" ref="canvas" aria-hidden="true"></canvas>
    <ul class="wk-friends">
      <li v-for="link in links" :key="link.url" :class="{ 'is-open': active === link.url }">
        <a :ref="el => el ? cards.set(link.url, el) : cards.delete(link.url)" class="wk-friend-card wk-panel"
          :href="link.url" :title="floating ? undefined : link.url" target="_blank" rel="noopener noreferrer"
          :draggable="floating ? false : undefined" v-on="floating ? cardEvents : {}">
          <span class="wk-friend-icon" aria-hidden="true">
            <img v-if="link.icon_url && !failedIcons.has(link.icon_url)" :src="link.icon_url" alt="" width="46" height="46"
              loading="lazy" referrerpolicy="no-referrer" @error="failedIcons.add(link.icon_url)" />
            <span v-else>{{ initial(link.name) }}</span>
          </span>
          <span class="wk-friend-info">
            <bdi>{{ link.name }}</bdi>
            <span dir="ltr">{{ link.url.replace(/^https:\/\//i, '') }}</span>
          </span>
          <AppIcon name="arrow" :size="18" />
        </a>
      </li>
    </ul>
  </div>
</template>

<style>
.wk-friend-list { display: contents; }
.wk-friend-actions { display: grid; justify-items: end; gap: 8px; }
.wk-friend-buttons { display: flex; align-items: center; flex-wrap: wrap-reverse; justify-content: end; gap: 4px 18px; }
.wk-friend-buttons .wk-action { min-height: 40px; font-size: 14px; font-weight: 600; }
.wk-friend-buttons .wk-action:hover { background: var(--wk-hover); }
.wk-friend-actions .wk-inline-link { min-height: 40px; text-decoration: none; }
.wk-friend-actions .wk-inline-link:hover { text-decoration: underline; }
.wk-friends {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 282px), 1fr));
  gap: 16px;
}
.wk-friend-card {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 15px;
  height: 100%;
  min-height: 112px;
  padding: 20px;
  border-radius: 12px;
  scroll-margin-block: 12px;
}
.wk-friend-card:is(:hover, :focus) {
  border-color: var(--wk-accent);
  background-color: var(--wk-hover);
}
.wk-friend-icon {
  position: relative;
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  border: 1px solid var(--wk-line);
  border-radius: 50%;
  color: var(--wk-accent);
  transition: var(--wk-colors);
}
.wk-friend-icon::after {
  content: '';
  position: absolute;
  top: 5px;
  right: 5px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background-color: var(--wk-brand);
}
.wk-friend-icon > * {
  width: 46px;
  height: 46px;
  display: grid;
  place-items: center;
  overflow: hidden;
  object-fit: cover;
  border-radius: 50%;
  background-color: var(--wk-card);
  font: 400 24px/1 var(--wk-serif);
  transition: var(--wk-colors);
}
.wk-friend-info bdi { display: block; font: 600 18px/1.4 var(--wk-sans); overflow-wrap: anywhere; }
.wk-friend-info span {
  display: block;
  margin-top: 6px;
  font: 12px/1.5 var(--wk-mono);
  color: var(--wk-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: color var(--wk-theme-timing);
}
.wk-friend-card svg {
  align-self: start;
  color: var(--wk-accent);
  transform: rotate(-45deg);
  transition: color var(--wk-theme-timing), transform 160ms ease-out;
}
.wk-friend-card:is(:hover, :focus-visible) svg { transform: translate(2px, -2px) rotate(-45deg); }
@media (max-width: 760px) {
  .wk-friend-content .wk-page-heading {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 12px 6px;
    padding-bottom: 12px;
  }
  .wk-friend-actions { display: contents; }
  .wk-friend-actions .wk-count { grid-area: 1 / 2; }
  .wk-friend-buttons { grid-column: 1 / -1; justify-content: space-between; gap: 6px; }
  .wk-friend-buttons .wk-action { padding-inline: 10px; font-size: 13px; gap: 6px; }
  .wk-friends { gap: 12px; }
  .wk-friend-card { padding: 15px; gap: 12px; min-height: 96px; }
}
</style>

<style src="../styles/friend-water.css"></style>
