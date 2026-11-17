<script setup lang="ts">
// Ear care — every block reads from SiteContent. The dBA table and the
// "on the night" rules are JSON arrays; the foot note + rules interpolate
// {dba} and {distance} placeholders with the live scalars.
import { computed } from "vue";
import { contentJson, contentStr, expand, useContent } from "../lib/content";

useContent();

interface ExposureRow { dba: string; hours: string; warn: boolean }
interface OnTheNightItem { lead: string; body: string }

const kicker = computed(() => contentStr("earcare.kicker"));
const heading = computed(() => contentStr("earcare.heading"));
const lede = computed(() => contentStr("earcare.lede"));
const plugsT = computed(() => contentStr("earcare.freePlugs.title"));
const plugsB = computed(() => contentStr("earcare.freePlugs.body"));
const expT = computed(() => contentStr("earcare.exposure.title"));
const expIntro = computed(() => contentStr("earcare.exposure.intro"));
const expTable = computed(() => contentJson<ExposureRow[]>("earcare.exposure.table", []));
const expFoot = computed(() => contentStr("earcare.exposure.foot"));
const onT = computed(() => contentStr("earcare.onTheNight.title"));
const onItems = computed(() => contentJson<OnTheNightItem[]>("earcare.onTheNight.items", []));
const promoT = computed(() => contentStr("earcare.forPromoters.title"));
const kidsT = computed(() => contentStr("earcare.kids.title"));
const kidsB = computed(() => contentStr("earcare.kids.body"));
const ringT = computed(() => contentStr("earcare.stillRinging.title"));
const ringB = computed(() => contentStr("earcare.stillRinging.body"));

const dba = computed(() => contentStr("earcare.dba"));
const distance = computed(() => contentStr("earcare.distanceM"));
const onExpanded = computed(() => onItems.value.map((i) => ({
  lead: expand(i.lead, { distance: distance.value }),
  body: expand(i.body, { distance: distance.value }),
})));
const expFootExpanded = computed(() => expand(expFoot.value, { dba: dba.value }));
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 56px; display: flex; flex-wrap: wrap; align-items: center; gap: 48px">
      <div style="flex: 1 1 520px; display: flex; flex-direction: column; gap: 16px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ kicker }}</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb" v-html="heading.replace('YOUR EARS,', 'YOUR EARS,<br />')" />
        <p style="margin: 0; max-width: 38rem; color: #b4b8bf">{{ lede }}</p>
      </div>
      <div style="flex: 0 1 340px; border: 2px solid #f2c230; padding: 26px; display: flex; flex-direction: column; gap: 8px">
        <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2.2rem; line-height: 1; color: #f2c230">{{ plugsT }}</div>
        <div style="font-size: 14px">{{ plugsB }}</div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 460px; display: flex; flex-direction: column; gap: 16px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">{{ expT }}</h2>
          <p style="margin: 0; font-size: 14px; color: #9a9ea6">{{ expIntro }}</p>
          <div style="overflow-x: auto; border: 1px solid #2c2e34">
            <table style="width: 100%; min-width: 360px; border-collapse: collapse; font-size: 15px">
              <thead><tr style="text-align: left; font-size: 11px; letter-spacing: 2px; color: #7c808a"><th style="padding: 10px 16px; border-bottom: 1px solid #2c2e34">LEVEL</th><th style="padding: 10px 16px; border-bottom: 1px solid #2c2e34; text-align: right">UNPROTECTED, PER DAY</th></tr></thead>
              <tbody>
                <tr v-for="(r, idx) in expTable" :key="idx" :style="r.warn ? 'color: #f2c230' : ''">
                  <td style="padding: 10px 16px; border-bottom: 1px solid #2c2e34" :style="r.warn ? 'color: #f2c230' : ''">{{ r.dba }}</td>
                  <td style="padding: 10px 16px; border-bottom: 1px solid #2c2e34; text-align: right" :style="r.warn ? 'color: #f2c230' : ''">{{ r.hours }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <div style="font-size: 12px; color: #7c808a">{{ expFootExpanded }}</div>
        </div>
        <div style="flex: 1 1 420px; display: flex; flex-direction: column; gap: 16px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">{{ onT }}</h2>
          <ul style="margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 14px; font-size: 15px">
            <li v-for="(i, idx) in onExpanded" :key="idx" style="display: flex; gap: 12px"><span aria-hidden="true" style="color: #f2c230">▲</span><span><b style="color: #e6e8eb">{{ i.lead }}</b> {{ i.body }}</span></li>
          </ul>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 64px 24px; display: flex; flex-wrap: wrap; gap: 32px">
        <div style="flex: 1 1 340px; display: flex; flex-direction: column; gap: 8px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #e6e8eb">{{ promoT }}</div>
          <div style="font-size: 14px; color: #9a9ea6">Plan a quiet zone away from the stack, somewhere to sit and talk. We'll help you place it on the <RouterLink class="ra-link" to="/stacks">stack plan</RouterLink>.</div>
        </div>
        <div style="flex: 1 1 340px; display: flex; flex-direction: column; gap: 8px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #e6e8eb">{{ kidsT }}</div>
          <div style="font-size: 14px; color: #9a9ea6">{{ kidsB }}</div>
        </div>
        <div style="flex: 1 1 340px; display: flex; flex-direction: column; gap: 8px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #e6e8eb">{{ ringT }}</div>
          <div style="font-size: 14px; color: #9a9ea6">{{ ringB }}</div>
        </div>
      </div>
    </section>

  </main>
</template>
