<script setup>
import { computed } from 'vue'
const props = defineProps({ event: Object })
defineEmits(['open', 'toggle'])

// Split-color: hard-stop gradient with one band per owner.
const bg = computed(() => {
  const segs = props.event.segments
  if (!segs.length) return 'var(--surface)'
  const n = segs.length
  const stops = segs.map((s, i) => `${s.color}${s.done ? '55' : '22'} ${(i / n) * 100}% ${((i + 1) / n) * 100}%`)
  return `linear-gradient(90deg, ${stops.join(',')})`
})
</script>

<template>
  <div class="card" :class="{ complete: event.complete }" :style="{ background: bg }" @click="$emit('open', event.id)">
    <div class="bar">
      <span v-for="s in event.segments" :key="s.id" :style="{ background: s.color }" />
    </div>
    <div class="title">{{ event.complete ? '✓ ' : '' }}{{ event.title }}</div>
    <div v-if="event.ticketComplete === false && event.segments[0]" class="muted small">part of a shared ticket</div>
    <ul>
      <li v-for="s in event.segments" :key="s.id">
        <input type="checkbox" :checked="s.done" :title="`${s.owner} done`" @click.stop @change="$emit('toggle', event.id, s.id, $event.target.checked)" />
        <b :style="{ color: s.color }">{{ s.owner }}</b>
        <span class="muted small">{{ s.title }}</span>
        <span v-if="s.end" class="muted small due">{{ s.start && s.start !== s.end ? s.start.slice(5) + ' → ' : '' }}{{ s.end.slice(5) }}</span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.card { border: 1px solid var(--line); border-radius: 8px; padding: 0 10px 8px; cursor: pointer; overflow: hidden; }
.card.complete { opacity: .6; }
.bar { display: flex; height: 5px; margin: 0 -10px 8px; }
.bar span { flex: 1; }
.title { font-weight: 600; margin-bottom: 4px; }
.small { font-size: 12px; }
ul { list-style: none; margin: 0; padding: 0; }
li { display: flex; gap: 6px; align-items: center; padding: 2px 0; }
.due { margin-left: auto; }
</style>
