<script setup>
defineProps({ label: { type: String, default: 'New ticket' } })
defineEmits(['click'])
</script>

<template>
  <button class="plus" :title="label" :aria-label="label" @click="$emit('click')">
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
      <path d="M12 7v10M7 12h10" />
    </svg>
  </button>
</template>

<style scoped>
.plus { width: 40px; height: 40px; padding: 0; border-radius: 50%; display: grid; place-items: center; color: var(--muted); border: 2px dashed var(--line); background: transparent; align-self: center; flex: none; transition: color .15s, border-color .15s, background .15s; }
.plus:hover, .plus:focus-visible { color: var(--accent); border-color: var(--accent); background: var(--surface); outline: none; }
</style>
