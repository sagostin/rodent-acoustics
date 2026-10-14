<script setup lang="ts">
// Privacy — every section reads from SiteContent. Pillar cards and
// section blocks both come from JSON arrays so the operator can edit
// copy (and add/remove pillars) without a redeploy.
import { computed } from "vue";
import { contentJson, contentStr, useContent } from "../lib/content";

useContent();

interface Pillar { title: string; body: string }
interface Section { title: string; body: string }

const kicker = computed(() => contentStr("privacy.kicker"));
const heading = computed(() => contentStr("privacy.heading"));
const lede = computed(() => contentStr("privacy.lede"));
const pillars = computed(() => contentJson<Pillar[]>("privacy.pillars", []));
const sections = computed(() => contentJson<Section[]>("privacy.sections", []));
const retention = computed(() => contentStr("privacy.retentionMonths"));

const sub = (s: string) => s.replace(/\{retentionMonths\}/g, retention.value);
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 48px; display: flex; flex-direction: column; gap: 14px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ kicker }}</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">{{ heading }}</h1>
      <p style="margin: 0; max-width: 42rem; color: #b4b8bf">{{ lede }}</p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 64px">
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 12px">
        <div
          v-for="(p, idx) in pillars"
          :key="idx"
          style="border: 1px solid #2c2e34; padding: 20px"
        >
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.6rem; line-height: 1; color: #f2c230">{{ p.title }}</div>
          <div style="font-size: 13px; color: #9a9ea6; margin-top: 6px">{{ p.body }}</div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 820px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 36px">
        <div
          v-for="(s, idx) in sections"
          :key="idx"
          style="display: flex; flex-direction: column; gap: 8px"
        >
          <h2 style="margin: 0; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1.1; color: #e6e8eb; text-transform: uppercase">{{ s.title }}</h2>
          <p style="margin: 0; color: #b4b8bf">{{ sub(s.body) }}</p>
        </div>
      </div>
    </section>

  </main>
</template>
