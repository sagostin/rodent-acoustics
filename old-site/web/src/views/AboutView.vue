<script setup lang="ts">
// About — long-form copy comes from SiteContent (about.* keys). The
// decorative drum SVGs are part of the visual identity and stay in code;
// the operator can edit the headline, lede, short story, timeline, and
// "How the burrow works" rules from AdminContent.
import { computed } from "vue";
import { contentJson, contentStr, useContent } from "../lib/content";

useContent();

interface TimelineEntry { when: string; label: string; kind: "past" | "current" | "future" }
interface BurrowRule { title: string; body: string }

const lede1 = computed(() => contentStr("about.lede.p1"));
const lede2 = computed(() => contentStr("about.lede.p2"));
const shortH2 = computed(() => contentStr("about.shortStory.h2"));
const shortP1 = computed(() => contentStr("about.shortStory.p1"));
const shortP2 = computed(() => contentStr("about.shortStory.p2"));
const timeline = computed(() => contentJson<TimelineEntry[]>("about.timeline", []));
const rulesH2 = computed(() => contentStr("about.burrowRules.h2"));
const rules = computed(() => contentJson<BurrowRule[]>("about.burrowRules", []));
const wantIn = computed(() => contentStr("about.wantIn.title"));
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 88px 24px 72px; display: flex; flex-wrap: wrap; align-items: center; gap: 56px">
      <div style="flex: 1 1 540px; display: flex; flex-direction: column; gap: 20px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">ABOUT</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.6rem, 9vw, 7.2rem); line-height: 0.86; color: #e6e8eb">WHY RODENTS?</h1>
        <p style="margin: 0; max-width: 36rem; font-size: 1.1rem; color: #e6e8eb">{{ lede1 }}</p>
        <p style="margin: 0; max-width: 36rem; color: #b4b8bf">{{ lede2 }}</p>
      </div>
      <div style="flex: 1 1 320px; display: flex; justify-content: center; align-items: flex-end; gap: 28px; height: 220px; border-bottom: 2px solid #5a5e3a" aria-hidden="true">
        <svg class="ra-drum" width="70" height="90" viewBox="0 0 70 90"><ellipse cx="35" cy="50" rx="28" ry="24" fill="none" stroke="#c9ccd1" stroke-width="3"></ellipse><circle cx="22" cy="30" r="6" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><circle cx="48" cy="30" r="6" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><rect x="16" y="74" width="12" height="14" fill="#7b4fc4"></rect><rect x="42" y="74" width="12" height="14" fill="#7b4fc4"></rect></svg>
        <svg class="ra-drum2" width="70" height="90" viewBox="0 0 70 90"><ellipse cx="35" cy="50" rx="28" ry="24" fill="none" stroke="#c9ccd1" stroke-width="3"></ellipse><circle cx="22" cy="30" r="6" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><circle cx="48" cy="30" r="6" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><rect x="16" y="74" width="12" height="14" fill="#f2c230"></rect><rect x="42" y="74" width="12" height="14" fill="#f2c230"></rect></svg>
        <svg class="ra-drum" width="70" height="90" viewBox="0 0 70 90"><ellipse cx="35" cy="50" rx="28" ry="24" fill="none" stroke="#c9ccd1" stroke-width="3"></ellipse><circle cx="22" cy="30" r="6" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><circle cx="48" cy="30" r="6" fill="none" stroke="#c9ccd1" stroke-width="3"></circle><rect x="16" y="74" width="12" height="14" fill="#7b4fc4"></rect><rect x="42" y="74" width="12" height="14" fill="#7b4fc4"></rect></svg>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 420px; display: flex; flex-direction: column; gap: 16px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.4rem, 5vw, 3.8rem); line-height: 1; color: #e6e8eb">{{ shortH2 }}</h2>
          <p style="margin: 0; color: #b4b8bf">{{ shortP1 }}</p>
          <p style="margin: 0; color: #b4b8bf">{{ shortP2 }}</p>
        </div>
        <div style="flex: 1 1 420px; display: flex; flex-direction: column; border-left: 2px solid #3a3d44; padding-left: 24px; gap: 20px">
          <div v-for="(t, idx) in timeline" :key="idx">
            <div
              :style="{
                fontSize: '12px',
                letterSpacing: '2px',
                color: t.kind === 'current' ? '#f2c230' : t.kind === 'future' ? '#7c808a' : '#f2c230',
              }"
            >{{ t.when }}</div>
            <div :style="{ color: t.kind === 'future' ? '#9a9ea6' : '#e6e8eb' }">{{ t.label }}</div>
          </div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-direction: column; gap: 28px">
        <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.4rem, 5vw, 3.8rem); line-height: 1; color: #e6e8eb">{{ rulesH2 }}</h2>
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 16px">
          <div
            v-for="(r, idx) in rules"
            :key="idx"
            style="border-top: 3px solid #7b4fc4; padding-top: 14px; display: flex; flex-direction: column; gap: 6px"
          >
            <div style="font-weight: 600; color: #e6e8eb">{{ r.title }}</div>
            <div style="font-size: 14px; color: #9a9ea6">{{ r.body }}</div>
          </div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 56px 24px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 20px">
        <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2rem; line-height: 1; color: #e6e8eb">{{ wantIn }}</div>
        <div style="display: flex; flex-wrap: wrap; gap: 12px">
          <RouterLink class="ra-btn" to="/crew" style="text-decoration: none; background: #f2c230; color: #121214; font-weight: 600; padding: 14px 20px; text-transform: uppercase; letter-spacing: 1px">Join the burrow</RouterLink>
          <RouterLink class="ra-btn" to="/#book" style="text-decoration: none; border: 2px solid #c9ccd1; padding: 12px 18px; text-transform: uppercase; letter-spacing: 1px">Book the rig</RouterLink>
        </div>
      </div>
    </section>

  </main>
</template>
