<script setup>
import { nextTick, ref, watch } from 'vue'

const props = defineProps({ modelValue: String, label: String })
const emit = defineEmits(['update:modelValue', 'complete'])
const input = ref(null), prefix = ref(''), scroll = ref(0)
const focused = ref(false), composing = ref(false), selected = ref(false)

function syncCaret() {
  const el = input.value
  if (!el) return
  prefix.value = el.value.slice(0, el.selectionStart ?? el.value.length)
  scroll.value = el.scrollLeft
  selected.value = el.selectionStart !== el.selectionEnd
}
async function focus() { focused.value = true; await nextTick(); syncCaret() }
function update(event) { emit('update:modelValue', event.target.value); syncCaret() }
async function complete(event) {
  // Shift+Tab remains a way out of the command line; IME owns Tab while composing.
  if (event.shiftKey || event.isComposing || composing.value) return
  event.preventDefault()
  emit('complete')
  await nextTick()
  input.value.setSelectionRange(input.value.value.length, input.value.value.length)
  syncCaret()
}
watch(() => props.modelValue, async () => { await nextTick(); syncCaret() })
</script>

<template>
  <span class="wk-command-line" :class="{ 'has-cursor': focused && !composing && !selected }">
    <input id="wk-command" ref="input" :value="modelValue" data-window-focus
      autocomplete="off" autocapitalize="off" spellcheck="false" :aria-label="label"
      @input="update" @focus="focus" @blur="focused = false" @select="syncCaret"
      @keyup="syncCaret" @click="syncCaret" @scroll="syncCaret" @keydown.tab="complete"
      @compositionstart="composing = true" @compositionend="composing = false; syncCaret()" />
    <span class="wk-command-caret-track" aria-hidden="true" :style="{ transform: `translateX(${-scroll}px)` }"><span class="wk-command-prefix">{{ prefix }}</span><span class="wk-command-caret"></span></span>
  </span>
</template>
