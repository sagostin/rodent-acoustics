<script setup lang="ts">
// Certificate of Inauthenticity index — ported from initial/public/coi.
// The framed certificate is the static COI-001 demo; the register table is
// rendered from the live register (src/lib/register.ts).
import { useRouter } from "vue-router";
import { computed, ref } from "vue";
import { useRegister } from "../lib/register";

const { units } = useRegister();

// Next available production № — serials are minted only when physical
// boxes land, so this is a forward pointer, not an issued number.
const nextNo = computed(() => units.value.reduce((max, u) => Math.max(max, u.productionNo), 0) + 1);

const router = useRouter();
const serial = ref("");

function verify() {
  if (serial.value.trim()) router.push({ path: "/scan", query: { s: serial.value.trim() } });
}

const anatomy = [
  { part: "RA", label: "Maker", bg: "#2c2e34", fg: "#e6e8eb", desc: "Rodent Acoustics. There is no other maker." },
  { part: "A", label: "Series", bg: "#7b4fc4", fg: "#ffffff", desc: "A = clone. B = built in the burrow. M = bought-in monitor rig." },
  { part: "218", label: "Model", bg: "#c9ccd1", fg: "#121214", desc: "218, MH2, and later JM, TH." },
  { part: "001", label: "Production №", bg: "#2c2e34", fg: "#e6e8eb", desc: "Counted across the whole rig, in order of arrival. Never reused." },
  { part: "26", label: "Year", bg: "#3a3d44", fg: "#e6e8eb", desc: "Year the box entered service." },
  { part: "0", label: "Check digit", bg: "#f2c230", fg: "#121214", desc: "Luhn over the rest, letters as A=10…Z=35." },
];

const certFields = [
  { dt: "SERIAL", dd: "RA-A218-001-26-0" },
  { dt: "MODEL", dd: 'RDNT-218 · Dual 18" bass' },
  { dt: "AUTHENTICITY", dd: "None whatsoever" },
  { dt: "PRODUCTION RUN", dd: "Unit 001 of 006" },
  { dt: "CHEEK-POUCH INSPECTION", dd: "Passed" },
  { dt: "ENTERED SERVICE", dd: "2026" },
];
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 40px; display: flex; flex-direction: column; gap: 12px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">QUALITY ASSURANCE DEPARTMENT · DEPT. OF ONE RODENT</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: clamp(3rem, 8vw, 6.5rem); line-height: 0.88; text-transform: uppercase; color: #e6e8eb">Certificate of<br />Inauthenticity</h1>
      <p style="margin: 0; max-width: 40rem; color: #b4b8bf">Every Rodent Acoustics cabinet ships with one. It confirms, beyond reasonable doubt, that the box is not what you thought it was.</p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 80px">
      <div style="background: repeating-linear-gradient(45deg, #d9d2bd 0 6px, #cfc7b0 6px 12px); padding: 14px">
        <article style="background: #f3efe3; color: #1b1c1f; border: 2px solid #1b1c1f; outline: 1px solid #1b1c1f; outline-offset: -10px; padding: clamp(28px, 5vw, 64px); display: flex; flex-direction: column; gap: 28px">
          <div style="display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-start; gap: 20px">
            <div style="display: flex; flex-direction: column; gap: 4px">
              <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 28px; letter-spacing: 1px; text-transform: uppercase">Rodent Acoustics</div>
              <div style="font-size: 11px; letter-spacing: 2px">KELOWNA · BRITISH COLUMBIA · EST. 2026</div>
            </div>
            <div style="font-size: 12px; text-align: right; line-height: 1.5">Certificate № <span style="font-weight: 600">COI-001</span><br />Form RA-QA-404</div>
          </div>

          <h2 style="margin: 0; font-family: 'IBM Plex Serif', serif; font-weight: 600; font-size: clamp(1.8rem, 3.6vw, 2.8rem); line-height: 1.1; text-align: center">Certificate of Inauthenticity</h2>

          <p style="margin: 0 auto; max-width: 46rem; font-family: 'IBM Plex Serif', serif; font-size: 1.1rem; line-height: 1.7; text-align: center">This is to certify that the cabinet bearing the serial below is <em>not</em>, has never been, and shall never become a genuine product of any loudspeaker manufacturer you may be thinking of. It is, however, a completely genuine Rodent Acoustics unit: received, inspected, measured, stenciled and loved by the undersigned rodent.</p>

          <dl style="margin: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 0; border-top: 1px solid #1b1c1f; border-left: 1px solid #1b1c1f">
            <div v-for="f in certFields" :key="f.dt" style="padding: 14px 16px; border-right: 1px solid #1b1c1f; border-bottom: 1px solid #1b1c1f">
              <dt style="font-size: 10px; letter-spacing: 2px">{{ f.dt }}</dt>
              <dd style="margin: 0; font-size: 18px; font-weight: 600">{{ f.dd }}</dd>
            </div>
          </dl>

          <div style="display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 32px">
            <div style="display: flex; flex-direction: column; gap: 6px; min-width: 240px">
              <div style="font-family: 'IBM Plex Serif', serif; font-style: italic; font-size: 2rem; line-height: 1">hamsterman</div>
              <div style="border-top: 1px solid #1b1c1f; padding-top: 6px; font-size: 11px; letter-spacing: 2px">HEAD OF RODENT QA</div>
            </div>
            <svg width="120" height="120" viewBox="0 0 120 120" aria-label="Rodent QA seal" style="flex: none">
              <g class="ra-seal">
                <circle cx="60" cy="60" r="56" fill="none" stroke="#7b4fc4" stroke-width="3"></circle>
                <circle cx="60" cy="60" r="48" fill="none" stroke="#7b4fc4" stroke-width="1.5" stroke-dasharray="3 4"></circle>
                <path id="ra-seal-arc" d="M60 60 m-40 0 a40 40 0 1 1 80 0 a40 40 0 1 1 -80 0" fill="none"></path>
                <text font-family="IBM Plex Mono, monospace" font-size="9" letter-spacing="2" fill="#7b4fc4"><textPath href="#ra-seal-arc">GENUINE COUNTERFEIT · RODENT QA · </textPath></text>
              </g>
              <circle cx="60" cy="60" r="18" fill="#7b4fc4"></circle>
            </svg>
            <div style="display: flex; flex-direction: column; gap: 6px; min-width: 240px; text-align: right">
              <div style="font-size: 13px; font-weight: 600">Not valid for resale as anything else.</div>
              <div style="font-size: 11px; letter-spacing: 1px">Void where taken seriously.</div>
            </div>
          </div>
        </article>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-direction: column; gap: 32px">
        <div style="display: flex; flex-direction: column; gap: 8px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">ANATOMY OF A SERIAL</div>
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.6rem, 6vw, 4.2rem); line-height: 1; color: #e6e8eb">SIX BOXES. ONE SERIAL SYSTEM.</h2>
          <p style="margin: 0; max-width: 42rem; color: #9a9ea6">Wildly over-engineered for a rig this size, which is the point. The last digit is a real check digit: mistype a serial and it won't verify.</p>
        </div>

        <div style="display: flex; flex-wrap: wrap; gap: 4px; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 6vw, 4.5rem); line-height: 1">
          <span v-for="a in anatomy" :key="a.part" :style="{ background: a.bg, color: a.fg, padding: '8px 14px' }">{{ a.part }}</span>
        </div>

        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 16px; font-size: 14px">
          <div v-for="a in anatomy" :key="a.label" style="display: flex; flex-direction: column; gap: 4px">
            <div style="font-weight: 600; color: #e6e8eb">{{ a.part }} · {{ a.label }}</div>
            <div style="color: #9a9ea6">{{ a.desc }}</div>
          </div>
        </div>

        <!-- Original used a GET form to /scan?s=; the SPA posts through the router. -->
        <form style="display: flex; flex-wrap: wrap; align-items: flex-end; gap: 12px; border: 1px solid #2c2e34; padding: 24px" @submit.prevent="verify">
          <label style="flex: 1 1 320px; display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">
            Verify a serial
            <input v-model="serial" type="text" name="s" placeholder="RA-A218-001-26-0" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 14px; font-size: 18px; letter-spacing: 1px" />
          </label>
          <button class="ra-btn" type="submit" style="background: #f2c230; color: #121214; border: 0; font-weight: 600; font-size: 15px; padding: 16px 22px; text-transform: uppercase; letter-spacing: 1px; cursor: pointer">Check inauthenticity</button>
        </form>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-direction: column; gap: 24px">
        <div style="display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 12px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 5vw, 3.4rem); line-height: 1; color: #e6e8eb">PRODUCTION REGISTER</h2>
          <div style="font-size: 13px; color: #7c808a">Total production to date: {{ units.length }} units. Demand: overwhelming.</div>
        </div>
        <div style="overflow-x: auto; border: 1px solid #2c2e34">
          <table style="width: 100%; min-width: 720px; border-collapse: collapse; font-size: 14px">
            <thead>
              <tr style="text-align: left; font-size: 11px; letter-spacing: 2px; color: #7c808a">
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">№</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">SERIAL</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">BOX ID</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">MODEL</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">REV</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">STATUS</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">CERTIFICATE</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="u in units" :key="u.serial" class="ra-row">
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ String(u.productionNo).padStart(3, "0") }}</td>
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; color: #e6e8eb; font-weight: 600"><RouterLink :to="`/b/${u.boxId}`">{{ u.serial }}</RouterLink></td>
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ u.boxId.toUpperCase() }}</td>
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ u.model }}</td>
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ u.rev }}</td>
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">In service</td>
                <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34"><RouterLink class="ra-link" :to="`/coi/${u.serial}`">Print →</RouterLink></td>
              </tr>
              <tr>
                <td style="padding: 12px 16px; color: #7c808a">{{ String(nextNo).padStart(3, "0") }}+</td>
                <td colspan="6" style="padding: 12px 16px; color: #7c808a">Serials are minted when physical boxes land, never before. Series A is being obtained; Series B is in the burrow.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>
  </main>
</template>
