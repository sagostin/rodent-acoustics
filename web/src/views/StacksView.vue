<script setup lang="ts">
// Stack configs — ported from initial/public/stacks/index.html. Source of
// truth is the API (GET /api/v1/stacks); the cards below stand in until
// the first response lands so the page never renders empty.
import { computed, onMounted, ref } from "vue";
import { fetchStacks, type ApiStack } from "../lib/api";

const stacks = ref<ApiStack[] | null>(null);
onMounted(() => {
  fetchStacks()
    .then((s) => {
      stacks.value = s;
    })
    .catch(() => {
      stacks.value = [];
    });
});

// Client-side fallback that mirrors the Go seed in store/siteContentDefaults
// — only shown briefly while /api/v1/stacks is in flight, or on API
// down. Real defaults, no placeholders.
const seed: ApiStack[] = [
  {
    id: 0, slug: "burrow", name: "BURROW", tagline: "Small room",
    description: "Basements, back rooms, house parties. One tight stack, still too loud.",
    boxesLine: "2 × 218 · 1 × MH2", crowdLine: "Up to 150",
    footprintLine: "2.6 × 1.8 m", powerLine: "20 A @ 120 V",
    loadInHours: "1", lifters: "2", vehicle: "SUV",
    needsLine: "One dedicated circuit", highlight: false, sort: 1,
  },
  {
    id: 0, slug: "the-wall", name: "THE WALL", tagline: "Warehouse",
    description: "The whole rig in one point-source block. Tekno wall, one direction, no apologies.",
    boxesLine: "4 × 218 · 2 × MH2", crowdLine: "Up to 500",
    footprintLine: "4.2 × 2.6 m", powerLine: "30 A @ 120 V",
    loadInHours: "1.5", lifters: "2+", vehicle: "Van + trailer",
    needsLine: "Dedicated circuits, level floor", highlight: true, sort: 2,
  },
  {
    id: 0, slug: "forest-floor", name: "FOREST FLOOR", tagline: "Outdoor",
    description: "Subs in a ground row on pads for coupling and throw, tops on the centre pair. Weather plan required.",
    boxesLine: "4 × 218 · 2 × MH2", crowdLine: "Up to 800",
    footprintLine: "6.0 × 2.6 m", powerLine: "Gen ≥ 15 kVA",
    loadInHours: "2", lifters: "3+", vehicle: "Truck + trailer",
    needsLine: "Generator, flat ground, cover", highlight: false, sort: 3,
  },
];

const cards = computed<ApiStack[]>(() => stacks.value && stacks.value.length > 0 ? stacks.value : seed);
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 48px; display: flex; flex-direction: column; gap: 14px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">STACK CONFIGS</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">PICK A STACK</h1>
      <p style="margin: 0; max-width: 40rem; color: #9a9ea6">Three ways to build the rig, sized by room. Pick one when you book and we'll show up with exactly that, plus a plan for power and load-in.</p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 80px; display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 20px">
      <article
        v-for="s in cards"
        :key="s.slug"
        class="ra-card"
        :style="{
          border: s.highlight ? '2px solid #7b4fc4' : '1px solid #2c2e34',
          display: 'flex',
          flexDirection: 'column',
          position: 'relative',
        }"
      >
        <div v-if="s.highlight" style="position: absolute; top: 12px; right: 12px; background: #7b4fc4; color: #ffffff; font-size: 11px; letter-spacing: 2px; padding: 2px 8px">FULL RIG</div>
        <div style="height: 260px; background: #18191d; border-bottom: 1px solid #2c2e34; display: flex; align-items: flex-end; justify-content: center; padding-bottom: 28px; position: relative" :aria-label="`Front elevation of ${s.name}`">
          <div style="display: flex; flex-direction: column; align-items: center; gap: 3px">
            <div style="display: flex; gap: 16px"><div style="width: 46px; height: 64px; border: 2px solid #c9ccd1; background: #121214"></div><div style="width: 46px; height: 64px; border: 2px solid #c9ccd1; background: #121214"></div></div>
            <div style="display: flex; gap: 3px"><div style="width: 100px; height: 48px; border: 2px solid #c9ccd1; background: #121214; display: flex; align-items: center; justify-content: center"><div style="width: 80%; height: 3px; background: #7b4fc4"></div></div><div style="width: 100px; height: 48px; border: 2px solid #c9ccd1; background: #121214; display: flex; align-items: center; justify-content: center"><div style="width: 80%; height: 3px; background: #7b4fc4"></div></div></div>
            <div style="display: flex; gap: 3px"><div style="width: 100px; height: 48px; border: 2px solid #c9ccd1; background: #121214; display: flex; align-items: center; justify-content: center"><div style="width: 80%; height: 3px; background: #7b4fc4"></div></div><div style="width: 100px; height: 48px; border: 2px solid #c9ccd1; background: #121214; display: flex; align-items: center; justify-content: center"><div style="width: 80%; height: 3px; background: #7b4fc4"></div></div></div>
          </div>
          <div style="position: absolute; left: 24px; right: 24px; bottom: 26px; height: 2px; background: #3a3d44"></div>
        </div>
        <div style="padding: 24px; display: flex; flex-direction: column; gap: 14px; flex: 1">
          <div style="display: flex; justify-content: space-between; align-items: baseline"><h2 style="margin: 0; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2.2rem; line-height: 1; color: #e6e8eb">{{ s.name }}</h2><span style="font-size: 12px; color: #7c808a">{{ s.tagline }}</span></div>
          <div style="font-size: 14px; color: #9a9ea6">{{ s.description }}</div>
          <dl style="margin: 0; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; font-size: 13px">
            <div><dt style="color: #7c808a; font-size: 11px; letter-spacing: 1px">BOXES</dt><dd style="margin: 0; color: #e6e8eb">{{ s.boxesLine }}</dd></div>
            <div><dt style="color: #7c808a; font-size: 11px; letter-spacing: 1px">CROWD</dt><dd style="margin: 0; color: #e6e8eb">{{ s.crowdLine }}</dd></div>
            <div><dt style="color: #7c808a; font-size: 11px; letter-spacing: 1px">FOOTPRINT</dt><dd style="margin: 0; color: #e6e8eb">{{ s.footprintLine }}</dd></div>
            <div><dt style="color: #7c808a; font-size: 11px; letter-spacing: 1px">POWER</dt><dd style="margin: 0; color: #e6e8eb">{{ s.powerLine }}</dd></div>
          </dl>
          <RouterLink class="ra-btn" to="/#book" :style="{
            marginTop: 'auto',
            textDecoration: 'none',
            padding: '12px 16px',
            textAlign: 'center',
            textTransform: 'uppercase',
            letterSpacing: '1px',
            fontSize: '13px',
            background: s.highlight ? '#f2c230' : 'transparent',
            color: s.highlight ? '#121214' : '#c9ccd1',
            border: s.highlight ? '0' : '2px solid #c9ccd1',
            fontWeight: s.highlight ? '600' : '400',
          }">Book {{ s.name.charAt(0) + s.name.slice(1).toLowerCase() }}</RouterLink>
        </div>
      </article>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 24px">
        <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 5vw, 3.4rem); line-height: 1; color: #e6e8eb">SIDE BY SIDE</h2>
        <div style="overflow-x: auto; border: 1px solid #2c2e34">
          <table style="width: 100%; min-width: 680px; border-collapse: collapse; font-size: 14px">
            <thead>
              <tr style="text-align: left; font-size: 11px; letter-spacing: 2px; color: #7c808a">
                <th style="padding: 12px 16px; border-bottom: 1px solid #2c2e34"></th>
                <th v-for="s in cards" :key="s.slug" :style="{
                  padding: '12px 16px',
                  borderBottom: '1px solid #2c2e34',
                  color: s.highlight ? '#9b6be0' : '#c9ccd1',
                }">{{ s.name }}</th>
              </tr>
            </thead>
            <tbody>
              <tr><td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; color: #7c808a">Load-in</td>
                <td v-for="s in cards" :key="s.slug" style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ s.loadInHours }} hr</td></tr>
              <tr><td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; color: #7c808a">Lifters</td>
                <td v-for="s in cards" :key="s.slug" style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ s.lifters }}</td></tr>
              <tr><td style="padding: 12px 16px; border-bottom: 1px solid #2c2e34; color: #7c808a">Vehicle</td>
                <td v-for="s in cards" :key="s.slug" style="padding: 12px 16px; border-bottom: 1px solid #2c2e34">{{ s.vehicle }}</td></tr>
              <tr><td style="padding: 12px 16px; color: #7c808a">Needs from you</td>
                <td v-for="s in cards" :key="s.slug" style="padding: 12px 16px">{{ s.needsLine }}</td></tr>
            </tbody>
          </table>
        </div>
        <div style="font-size: 13px; color: #7c808a">Every config: stacks strapped, clear zone in front of the subs, our tech's call is final. Full details in the <RouterLink class="ra-link" to="/terms#agreement" style="color: #c9ccd1">tech sheet</RouterLink>.</div>
      </div>
    </section>
  </main>
</template>
