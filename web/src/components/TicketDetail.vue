<script setup>
import { reactive } from 'vue'
const props = defineProps({ ticket: Object, ownerColors: Object, me: String })
const emit = defineEmits(['close', 'update', 'remove', 'addPart', 'patchPart', 'removePart'])
const np = reactive({ owner: props.me || '', title: '', startDate: '', dueDate: '' })

function add() {
  if (!np.owner.trim()) return
  emit('addPart', props.ticket.id, { ...np })
  Object.assign(np, { owner: props.me || '', title: '', startDate: '', dueDate: '' })
}
</script>

<template>
  <div class="overlay" @click.self="$emit('close')">
    <div class="modal">
      <header>
        <input class="t" :value="ticket.title" @change="$emit('update', ticket.id, { title: $event.target.value })" />
        <button @click="$emit('close')">✕</button>
      </header>
      <p class="muted">{{ ticket.complete ? '✓ Complete — everyone signed off' : 'Complete only when every owner marks their part done' }}</p>
      <input placeholder="Category" :value="ticket.category" @change="$emit('update', ticket.id, { category: $event.target.value })" />
      <textarea rows="2" placeholder="Description" :value="ticket.description" @change="$emit('update', ticket.id, { description: $event.target.value })" />

      <h4>Parts</h4>
      <div v-for="p in ticket.parts" :key="p.id" class="part">
        <input type="checkbox" :checked="p.done" @change="$emit('patchPart', ticket.id, p.id, { done: $event.target.checked })" />
        <b :style="{ color: ownerColors[p.owner] }">{{ p.owner }}</b>
        <input class="grow" placeholder="what they own" :value="p.title" @change="$emit('patchPart', ticket.id, p.id, { title: $event.target.value })" />
        <input type="date" :value="p.startDate" @change="$emit('patchPart', ticket.id, p.id, { startDate: $event.target.value })" />
        <input type="date" :value="p.dueDate" @change="$emit('patchPart', ticket.id, p.id, { dueDate: $event.target.value })" />
        <button @click="$emit('removePart', ticket.id, p.id)">✕</button>
      </div>
      <div class="part add">
        <input v-model="np.owner" placeholder="owner" size="8" list="owners" />
        <input v-model="np.title" class="grow" placeholder="their responsibility" />
        <input v-model="np.startDate" type="date" />
        <input v-model="np.dueDate" type="date" />
        <button class="primary" @click="add">Add</button>
      </div>
      <datalist id="owners"><option v-for="(_, o) in ownerColors" :key="o" :value="o" /></datalist>

      <footer><button @click="$emit('remove', ticket.id)">Delete ticket</button></footer>
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; background: #0008; display: grid; place-items: center; z-index: 10; }
.modal { background: var(--bg); border-radius: 10px; padding: 24px; width: min(760px, 94vw); max-height: 90vh; overflow: auto; display: flex; flex-direction: column; gap: 12px; }
header { display: flex; gap: 10px; }
.t { flex: 1; font-size: 18px; font-weight: 600; }
h4 { margin: 12px 0 0; }
.part { display: flex; gap: 8px; padding: 2px 0; align-items: center; }
.grow { flex: 1; min-width: 0; }
footer { margin-top: 12px; }
</style>
