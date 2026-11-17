<script setup lang="ts">
// Methodology — every operator-editable number and the kit rows, the
// procedure steps, the preset rules, and the "what this isn't" list
// read from SiteContent (method.* keys). Templates that interpolate
// numbers use {placeholders} so the seed copy can carry live scalars
// like {sweepSec}, {deviationDb}, {peqBandsMax}.
import { computed } from "vue";
import { contentJson, contentStr, expand, useContent } from "../lib/content";

useContent();

interface KitRow { label: string; value: string }
interface ProcedureStep { title: string; body: string }
interface Rule { body: string }

const kitH2 = computed(() => contentStr("method.theKit.h2"));
const kitRows = computed<KitRow[]>(() => contentJson<KitRow[]>("method.theKitRows", []));
const kitVars = computed(() => ({
  micModel: contentStr("method.micModel"),
  interface: contentStr("method.interface"),
  software: contentStr("method.software"),
  calibrator: contentStr("method.calibrator"),
  impedanceJig: contentStr("method.impedanceJig"),
  sweepSec: contentStr("method.sweepSec"),
  sweepPasses: contentStr("method.sweepPasses"),
  driveVolts: contentStr("method.driveVolts"),
  micDistanceM: contentStr("method.micDistanceM"),
  groundClearanceM: contentStr("method.groundClearanceM"),
  gateMs: contentStr("method.gateMs"),
  groundplaneBelowHz: contentStr("method.groundplaneBelowHz"),
  warmupMin: contentStr("method.warmupMin"),
  driftVoidDb: contentStr("method.driftVoidDb"),
  deviationDb: contentStr("method.deviationDb"),
  peqBandsMax: contentStr("method.peqBandsMax"),
  peqBoostMaxDb: contentStr("method.peqBoostMaxDb"),
  micCalDb: contentStr("method.micCalDb"),
}));

const kitExpanded = computed(() => kitRows.value.map((r) => ({
  label: r.label,
  value: expand(r.value, kitVars.value),
})));

const captionExpanded = computed(() => expand(contentStr("method.groundPlane.caption"), kitVars.value));
const noteExpanded = computed(() => expand(contentStr("method.groundPlane.note"), kitVars.value));
const micExpanded = computed(() => expand(contentStr("method.groundPlane.mic"), kitVars.value));

const procedureH2 = computed(() => contentStr("method.procedure.h2"));
const procedure = computed<ProcedureStep[]>(() => contentJson<ProcedureStep[]>("method.procedureSteps", []));
const procedureExpanded = computed(() => procedure.value.map((s) => ({
  title: s.title,
  body: expand(s.body, kitVars.value),
})));

const rulesH2 = computed(() => contentStr("method.presetRules.h2"));
const rules = computed<Rule[]>(() => contentJson<Rule[]>("method.presetRules", []));
const rulesExpanded = computed(() => rules.value.map((r) => ({
  body: expand(r.body, kitVars.value),
})));

const limitsT = computed(() => contentStr("method.limits.title"));
const limits = computed<string[]>(() => contentJson<string[]>("method.limits", []));
const limitsExpanded = computed(() => limits.value.map((s) => expand(s, kitVars.value)));

const footerH2 = computed(() => contentStr("method.footer.h2"));
const footerFiles = computed(() => contentStr("method.footer.files"));
const repoUrl = computed(() => contentStr("method.repoUrl"));
const repoLabel = computed(() => contentStr("method.repoLabel"));
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 48px; display: flex; flex-direction: column; gap: 14px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">METHODOLOGY · REV A</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">MEASURED HOW?</h1>
      <p style="margin: 0; max-width: 42rem; color: #b4b8bf">Every number on this site comes out of the same procedure, so you can check it, repeat it, or tell us where it's wrong. Raw files are unsmoothed. The charts are smoothed for reading.</p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 72px; display: flex; flex-wrap: wrap; gap: 40px">
      <div style="flex: 1 1 480px; display: flex; flex-direction: column; gap: 14px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ kitH2 }}</div>
        <div style="border-top: 1px solid #3a3d44">
          <div
            v-for="r in kitExpanded"
            :key="r.label"
            style="display: flex; justify-content: space-between; gap: 12px; padding: 12px 4px; border-bottom: 1px solid #3a3d44"
          >
            <span style="color: #7c808a">{{ r.label }}</span>
            <span style="color: #e6e8eb; text-align: right">{{ r.value }}</span>
          </div>
        </div>
      </div>
      <figure style="flex: 1 1 420px; margin: 0; display: flex; flex-direction: column; gap: 10px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">GROUND-PLANE SETUP · SUBS</div>
        <div style="height: 280px; background: #18191d; border: 1px solid #2c2e34; position: relative" aria-label="Diagram: sub cabinet on open ground, microphone lying on the ground one metre in front">
          <div style="position: absolute; left: 60px; bottom: 60px; width: 130px; height: 110px; border: 2px solid #c9ccd1; background: #121214; display: flex; align-items: center; justify-content: center; font-size: 12px; color: #9a9ea6">218-0X</div>
          <div style="position: absolute; left: 330px; bottom: 60px; width: 34px; height: 8px; background: #f2c230; border-radius: 2px"></div>
          <div style="position: absolute; left: 318px; bottom: 74px; font-size: 11px; color: #f2c230">MIC</div>
          <div style="position: absolute; left: 190px; right: 76px; bottom: 34px; border-top: 1px dashed #9a9ea6"></div>
          <div style="position: absolute; left: 230px; bottom: 12px; font-size: 11px; color: #9a9ea6">{{ micExpanded }}</div>
          <div style="position: absolute; left: 24px; right: 24px; bottom: 58px; height: 2px; background: #5a5e3a"></div>
          <div style="position: absolute; left: 24px; top: 18px; font-size: 11px; color: #7c808a">{{ noteExpanded }}</div>
        </div>
        <figcaption style="font-size: 12px; color: #7c808a">{{ captionExpanded }}</figcaption>
      </figure>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-direction: column; gap: 28px">
        <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.4rem, 5vw, 3.8rem); line-height: 1; color: #e6e8eb">{{ procedureH2 }}</h2>
        <ol style="margin: 0; padding: 0; list-style: none; display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 16px">
          <li
            v-for="(s, idx) in procedureExpanded"
            :key="idx"
            style="border-top: 3px solid #f2c230; padding-top: 14px"
          >
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2rem; color: #f2c230; line-height: 1">{{ String(idx + 1).padStart(2, "0") }}</div>
            <div style="font-weight: 600; color: #e6e8eb; margin-top: 6px">{{ s.title }}</div>
            <div style="font-size: 14px; color: #9a9ea6">{{ s.body }}</div>
          </li>
        </ol>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 460px; display: flex; flex-direction: column; gap: 16px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">{{ rulesH2 }}</h2>
          <ul style="margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 12px; font-size: 15px">
            <li
              v-for="(r, idx) in rulesExpanded"
              :key="idx"
              style="display: flex; gap: 12px"
            >
              <span aria-hidden="true" style="color: #7b4fc4">▲</span>
              <span>{{ r.body }}</span>
            </li>
          </ul>
        </div>
        <div style="flex: 1 1 400px; display: flex; flex-direction: column; gap: 16px; border: 1px solid #3a3d44; padding: 28px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #f2c230">{{ limitsT }}</div>
          <ul style="margin: 0; padding-left: 18px; display: flex; flex-direction: column; gap: 8px; font-size: 14px; color: #b4b8bf">
            <li v-for="(l, idx) in limitsExpanded" :key="idx">{{ l }}</li>
          </ul>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 56px 24px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 20px">
        <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2rem; line-height: 1; color: #e6e8eb">{{ footerH2 }}</div>
        <div style="display: flex; flex-wrap: wrap; gap: 12px">
          <RouterLink class="ra-btn" to="/#data" style="text-decoration: none; background: #f2c230; color: #121214; font-weight: 600; padding: 14px 20px; text-transform: uppercase; letter-spacing: 1px">{{ footerFiles }}</RouterLink>
          <a
            v-if="repoUrl"
            class="ra-btn"
            :href="repoUrl"
            target="_blank"
            rel="noopener"
            style="text-decoration: none; border: 2px solid #c9ccd1; padding: 12px 18px; text-transform: uppercase; letter-spacing: 1px"
          >{{ repoLabel }} →</a>
        </div>
      </div>
    </section>

  </main>
</template>
