<script setup lang="ts">
// Join the burrow (crew) — copy and the 4 role cards read from
// SiteContent (crew.* keys); next measurement night is a small set of
// scalar fields (crew.nextSession.*) the admin sets in AdminContent.
import { computed } from "vue";
import { contentJson, contentStr, useContent } from "../lib/content";

const { values: c } = useContent();
const heading = computed(() => contentStr("crew.heading"));
const lede = computed(() => contentStr("crew.lede"));
interface Role { title: string; subtitle: string; body: string; youGet: string; available: boolean }
const roles = computed<Role[]>(() => contentJson<Role[]>("crew.roles", []));
const mhH2 = computed(() => contentStr("crew.measurementNights.h2"));
const mhTitle = computed(() => contentStr("crew.measurementNights.title"));
const mhLede = computed(() => contentStr("crew.measurementNights.lede"));
const rulesH2 = computed(() => contentStr("crew.burrowRules.h2"));
const rules = computed(() => contentJson<string[]>("crew.burrowRules", []));
const hasSession = computed(() => Boolean(c.value["crew.nextSession.date"] || c.value["crew.nextSession.topic"]));
const sessionDate = computed(() => c.value["crew.nextSession.date"] ?? "");
const sessionTopic = computed(() => c.value["crew.nextSession.topic"] ?? "");
const sessionNote = computed(() => c.value["crew.nextSession.note"] ?? "Sign up below for the location.");
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 56px; display: flex; flex-direction: column; gap: 14px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">CREW</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">{{ heading }}</h1>
      <p style="margin: 0; max-width: 42rem; color: #b4b8bf">{{ lede }}</p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 80px; display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 16px">
      <article
        v-for="(r, idx) in roles"
        :key="idx"
        class="ra-card"
        :style="{ border: r.available ? '1px solid #2c2e34' : '1px dashed #3a3d44', padding: '24px', display: 'flex', flexDirection: 'column', gap: '10px' }"
      >
        <div style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 2.2rem; line-height: 1; color: #e6e8eb">{{ r.title }}</div>
        <div style="font-size: 12px; letter-spacing: 1px; color: #f2c230">{{ r.subtitle }}</div>
        <div style="font-size: 14px">{{ r.body }}</div>
        <div style="font-size: 13px; color: #9a9ea6; margin-top: auto">{{ r.youGet }}</div>
      </article>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px; align-items: center">
        <div style="flex: 1 1 460px; display: flex; flex-direction: column; gap: 14px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ mhH2 }}</div>
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">{{ mhTitle }}</h2>
          <p style="margin: 0; color: #b4b8bf">{{ mhLede }}</p>
        </div>
        <div style="flex: 1 1 360px; border: 2px solid #7b4fc4; padding: 24px; display: flex; flex-direction: column; gap: 6px">
          <div style="font-size: 12px; letter-spacing: 2px; color: #9b6be0">{{ hasSession ? "NEXT SESSION" : mhH2 }}</div>
          <template v-if="hasSession">
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2.4rem; line-height: 1; color: #e6e8eb">{{ sessionDate || "Date TBA" }}</div>
            <div style="font-size: 14px">{{ sessionTopic || "Topic TBA" }}</div>
            <div style="font-size: 12px; color: #7c808a">{{ sessionNote }}</div>
          </template>
          <template v-else>
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1.1; color: #e6e8eb">No session scheduled yet</div>
            <div style="font-size: 14px; color: #b4b8bf">Sign up below and we'll email you when the next one is on.</div>
          </template>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 360px; display: flex; flex-direction: column; gap: 18px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #f2c230">{{ rulesH2 }}</h2>
          <ol style="margin: 0; padding-left: 22px; display: flex; flex-direction: column; gap: 10px; font-size: 15px">
            <li v-for="(r, i) in rules" :key="i">{{ r }}</li>
          </ol>
        </div>
        <form style="flex: 1 1 460px; display: flex; flex-direction: column; gap: 16px; border: 1px solid #2c2e34; padding: 28px">
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 16px">
            <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Name or handle<input type="text" name="handle" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px" /></label>
            <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Best way to reach you<input type="text" name="contact" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px" /></label>
          </div>
          <fieldset style="margin: 0; border: 1px solid #3a3d44; padding: 14px 16px; display: flex; flex-wrap: wrap; gap: 10px 22px">
            <legend style="font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6; padding: 0 6px">Interested in</legend>
            <label style="display: flex; align-items: center; gap: 8px; font-size: 14px"><input type="checkbox" name="role" value="lifter" style="width: 18px; height: 18px; accent-color: #f2c230" /> Lifter</label>
            <label style="display: flex; align-items: center; gap: 8px; font-size: 14px"><input type="checkbox" name="role" value="tech" style="width: 18px; height: 18px; accent-color: #f2c230" /> Tech in training</label>
            <label style="display: flex; align-items: center; gap: 8px; font-size: 14px"><input type="checkbox" name="role" value="measure" style="width: 18px; height: 18px; accent-color: #f2c230" /> Measurement</label>
            <label style="display: flex; align-items: center; gap: 8px; font-size: 14px"><input type="checkbox" name="role" value="build" style="width: 18px; height: 18px; accent-color: #f2c230" /> Builder</label>
          </fieldset>
          <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Anything we should know<textarea name="notes" rows="3" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px; resize: vertical"></textarea></label>
          <button class="ra-btn" type="button" style="background: #f2c230; color: #121214; border: 0; font-weight: 600; font-size: 15px; padding: 16px 22px; text-transform: uppercase; letter-spacing: 1px; cursor: pointer">Dig in</button>
        </form>
      </div>
    </section>

  </main>
</template>
