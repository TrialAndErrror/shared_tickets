<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { api } from './api'
import { allOwners, ownerColor, toEvents, splitEvents, combinedEvents } from './events'
import CardsView from './components/CardsView.vue'
import TimelineView from './components/TimelineView.vue'
import TicketDetail from './components/TicketDetail.vue'
import NewTicketModal from './components/NewTicketModal.vue'

const tickets = ref([])
const error = ref('')
const view = ref('cards') // cards | timeline
const split = ref(false) // false = one split-color card per ticket, true = one per person's part
const filterOwner = ref('')
const openId = ref(null)
const creating = ref(null) // null | { category } — the new-ticket modal

// Identity is per-browser (no accounts): your name + whether your tickets glow.
const store = {
  get: (k, d) => { try { return localStorage.getItem(k) ?? d } catch { return d } },
  set: (k, v) => { try { localStorage.setItem(k, v) } catch {} },
}
const me = ref(store.get('st.name', ''))
const pickOpen = ref(false)
const suggestions = computed(() => owners.value.filter((o) => o.toLowerCase() !== me.value.trim().toLowerCase() && o.toLowerCase().includes(me.value.trim().toLowerCase())))
const glow = ref(store.get('st.glow', '1') === '1')
watch(me, (v) => store.set('st.name', v.trim()))
watch(glow, (v) => store.set('st.glow', v ? '1' : '0'))
const isMe = (owner) => !!me.value.trim() && owner.trim().toLowerCase() === me.value.trim().toLowerCase()

const owners = computed(() => allOwners(tickets.value))
const ownerColors = computed(() => Object.fromEntries(owners.value.map((o) => [o, ownerColor(o, owners.value)])))

const events = computed(() => {
  let ev = toEvents(tickets.value, owners.value)
  if (filterOwner.value) ev = ev.map((e) => ({ ...e, segments: e.segments.filter((s) => s.owner === filterOwner.value) })).filter((e) => e.segments.length)
  ev = split.value ? splitEvents(ev) : combinedEvents(ev)
  return ev.map((e) => ({ ...e, mine: e.segments.some((s) => isMe(s.owner)) }))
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
const create = (payload) => guard(async () => {
  tickets.value.push(await api.create(payload)) // list is oldest-first, so it lands where the + was
  creating.value = null
})
const setStatus = (id, status) => update(id, { status })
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
      <div class="me">
        <div class="pick">
          <input
            v-model="me" placeholder="Who are you?" size="12" autocomplete="off" name="st-display-name"
            spellcheck="false" @focus="pickOpen = true" @blur="pickOpen = false" @keydown.esc="pickOpen = false"
          />
          <ul v-if="pickOpen && suggestions.length">
            <li v-for="o in suggestions" :key="o" @mousedown.prevent="me = o; pickOpen = false">{{ o }}</li>
          </ul>
        </div>
        <label :title="me.trim() ? 'Make tickets you own a part of glow' : 'Set your name first'">
          <input v-model="glow" type="checkbox" :disabled="!me.trim()" /> Glow mine
        </label>
      </div>
      <button class="primary" @click="creating = { category: '' }">New ticket</button>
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

    <CardsView v-if="view === 'cards'" :events="events" :glow="glow" @open="openId = $event" @toggle="toggle" @status="setStatus" @new="creating = { category: $event }" />
    <TimelineView v-else :events="events" :glow="glow" @open="openId = $event" @new="creating = { category: $event }" />

    <NewTicketModal
      v-if="creating" :owners="owners" :me="me.trim()" :category="creating.category"
      @close="creating = null" @create="create"
    />

    <TicketDetail
      v-if="open" :ticket="open" :owner-colors="ownerColors" :me="me.trim()"
      @close="openId = null" @update="update" @remove="remove"
      @add-part="addPart" @patch-part="patchPart" @remove-part="removePart"
    />
  </main>
</template>

<style scoped>
main { max-width: 1200px; margin: 0 auto; padding: 28px 24px 48px; }
header { display: flex; align-items: center; justify-content: space-between; gap: 20px; flex-wrap: wrap; padding-bottom: 8px; }
h1 { margin: 0; font-size: 20px; }
.me { display: flex; gap: 10px; align-items: center; margin-left: auto; font-size: 13px; }
.pick { position: relative; }
.pick ul { position: absolute; top: calc(100% + 4px); left: 0; min-width: 100%; margin: 0; padding: 4px; list-style: none; background: var(--surface); border: 1px solid var(--line); border-radius: 6px; z-index: 5; box-shadow: 0 4px 14px #0003; }
.pick li { padding: 5px 8px; border-radius: 4px; cursor: pointer; white-space: nowrap; }
.pick li:hover { background: var(--line); }
.me label { display: inline-flex; gap: 4px; align-items: center; color: var(--muted); }
.toolbar { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; margin: 20px 0 24px; }
.sep { width: 1px; height: 20px; background: var(--line); margin: 0 8px; }
.chip { display: inline-flex; align-items: center; gap: 6px; margin-left: 4px; font-size: 12px; color: var(--muted); }
.chip i { width: 10px; height: 10px; border-radius: 50%; }
.err { color: #d33; }
</style>
