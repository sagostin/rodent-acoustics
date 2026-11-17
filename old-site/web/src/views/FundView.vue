<script setup lang="ts">
// Wear fund — ported from initial/public/fund. Total, goal and ledger
// come from GET /api/v1/fund. Empty states (no goal, no entries) render
// honest messages, not fake placeholder rows.
import { computed, onMounted, ref } from "vue";
import { fetchFund, formatCAD, formatMonth, type ApiFund } from "../lib/api";

const fund = ref<ApiFund | null>(null);
onMounted(() => {
  fetchFund()
    .then((f) => {
      fund.value = f;
    })
    .catch(() => {
      // API down — placeholders stand in.
    });
});

const goalPct = computed(() => {
  const g = fund.value?.goal;
  return g && g.targetCents > 0 ? Math.min(100, Math.round((g.savedCents / g.targetCents) * 100)) : 0;
});

const give = [
  {
    title: "AT THE PARTY",
    body: "Look for the jar on the amp rack case. It has a hamster on it.",
  },
  {
    title: "E-TRANSFER",
    body: 'fund@rodentacoustics.ca. Put "wear fund" in the message.',
  },
];
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 48px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 32px">
      <div style="flex: 1 1 520px; display: flex; flex-direction: column; gap: 14px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">WEAR FUND</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">WHERE THE TIPS GO</h1>
        <p style="margin: 0; max-width: 40rem; color: #b4b8bf">The rig plays for free or close to it. Tips go to one thing only: replacing what wears out. Here's every dollar out. Nobody's name is ever listed.</p>
      </div>
      <div style="flex: 0 1 320px; border: 2px solid #f2c230; padding: 22px; display: flex; flex-direction: column; gap: 4px">
        <div style="font-size: 12px; letter-spacing: 2px; color: #f2c230">SPENT ON THE RIG TO DATE</div>
        <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 3.4rem; line-height: 1; color: #e6e8eb">{{ fund ? formatCAD(fund.totalSpentCents) : formatCAD(0) }}</div>
        <div style="font-size: 12px; color: #9a9ea6">Across {{ fund ? fund.entries.length : 0 }} {{ fund && fund.entries.length === 1 ? "entry" : "entries" }}</div>
      </div>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 72px">
      <div style="border: 1px solid #2c2e34; padding: 24px; display: flex; flex-direction: column; gap: 12px">
        <div style="display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px">
          <div style="font-weight: 600; color: #e6e8eb">{{ fund?.goal ? fund.goal.label : "No active goal. Set one in Admin → Fund." }}</div>
          <div v-if="fund?.goal" style="font-size: 13px; color: #9a9ea6">{{ formatCAD(fund.goal.savedCents) }} of {{ formatCAD(fund.goal.targetCents) }}</div>
        </div>
        <div style="height: 16px; background: #1c1d21; border: 1px solid #3a3d44" role="progressbar" aria-label="Progress toward current goal" aria-valuemin="0" aria-valuemax="100" :aria-valuenow="fund?.goal ? goalPct : 0">
          <div :style="{ width: `${fund?.goal ? goalPct : 0}%`, height: '100%', background: 'repeating-linear-gradient(-45deg, #f2c230 0 8px, #d9a91c 8px 16px)' }"></div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 24px">
        <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">LEDGER</h2>
        <div style="overflow-x: auto; border: 1px solid #2c2e34">
          <table style="width: 100%; min-width: 720px; border-collapse: collapse; font-size: 14px">
            <thead>
              <tr style="text-align: left; font-size: 11px; letter-spacing: 2px; color: #7c808a">
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">MONTH</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">WHAT</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">FOR</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">SERVICE №</th>
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">COST</th>
              </tr>
            </thead>
            <tbody>
              <template v-if="fund?.entries.length">
                <tr v-for="e in fund.entries" :key="`${e.month}:${e.description}`" class="ra-row">
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ formatMonth(e.month) }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; color: #e6e8eb">{{ e.description }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ e.forLabel }}</td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34"><RouterLink v-if="e.serviceEntry" to="/service">{{ e.serviceEntry.number }}</RouterLink><span v-else>—</span></td>
                  <td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; text-align: right">{{ formatCAD(e.costCents) }}</td>
                </tr>
              </template>
              <tr v-else>
                <td style="padding: 24px 16px; color: #7c808a; font-size: 14px" colspan="5">No ledger entries yet. Add the first expense in Admin → Fund.</td>
              </tr>
              <tr><td style="padding: 12px 16px; color: #7c808a" colspan="5">Every entry with a service № links to the repair it paid for.</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-wrap: wrap; gap: 32px">
        <div v-for="g in give" :key="g.title" style="flex: 1 1 300px; display: flex; flex-direction: column; gap: 8px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #e6e8eb">{{ g.title }}</div>
          <div style="font-size: 14px; color: #9a9ea6">{{ g.body }}</div>
        </div>
        <div style="flex: 1 1 300px; display: flex; flex-direction: column; gap: 8px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #e6e8eb">IN PARTS</div>
          <div style="font-size: 14px; color: #9a9ea6">Got spare cable, straps or a dead driver to donate? <RouterLink class="ra-link" to="/crew">Talk to the burrow →</RouterLink></div>
        </div>
      </div>
    </section>
  </main>
</template>
