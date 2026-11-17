<script setup lang="ts">
// Unit register: edit hours/status inline, mint + add new boxes, QR plates.
import { computed, onMounted, reactive, ref } from "vue";
import {
  adminAllPlatesSheetUrl, adminCreateUnit, adminDeleteUnit, adminMintSerial,
  adminUnitPrint, adminUnitQrUrl, adminUpdateUnit,
  fetchModels, fetchUnits, formatHours,
  type ApiModel, type ApiUnit, type MintPreview,
} from "../../lib/api";

const units = ref<ApiUnit[]>([]);
const models = ref<ApiModel[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    [units.value, models.value] = await Promise.all([fetchUnits(), fetchModels()]);
    // Default the add-box form to the first speaker model on record.
    const firstSpeaker = models.value.find((m) => !m.kind || m.kind === "speaker");
    if (firstSpeaker && !models.value.some((m) => m.slug === add.modelSlug)) {
      add.modelSlug = firstSpeaker.slug;
    }
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

// ---- inline edit (hours / status / rev) ----
const saving = ref<string>(""); // boxId currently saving

async function saveUnit(u: ApiUnit, field: "hoursRun" | "status" | "rev", value: string) {
  note.value = "";
  saving.value = u.boxId;
  try {
    const input = field === "hoursRun" ? { hoursRun: Number(value) } : { [field]: value };
    const updated = await adminUpdateUnit(u.boxId, input);
    Object.assign(u, updated);
    note.value = `${u.boxId} saved.`;
  } catch (e) {
    note.value = e instanceof Error ? e.message : "save failed";
  } finally {
    saving.value = "";
  }
}

async function removeUnit(u: ApiUnit) {
  if (!confirm(`Delete ${u.boxId} (${u.serial})? This cannot be undone.`)) return;
  note.value = "";
  try {
    await adminDeleteUnit(u.boxId);
    units.value = units.value.filter((x) => x.boxId !== u.boxId);
    note.value = `${u.boxId} deleted.`;
  } catch (e) {
    note.value = e instanceof Error ? e.message : "delete failed";
  }
}

// ---- add a box (serial mints server-side; preview first) ----
const add = reactive({ boxId: "", modelSlug: "218", rev: "A" });
const preview = ref<MintPreview | null>(null);
const adding = ref(false);

async function previewSerial() {
  note.value = "";
  preview.value = null;
  try {
    preview.value = await adminMintSerial(add.modelSlug);
  } catch (e) {
    note.value = e instanceof Error ? e.message : "mint failed";
  }
}

async function addUnit() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const u = await adminCreateUnit({ boxId: add.boxId.trim(), modelSlug: add.modelSlug, rev: add.rev });
    units.value = [...units.value, u].sort((a, b) => a.productionNo - b.productionNo);
    note.value = `${u.boxId} added — serial ${u.serial}. Print the plate.`;
    add.boxId = "";
    preview.value = null;
  } catch (e) {
    note.value = e instanceof Error ? e.message : "create failed";
  } finally {
    adding.value = false;
  }
}

const statuses = ["in_service", "repair", "retired"];
const unitStatuses = computed(() => statuses);
// Only speaker models mint serials / take units (enforced server-side too).
const speakerModels = computed(() => models.value.filter((m) => !m.kind || m.kind === "speaker"));

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">Unit register</h1>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <div style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th>№</th><th>Box</th><th>Serial</th><th>Model</th><th>Rev</th><th>Hours</th><th>Status</th><th>Plate</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="u in units" :key="u.boxId">
              <td style="color: #9a9ea6">{{ u.productionNo }}</td>
              <td><RouterLink :to="`/b/${u.boxId}`" style="color: #e6e8eb">{{ u.boxId }}</RouterLink></td>
              <td style="color: #9a9ea6; white-space: nowrap">{{ u.serial }}</td>
              <td>{{ u.model.name }}</td>
              <td style="width: 70px">
                <input
                  class="adm-input" style="padding: 6px 8px; width: 60px" :value="u.rev" aria-label="Revision"
                  @change="saveUnit(u, 'rev', ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td style="width: 110px">
                <input
                  class="adm-input" style="padding: 6px 8px; width: 90px" type="number" min="0" step="0.5"
                  :value="u.hoursRun" aria-label="Hours run"
                  @change="saveUnit(u, 'hoursRun', ($event.target as HTMLInputElement).value)"
                />
                <span style="font-size: 11px; color: #6b6f76">{{ formatHours(u.hoursRun) }}</span>
              </td>
              <td>
                <select
                  class="adm-input" style="width: auto; padding: 6px 8px; font-size: 12px" :value="u.status"
                  aria-label="Status" @change="saveUnit(u, 'status', ($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="s in unitStatuses" :key="s" :value="s">{{ s }}</option>
                </select>
              </td>
              <td>
                <div style="display: flex; flex-wrap: wrap; gap: 6px; font-size: 11px; letter-spacing: 0.3px">
                  <a :href="adminUnitPrint.qr(u.boxId)" target="_blank" rel="noopener" class="ra-link">QR</a>
                  <a :href="adminUnitPrint.qrInverted(u.boxId)" target="_blank" rel="noopener" class="ra-link">QR ⏚</a>
                  <a :href="adminUnitPrint.spec(u.boxId)" target="_blank" rel="noopener" class="ra-link">Spec</a>
                  <a :href="adminUnitPrint.stencil(u.boxId)" target="_blank" rel="noopener" class="ra-link">Stencil</a>
                  <a :href="adminUnitQrUrl(u.boxId)" target="_blank" rel="noopener" class="ra-link" title="Bare QR bitmap (legacy)">qr.svg</a>
                </div>
              </td>
              <td>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="removeUnit(u)">Delete</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Add a box</h2>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addUnit">
          <label class="adm-label" style="flex: 1 1 140px">Box ID<input v-model="add.boxId" required class="adm-input" placeholder="218-05" /></label>
          <label class="adm-label" style="flex: 1 1 160px">Model
            <select v-model="add.modelSlug" class="adm-input" @change="previewSerial">
              <option v-for="m in speakerModels" :key="m.slug" :value="m.slug">{{ m.name }}</option>
            </select>
          </label>
          <label class="adm-label" style="flex: 0 1 90px">Rev<input v-model="add.rev" class="adm-input" /></label>
          <button type="button" class="adm-btn adm-btn-ghost" @click="previewSerial">Preview serial</button>
          <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Adding…" : "Mint + add" }}</button>
        </form>
        <p v-if="preview" style="margin: 14px 0 0; font-size: 14px; color: #e6e8eb">
          Next serial: <strong style="color: #f2c230">{{ preview.serial }}</strong>
          <span style="color: #9a9ea6"> · production №{{ preview.productionNo }} · year {{ preview.serviceYear }}</span>
        </p>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Print run</h2>
        <p style="margin: 0 0 14px; font-size: 13px; color: #9a9ea6">All units at once, in one A4-ish sheet. Open in Inkscape, run "Object to Path" on every text node, send to the cutter.</p>
        <a :href="adminAllPlatesSheetUrl()" target="_blank" rel="noopener" class="adm-btn" style="text-decoration: none; display: inline-block; padding: 12px 18px; font-size: 13px; text-transform: uppercase; letter-spacing: 1px">
          Download all-plates sheet.svg
        </a>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
