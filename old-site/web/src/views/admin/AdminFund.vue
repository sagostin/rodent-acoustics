<script setup lang="ts">
// Wear fund admin: ledger entries (integer cents in the DB; dollars in the
// form) plus the savings goals that drive the public /fund progress bar.
import { onMounted, reactive, ref } from "vue";
import {
  adminCreateFundGoal, adminCreateLedgerEntry, adminDeleteFundGoal, adminDeleteLedgerEntry,
  adminListFundGoals, adminUpdateFundGoal, adminUpdateLedgerEntry,
  fetchFund, fetchService, fetchUnits, formatCAD, formatMonth,
  type ApiFund, type ApiFundGoal, type ApiLedgerEntry, type ApiServiceEntry, type ApiUnit,
} from "../../lib/api";

const fund = ref<ApiFund | null>(null);
const goals = ref<ApiFundGoal[]>([]);
const units = ref<ApiUnit[]>([]);
const repairs = ref<ApiServiceEntry[]>([]);
const state = ref<"loading" | "ready" | "error">("loading");
const note = ref("");

async function load() {
  state.value = "loading";
  try {
    const [f, g, us, svc] = await Promise.all([fetchFund(), adminListFundGoals(), fetchUnits(), fetchService()]);
    fund.value = f;
    goals.value = g;
    units.value = us;
    repairs.value = svc.repairs;
    state.value = "ready";
  } catch {
    state.value = "error";
  }
}

const toCents = (dollars: number) => Math.round(dollars * 100);
const toDollars = (cents: number) => (cents / 100).toFixed(2);

// ---- ledger ----
const add = reactive({ month: "", description: "", forLabel: "", unitBoxId: "", serviceNumber: "", dollars: "" });
const adding = ref(false);

async function addEntry() {
  if (adding.value) return;
  adding.value = true;
  note.value = "";
  try {
    const e = await adminCreateLedgerEntry({
      month: add.month, description: add.description.trim(), forLabel: add.forLabel.trim(),
      unitBoxId: add.unitBoxId, serviceNumber: add.serviceNumber, costCents: toCents(Number(add.dollars)),
    });
    if (fund.value) {
      fund.value.entries = [e, ...fund.value.entries];
      fund.value.totalSpentCents += e.costCents;
    }
    note.value = "Ledger entry added.";
    add.description = "";
    add.forLabel = "";
    add.dollars = "";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    adding.value = false;
  }
}

async function saveCost(e: ApiLedgerEntry, dollars: string) {
  note.value = "";
  const cents = toCents(Number(dollars));
  try {
    const updated = await adminUpdateLedgerEntry(e.id, { costCents: cents });
    if (fund.value) fund.value.totalSpentCents += updated.costCents - e.costCents;
    Object.assign(e, updated);
    note.value = "Entry saved.";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function removeEntry(e: ApiLedgerEntry) {
  if (!confirm(`Delete "${e.description}" (${formatCAD(e.costCents)})?`)) return;
  note.value = "";
  try {
    await adminDeleteLedgerEntry(e.id);
    if (fund.value) {
      fund.value.entries = fund.value.entries.filter((x) => x.id !== e.id);
      fund.value.totalSpentCents -= e.costCents;
    }
    note.value = "Entry deleted.";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

// ---- goals ----
const goalForm = reactive({ label: "", targetDollars: "", savedDollars: "0", active: true });
const goalBusy = ref(false);

async function addGoal() {
  if (goalBusy.value) return;
  goalBusy.value = true;
  note.value = "";
  try {
    const g = await adminCreateFundGoal({
      label: goalForm.label.trim(), targetCents: toCents(Number(goalForm.targetDollars)),
      savedCents: toCents(Number(goalForm.savedDollars)), active: goalForm.active,
    });
    if (g.active) goals.value.forEach((x) => (x.active = false)); // server enforces single-active
    goals.value = [g, ...goals.value];
    note.value = "Goal saved.";
    goalForm.label = "";
    goalForm.targetDollars = "";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "create failed";
  } finally {
    goalBusy.value = false;
  }
}

async function saveGoal(g: ApiFundGoal, patch: Parameters<typeof adminUpdateFundGoal>[1]) {
  note.value = "";
  try {
    const updated = await adminUpdateFundGoal(g.id, patch);
    if (updated.active) goals.value.forEach((x) => { if (x.id !== g.id) x.active = false; });
    Object.assign(g, updated);
    note.value = "Goal saved.";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "save failed";
  }
}

async function removeGoal(g: ApiFundGoal) {
  if (!confirm(`Delete goal "${g.label}"?`)) return;
  note.value = "";
  try {
    await adminDeleteFundGoal(g.id);
    goals.value = goals.value.filter((x) => x.id !== g.id);
    note.value = "Goal deleted.";
  } catch (err) {
    note.value = err instanceof Error ? err.message : "delete failed";
  }
}

const thisMonth = new Date().toISOString().slice(0, 7);
add.month = thisMonth;

onMounted(load);
</script>

<template>
  <section>
    <h1 style="margin: 0 0 20px; font-size: 20px; font-weight: 600; color: #e6e8eb">Wear fund</h1>
    <p v-if="state === 'loading'" style="color: #9a9ea6">Loading…</p>
    <p v-else-if="state === 'error'" class="adm-note">Couldn't reach the API.</p>
    <template v-else-if="fund">
      <p style="margin: 0 0 20px; color: #9a9ea6">
        Total spent: <strong style="color: #e6e8eb">{{ formatCAD(fund.totalSpentCents) }}</strong>
        <span v-if="fund.goal"> · active goal: <strong style="color: #f2c230">{{ fund.goal.label }}</strong>
          ({{ formatCAD(fund.goal.savedCents) }} of {{ formatCAD(fund.goal.targetCents) }})</span>
        <span v-else> · no active goal</span>
      </p>

      <div style="overflow-x: auto">
        <table class="adm-table">
          <thead>
            <tr><th>Month</th><th>Description</th><th>For</th><th>Linked repair</th><th>Cost ($)</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="e in fund.entries" :key="e.id">
              <td style="white-space: nowrap">{{ formatMonth(e.month) }}</td>
              <td style="color: #e6e8eb; min-width: 200px">{{ e.description }}</td>
              <td>{{ e.forLabel }}</td>
              <td style="color: #9a9ea6">{{ e.serviceEntry?.number ?? "—" }}</td>
              <td style="width: 120px">
                <input
                  class="adm-input" style="padding: 6px 8px; width: 100px" type="number" min="0" step="0.01"
                  :value="toDollars(e.costCents)" aria-label="Cost in dollars"
                  @change="saveCost(e, ($event.target as HTMLInputElement).value)"
                />
              </td>
              <td>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="removeEntry(e)">Delete</button>
              </td>
            </tr>
            <tr v-if="fund.entries.length === 0">
              <td colspan="6" style="color: #9a9ea6">Nothing spent yet.</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Add an expense</h2>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addEntry">
          <label class="adm-label" style="flex: 0 1 130px">Month<input v-model="add.month" required type="month" class="adm-input" /></label>
          <label class="adm-label" style="flex: 2 1 220px">Description<input v-model="add.description" required class="adm-input" /></label>
          <label class="adm-label" style="flex: 1 1 140px">For<input v-model="add.forLabel" class="adm-input" placeholder="218-03 / Whole rig" /></label>
          <label class="adm-label" style="flex: 0 1 120px">Box
            <select v-model="add.unitBoxId" class="adm-input">
              <option value="">—</option>
              <option v-for="u in units" :key="u.boxId" :value="u.boxId">{{ u.boxId }}</option>
            </select>
          </label>
          <label class="adm-label" style="flex: 0 1 130px">Repair
            <select v-model="add.serviceNumber" class="adm-input">
              <option value="">—</option>
              <option v-for="r in repairs" :key="r.number" :value="r.number">{{ r.number }}</option>
            </select>
          </label>
          <label class="adm-label" style="flex: 0 1 110px">Cost ($)<input v-model="add.dollars" required type="number" min="0" step="0.01" class="adm-input" /></label>
          <button class="adm-btn" type="submit" :disabled="adding">{{ adding ? "Saving…" : "Add" }}</button>
        </form>
      </div>

      <div class="adm-card" style="margin-top: 28px">
        <h2 style="margin: 0 0 14px; font-size: 14px; letter-spacing: 1px; text-transform: uppercase; color: #f2c230">Savings goals</h2>
        <table v-if="goals.length" class="adm-table" style="margin-bottom: 20px">
          <thead>
            <tr><th>Label</th><th>Saved ($)</th><th>Target ($)</th><th>Active</th><th /></tr>
          </thead>
          <tbody>
            <tr v-for="g in goals" :key="g.id">
              <td style="color: #e6e8eb; min-width: 200px">{{ g.label }}</td>
              <td style="width: 110px">
                <input
                  class="adm-input" style="padding: 6px 8px; width: 100px" type="number" min="0" step="0.01"
                  :value="toDollars(g.savedCents)" aria-label="Saved in dollars"
                  @change="saveGoal(g, { savedCents: toCents(Number(($event.target as HTMLInputElement).value)) })"
                />
              </td>
              <td style="width: 110px">
                <input
                  class="adm-input" style="padding: 6px 8px; width: 100px" type="number" min="1" step="0.01"
                  :value="toDollars(g.targetCents)" aria-label="Target in dollars"
                  @change="saveGoal(g, { targetCents: toCents(Number(($event.target as HTMLInputElement).value)) })"
                />
              </td>
              <td style="text-align: center">
                <input
                  type="checkbox" :checked="g.active" aria-label="Active goal"
                  style="width: 18px; height: 18px; accent-color: #f2c230"
                  @change="saveGoal(g, { active: ($event.target as HTMLInputElement).checked })"
                />
              </td>
              <td>
                <button type="button" class="adm-btn adm-btn-danger" style="padding: 6px 10px; font-size: 12px" @click="removeGoal(g)">Delete</button>
              </td>
            </tr>
          </tbody>
        </table>
        <form style="display: flex; gap: 14px; flex-wrap: wrap; align-items: flex-end" @submit.prevent="addGoal">
          <label class="adm-label" style="flex: 2 1 240px">New goal<input v-model="goalForm.label" required class="adm-input" placeholder="spare 18&quot; driver" /></label>
          <label class="adm-label" style="flex: 0 1 120px">Target ($)<input v-model="goalForm.targetDollars" required type="number" min="1" step="0.01" class="adm-input" /></label>
          <label class="adm-label" style="flex: 0 1 120px">Saved ($)<input v-model="goalForm.savedDollars" type="number" min="0" step="0.01" class="adm-input" /></label>
          <label class="adm-label" style="flex: 0 1 auto; flex-direction: row; align-items: center; gap: 8px">
            <input v-model="goalForm.active" type="checkbox" style="width: 18px; height: 18px; accent-color: #f2c230" /> Active
          </label>
          <button class="adm-btn" type="submit" :disabled="goalBusy">{{ goalBusy ? "Saving…" : "Add goal" }}</button>
        </form>
      </div>
      <p aria-live="polite" class="adm-note" style="margin-top: 16px">{{ note }}</p>
    </template>
  </section>
</template>
