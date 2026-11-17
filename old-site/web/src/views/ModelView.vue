<script setup lang="ts">
// Model page /m/<slug> — ported from initial/public/m/*. Speaker models get
// specs + batch spread + unit cards (in service) or build progress (in the
// burrow); other gear (amp/mixer/mic/other) gets a simpler spec sheet.
// Data comes from the live register; models without units are fetched
// directly via ensureModel.
import { computed, watchEffect } from "vue";
import { useRoute } from "vue-router";
import { modelBySlug, unitsOfModel } from "../data/units";
import { formatHours } from "../lib/api";
import { contentStr, useContent } from "../lib/content";
import { ensureModel, useRegister } from "../lib/register";

const route = useRoute();
const { models, units, hours, live } = useRegister();
useContent();
watchEffect(() => ensureModel(String(route.params.slug ?? "")));
const model = computed(() => modelBySlug(String(route.params.slug ?? ""), models.value));
const modelUnits = computed(() => (model.value ? unitsOfModel(model.value.slug, units.value) : []));
const isA = computed(() => model.value?.series === "A");
const isSpeaker = computed(() => !model.value?.kind || model.value.kind === "speaker");
const unitHours = (boxId: string) => (live.value ? formatHours(hours.value[boxId] ?? 0) : "—");

// Status badge + lede copy. Speaker ledes are per-series SiteContent keys
// (model.seriesA/…/seriesM.blurb) so the admin can edit them without a
// redeploy, falling back to the model's own description; gear uses its
// description directly.
const statusBadge = computed(() => {
  const n = modelUnits.value.length;
  switch (model.value?.status) {
    // A speaker with no minted units (e.g. the Alto monitor rig) just
    // says "In service" — "0 units in service" would be a placeholder.
    case "in_service": return isSpeaker.value && n > 0 ? `${n} unit${n === 1 ? "" : "s"} in service` : "In service";
    case "coming_soon": return "Coming soon";
    case "retired": return "Retired";
    default: return "In development";
  }
});
const lede = computed(() => {
  if (!model.value) return "";
  if (!isSpeaker.value) return model.value.description ?? "";
  return contentStr(`model.series${model.value.series}.blurb`) || model.value.description || "";
});

// Specs come from model.specs (the JSONB column). Missing keys render
// as an em dash — the operator hasn't entered a measurement yet.
const spec = (key: string, unit: string) => {
  const v = model.value?.specs?.[key];
  return v == null ? `— ${unit}` : `${v} ${unit}`;
};
const dimsLine = () => {
  const d = model.value?.specs?.["dimsMm"] as { w?: number; h?: number; d?: number } | undefined;
  if (!d) return "FRONT · W — × H — × D — MM";
  return `FRONT · W ${d.w ?? "—"} × H ${d.h ?? "—"} × D ${d.d ?? "—"} MM`;
};

// Gear spec sheet: every scalar entry in the specs JSONB, keyed by label.
// Objects (dimsMm etc.) and nulls are skipped — no placeholder cells.
const gearSpecs = computed(() => {
  const s = model.value?.specs ?? {};
  return Object.entries(s)
    .filter(([, v]) => typeof v === "string" || typeof v === "number")
    .map(([k, v]) => ({ label: k, value: String(v) }));
});

// Per-unit measurements: Fb (Hz), max dev (dB), preset trim (dB). Read
// from the unit's measurements JSONB. The batch spread table renders the
// unit list once measurements land.
type UnitMeasure = { fbHz?: number; vsBatchDb?: number; trimDb?: number };
const unitMeas = (boxId: string): UnitMeasure | null => {
  const u = units.value.find((x) => x.boxId === boxId);
  return (u?.measurements as UnitMeasure | undefined) ?? null;
};
const unitFb = (boxId: string) => {
  const m = unitMeas(boxId);
  return m?.fbHz == null ? "— Hz" : `${m.fbHz} Hz`;
};
const unitDev = (boxId: string) => {
  const m = unitMeas(boxId);
  return m?.vsBatchDb == null ? "— dB" : `±${m.vsBatchDb} dB`;
};
const unitTrim = (boxId: string) => {
  const m = unitMeas(boxId);
  return m?.trimDb == null ? "— dB" : `${m.trimDb} dB`;
};

// Match the static originals: "RDNT-218 · Rodent Acoustics".
watchEffect(() => {
  if (model.value) document.title = `${model.value.name} · Rodent Acoustics`;
});
</script>

<template>
  <main id="main">
    <template v-if="model">
      <div style="max-width: 1200px; margin: 0 auto; padding: 20px 24px 0; font-size: 12px; letter-spacing: 1px; color: #7c808a">
        <RouterLink class="ra-link" to="/#rig" style="text-decoration: none">Rig</RouterLink> /
        <span v-if="isSpeaker">Series {{ model.series }}</span>
        <span v-else style="text-transform: capitalize">{{ model.kind }}</span> /
        <span style="color: #e6e8eb">{{ model.name }}</span>
      </div>

      <section style="max-width: 1200px; margin: 0 auto; padding: 40px 24px 64px; display: flex; flex-wrap: wrap; align-items: center; gap: 48px">
        <div style="flex: 1 1 520px; min-width: 0; display: flex; flex-direction: column; gap: 18px">
          <div style="display: flex; flex-wrap: wrap; gap: 10px; font-size: 12px; letter-spacing: 2px; text-transform: uppercase">
            <span v-if="isSpeaker && isA" style="background: #c9ccd1; color: #121214; padding: 2px 8px">Series A · clone</span>
            <span v-else-if="isSpeaker && model.series === 'B'" style="border: 1px dashed #c9ccd1; padding: 1px 8px">Series B · burrow-built</span>
            <span v-else-if="isSpeaker" style="border: 1px solid #3a3d44; padding: 1px 8px">Series {{ model.series }}</span>
            <span v-else style="border: 1px solid #3a3d44; padding: 1px 8px; text-transform: capitalize">{{ model.kind }}</span>
            <span v-if="model.manufacturer" style="border: 1px solid #3a3d44; padding: 1px 8px">{{ model.manufacturer }}</span>
            <span style="border: 1px solid #3a3d44; padding: 1px 8px">{{ statusBadge }}</span>
          </div>
          <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(4rem, 10vw, 8rem); line-height: 0.85; color: #e6e8eb">{{ model.name }}</h1>
          <p style="margin: 0; font-size: 1.15rem; color: #e6e8eb">{{ model.tagline }}.</p>
          <p v-if="lede" style="margin: 0; max-width: 34rem; color: #9a9ea6">{{ lede }}</p>
        </div>
        <figure style="flex: 1 1 340px; margin: 0; display: flex; flex-direction: column; align-items: center; gap: 10px">
          <!-- Gear: kind glyph (matches the home-page card icons) -->
          <svg
            v-if="!isSpeaker"
            width="260" height="300" viewBox="0 0 260 300" style="max-width: 100%; height: auto"
            :aria-label="`Line drawing of a ${model.name}`"
          >
            <rect x="30" y="10" width="200" height="280" fill="none" stroke="#c9ccd1" stroke-width="4"></rect>
            <g v-if="model.kind === 'amp'"><circle cx="85" cy="150" r="22" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><circle cx="145" cy="150" r="22" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><rect x="180" y="130" width="40" height="40" fill="none" stroke="#7b4fc4" stroke-width="3"></rect><line x1="60" y1="230" x2="200" y2="230" stroke="#c9ccd1" stroke-width="3"></line></g>
            <g v-else-if="model.kind === 'mixer'"><line x1="85" y1="70" x2="85" y2="230" stroke="#c9ccd1" stroke-width="3"></line><line x1="130" y1="70" x2="130" y2="230" stroke="#c9ccd1" stroke-width="3"></line><line x1="175" y1="70" x2="175" y2="230" stroke="#c9ccd1" stroke-width="3"></line><rect x="76" y="120" width="18" height="12" fill="#7b4fc4"></rect><rect x="121" y="170" width="18" height="12" fill="#7b4fc4"></rect><rect x="166" y="90" width="18" height="12" fill="#7b4fc4"></rect></g>
            <g v-else-if="model.kind === 'mic'"><rect x="110" y="50" width="40" height="80" rx="20" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><path d="M90 120 a40 40 0 0 0 80 0" fill="none" stroke="#c9ccd1" stroke-width="3"></path><line x1="130" y1="160" x2="130" y2="230" stroke="#c9ccd1" stroke-width="3"></line><line x1="105" y1="230" x2="155" y2="230" stroke="#7b4fc4" stroke-width="3"></line></g>
            <g v-else><rect x="80" y="100" width="100" height="100" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><circle cx="130" cy="150" r="12" fill="#7b4fc4"></circle></g>
          </svg>
          <svg
            v-else-if="model.heroSvg === 'wide'"
            width="360" height="300" viewBox="0 0 360 300" style="max-width: 100%; height: auto"
            :aria-label="`Line drawing of a ${model.name}, front view`"
          ><rect x="20" y="20" width="320" height="260" fill="none" stroke="#c9ccd1" stroke-width="4"></rect><rect x="44" y="52" width="272" height="60" fill="none" stroke="#c9ccd1" stroke-width="2.5"></rect><rect x="44" y="188" width="272" height="60" fill="none" stroke="#c9ccd1" stroke-width="2.5"></rect><line x1="44" y1="150" x2="316" y2="150" stroke="#7b4fc4" stroke-width="5"></line></svg>
          <svg
            v-else
            width="260" height="300" viewBox="0 0 260 300" style="max-width: 100%; height: auto"
            :aria-label="`Line drawing of a ${model.name}, front view`"
          ><rect x="30" y="10" width="200" height="280" fill="none" stroke="#c9ccd1" stroke-width="4"></rect><path d="M56 40 L204 40 L164 120 L96 120 Z" fill="none" stroke="#c9ccd1" stroke-width="2.5"></path><circle cx="130" cy="205" r="52" fill="none" stroke="#c9ccd1" stroke-width="2.5"></circle><circle cx="130" cy="205" r="14" fill="#7b4fc4"></circle></svg>
          <figcaption v-if="isSpeaker || model.specs?.['dimsMm']" style="font-size: 11px; letter-spacing: 2px; color: #7c808a">{{ dimsLine() }}</figcaption>
        </figure>
      </section>

      <!-- Speaker in service with minted units: specs, batch spread, unit
           cards. An in-service speaker with no units yet (the Alto monitor
           rig) falls through to the spec sheet / nothing, never empty
           tables. -->
      <template v-if="isSpeaker && model.status === 'in_service' && modelUnits.length">
        <section aria-label="Specifications" style="max-width: 1200px; margin: 0 auto; padding: 0 24px 72px">
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); border: 1px solid #2c2e34">
            <div style="padding: 18px 20px; border-right: 1px solid #2c2e34; border-bottom: 1px solid #2c2e34"><div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">DRIVERS</div><div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ model.drivers }}</div></div>
            <div style="padding: 18px 20px; border-right: 1px solid #2c2e34; border-bottom: 1px solid #2c2e34"><div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">BATCH Fb</div><div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ spec("batchFbHz", "Hz") }}</div></div>
            <div style="padding: 18px 20px; border-right: 1px solid #2c2e34; border-bottom: 1px solid #2c2e34"><div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">−6 dB</div><div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ spec("minus6dBHz", "Hz") }}</div></div>
            <div style="padding: 18px 20px; border-right: 1px solid #2c2e34; border-bottom: 1px solid #2c2e34"><div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">NOMINAL Z</div><div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ spec("nominalZOhm", "Ω") }}</div></div>
            <div style="padding: 18px 20px; border-right: 1px solid #2c2e34; border-bottom: 1px solid #2c2e34"><div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">MASS</div><div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ spec("massKg", "kg") }}</div></div>
            <div style="padding: 18px 20px; border-bottom: 1px solid #2c2e34"><div style="font-size: 11px; letter-spacing: 2px; color: #7c808a">CROSSOVER</div><div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ spec("crossoverHz", "Hz") }}</div></div>
          </div>
        </section>

        <section style="border-top: 1px solid #2c2e34; background: #18191d">
          <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-direction: column; gap: 28px">
            <div style="display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 16px">
              <div style="display: flex; flex-direction: column; gap: 8px">
                <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">BATCH SPREAD</div>
                <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.4rem, 5vw, 3.8rem); line-height: 1; color: #e6e8eb">HOW IDENTICAL IS "IDENTICAL"?</h2>
              </div>
            </div>
            <div style="height: 280px; border: 1px dashed #3a3d44; background: #121214; display: flex; align-items: center; justify-content: center; text-align: center; padding: 24px; color: #7c808a; font-size: 14px">The overlay appears once every unit has a measurement on file.</div>
            <div style="overflow-x: auto; border: 1px solid #2c2e34">
              <table style="width: 100%; min-width: 640px; border-collapse: collapse; font-size: 14px">
                <thead>
                  <tr style="text-align: left; font-size: 11px; letter-spacing: 2px; color: #7c808a">
                    <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">UNIT</th>
                    <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">Fb</th>
                    <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">MAX DEV. FROM AVG</th>
                    <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">PRESET TRIM</th>
                    <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">HOURS</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="u in modelUnits" :key="u.boxId" class="ra-row">
                    <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34"><RouterLink :to="`/b/${u.boxId}`">{{ u.boxId.toUpperCase() }}</RouterLink></td>
                    <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">{{ unitFb(u.boxId) }}</td>
                    <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">{{ unitDev(u.boxId) }}</td>
                    <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">{{ unitTrim(u.boxId) }}</td>
                    <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ unitHours(u.boxId) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </section>

        <section style="border-top: 1px solid #2c2e34">
          <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-direction: column; gap: 24px">
            <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">THE {{ modelUnits.length }} UNITS</div>
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 16px">
              <RouterLink
                v-for="u in modelUnits"
                :key="u.boxId"
                class="ra-card"
                :to="`/b/${u.boxId}`"
                style="text-decoration: none; border: 1px solid #2c2e34; padding: 22px; display: flex; flex-direction: column; gap: 6px"
              >
                <div style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 2.4rem; line-height: 1; color: #e6e8eb">{{ u.boxId.toUpperCase() }}</div>
                <div style="font-size: 12px; color: #9a9ea6">{{ u.serial }}</div>
                <div style="display: flex; align-items: center; gap: 8px; font-size: 12px; margin-top: 8px"><span style="width: 8px; height: 8px; border-radius: 4px; background: #5fbf7f"></span>In service · Rev {{ u.rev }}</div>
              </RouterLink>
            </div>
          </div>
        </section>
      </template>

      <!-- Speaker in the burrow / coming soon with a checklist: build
           progress. Coming-soon models without build steps (218/MH2 being
           obtained) show no progress section — the badge says it. -->
      <section v-else-if="isSpeaker && model.buildSteps?.length" style="border-top: 1px solid #2c2e34; background: #18191d">
        <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px">
          <div style="flex: 1 1 380px; display: flex; flex-direction: column; gap: 14px">
            <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">BUILD PROGRESS</div>
            <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.4rem, 5vw, 3.8rem); line-height: 1; color: #e6e8eb">0 OF {{ model.buildSteps?.length }} DONE</h2>
            <div style="height: 16px; background: #121214; border: 1px solid #3a3d44" role="progressbar" aria-label="Build progress" :aria-valuemax="model.buildSteps?.length" aria-valuemin="0" :aria-valuenow="0">
              <div style="width: 0%; height: 100%; background: repeating-linear-gradient(-45deg, #f2c230 0 8px, #d9a91c 8px 16px)"></div>
            </div>
            <p style="margin: 0; color: #9a9ea6">Want to help build it? <RouterLink class="ra-link" to="/crew">Join the burrow</RouterLink> as a builder.</p>
          </div>
          <ol style="flex: 1 1 420px; margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; border-top: 1px solid #3a3d44">
            <li v-for="step in model.buildSteps" :key="step" style="display: flex; gap: 14px; align-items: center; padding: 14px 4px; border-bottom: 1px solid #3a3d44">
              <span aria-hidden="true" style="width: 20px; height: 20px; flex: none; border: 2px solid #5a5e66; background: transparent"></span>
              <span style="color: #9a9ea6">{{ step }}</span>
              <span style="margin-left: auto; font-size: 12px; color: #7c808a">To do</span>
            </li>
          </ol>
        </div>
      </section>

      <!-- Other gear: spec sheet from the specs JSONB scalars -->
      <section v-else-if="gearSpecs.length" style="border-top: 1px solid #2c2e34; background: #18191d">
        <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a; margin-bottom: 24px">SPEC SHEET</div>
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); border: 1px solid #2c2e34">
            <div v-for="s in gearSpecs" :key="s.label" style="padding: 18px 20px; border-right: 1px solid #2c2e34; border-bottom: 1px solid #2c2e34">
              <div style="font-size: 11px; letter-spacing: 2px; color: #7c808a; text-transform: uppercase">{{ s.label }}</div>
              <div style="font-size: 18px; color: #e6e8eb; font-weight: 600">{{ s.value }}</div>
            </div>
          </div>
        </div>
      </section>

      <section :style="{ borderTop: '1px solid #2c2e34', background: isSpeaker && model.status === 'in_service' ? '#18191d' : '#121214' }">
        <div style="max-width: 1200px; margin: 0 auto; padding: 64px 24px; display: flex; flex-wrap: wrap; gap: 40px">
          <div style="flex: 1 1 380px; display: flex; flex-direction: column; gap: 14px">
            <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">MORE</div>
            <RouterLink v-if="isSpeaker" class="ra-link" to="/method" style="text-decoration: none; color: #e6e8eb; border-bottom: 1px solid #3a3d44; padding-bottom: 10px">How every box is measured →</RouterLink>
            <RouterLink v-if="isSpeaker" class="ra-link" to="/stacks" style="text-decoration: none; color: #e6e8eb; border-bottom: 1px solid #3a3d44; padding-bottom: 10px">Where the {{ model.name }}s go in each stack →</RouterLink>
            <RouterLink class="ra-link" to="/coi" style="text-decoration: none; color: #e6e8eb; border-bottom: 1px solid #3a3d44; padding-bottom: 10px">Production register →</RouterLink>
          </div>
        </div>
      </section>
    </template>

    <section v-else style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 12px">
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 2.6rem; line-height: 0.9; color: #e6e8eb">UNKNOWN MODEL</h1>
      <p style="margin: 0; color: #9a9ea6; font-size: 14px">
        No model “{{ route.params.slug }}” exists. <RouterLink class="ra-link" to="/#rig">Back to the rig →</RouterLink>
      </p>
    </section>
  </main>
</template>
