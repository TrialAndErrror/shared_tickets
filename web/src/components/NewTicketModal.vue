<script setup>
import { reactive, ref, computed } from 'vue'
import DueDate from './DueDate.vue'
const props = defineProps({ owners: Array, me: String, category: String })
const emit = defineEmits(['close', 'create'])

const f = reactive({ title: '', description: '', category: props.category || '' })
// Each tagged person has an optional due date, added via the calendar button.
const people = ref(props.me ? [{ owner: props.me, due: '' }] : [])
const who = ref('')

const suggestions = computed(() => props.owners.filter((o) => !people.value.some((p) => same(p.owner, o))))
const same = (a, b) => a.trim().toLowerCase() === b.trim().toLowerCase()

function tag(name = who.value) {
  name = name.trim()
  if (name && !people.value.some((p) => same(p.owner, name))) people.value.push({ owner: name, due: '' })
  who.value = ''
}

function submit() {
  if (!f.title.trim()) return
  tag() // a name typed but not yet added still counts
  emit('create', {
    title: f.title.trim(),
    description: f.description.trim(),
    category: f.category.trim(),
    parts: people.value.map((p) => ({ owner: p.owner, title: '', dueDate: p.due })),
  })
}
</script>

<template>
  <div class="overlay" @click.self="$emit('close')" @keydown.esc="$emit('close')">
    <form class="modal" @submit.prevent="submit">
      <header>
        <h2>New ticket</h2>
        <button type="button" aria-label="Close" @click="$emit('close')">✕</button>
      </header>

      <label>Name
        <input v-model="f.title" placeholder="What needs doing?" autofocus autocomplete="off" />
      </label>
      <label>Description
        <textarea v-model="f.description" rows="3" placeholder="Details, context, links…" />
      </label>
      <label>Category
        <input v-model="f.category" placeholder="Uncategorized" autocomplete="off" />
      </label>

      <fieldset>
        <legend>Who's on it</legend>
        <div v-for="p in people" :key="p.owner" class="person">
          <b class="who">{{ p.owner }}</b>
          <DueDate v-model="p.due" />
          <button type="button" class="x" :aria-label="`Remove ${p.owner}`" @click="people.splice(people.indexOf(p), 1)">✕</button>
        </div>
        <p v-if="!people.length" class="muted small">Nobody tagged yet. Anyone you add can mark their part done.</p>

        <div class="add">
          <input v-model="who" placeholder="Tag someone…" autocomplete="off" name="st-tag-person" @keydown.enter.prevent="tag()" />
          <button type="button" @click="tag()">Add</button>
        </div>
        <div v-if="suggestions.length" class="sugg">
          <button v-for="o in suggestions" :key="o" type="button" @click="tag(o)">+ {{ o }}</button>
        </div>
      </fieldset>

      <footer>
        <button type="button" @click="$emit('close')">Cancel</button>
        <button class="primary" :disabled="!f.title.trim()">Create ticket</button>
      </footer>
    </form>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; background: #0008; display: grid; place-items: center; z-index: 10; }
.modal { background: var(--bg); border-radius: 10px; padding: 24px; width: min(560px, 94vw); max-height: 90vh; overflow: auto; display: flex; flex-direction: column; gap: 14px; }
header { display: flex; justify-content: space-between; align-items: center; }
h2 { margin: 0; font-size: 18px; }
label { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: var(--muted); }
label input, label textarea { color: var(--text); font-size: 14px; }
fieldset { border: 1px solid var(--line); border-radius: 8px; padding: 12px 14px 14px; margin: 0; display: flex; flex-direction: column; gap: 10px; }
legend { font-size: 12px; color: var(--muted); padding: 0 6px; }
.person { display: flex; gap: 10px; align-items: center; }
.who { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; }
.x { padding: 3px 8px; }
.add { display: flex; gap: 8px; }
.add input { flex: 1; min-width: 0; }
.sugg { display: flex; flex-wrap: wrap; gap: 6px; }
.sugg button { font-size: 12px; padding: 3px 10px; border-radius: 999px; color: var(--muted); }
.small { font-size: 12px; margin: 0; }
footer { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }
button:disabled { opacity: .5; cursor: default; }
</style>
