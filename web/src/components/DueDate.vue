<script setup>
import { ref, nextTick } from 'vue'
// Due dates are opt-in: a calendar button that, once clicked, reveals a date picker.
// Empty value + no click = no due date.
defineProps({ modelValue: { type: String, default: '' } })
const emit = defineEmits(['update:modelValue'])
const open = ref(false)
const inp = ref(null)

function start() {
  open.value = true
  nextTick(() => {
    inp.value?.focus()
    try { inp.value?.showPicker() } catch { /* not supported: the focused field still works */ }
  })
}
</script>

<template>
  <span class="due">
    <template v-if="modelValue || open">
      <input ref="inp" type="date" :value="modelValue" aria-label="Due date" @change="emit('update:modelValue', $event.target.value)" @blur="open = false" />
      <button v-if="modelValue" type="button" class="clear" title="Remove due date" aria-label="Remove due date" @click="emit('update:modelValue', '')">✕</button>
    </template>
    <button v-else type="button" class="cal" title="Add a due date" aria-label="Add a due date" @click="start">
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <rect x="3.5" y="5" width="17" height="15" rx="2.5" /><path d="M3.5 10h17M8 3v4M16 3v4" />
      </svg>
    </button>
  </span>
</template>

<style scoped>
.due { display: inline-flex; align-items: center; gap: 4px; }
.cal { padding: 5px 7px; display: grid; place-items: center; color: var(--muted); }
.cal:hover { color: var(--accent); border-color: var(--accent); }
.clear { padding: 3px 8px; }
</style>
