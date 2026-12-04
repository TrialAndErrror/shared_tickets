<script setup>
import { reactive, computed } from 'vue'
import DueDate from './DueDate.vue'
import { STATUSES, fmtDay, fmtIso, fmtTime, variance, projectedDue, describe } from '../stats'
const props = defineProps({ ticket: Object, ownerColors: Object, me: String })
const emit = defineEmits(['close', 'update', 'remove', 'addPart', 'patchPart', 'removePart'])
const np = reactive({ owner: props.me || '', title: '', dueDate: '' })

function add() {
  if (!np.owner.trim()) return
  emit('addPart', props.ticket.id, { ...np })
  Object.assign(np, { owner: props.me || '', title: '', dueDate: '' })
}

// Projected = latest part due date. Actual = when the ticket went Done.
const projected = computed(() => projectedDue(props.ticket))
const overall = computed(() => variance(projected.value, props.ticket.completedAt))
const status = computed(() => props.ticket.status || (props.ticket.complete ? 'Done' : 'Not Started'))
const history = computed(() => [...(props.ticket.history || [])].reverse())
</script>

<template>
  <div class="overlay" @click.self="$emit('close')">
    <div class="modal">
      <header>
        <input class="t" :value="ticket.title" @change="$emit('update', ticket.id, { title: $event.target.value })" />
        <select :value="status" aria-label="Status" @change="$emit('update', ticket.id, { status: $event.target.value })">
          <option v-for="s in STATUSES" :key="s" :value="s">{{ s }}</option>
        </select>
        <button aria-label="Close" @click="$emit('close')">✕</button>
      </header>
      <p class="muted">{{ ticket.complete ? '✓ Complete — everyone signed off' : 'Done once every owner marks their part done (or set the status to Done)' }}</p>
      <input placeholder="Category" :value="ticket.category" @change="$emit('update', ticket.id, { category: $event.target.value })" />
      <textarea rows="2" placeholder="Description" :value="ticket.description" @change="$emit('update', ticket.id, { description: $event.target.value })" />

      <h4>Parts</h4>
      <div v-for="p in ticket.parts" :key="p.id" class="part">
        <input type="checkbox" :checked="p.done" @change="$emit('patchPart', ticket.id, p.id, { done: $event.target.checked })" />
        <b :style="{ color: ownerColors[p.owner] }">{{ p.owner }}</b>
        <input class="grow" placeholder="what they own" :value="p.title" @change="$emit('patchPart', ticket.id, p.id, { title: $event.target.value })" />
        <DueDate :model-value="p.dueDate" @update:model-value="$emit('patchPart', ticket.id, p.id, { dueDate: $event })" />
        <button aria-label="Remove" @click="$emit('removePart', ticket.id, p.id)">✕</button>
      </div>
      <div class="part add">
        <input v-model="np.owner" placeholder="owner" size="8" autocomplete="off" name="st-part-owner" />
        <input v-model="np.title" class="grow" placeholder="their responsibility" />
        <DueDate v-model="np.dueDate" />
        <button class="primary" @click="add">Add</button>
      </div>

      <h4>Stats</h4>
      <dl class="stats">
        <dt>Created</dt><dd>{{ fmtTime(ticket.createdAt) }} <span class="muted">by {{ ticket.createdBy || 'someone without a name' }}</span></dd>
        <dt>Status</dt><dd>{{ status }}</dd>
        <dt>Projected</dt><dd>{{ fmtDay(projected) }}</dd>
        <dt>Actual</dt><dd>{{ ticket.completedAt ? fmtIso(ticket.completedAt) : 'not finished' }} <span :class="overall.cls">· {{ overall.text }}</span></dd>
      </dl>

      <table v-if="ticket.parts.length" class="vs">
        <thead><tr><th>Owner</th><th>Projected</th><th>Actual</th><th /></tr></thead>
        <tbody>
          <tr v-for="p in ticket.parts" :key="p.id">
            <td :style="{ color: ownerColors[p.owner] }">{{ p.owner }}</td>
            <td>{{ fmtDay(p.dueDate) }}</td>
            <td>{{ p.doneAt ? fmtIso(p.doneAt) : '—' }}</td>
            <td :class="variance(p.dueDate, p.doneAt).cls">{{ variance(p.dueDate, p.doneAt).text }}</td>
          </tr>
        </tbody>
      </table>

      <h4>History</h4>
      <ul class="history">
        <li v-for="(e, i) in history" :key="i">
          <span class="muted when">{{ fmtTime(e.at) }}</span>
          <span><b>{{ e.by || 'Someone' }}</b> {{ describe(e) }}</span>
        </li>
        <li v-if="!history.length" class="muted">No history recorded for this ticket.</li>
      </ul>

      <footer><button @click="$emit('remove', ticket.id)">Delete ticket</button></footer>
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; background: #0008; display: grid; place-items: center; z-index: 10; }
.modal { background: var(--bg); border-radius: 10px; padding: 24px; width: min(760px, 94vw); max-height: 90vh; overflow: auto; display: flex; flex-direction: column; gap: 12px; }
header { display: flex; gap: 10px; }
.t { flex: 1; font-size: 18px; font-weight: 600; min-width: 0; }
h4 { margin: 12px 0 0; }
.part { display: flex; gap: 8px; padding: 2px 0; align-items: center; }
.grow { flex: 1; min-width: 0; }
.stats { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px; margin: 0; }
.stats dt { color: var(--muted); }
.stats dd { margin: 0; }
.vs { border-collapse: collapse; font-size: 13px; }
.vs th { text-align: left; font-weight: 500; color: var(--muted); }
.vs th, .vs td { padding: 4px 16px 4px 0; border-bottom: 1px solid var(--line); }
.late { color: #d33; }
.early { color: #2fa862; }
.history { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; font-size: 13px; }
.history li { display: flex; gap: 12px; }
.when { flex: 0 0 120px; }
footer { margin-top: 12px; }
</style>
