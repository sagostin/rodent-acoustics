<script setup lang="ts">
// Stack configs admin — edit the three rig presets (Burrow, The Wall,
// Forest Floor). Same pattern as AdminLog / AdminFund: load, edit inline,
// the sort field sets the order on the public /stacks page.
import { computed, onMounted, reactive, ref } from "vue";
import {
  adminCreateStack, adminDeleteStack, adminUpdateStack,
  fetchStacks, type ApiStack,
} from "../../lib/api";

const stacks = ref<ApiStack[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    stacks.value = await fetchStacks();
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

async function saveField<K extends keyof ApiStack>(s: ApiStack, field: K, value: ApiStack[K]) {
  note.value = "";
  try {
    const updated = await adminUpdateStack(s.slug, { [field]: value } as Partial<ApiStack>);
    Object.assign(s, updated);
    note.value = `${s.name} saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

// ---- add a new stack ----
const add = reactive({ slug: "", name: "", tagline: "", description: "" });
const adding = ref(false);

async function addStack() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const s = await adminCreateStack({
      slug: add.slug.trim().toLowerCase(),
      name: add.name.trim().toUpperCase(),
      tagline: add.tagline.trim(),
      description: add.description.trim(),
      boxesLine: "", crowdLine: "", footprintLine: "", powerLine: "",
      loadInHours: "", lifters: "", vehicle: "", needsLine: "",
      highlight: false, sort: 99,
    });
    stacks.value = [...stacks.value, s].sort((a, b) => a.sort - b.sort);
    note.value = `${s.name} added — fill in the lines below.`;
    add.slug = ""; add.name = ""; add.tagline = ""; add.description = "";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

async function remove(s: ApiStack) {
  if (!confirm(`Delete ${s.name}?`)) return;
  note.value = "";
  try {
    await adminDeleteStack(s.slug);
    stacks.value = stacks.value.filter((x) => x.slug !== s.slug);
    note.value = `${s.name} deleted.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

const sorted = computed(() => [...stacks.value].sort((a, b) => a.sort - b.sort));

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 8px; font-size: 20px; font-weight: 600; color: #e6e8eb">Stack configs</h1>
    <p style="margin: 0 0 20px; color: #9a9ea6; font-size: 14px">
      The three rig presets on <RouterLink class="ra-link" to="/stacks">/stacks</RouterLink>. Edit any line; the public page swaps on next refresh.
    </p>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <p v-if="!stacks.length" style="color: #9a9ea6; font-size: 14px">No stacks yet. Add the first one below.</p>
      <div v-else style="display: flex; flex-direction: column; gap: 16px">
        <div
          v-for="s in sorted"
          :key="s.slug"
          class="adm-card"
          :style="{ borderColor: s.highlight ? '#7b4fc4' : '#2c2e34' }"
        >
          <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px">
            <span style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.6rem; color: #e6e8eb; letter-spacing: 1px">{{ s.name }}</span>
            <span style="font-size: 11px; color: #7c808a">/{{ s.slug }} · sort {{ s.sort }}</span>
            <label style="margin-left: auto; display: flex; gap: 6px; align-items: center; font-size: 12px; color: #9a9ea6">
              <input
                type="checkbox" :checked="s.highlight"
                @change="saveField(s, 'highlight', ($event.target as HTMLInputElement).checked)"
              /> Highlight
            </label>
            <button type="button" class="adm-btn adm-btn-danger" style="padding: 4px 10px; font-size: 11px" @click="remove(s)">Delete</button>
          </div>
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 10px">
            <label class="adm-label" style="flex: 2 1 220px">Tagline<input class="adm-input" :value="s.tagline" @change="saveField(s, 'tagline', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 2 1 260px">Description (1 line)<input class="adm-input" :value="s.description" @change="saveField(s, 'description', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 1 1 200px">Boxes (e.g. "4 × 218 · 2 × MH2")<input class="adm-input" :value="s.boxesLine" @change="saveField(s, 'boxesLine', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 1 1 160px">Crowd (e.g. "Up to 500")<input class="adm-input" :value="s.crowdLine" @change="saveField(s, 'crowdLine', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 1 1 180px">Footprint (e.g. "4.2 × 2.6 m")<input class="adm-input" :value="s.footprintLine" @change="saveField(s, 'footprintLine', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 1 1 180px">Power (e.g. "30 A @ 120 V")<input class="adm-input" :value="s.powerLine" @change="saveField(s, 'powerLine', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 0 1 100px">Load-in (hr)<input class="adm-input" :value="s.loadInHours" @change="saveField(s, 'loadInHours', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 0 1 80px">Lifters<input class="adm-input" :value="s.lifters" @change="saveField(s, 'lifters', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 1 1 180px">Vehicle<input class="adm-input" :value="s.vehicle" @change="saveField(s, 'vehicle', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 2 1 260px">Needs from you<input class="adm-input" :value="s.needsLine" @change="saveField(s, 'needsLine', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label" style="flex: 0 1 80px">Sort<input class="adm-input" type="number" :value="s.sort" @change="saveField(s, 'sort', Number(($event.target as HTMLInputElement).value))" /></label>
          </div>
        </div>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">New stack</h2>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addStack">
          <label class="adm-label" style="flex: 1 1 140px">Slug<input v-model="add.slug" required class="adm-input" placeholder="mid" /></label>
          <label class="adm-label" style="flex: 1 1 160px">Name<input v-model="add.name" required class="adm-input" placeholder="MID" /></label>
          <label class="adm-label" style="flex: 1 1 180px">Tagline<input v-model="add.tagline" class="adm-input" placeholder="Mid room" /></label>
          <label class="adm-label" style="flex: 2 1 260px">Description<input v-model="add.description" class="adm-input" placeholder="One short line." /></label>
          <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Adding…" : "Add" }}</button>
        </form>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
