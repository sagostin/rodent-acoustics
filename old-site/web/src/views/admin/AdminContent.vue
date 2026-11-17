<script setup lang="ts">
// Site content admin — every placeholder on the public site maps to a
// key here. Values are raw JSON (string, number, bool, array, object),
// so primitive types survive the round-trip without the admin editor
// needing to know about quoting. For URL-type fields (kit.zipUrl,
// terms.agreementPdfUrl, kit.svgShortDarkUrl, etc.) the operator
// uploads the file in /admin/files first, then pastes the URL here.
import { onMounted, ref } from "vue";
import { adminDeleteContent, adminListContent, adminUpsertContent } from "../../lib/api";

interface ContentEntry { key: string; value: string }
const rows = ref<ContentEntry[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    const m = (await adminListContent()) ?? {};
    rows.value = Object.entries(m)
      .map(([key, value]) => ({ key, value: JSON.stringify(value) }))
      .sort((a, b) => a.key.localeCompare(b.key));
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

async function save(r: ContentEntry) {
  note.value = "";
  let parsed: unknown;
  try {
    parsed = JSON.parse(r.value);
  } catch (e) {
    note.value = e instanceof Error ? `bad JSON: ${e.message}` : "bad JSON";
    return;
  }
  try {
    await adminUpsertContent(r.key, parsed);
    note.value = `${r.key} saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function remove(r: ContentEntry) {
  if (!confirm(`Delete ${r.key}?`)) return;
  note.value = "";
  try {
    await adminDeleteContent(r.key);
    rows.value = rows.value.filter((x) => x.key !== r.key);
    note.value = `${r.key} deleted.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

// ---- new key ----
const newKey = ref("");
const newValue = ref("");
const adding = ref(false);

async function add() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  const key = newKey.value.trim().toLowerCase();
  if (!key) {
    note.value = "key required";
    adding.value = false;
    return;
  }
  let parsed: unknown;
  try {
    parsed = JSON.parse(newValue.value || '""');
  } catch (e) {
    note.value = e instanceof Error ? `bad JSON: ${e.message}` : "bad JSON";
    adding.value = false;
    return;
  }
  try {
    await adminUpsertContent(key, parsed);
    rows.value = [...rows.value, { key, value: JSON.stringify(parsed) }].sort((a, b) => a.key.localeCompare(b.key));
    newKey.value = "";
    newValue.value = "";
    note.value = `${key} added.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 8px; font-size: 20px; font-weight: 600; color: #e6e8eb">Site content</h1>
    <p style="margin: 0 0 20px; color: #9a9ea6; font-size: 14px">
      Editable page copy — rig totals, lead times, ear-care limits, terms phrases. Keys are dotted, lower-case. Values are raw JSON.
    </p>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <div v-if="rows.length" style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th style="width: 200px">Key</th><th>Value (JSON)</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.key">
              <td style="color: #e6e8eb; font-family: 'IBM Plex Mono', monospace; font-size: 12px">{{ r.key }}</td>
              <td>
                <input
                  v-model="r.value" class="adm-input" style="width: 100%; font-family: 'IBM Plex Mono', monospace; font-size: 13px"
                  :aria-label="`Value for ${r.key}`"
                  @change="save(r)"
                />
              </td>
              <td>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="remove(r)">Delete</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else style="color: #9a9ea6; font-size: 14px">No content yet. Add the first key below.</p>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">New key</h2>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="add">
          <label class="adm-label" style="flex: 1 1 200px">Key<input v-model="newKey" required class="adm-input" placeholder="home.kw" /></label>
          <label class="adm-label" style="flex: 2 1 320px">Value (JSON)<input v-model="newValue" class="adm-input" placeholder="8" /></label>
          <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Adding…" : "Add" }}</button>
        </form>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
