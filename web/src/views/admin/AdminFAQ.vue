<script setup lang="ts">
// FAQ — typed Q&A rows. Add, edit inline, delete, and reorder by setting
// the sort field (lower = earlier). The first item gets the `open` flag
// set automatically so the first Q&A expands by default.
import { onMounted, reactive, ref } from "vue";
import {
  adminCreateFaq, adminDeleteFaq, adminListFaq, adminUpdateFaq,
  type ApiFaqItem,
} from "../../lib/api";

const items = ref<ApiFaqItem[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    items.value = await adminListFaq();
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

const add = reactive({ question: "", answer: "", open: false });
const adding = ref(false);

async function addItem() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const it = await adminCreateFaq({
      question: add.question.trim(),
      answer: add.answer.trim(),
      open: add.open,
    });
    items.value = [...items.value, it].sort((a, b) => a.sort - b.sort);
    note.value = `Added.`;
    add.question = "";
    add.answer = "";
    add.open = false;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

async function save(it: ApiFaqItem, patch: { question?: string; answer?: string; open?: boolean; sort?: number }) {
  note.value = "";
  try {
    const updated = await adminUpdateFaq(it.id, patch);
    Object.assign(it, updated);
    items.value = [...items.value].sort((a, b) => a.sort - b.sort);
    note.value = "Saved.";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function remove(it: ApiFaqItem) {
  if (!confirm(`Delete the FAQ item "${it.question}"?`)) return;
  note.value = "";
  try {
    await adminDeleteFaq(it.id);
    items.value = items.value.filter((x) => x.id !== it.id);
    note.value = "Deleted.";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

async function move(it: ApiFaqItem, delta: number) {
  const sorted = [...items.value].sort((a, b) => a.sort - b.sort);
  const idx = sorted.findIndex((x) => x.id === it.id);
  const target = sorted[idx + delta];
  if (!target) return;
  // Swap sorts to keep the rest stable.
  const a = it.sort, b = target.sort;
  await save(it, { sort: b });
  await save(target, { sort: a });
}

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">FAQ</h1>
    <p style="margin: 0 0 14px; font-size: 13px; color: #9a9ea6; max-width: 56rem">
      Q&amp;A rows shown on the public <RouterLink class="ra-link" to="/faq">/faq</RouterLink> page. Inline-edit any field; the first row in the list is open by default. Reorder with the up/down arrows.
    </p>

    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <div v-if="items.length === 0" style="border: 1px dashed #3a3d44; padding: 28px; color: #7c808a; font-size: 14px">
        No FAQ items yet. Add the first one below.
      </div>
      <ul v-else style="list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 12px">
        <li
          v-for="(it, idx) in [...items].sort((a, b) => a.sort - b.sort)"
          :key="it.id"
          style="border: 1px solid #2c2e34; padding: 16px; display: flex; flex-direction: column; gap: 10px"
        >
          <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap">
            <span style="font-size: 11px; color: #7c808a; min-width: 28px">#{{ idx + 1 }}</span>
            <input
              class="adm-input" style="flex: 1 1 280px; padding: 6px 8px; font-size: 16px; font-weight: 600" :value="it.question" aria-label="Question"
              @change="save(it, { question: ($event.target as HTMLInputElement).value })"
            />
            <label style="display: flex; align-items: center; gap: 6px; font-size: 12px; color: #9a9ea6">
              <input type="checkbox" :checked="it.open" @change="save(it, { open: ($event.target as HTMLInputElement).checked })" style="accent-color: #f2c230" />
              Open by default
            </label>
            <span style="font-size: 12px; color: #7c808a; min-width: 32px; text-align: right">sort {{ it.sort }}</span>
            <button type="button" class="adm-btn" style="padding: 4px 8px; font-size: 12px" :disabled="idx === 0" @click="move(it, -1)">↑</button>
            <button type="button" class="adm-btn" style="padding: 4px 8px; font-size: 12px" :disabled="idx === items.length - 1" @click="move(it, 1)">↓</button>
            <button type="button" class="adm-btn adm-btn-danger" style="padding: 4px 10px; font-size: 12px" @click="remove(it)">Delete</button>
          </div>
          <textarea
            class="adm-input" rows="3" style="padding: 6px 8px; font-family: inherit; resize: vertical" :value="it.answer" aria-label="Answer"
            @change="save(it, { answer: ($event.target as HTMLTextAreaElement).value })"
          />
        </li>
      </ul>

      <div class="adm-card" style="margin-top: 20px">
        <h2 style="margin: 0 0 12px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Add Q&amp;A</h2>
        <form style="display: flex; flex-direction: column; gap: 10px" @submit.prevent="addItem">
          <label class="adm-label">Question<input v-model="add.question" required class="adm-input" placeholder="Will it play outdoors?" /></label>
          <label class="adm-label">Answer<textarea v-model="add.answer" required rows="3" class="adm-input" placeholder="A short answer." style="font-family: inherit; resize: vertical" /></label>
          <label style="display: flex; align-items: center; gap: 6px; font-size: 13px; color: #9a9ea6">
            <input v-model="add.open" type="checkbox" style="accent-color: #f2c230" />
            Open by default (only the first item usually is)
          </label>
          <div><button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Saving…" : "Add" }}</button></div>
        </form>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
