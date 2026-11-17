<script setup lang="ts">
// Service log — ported from initial/public/service. Odometers and repairs
// render from the live register + GET /api/v1/service. Intervals render
// from /api/v1/service (interval rows included in the response).
import { onMounted, ref } from "vue";
import { fetchService, formatHours, type ApiServiceEntry, type ApiServiceInterval } from "../lib/api";
import { useRegister } from "../lib/register";

const { units, hours } = useRegister();
const repairs = ref<ApiServiceEntry[] | null>(null);
const intervals = ref<ApiServiceInterval[] | null>(null);

onMounted(() => {
  fetchService()
    .then((s) => {
      repairs.value = s.repairs;
      intervals.value = s.intervals;
    })
    .catch(() => {
      // API down — no data shown (no fake rows).
    });
});

const preflight = [
  "Connectors seated, locked, no bent pins",
  "Grille and driver fasteners snug",
  "Gentle push test on each cone: no rubbing",
  "Low sine sweep: no rattles or buzzes",
  "Plates, stencils and QR readable",
  "DSP preset matches the box ID",
];
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 48px; display: flex; flex-direction: column; gap: 14px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">SERVICE LOG</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">PIT CREW</h1>
      <p style="margin: 0; max-width: 42rem; color: #b4b8bf">Hours on every box, every repair, every rattle chased down. We log hours run, never where or when a box was played.</p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 72px; display: flex; flex-direction: column; gap: 16px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">ODOMETERS</div>
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 12px">
        <RouterLink
          v-for="u in units"
          :key="u.boxId"
          :to="`/b/${u.boxId}`"
          style="text-decoration: none; border: 1px solid #2c2e34; padding: 16px; display: flex; flex-direction: column; gap: 4px"
        >
          <div style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 1.6rem; line-height: 1; color: #e6e8eb">{{ u.boxId.toUpperCase() }}</div>
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2.4rem; line-height: 1; color: #f2c230">{{ formatHours(hours[u.boxId] ?? 0) }}</div>
          <div :style="{ fontSize: '12px', color: u.status !== 'in_service' ? '#f2c230' : '#5fbf7f' }">● {{ u.status !== "in_service" ? u.status.replace("_", " ") : "OK" }}</div>
        </RouterLink>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 420px; display: flex; flex-direction: column; gap: 16px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">PRE-FLIGHT</h2>
          <div style="font-size: 14px; color: #9a9ea6">Before every load-out, every box.</div>
          <ul style="margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 10px; font-size: 15px">
            <li v-for="item in preflight" :key="item" style="display: flex; gap: 12px">
              <span aria-hidden="true" style="width: 18px; height: 18px; border: 2px solid #f2c230; flex: none; margin-top: 3px"></span>{{ item }}
            </li>
          </ul>
        </div>
        <div style="flex: 1 1 420px; display: flex; flex-direction: column; gap: 16px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">SERVICE INTERVALS</h2>
          <div style="border-top: 1px solid #3a3d44">
            <template v-if="intervals?.length">
              <div v-for="i in intervals" :key="i.id" style="display: flex; justify-content: space-between; gap: 12px; padding: 12px 4px; border-bottom: 1px solid #3a3d44">
                <span>{{ i.what }}</span><span style="color: #e6e8eb">every {{ i.everyHours }} h</span>
              </div>
            </template>
            <div v-else style="padding: 16px 4px; color: #7c808a; font-size: 14px">No intervals set yet. Add them in Admin → Service → Intervals.</div>
          </div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 24px">
        <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">REPAIRS</h2>
        <div style="overflow-x: auto; border: 1px solid #2c2e34">
          <table style="width: 100%; min-width: 760px; border-collapse: collapse; font-size: 14px">
            <thead>
              <tr style="text-align: left; font-size: 11px; letter-spacing: 2px; color: #7c808a">
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">№</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">BOX</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">AT HOURS</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">SYMPTOM</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">FIX</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">RE-MEASURED</th>
              </tr>
            </thead>
            <tbody>
              <template v-if="repairs?.length">
                <tr v-for="r in repairs" :key="r.number" class="ra-row">
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; color: #e6e8eb">{{ r.number }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ r.unit ? r.unit.boxId.toUpperCase() : "—" }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">{{ formatHours(r.atHours) }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ r.symptom }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ r.fix }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ r.reMeasured ? "Y" : "N" }}</td>
                </tr>
              </template>
              <tr v-else>
                <td style="padding: 24px 16px; color: #7c808a; font-size: 14px" colspan="6">No repairs logged yet. Add the first one in Admin → Service.</td>
              </tr>
              <tr><td style="padding: 12px 16px; color: #7c808a" colspan="6">Repairs paid from the wear fund link back to the <RouterLink class="ra-link" to="/fund">ledger</RouterLink>.</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>
  </main>
</template>
