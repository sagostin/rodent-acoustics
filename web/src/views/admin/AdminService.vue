<script setup lang="ts">
// Service log admin: record repairs (SVC-### auto-numbers server-side),
// edit/delete entries. Mirrors the public /service page. Also manages
// the maintenance intervals table.
import { onMounted, reactive, ref } from "vue";
import {
  adminCreateServiceEntry, adminCreateServiceInterval, adminDeleteServiceEntry,
  adminDeleteServiceInterval, adminUpdateServiceEntry, adminUpdateServiceInterval,
  adminListServiceIntervals,
  fetchService, fetchUnits,
  type ApiServiceEntry, type ApiServiceInterval, type ApiUnit,
} from "../../lib/api";

const repairs = ref<ApiServiceEntry[]>([]);
const units = ref<ApiUnit[]>([]);
const intervals = ref<ApiServiceInterval[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    const [svc, us, ivs] = await Promise.all([fetchService(), fetchUnits(), adminListServiceIntervals()]);
    repairs.value = svc.repairs;
    units.value = us;
    intervals.value = ivs;
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

const dateStr = (iso: string) => iso.slice(0, 10);

// ---- add ----
const add = reactive({ unitBoxId: "", atHours: 0, symptom: "", fix: "", reMeasured: false, date: "" });
const adding = ref(false);

async function addEntry() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const e = await adminCreateServiceEntry({ ...add, symptom: add.symptom.trim(), fix: add.fix.trim() });
    repairs.value = [...repairs.value, e].sort((a, b) => a.number.localeCompare(b.number));
    note.value = `${e.number} recorded.`;
    add.symptom = "";
    add.fix = "";
    add.date = "";
    add.atHours = 0;
    add.reMeasured = false;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

// ---- inline edit ----
async function saveEntry(e: ApiServiceEntry, patch: Parameters<typeof adminUpdateServiceEntry>[1]) {
  note.value = "";
  try {
    const updated = await adminUpdateServiceEntry(e.number, patch);
    Object.assign(e, updated);
    note.value = `${e.number} saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function removeEntry(e: ApiServiceEntry) {
  if (!confirm(`Delete ${e.number}? Linked ledger entries keep their history.`)) return;
  note.value = "";
  try {
    await adminDeleteServiceEntry(e.number);
    repairs.value = repairs.value.filter((x) => x.number !== e.number);
    note.value = `${e.number} deleted.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

// ---- intervals ----
const addIv = reactive({ what: "", everyHours: "" });
const addingIv = ref(false);

async function addInterval() {
  if (addingIv.value) return;
  addingIv.value = true;
  note.value = "";
  try {
    const iv = await adminCreateServiceInterval({
      what: addIv.what.trim(),
      everyHours: addIv.everyHours.trim(),
    });
    intervals.value = [...intervals.value, iv].sort((a, b) => a.sort - b.sort);
    note.value = `Interval added.`;
    addIv.what = "";
    addIv.everyHours = "";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    addingIv.value = false;
  }
}

async function saveInterval(iv: ApiServiceInterval, patch: { what?: string; everyHours?: string }) {
  note.value = "";
  try {
    const updated = await adminUpdateServiceInterval(iv.id, patch);
    Object.assign(iv, updated);
    note.value = `Interval updated.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function removeInterval(iv: ApiServiceInterval) {
  if (!confirm(`Delete "${iv.what}"?`)) return;
  note.value = "";
  try {
    await adminDeleteServiceInterval(iv.id);
    intervals.value = intervals.value.filter((x) => x.id !== iv.id);
    note.value = `Interval deleted.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">Service entries</h1>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <div style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th>№</th><th>Date</th><th>Box</th><th>At hours</th><th>Symptom</th><th>Fix</th><th>Re-measured</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="e in repairs" :key="e.number">
              <td style="white-space: nowrap; color: #f2c230">{{ e.number }}</td>
              <td style="width: 150px">
                <input
                  class="adm-input" style="padding: 6px 8px" type="date" :value="dateStr(e.date)" aria-label="Date"
                  @change="saveEntry(e, { date: ($event.target as HTMLInputElement).value })"
                />
              </td>
              <td style="width: 120px">
                <select
                  class="adm-input" style="padding: 6px 8px; width: auto" :value="e.unit?.boxId ?? ''" aria-label="Box"
                  @change="saveEntry(e, { unitBoxId: ($event.target as HTMLSelectElement).value })"
                >
                  <option value="">Whole rig</option>
                  <option v-for="u in units" :key="u.boxId" :value="u.boxId">{{ u.boxId }}</option>
                </select>
              </td>
              <td style="width: 100px">
                <input
                  class="adm-input" style="padding: 6px 8px; width: 80px" type="number" min="0" step="0.5"
                  :value="e.atHours" aria-label="At hours"
                  @change="saveEntry(e, { atHours: Number(($event.target as HTMLInputElement).value) })"
                />
              </td>
              <td style="min-width: 180px">
                <input
                  class="adm-input" style="padding: 6px 8px" :value="e.symptom" aria-label="Symptom"
                  @change="saveEntry(e, { symptom: ($event.target as HTMLInputElement).value })"
                />
              </td>
              <td style="min-width: 180px">
                <input
                  class="adm-input" style="padding: 6px 8px" :value="e.fix" aria-label="Fix"
                  @change="saveEntry(e, { fix: ($event.target as HTMLInputElement).value })"
                />
              </td>
              <td style="text-align: center">
                <input
                  type="checkbox" :checked="e.reMeasured" aria-label="Re-measured"
                  style="width: 18px; height: 18px; accent-color: #f2c230"
                  @change="saveEntry(e, { reMeasured: ($event.target as HTMLInputElement).checked })"
                />
              </td>
              <td>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="removeEntry(e)">Delete</button>
              </td>
            </tr>
            <tr v-if="repairs.length === 0">
              <td colspan="8" style="color: #9a9ea6">No repairs yet — the rig is holding together.</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Record a repair</h2>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addEntry">
          <label class="adm-label" style="flex: 0 1 130px">Box
            <select v-model="add.unitBoxId" class="adm-input">
              <option value="">Whole rig</option>
              <option v-for="u in units" :key="u.boxId" :value="u.boxId">{{ u.boxId }}</option>
            </select>
          </label>
          <label class="adm-label" style="flex: 0 1 140px">Date<input v-model="add.date" required type="date" class="adm-input" /></label>
          <label class="adm-label" style="flex: 0 1 110px">At hours<input v-model.number="add.atHours" type="number" min="0" step="0.5" class="adm-input" /></label>
          <label class="adm-label" style="flex: 2 1 220px">Symptom<input v-model="add.symptom" required class="adm-input" /></label>
          <label class="adm-label" style="flex: 2 1 220px">Fix<input v-model="add.fix" class="adm-input" /></label>
          <label class="adm-label" style="flex: 0 1 auto; flex-direction: row; align-items: center; gap: 8px">
            <input v-model="add.reMeasured" type="checkbox" style="width: 18px; height: 18px; accent-color: #f2c230" /> Re-measured
          </label>
          <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Saving…" : "Record" }}</button>
        </form>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>

      <h2 style="margin: 40px 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Maintenance intervals</h2>
      <p style="margin: 0 0 14px; font-size: 13px; color: #9a9ea6">Shown on the public <RouterLink class="ra-link" to="/service">/service</RouterLink> page. Order is set by the Sort field.</p>
      <div style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th>What</th><th>Every (hours)</th><th>Sort</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="iv in intervals" :key="iv.id">
              <td style="min-width: 280px">
                <input
                  class="adm-input" style="padding: 6px 8px" :value="iv.what" aria-label="What"
                  @change="saveInterval(iv, { what: ($event.target as HTMLInputElement).value })"
                />
              </td>
              <td style="width: 130px">
                <input
                  class="adm-input" style="padding: 6px 8px" :value="iv.everyHours" aria-label="Every hours"
                  @change="saveInterval(iv, { everyHours: ($event.target as HTMLInputElement).value })"
                />
              </td>
              <td style="width: 80px; text-align: center; color: #9a9ea6">{{ iv.sort }}</td>
              <td>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="removeInterval(iv)">Delete</button>
              </td>
            </tr>
            <tr v-if="intervals.length === 0">
              <td colspan="4" style="color: #9a9ea6">No intervals yet.</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="adm-card" style="margin-top: 14px">
        <h3 style="margin: 0 0 12px; font-size: 13px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Add interval</h3>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addInterval">
          <label class="adm-label" style="flex: 2 1 280px">What<input v-model="addIv.what" required class="adm-input" placeholder="Driver recone check" /></label>
          <label class="adm-label" style="flex: 0 1 130px">Every (hours)<input v-model="addIv.everyHours" required class="adm-input" placeholder="50" /></label>
          <button class="adm-btn" type="submit" :disabled="addingIv">{{ addingIv ? "Saving…" : "Add" }}</button>
        </form>
      </div>
    </template>
  </section>
</template>
