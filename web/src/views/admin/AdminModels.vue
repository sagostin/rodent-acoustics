<script setup lang="ts">
// Model catalog admin — every row in THE RIG, speaker or other gear.
// Same pattern as AdminStacks: load, edit inline, saveField PATCHes one
// field at a time. Specs is a raw JSONB editor; buildSteps is one step
// per line. Only speaker models can take units (mint serials, print
// plates) — see AdminUnits.
import { computed, onMounted, reactive, ref } from "vue";
import {
  adminCreateModel, adminDeleteModel, adminUpdateModel,
  fetchModels, type ApiModel, type ModelKind, type ModelSeries, type ModelStatus,
} from "../../lib/api";

const models = ref<ApiModel[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    models.value = await fetchModels();
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

const kinds: ModelKind[] = ["speaker", "amp", "mixer", "mic", "other"];
const statuses: ModelStatus[] = ["in_service", "in_the_burrow", "coming_soon", "retired"];

type ScalarField = "name" | "tagline" | "manufacturer" | "description" | "status" | "kind" | "heroSvg" | "sort" | "showInRig";

async function saveField(m: ApiModel, field: ScalarField, value: string | number | boolean) {
  note.value = "";
  try {
    const updated = await adminUpdateModel(m.slug, { [field]: value });
    Object.assign(m, updated);
    note.value = `${m.name} saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

// ---- specs JSONB ----
// Edited as raw JSON per model; validated before sending so a typo can't
// wedge the public page.
function specsText(m: ApiModel): string {
  return JSON.stringify(m.specs ?? {}, null, 2);
}

async function saveSpecs(m: ApiModel, raw: string) {
  note.value = "";
  try {
    JSON.parse(raw);
  } catch {
    note.value = `${m.name}: specs must be valid JSON — not saved.`;
    return;
  }
  try {
    const updated = await adminUpdateModel(m.slug, { specs: raw });
    Object.assign(m, updated);
    note.value = `${m.name} specs saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

// ---- build steps (one per line) ----
function stepsText(m: ApiModel): string {
  return (m.buildSteps ?? []).join("\n");
}

async function saveSteps(m: ApiModel, raw: string) {
  note.value = "";
  const steps = raw.split("\n").map((s) => s.trim()).filter(Boolean);
  try {
    const updated = await adminUpdateModel(m.slug, { buildSteps: JSON.stringify(steps) });
    Object.assign(m, updated);
    note.value = `${m.name} build steps saved.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

// ---- add a model ----
const add = reactive({ slug: "", name: "", series: "M" as ModelSeries, kind: "speaker" as ModelKind, manufacturer: "" });
const adding = ref(false);

async function addModel() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const m = await adminCreateModel({
      slug: add.slug.trim().toLowerCase(),
      name: add.name.trim(),
      series: add.series,
      kind: add.kind,
      manufacturer: add.manufacturer.trim(),
    });
    models.value = [...models.value, m];
    note.value = `${m.name} added — set its tagline, status and specs below.`;
    add.slug = ""; add.name = ""; add.manufacturer = "";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

async function remove(m: ApiModel) {
  const n = m.units?.length ?? 0;
  if (n > 0) {
    note.value = `${m.name} still has ${n} unit${n === 1 ? "" : "s"} — delete or move them first.`;
    return;
  }
  if (!confirm(`Delete ${m.name}? Its public page /m/${m.slug} will 404.`)) return;
  note.value = "";
  try {
    await adminDeleteModel(m.slug);
    models.value = models.value.filter((x) => x.slug !== m.slug);
    note.value = `${m.name} deleted.`;
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

const sorted = computed(() =>
  [...models.value].sort((a, b) => a.status.localeCompare(b.status) || a.sort - b.sort || a.slug.localeCompare(b.slug)),
);

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 8px; font-size: 20px; font-weight: 600; color: #e6e8eb">Model catalog</h1>
    <p style="margin: 0 0 20px; color: #9a9ea6; font-size: 14px">
      Everything listed in THE RIG on the home page — speakers and other gear.
      Status groups the cards publicly; "Show in rig" also controls the footer link.
      Only <em>speaker</em> models can take units, serials and print plates.
    </p>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else>
      <div style="display: flex; flex-direction: column; gap: 16px">
        <div v-for="m in sorted" :key="m.slug" class="adm-card">
          <div style="display: flex; align-items: center; gap: 12px; margin-bottom: 12px; flex-wrap: wrap">
            <RouterLink :to="`/m/${m.slug}`" style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.6rem; color: #e6e8eb; letter-spacing: 1px; text-decoration: none">{{ m.name }}</RouterLink>
            <span style="font-size: 11px; color: #7c808a">/m/{{ m.slug }} · Series {{ m.series }} · {{ m.kind }} · {{ m.units?.length ?? 0 }} units</span>
            <label style="margin-left: auto; display: flex; gap: 6px; align-items: center; font-size: 12px; color: #9a9ea6">
              <input
                type="checkbox" :checked="m.showInRig"
                @change="saveField(m, 'showInRig', ($event.target as HTMLInputElement).checked)"
              /> Show in rig
            </label>
            <button type="button" class="adm-btn adm-btn-danger" style="padding: 4px 10px; font-size: 11px" @click="remove(m)">Delete</button>
          </div>
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 10px">
            <label class="adm-label">Name<input class="adm-input" :value="m.name" @change="saveField(m, 'name', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label">Tagline<input class="adm-input" :value="m.tagline" @change="saveField(m, 'tagline', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label">Manufacturer<input class="adm-input" :value="m.manufacturer" placeholder="Rodent Acoustics" @change="saveField(m, 'manufacturer', ($event.target as HTMLInputElement).value)" /></label>
            <label class="adm-label">Status
              <select class="adm-input" :value="m.status" @change="saveField(m, 'status', ($event.target as HTMLSelectElement).value)">
                <option v-for="s in statuses" :key="s" :value="s">{{ s }}</option>
              </select>
            </label>
            <label class="adm-label">Kind
              <select class="adm-input" :value="m.kind" @change="saveField(m, 'kind', ($event.target as HTMLSelectElement).value)">
                <option v-for="k in kinds" :key="k" :value="k">{{ k }}</option>
              </select>
            </label>
            <label class="adm-label">Hero drawing
              <select class="adm-input" :value="m.heroSvg" @change="saveField(m, 'heroSvg', ($event.target as HTMLSelectElement).value)">
                <option value="wide">wide</option>
                <option value="tall">tall</option>
              </select>
            </label>
            <label class="adm-label" style="max-width: 110px">Sort<input class="adm-input" type="number" :value="m.sort" @change="saveField(m, 'sort', Number(($event.target as HTMLInputElement).value))" /></label>
          </div>
          <label class="adm-label" style="display: flex; margin-top: 10px">Description
            <input class="adm-input" :value="m.description" @change="saveField(m, 'description', ($event.target as HTMLInputElement).value)" />
          </label>
          <details style="margin-top: 12px">
            <summary style="cursor: pointer; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Specs &amp; build steps</summary>
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 14px; margin-top: 12px">
              <div>
                <label class="adm-label">Specs (JSONB — drivers, batchFbHz, dimsMm…)</label>
                <textarea
                  class="adm-input" rows="7" style="font-family: 'IBM Plex Mono', monospace; font-size: 12px; resize: vertical"
                  :default-value="specsText(m)"
                  @change="saveSpecs(m, ($event.target as HTMLTextAreaElement).value)"
                ></textarea>
              </div>
              <div>
                <label class="adm-label">Build steps (one per line — Series B checklist)</label>
                <textarea
                  class="adm-input" rows="7" style="font-size: 13px; resize: vertical"
                  :default-value="stepsText(m)"
                  @change="saveSteps(m, ($event.target as HTMLTextAreaElement).value)"
                ></textarea>
              </div>
            </div>
          </details>
        </div>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">New model / gear</h2>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addModel">
          <label class="adm-label" style="flex: 1 1 120px">Slug<input v-model="add.slug" required class="adm-input" placeholder="mr18" /></label>
          <label class="adm-label" style="flex: 1 1 180px">Name<input v-model="add.name" required class="adm-input" placeholder="MIDAS MR18" /></label>
          <label class="adm-label" style="flex: 0 1 120px">Series
            <select v-model="add.series" class="adm-input">
              <option value="A">A · clone</option>
              <option value="B">B · burrow-built</option>
              <option value="M">M · monitor</option>
            </select>
          </label>
          <label class="adm-label" style="flex: 0 1 130px">Kind
            <select v-model="add.kind" class="adm-input">
              <option v-for="k in kinds" :key="k" :value="k">{{ k }}</option>
            </select>
          </label>
          <label class="adm-label" style="flex: 1 1 180px">Manufacturer<input v-model="add.manufacturer" class="adm-input" placeholder="Midas" /></label>
          <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Adding…" : "Add" }}</button>
        </form>
        <p style="margin: 12px 0 0; font-size: 12px; color: #7c808a">
          New speaker models also need a cut stencil at <code>api/internal/printgen/assets/box/box-&lt;slug&gt;-100mm.svg</code> before plates can be printed.
        </p>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
