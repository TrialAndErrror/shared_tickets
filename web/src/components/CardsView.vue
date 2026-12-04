<script setup>
import { computed } from 'vue'
import EventCard from './EventCard.vue'
import PlusTile from './PlusTile.vue'
const props = defineProps({ events: Array, glow: Boolean })
defineEmits(['open', 'toggle', 'status', 'new'])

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
      <EventCard v-for="e in items" :key="e.key" :event="e" :glow="glow" @open="(...a) => $emit('open', ...a)" @toggle="(...a) => $emit('toggle', ...a)" @status="(...a) => $emit('status', ...a)" />
      <!-- next in line: a new ticket in this column's category lands right here -->
      <PlusTile :label="`New ticket in ${cat}`" @click="$emit('new', cat === 'Uncategorized' ? '' : cat)" />
    </section>
    <!-- nothing to hang a + under yet -->
    <section v-if="!columns.length" class="newcol">
      <PlusTile label="Create your first ticket" @click="$emit('new', '')" />
      <p class="muted">No tickets yet.</p>
    </section>
  </div>
</template>

<style scoped>
.board { display: flex; gap: 24px; align-items: flex-start; overflow-x: auto; padding: 4px 4px 16px; }
section { flex: 0 0 280px; display: flex; flex-direction: column; gap: 14px; }
section.newcol { flex: 0 0 auto; justify-content: flex-start; align-items: center; padding-top: 4px; }
h3 { margin: 0 0 6px; font-size: 13px; text-transform: uppercase; letter-spacing: .05em; }
</style>
