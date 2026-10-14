<script setup lang="ts">
// Scan page — ported from initial/public/scan/index.html. Behaviour lives in
// src/lib/useScan.ts (a composable port of static/scan.js).
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useScan } from "../lib/useScan";

const route = useRoute();
const router = useRouter();

const input = ref(typeof route.query.s === "string" ? route.query.s : "");
const video = ref<HTMLVideoElement | null>(null);

const { result, camMsg, cameraSupported, cameraActive, startCamera } = useScan(input);

function start() {
  if (video.value) startCamera(video.value, (unit) => router.push(`/b/${unit.boxId}`));
}

// ?s= param support mirrors the original (used by the COI verify form).
watch(
  () => route.query.s,
  (s) => {
    if (typeof s === "string") input.value = s;
  },
);
</script>

<template>
  <main id="main">
    <div style="max-width: 640px; margin: 0 auto">
      <section style="padding: 22px 20px 0; display: flex; flex-direction: column; gap: 12px">
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 3rem; line-height: 0.9; color: #e6e8eb">SCAN / VERIFY</h1>
        <div style="position: relative; height: 240px; background: #1c1d21; border: 1px solid #2c2e34; overflow: hidden">
          <video
            ref="video"
            playsinline
            muted
            :hidden="!cameraActive"
            style="position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover"
          ></video>
          <div aria-hidden="true" style="position: absolute; top: 34px; left: calc(50% - 84px); width: 32px; height: 32px; border-top: 4px solid #f2c230; border-left: 4px solid #f2c230"></div>
          <div aria-hidden="true" style="position: absolute; top: 34px; right: calc(50% - 84px); width: 32px; height: 32px; border-top: 4px solid #f2c230; border-right: 4px solid #f2c230"></div>
          <div aria-hidden="true" style="position: absolute; bottom: 34px; left: calc(50% - 84px); width: 32px; height: 32px; border-bottom: 4px solid #f2c230; border-left: 4px solid #f2c230"></div>
          <div aria-hidden="true" style="position: absolute; bottom: 34px; right: calc(50% - 84px); width: 32px; height: 32px; border-bottom: 4px solid #f2c230; border-right: 4px solid #f2c230"></div>
          <div class="ra-sweep" aria-hidden="true" style="position: absolute; left: calc(50% - 84px); right: calc(50% - 84px); height: 2px; background: #f2c230; opacity: 0.8"></div>
          <div style="position: absolute; left: 0; right: 0; bottom: 8px; text-align: center; font-size: 11px; letter-spacing: 1px; color: #9a9ea6">{{ camMsg }}</div>
        </div>
        <button
          v-show="!cameraActive"
          type="button"
          :disabled="!cameraSupported"
          :style="{
            background: 'transparent',
            color: '#e6e8eb',
            border: '2px solid #c9ccd1',
            padding: '12px',
            fontSize: '13px',
            textTransform: 'uppercase',
            letterSpacing: '1px',
            cursor: cameraSupported ? 'pointer' : 'default',
            opacity: cameraSupported ? 1 : 0.6,
          }"
          @click="start"
        >
          {{ cameraSupported ? "Start camera" : "Use your camera app to scan" }}
        </button>
        <div style="font-size: 11px; color: #7c808a">The camera stays on your phone. Nothing is uploaded. Your phone's own camera app reads the plates too.</div>
      </section>

      <section style="padding: 18px 20px 0; display: flex; flex-direction: column; gap: 8px">
        <label style="display: flex; flex-direction: column; gap: 6px; font-size: 11px; letter-spacing: 2px; color: #9a9ea6">
          OR TYPE A SERIAL / BOX ID
          <input
            v-model="input"
            type="text"
            placeholder="RA-A218-001-26-0"
            autocomplete="off"
            autocapitalize="characters"
            spellcheck="false"
            style="background: #1c1d21; color: #e6e8eb; border: 1px solid #3a3d44; padding: 14px; font-size: 18px; letter-spacing: 1px; text-transform: uppercase"
          />
        </label>
      </section>

      <section aria-live="polite" style="padding: 16px 20px 28px">
        <div v-if="result.state === 'empty'" style="border: 1px dashed #3a3d44; padding: 16px; color: #7c808a; font-size: 13px">
          Full serials are checked as you type. The last digit has to add up.
        </div>
        <div v-else-if="result.state === 'format'" style="border: 1px solid #3a3d44; padding: 16px">
          <div style="font-weight: 600; color: #e6e8eb">Keep going…</div>
          <div style="font-size: 12px; color: #9a9ea6">Serials look like RA-A218-001-26-0. Box IDs look like 218-01.</div>
        </div>
        <div v-else-if="result.state === 'check'" style="border: 2px solid #f2c230; padding: 16px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 26px; line-height: 1; color: #f2c230">CHECK DIGIT SAYS NO</div>
          <div style="font-size: 12px">Typo, or a counterfeit counterfeit. The last digit should be <b>{{ result.expected }}</b>.</div>
        </div>
        <div v-else-if="result.state === 'unknown'" style="border: 2px solid #c9ccd1; padding: 16px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 26px; line-height: 1; color: #e6e8eb">VALID, BUT NOT OURS (YET)</div>
          <div style="font-size: 12px">The serial adds up, but it's not in the production register.</div>
          <RouterLink to="/found" style="font-size: 12px; color: #f2c230">Seen this box somewhere? Tell us →</RouterLink>
        </div>
        <RouterLink
          v-else-if="result.state === 'ok' && result.unit"
          :to="`/b/${result.unit.boxId}`"
          style="text-decoration: none; border: 2px solid #7b4fc4; background: #1c1d21; padding: 16px; display: flex; flex-direction: column; gap: 4px"
        >
          <div style="display: flex; justify-content: space-between; font-size: 11px; letter-spacing: 2px">
            <span style="color: #b798ee">✓ VERIFIED INAUTHENTIC</span>
            <span style="color: #7c808a">№ {{ String(result.unit.productionNo).padStart(3, "0") }}</span>
          </div>
          <div style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 44px; line-height: 1; color: #e6e8eb">
            {{ result.unit.boxId.toUpperCase() }}
          </div>
          <div style="font-size: 12px; color: #9a9ea6">{{ result.unit.serial }} · {{ result.unit.model }}</div>
          <div style="margin-top: 8px; background: #f2c230; color: #121214; font-weight: 600; text-align: center; padding: 12px; text-transform: uppercase; letter-spacing: 1px">Open box page →</div>
        </RouterLink>
      </section>
    </div>
  </main>
</template>
