<script setup lang="ts">
// Printable Certificate of Inauthenticity /coi/<serial> — ported from
// initial/public/coi/<serial>/index.html. Chrome-free route (meta.chrome:
// "none"); the toolbar + sheet are the whole page.
import { computed, onBeforeUnmount, onMounted, watchEffect } from "vue";
import { useRoute } from "vue-router";
import { useRegister } from "../lib/register";
import { certificateQrPaths } from "../data/certificates";

const route = useRoute();
const { units } = useRegister();
const serial = computed(() => String(route.params.serial ?? ""));
const unit = computed(() => units.value.find((u) => u.serial === serial.value));
const qrPath = computed(() => certificateQrPaths[serial.value] ?? "");
const coiNo = computed(() => (unit.value ? `COI-${String(unit.value.productionNo).padStart(3, "0")}` : ""));
const run = computed(() =>
  unit.value
    ? `${String(unit.value.productionNo).padStart(3, "0")} of ${String(units.value.length).padStart(3, "0")}`
    : "",
);

function doPrint() {
  window.print();
}

// Match the static originals: "Certificate RA-A218-001-26-0 · Rodent Acoustics".
watchEffect(() => {
  document.title = `Certificate ${serial.value} · Rodent Acoustics`;
});

// The static page paints the body a lighter grey behind the sheet.
onMounted(() => {
  document.body.style.background = "#2a2b30";
});
onBeforeUnmount(() => {
  document.body.style.background = "";
});
</script>

<template>
  <div class="toolbar">
    <RouterLink v-if="unit" class="ra-link" :to="`/b/${unit.boxId}`">← {{ unit.model }}-{{ unit.boxId.split("-")[1] }}</RouterLink>
    <RouterLink v-else class="ra-link" to="/coi">← Production register</RouterLink>
    <button v-if="unit" type="button" @click="doPrint">Print · Letter landscape</button>
  </div>

  <div v-if="unit" class="sheet">
    <div style="height: 100%; border: 3px solid #1b1c1f; padding: 10px">
      <div style="height: 100%; border: 1px solid #1b1c1f; padding: 34px 48px; display: flex; flex-direction: column; justify-content: space-between">
        <div style="display: flex; justify-content: space-between; align-items: flex-start">
          <div style="display: flex; flex-direction: column; gap: 2px">
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 30px; letter-spacing: 1px; text-transform: uppercase">Rodent Acoustics</div>
            <div style="font-size: 12px; letter-spacing: 2px; text-transform: uppercase">Quality assurance dept. · Kelowna, BC</div>
          </div>
          <div style="text-align: right; font-size: 13px; line-height: 1.5">Certificate № <b>{{ coiNo }}</b><br />Form RA-QA-404 · Rev A</div>
        </div>

        <div style="display: flex; flex-direction: column; align-items: center; gap: 14px; text-align: center">
          <div style="font-family: 'IBM Plex Serif', serif; font-weight: 600; font-size: 46px; line-height: 1.05">Certificate of Inauthenticity</div>
          <div style="font-family: 'IBM Plex Serif', serif; font-size: 17px; line-height: 1.6; max-width: 720px">This certifies that the cabinet bearing the serial below is not, has never been, and shall never become a genuine product of any loudspeaker manufacturer you may be thinking of. It is, however, a completely genuine Rodent Acoustics unit.</div>
          <div style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 64px; line-height: 1; letter-spacing: 3px; margin-top: 4px">{{ unit.serial }}</div>
        </div>

        <div style="display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); border-top: 1px solid #1b1c1f; border-bottom: 1px solid #1b1c1f">
          <div style="padding: 10px 12px; border-right: 1px solid #1b1c1f"><div style="font-size: 12px; letter-spacing: 1px">BOX ID</div><div style="font-size: 16px; font-weight: 600">{{ unit.boxId.toUpperCase() }}</div></div>
          <div style="padding: 10px 12px; border-right: 1px solid #1b1c1f"><div style="font-size: 12px; letter-spacing: 1px">MODEL</div><div style="font-size: 16px; font-weight: 600">{{ unit.model }}</div></div>
          <div style="padding: 10px 12px; border-right: 1px solid #1b1c1f"><div style="font-size: 12px; letter-spacing: 1px">RUN</div><div style="font-size: 16px; font-weight: 600">{{ run }}</div></div>
          <div style="padding: 10px 12px; border-right: 1px solid #1b1c1f"><div style="font-size: 12px; letter-spacing: 1px">AUTHENTICITY</div><div style="font-size: 16px; font-weight: 600">None</div></div>
          <div style="padding: 10px 12px"><div style="font-size: 12px; letter-spacing: 1px">CHEEK POUCH</div><div style="font-size: 16px; font-weight: 600">Passed</div></div>
        </div>

        <div style="display: flex; justify-content: space-between; align-items: flex-end; gap: 24px">
          <div style="display: flex; flex-direction: column; gap: 6px; width: 260px">
            <div style="height: 44px"></div>
            <div style="border-top: 1px solid #1b1c1f; padding-top: 6px; font-size: 12px; letter-spacing: 1px">HAMSTERMAN · HEAD OF RODENT QA</div>
            <div style="font-size: 12px">Entered service 2026</div>
          </div>
          <svg width="116" height="116" viewBox="0 0 120 120" aria-label="Rodent QA seal" style="flex: none">
            <circle cx="60" cy="60" r="56" fill="none" stroke="#5e3a99" stroke-width="3"></circle>
            <circle cx="60" cy="60" r="48" fill="none" stroke="#5e3a99" stroke-width="1.5" stroke-dasharray="3 4"></circle>
            <path id="ra-cert-arc" d="M60 60 m-40 0 a40 40 0 1 1 80 0 a40 40 0 1 1 -80 0" fill="none"></path>
            <text font-family="IBM Plex Mono, monospace" font-size="9" letter-spacing="2" fill="#5e3a99"><textPath href="#ra-cert-arc">GENUINE COUNTERFEIT · RODENT QA · </textPath></text>
            <circle cx="60" cy="60" r="18" fill="#5e3a99"></circle>
          </svg>
          <div style="display: flex; align-items: flex-end; gap: 14px">
            <div style="display: flex; flex-direction: column; gap: 4px; text-align: right; font-size: 12px; line-height: 1.5">
              <div><b>Verify online</b></div>
              <div>rodentacoustics.ca/coi/</div>
              <div>{{ unit.serial }}</div>
              <div style="margin-top: 6px">Void where taken seriously.</div>
            </div>
            <svg v-if="qrPath" width="96" height="96" viewBox="0 0 100 100" role="img" aria-label="QR code linking to this certificate" style="flex: none; background: #fff">
              <path :d="qrPath" />
            </svg>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div v-else class="sheet" style="display: flex; align-items: center; justify-content: center; text-align: center; padding: 48px">
    <div>
      <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 32px">UNKNOWN CERTIFICATE</div>
      <div style="margin-top: 8px; font-size: 14px">No certificate on file for “{{ serial }}”.</div>
    </div>
  </div>
</template>

<!-- Print-sheet rules can't be scoped (@page has no element), so this block
     is intentionally global; class names match the static original. -->
<style>
@page { size: 11in 8.5in; margin: 0; }
.sheet { width: 11in; height: 8.5in; background: #f3efe3; padding: 0.42in; color: #1b1c1f; margin: 24px auto; }
.toolbar { max-width: 11in; margin: 24px auto 0; padding: 0 4px; display: flex; justify-content: space-between; gap: 12px; flex-wrap: wrap; font-size: 13px; }
.toolbar button { background: #f2c230; color: #121214; border: 0; font-weight: 600; padding: 10px 16px; text-transform: uppercase; letter-spacing: 1px; cursor: pointer; }
@media print { body { background: none; } .toolbar { display: none; } .sheet { margin: 0; } }
@media screen and (max-width: 11.5in) { .sheet { zoom: 0.5; } }
</style>
