<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from './api'
import { allOwners, ownerColor, toEvents, splitEvents, combinedEvents } from './events'
import CardsView from './components/CardsView.vue'
import TimelineView from './components/TimelineView.vue'
import TicketDetail from './components/TicketDetail.vue'

const tickets = ref([])
const error = ref('')
const view = ref('cards') // cards | timeline
const split = ref(false) // false = one split-color card per ticket, true = one per person's part
const filterOwner = ref('')
const openId = ref(null)
const draft = ref({ title: '', category: '' })

const owners = computed(() => allOwners(tickets.value))
const ownerColors = computed(() => Object.fromEntries(owners.value.map((o) => [o, ownerColor(o, owners.value)])))

const events = computed(() => {
  let ev = toEvents(tickets.value, owners.value)
  if (filterOwner.value) ev = ev.map((e) => ({ ...e, segments: e.segments.filter((s) => s.owner === filterOwner.value) })).filter((e) => e.segments.length)
  return split.value ? splitEvents(ev) : combinedEvents(ev)
})
const open = computed(() => tickets.value.find((t) => t.id === openId.value))

async function guard(fn) {
  try { error.value = ''; await fn() } catch (e) { error.value = e.message }
}
const load = () => guard(async () => (tickets.value = await api.list()))
function replace(t) {
  const i = tickets.value.findIndex((x) => x.id === t.id)
  if (i >= 0) tickets.value[i] = t
}
const create = () => guard(async () => {
  if (!draft.value.title.trim()) return
  const t = await api.create({ ...draft.value, parts: [] })
  tickets.value.unshift(t)
  draft.value = { title: '', category: draft.value.category }
  openId.value = t.id
})
const toggle = (id, pid, done) => guard(async () => replace(await api.patchPart(id, pid, { done })))
const update = (id, p) => guard(async () => replace(await api.update(id, p)))
const addPart = (id, p) => guard(async () => replace(await api.addPart(id, p)))
const patchPart = (id, pid, p) => guard(async () => replace(await api.patchPart(id, pid, p)))
const removePart = (id, pid) => guard(async () => replace(await api.removePart(id, pid)))
const remove = (id) => guard(async () => {
  await api.remove(id)
  tickets.value = tickets.value.filter((t) => t.id !== id)
  openId.value = null
})

onMounted(load)
</script>

<template>
  <main>
    <header>
      <h1>Shared Tickets</h1>
      <form class="new" @submit.prevent="create">
        <input v-model="draft.title" placeholder="New ticket…" />
        <input v-model="draft.category" placeholder="Category" size="10" />
        <button class="primary">Create</button>
      </form>
    </header>

    <div class="toolbar">
      <button :class="{ active: view === 'cards' }" @click="view = 'cards'">Cards</button>
      <button :class="{ active: view === 'timeline' }" @click="view = 'timeline'">Timeline</button>
      <span class="sep" />
      <button :class="{ active: !split }" @click="split = false">Together</button>
      <button :class="{ active: split }" @click="split = true">Split by person</button>
      <span class="sep" />
      <select v-model="filterOwner">
        <option value="">Everyone</option>
        <option v-for="o in owners" :key="o" :value="o">{{ o }}</option>
      </select>
      <span v-for="o in owners" :key="o" class="chip"><i :style="{ background: ownerColors[o] }" />{{ o }}</span>
    </div>

    <p v-if="error" class="err">{{ error }}</p>

    <CardsView v-if="view === 'cards'" :events="events" @open="openId = $event" @toggle="toggle" />
    <TimelineView v-else :events="events" @open="openId = $event" />

    <TicketDetail
      v-if="open" :ticket="open" :owner-colors="ownerColors"
      @close="openId = null" @update="update" @remove="remove"
      @add-part="addPart" @patch-part="patchPart" @remove-part="removePart"
    />
  </main>
</template>

<style scoped>
main { max-width: 1200px; margin: 0 auto; padding: 16px; }
header { display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap; }
h1 { margin: 0; font-size: 20px; }
.new { display: flex; gap: 6px; }
.toolbar { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; margin: 14px 0; }
.sep { width: 1px; height: 20px; background: var(--line); margin: 0 6px; }
.chip { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; color: var(--muted); }
.chip i { width: 10px; height: 10px; border-radius: 50%; }
.err { color: #d33; }
</style>
