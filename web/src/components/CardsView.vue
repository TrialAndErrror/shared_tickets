<script setup>
import { computed } from 'vue'
import EventCard from './EventCard.vue'
const props = defineProps({ events: Array, glow: Boolean })
defineEmits(['open', 'toggle'])

const columns = computed(() => {
  const m = {}
  for (const e of props.events) (m[e.category] ||= []).push(e)
  return Object.entries(m).sort(([a], [b]) => a.localeCompare(b))
})
</script>

<template>
  <div class="board">
    <section v-for="[cat, items] in columns" :key="cat">
      <h3>{{ cat }} <span class="muted">{{ items.length }}</span></h3>
      <EventCard v-for="e in items" :key="e.key" :event="e" :glow="glow" @open="(...a) => $emit('open', ...a)" @toggle="(...a) => $emit('toggle', ...a)" />
    </section>
    <p v-if="!columns.length" class="muted">No tickets yet.</p>
  </div>
</template>

<style scoped>
.board { display: flex; gap: 24px; align-items: flex-start; overflow-x: auto; padding: 4px 4px 16px; }
section { flex: 0 0 280px; display: flex; flex-direction: column; gap: 14px; }
h3 { margin: 0 0 6px; font-size: 13px; text-transform: uppercase; letter-spacing: .05em; }
</style>
