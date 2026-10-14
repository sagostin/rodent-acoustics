<script setup lang="ts">
// Unit page /b/<box-id> — ported from initial/public/b/*. Frozen URL: QR
// plates on the cabinets point here. Data comes from the live register
// (seed first, /api/v1/units once it answers).
import { computed, watchEffect } from "vue";
import { useRoute } from "vue-router";
import { modelBySlug, unitByBoxId, unitDisplayName } from "../data/units";
import { formatHours, type ApiUnit } from "../lib/api";
import { useRegister } from "../lib/register";

const route = useRoute();
const { units, models, hours, live } = useRegister();
const unit = computed(() => unitByBoxId(String(route.params.boxId ?? ""), units.value));
const model = computed(() => (unit.value ? modelBySlug(unit.value.modelSlug, models.value) : undefined));
const hoursText = computed(() =>
  unit.value && live.value ? formatHours(hours.value[unit.value.boxId] ?? 0) : "—",
);

// Match the static originals: "RDNT-218-01 · Rodent Acoustics".
watchEffect(() => {
  if (unit.value) document.title = `${unitDisplayName(unit.value)} · Rodent Acoustics`;
});

// Per-unit measurements (JSONB on Unit.measurements): Fb, −6dB, minZ, vsBatch.
type Meas = { fbHz?: number; minus6dBHz?: number; minZOhm?: number; vsBatchDb?: number; trimDb?: number; peqBands?: number };
const m = computed<Meas>(() => {
  const u = unit.value as (typeof units.value)[number] & { measurements?: Meas };
  return (u?.measurements as Meas) ?? {};
});
const fmtHz = (v: number | undefined, label: string) => (v == null ? `— ${label}` : `${v} ${label}`);
const fmtDbSigned = (v: number | undefined) => (v == null ? "— dB" : `±${v} dB`);

const measured = computed(() => [
  { label: "Fb", value: fmtHz(m.value.fbHz, "Hz") },
  { label: "−6 dB", value: fmtHz(m.value.minus6dBHz, "Hz") },
  { label: "Min Z", value: m.value.minZOhm == null ? "— Ω" : `${m.value.minZOhm} Ω` },
  { label: "vs batch", value: fmtDbSigned(m.value.vsBatchDb) },
]);

// Mass comes from Unit.specs (per-unit, may differ from the model batch
// average). Falls back to model.specs.massKg if the unit has no override.
const massKg = computed(() => {
  const u = unit.value as ApiUnit | undefined;
  const v = (u?.specs as { massKg?: number } | undefined)?.massKg
    ?? (model.value?.specs as { massKg?: number } | undefined)?.massKg;
  return v == null ? "— kg" : `${v} kg`;
});
</script>

<template>
  <main id="main">
    <div style="max-width: 640px; margin: 0 auto">
      <template v-if="unit && model">
        <section style="padding: 24px 20px 20px; display: flex; flex-direction: column; gap: 6px">
          <div style="display: flex; justify-content: space-between; align-items: center; gap: 12px">
            <div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">YOU SCANNED</div>
            <div style="font-size: 10px; letter-spacing: 2px; color: #121214; background: #c9ccd1; padding: 2px 8px">
              SERIES {{ model.series }} · CLONE
            </div>
          </div>
          <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.2rem, 15vw, 4.6rem); line-height: 0.9; color: #e6e8eb">
            {{ unitDisplayName(unit) }}
          </h1>
          <div style="color: #9a9ea6">{{ model.tagline }} · Rev {{ unit.rev }} · in service 2026</div>
          <div style="font-size: 12px; color: #7c808a">
            Serial <RouterLink class="ra-link" :to="`/coi/${unit.serial}`">{{ unit.serial }}</RouterLink>
          </div>
        </section>

        <div aria-hidden="true" style="height: 10px; background: repeating-linear-gradient(-45deg, #f2c230 0 10px, #121214 10px 20px)"></div>

        <section style="padding: 20px; display: flex; flex-direction: column; gap: 10px">
          <div style="display: flex; justify-content: space-between; flex-wrap: wrap; gap: 8px">
            <h2 style="margin: 0; font-size: 11px; font-weight: 400; letter-spacing: 2px; color: #7c808a">FREQUENCY RESPONSE</h2>
          </div>
          <div style="height: 180px; border: 1px dashed #3a3d44; display: flex; align-items: center; justify-content: center; text-align: center; padding: 16px; font-size: 13px; color: #7c808a">
            Not measured yet. Curves appear here after the first measurement session.
          </div>
        </section>

        <section style="padding: 0 20px 20px; display: flex; flex-direction: column; gap: 10px">
          <h2 style="margin: 0; font-size: 11px; font-weight: 400; letter-spacing: 2px; color: #7c808a">MEASURED</h2>
          <div style="display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px">
            <div v-for="m in measured" :key="m.label" style="border: 1px solid #2c2e34; padding: 12px">
              <div style="font-size: 11px; color: #7c808a">{{ m.label }}</div>
              <div style="font-size: 20px; color: #e6e8eb; font-weight: 600">{{ m.value }}</div>
            </div>
          </div>
        </section>

        <section style="padding: 0 20px 20px; display: flex; flex-direction: column; gap: 10px">
          <h2 style="margin: 0; font-size: 11px; font-weight: 400; letter-spacing: 2px; color: #7c808a">DSP</h2>
          <div style="border: 1px dashed #3a3d44; padding: 14px 16px; color: #7c808a; font-size: 13px">Preset not published yet.</div>
          <div style="font-size: 12px; color: #9a9ea6">Per-box correction: {{ m.trimDb == null ? "—" : m.trimDb }} dB trim, {{ m.peqBands == null ? "—" : m.peqBands }} PEQ bands.</div>
        </section>

        <section style="padding: 0 20px 20px; display: flex; flex-direction: column; gap: 10px">
          <h2 style="margin: 0; font-size: 11px; font-weight: 400; letter-spacing: 2px; color: #7c808a">GUTS</h2>
          <div style="border: 1px solid #2c2e34">
            <div style="display: flex; justify-content: space-between; gap: 12px; padding: 10px 12px; border-bottom: 1px solid #2c2e34"><span style="color: #7c808a">Drivers</span><span>{{ model.drivers }}</span></div>
            <div style="display: flex; justify-content: space-between; gap: 12px; padding: 10px 12px; border-bottom: 1px solid #2c2e34"><span style="color: #7c808a">Batch</span><span>[batch / date code]</span></div>
            <div style="display: flex; justify-content: space-between; gap: 12px; padding: 10px 12px; border-bottom: 1px solid #2c2e34"><span style="color: #7c808a">Mass</span><span>{{ massKg }}</span></div>
            <RouterLink to="/service" style="text-decoration: none; display: flex; justify-content: space-between; gap: 12px; padding: 10px 12px"><span style="color: #7c808a">Hours run</span><span style="color: #f2c230">{{ hoursText }} →</span></RouterLink>
          </div>
        </section>

        <section style="padding: 0 20px 24px; display: flex; flex-direction: column; gap: 10px">
          <h2 style="margin: 0; font-size: 11px; font-weight: 400; letter-spacing: 2px; color: #7c808a">REV HISTORY</h2>
          <div style="display: flex; flex-direction: column; gap: 8px; border-left: 2px solid #3a3d44; padding-left: 14px">
            <div><span style="color: #e6e8eb; font-weight: 600">Rev {{ unit.rev }}</span> · 2026 · arrived, measured, stenciled</div>
          </div>
        </section>

        <section style="padding: 0 20px 28px; display: flex; gap: 10px; flex-wrap: wrap">
          <RouterLink class="ra-btn" :to="`/m/${model.slug}`" style="flex: 1 1 160px; text-decoration: none; border: 2px solid #c9ccd1; padding: 12px; text-align: center; font-size: 13px; text-transform: uppercase; letter-spacing: 1px">
            All {{ model.name }}s
          </RouterLink>
          <RouterLink class="ra-btn" :to="`/coi/${unit.serial}`" style="flex: 1 1 160px; text-decoration: none; border: 2px solid #3a3d44; padding: 12px; text-align: center; font-size: 13px; text-transform: uppercase; letter-spacing: 1px">
            Certificate
          </RouterLink>
        </section>
      </template>

      <!-- Unknown box ID: the plate may be new, mistyped, or not ours. -->
      <section v-else style="padding: 48px 20px; display: flex; flex-direction: column; gap: 12px">
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 2.6rem; line-height: 0.9; color: #e6e8eb">NOT IN THE REGISTER</h1>
        <p style="margin: 0; color: #9a9ea6; font-size: 14px">
          No box with ID “{{ route.params.boxId }}” is in the production register.
          <RouterLink class="ra-link" to="/scan">Scan or verify another box →</RouterLink>
        </p>
      </section>
    </div>
  </main>
</template>
