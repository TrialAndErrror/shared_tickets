<script setup>
import { computed } from 'vue'
import PlusTile from './PlusTile.vue'
const props = defineProps({ events: Array, glow: Boolean })
defineEmits(['open', 'new'])

const day = (s) => Date.parse(s + 'T00:00:00Z') / 864e5
const dated = computed(() => props.events.filter((e) => e.segments.some((s) => s.end)))
const undated = computed(() => props.events.filter((e) => !e.segments.some((s) => s.end)))

const range = computed(() => {
  const ds = dated.value.flatMap((e) => e.segments.flatMap((s) => [s.start, s.end].filter(Boolean).map(day)))
  const min = Math.min(...ds), max = Math.max(...ds)
  return { min, span: Math.max(max - min + 1, 7) }
})

const ticks = computed(() => {
  const { min, span } = range.value
  const step = span > 60 ? 14 : span > 21 ? 7 : 1
  const out = []
  for (let d = 0; d < span; d += step) out.push({ pct: (d / span) * 100, label: new Date((min + d) * 864e5).toISOString().slice(5, 10) })
  return out
})

function pos(s) {
  const { min, span } = range.value
  const a = day(s.start), b = day(s.end)
  return { left: ((a - min) / span) * 100 + '%', width: ((b - a + 1) / span) * 100 + '%', background: s.color, opacity: s.done ? 0.45 : 1 }
}
</script>

<template>
  <div v-if="dated.length" class="tl">
    <div class="axis"><span v-for="t in ticks" :key="t.label" :style="{ left: t.pct + '%' }">{{ t.label }}</span></div>
    <div v-for="e in dated" :key="e.key" class="row" :class="{ glow: glow && e.mine }" @click="$emit('open', e.id)">
      <div class="label">{{ e.complete ? '✓ ' : '' }}{{ e.title }} <span class="muted">· {{ e.category }}</span></div>
      <div class="lanes">
        <div v-for="s in e.segments.filter((x) => x.end)" :key="s.id" class="lane">
          <div class="seg" :style="pos(s)" :title="`${s.owner}: ${s.title || e.title} (${s.start} → ${s.end})`">{{ s.owner }}</div>
        </div>
      </div>
    </div>
  </div>
  <p v-else class="muted">No dated work yet — give someone's part a due date.</p>
  <div class="add"><PlusTile label="New ticket" @click="$emit('new', '')" /></div>
  <div v-if="undated.length" class="undated muted">Undated: {{ undated.map((e) => e.title).join(', ') }}</div>
</template>

<style scoped>
.tl { background: var(--surface); border: 1px solid var(--line); border-radius: 8px; padding: 14px 18px; }
.axis { position: relative; height: 18px; margin-left: 220px; font-size: 11px; color: var(--muted); }
.axis span { position: absolute; transform: translateX(-2px); }
.row { display: flex; padding: 10px 0; border-top: 1px solid var(--line); cursor: pointer; }
.label { flex: 0 0 220px; padding-right: 8px; font-weight: 500; }
.lanes { flex: 1; display: flex; flex-direction: column; gap: 5px; }
.lane { position: relative; height: 18px; }
.seg { position: absolute; height: 100%; border-radius: 4px; color: #fff; font-size: 11px; padding: 0 6px; overflow: hidden; white-space: nowrap; min-width: 6px; }
.undated { margin-top: 16px; }
.add { display: flex; justify-content: center; margin-top: 16px; }
.row.glow .label { animation: glow 2.4s ease-in-out infinite; }
@keyframes glow {
  0%, 100% { text-shadow: 0 0 2px var(--accent); }
  50% { text-shadow: 0 0 10px var(--accent), 0 0 3px var(--accent); }
}
@media (prefers-reduced-motion: reduce) { .row.glow .label { animation: none; text-shadow: 0 0 8px var(--accent); } }
</style>
