<script setup lang="ts">
// Promoter kit — every copy block, the lockup labels, and the do/don't
// rules read from SiteContent (kit.* keys). Asset URLs (kit.zipUrl,
// kit.svgShort{Dark,Light}Url, kit.svgFullDarkUrl) are also SiteContent
// and the buttons/links hide when the URL is empty.
import { computed } from "vue";
import { contentJson, contentStr, useContent } from "../lib/content";

const { values: c } = useContent();

const kicker = computed(() => contentStr("kit.kicker"));
const heading = computed(() => contentStr("kit.heading"));
const lede = computed(() => contentStr("kit.lede"));
const lockups = computed(() => contentJson<{ label: string }[]>("kit.lockups", [
  { label: "Short · on dark" },
  { label: "Short · on light" },
  { label: "Full name · on dark" },
]));
const whereH2 = computed(() => contentStr("kit.whereItGoes.h2"));
const whereBody = computed(() => contentStr("kit.whereItGoes.body"));
const doH2 = computed(() => contentStr("kit.do.h2"));
const doItems = computed(() => contentJson<string[]>("kit.do", []));
const dontH2 = computed(() => contentStr("kit.dont.h2"));
const dontItems = computed(() => contentJson<string[]>("kit.dont", []));
const example = computed(() => contentJson<{ title: string; lineup: string[]; date: string }>("kit.examplePoster", { title: "Your night", lineup: ["Lineup one", "Lineup two", "Lineup three"], date: "Sat 21 Jun · doors 22:00" }));
const blurbT = computed(() => contentStr("kit.blurb.title"));
const blurbB = computed(() => contentStr("kit.blurb.body"));
const blurbShort = computed(() => contentStr("kit.blurb.short"));
const coloursH2 = computed(() => contentStr("kit.colours.h2"));
const coloursBody = computed(() => contentStr("kit.colours.body"));
const photosH2 = computed(() => contentStr("kit.photos.h2"));

const lockupUrls = computed(() => [
  c.value["kit.svgShortDarkUrl"],
  c.value["kit.svgShortLightUrl"],
  c.value["kit.svgFullDarkUrl"],
]);
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 48px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 24px">
      <div style="display: flex; flex-direction: column; gap: 14px; max-width: 44rem">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ kicker }}</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">{{ heading }}</h1>
        <p style="margin: 0; color: #b4b8bf">{{ lede }}</p>
      </div>
      <a
        v-if="c['kit.zipUrl']"
        class="ra-btn"
        :href="c['kit.zipUrl']"
        style="text-decoration: none; background: #f2c230; color: #121214; font-weight: 600; padding: 16px 22px; text-transform: uppercase; letter-spacing: 1px"
      >Download whole kit<span v-if="c['kit.zipSize']"> · {{ c["kit.zipSize"] }}</span> .zip ↓</a>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 72px; display: flex; flex-direction: column; gap: 16px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">CREDIT LOCKUPS</div>
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 16px">
        <div
          v-for="(lock, idx) in lockups"
          :key="lock.label"
          style="border: 1px solid #2c2e34; display: flex; flex-direction: column"
        >
          <div
            :style="{
              height: '180px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              gap: '14px',
              background: idx === 1 ? '#e6e8eb' : '#121214',
            }"
          >
            <span
              v-if="idx < 2"
              :style="{
                fontSize: '14px',
                letterSpacing: '2px',
                textTransform: 'uppercase',
                color: idx === 1 ? '#3a3d44' : '#9a9ea6',
              }"
            >sound by</span>
            <span
              v-if="idx < 2"
              :style="{
                fontFamily: `'Big Shoulders Stencil Display', sans-serif`,
                fontWeight: 900,
                fontSize: '56px',
                letterSpacing: '3px',
                color: idx === 1 ? '#121214' : '#7b4fc4',
              }"
            >RDNT</span>
            <template v-else>
              <span style="font-size: 13px; letter-spacing: 2px; color: #9a9ea6; text-transform: uppercase; margin-bottom: 4px">sound by</span>
              <span style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 40px; line-height: 0.9; color: #e6e8eb; text-transform: uppercase">Rodent Acoustics</span>
            </template>
          </div>
          <div style="display: flex; justify-content: space-between; align-items: center; padding: 12px 16px; border-top: 1px solid #2c2e34; font-size: 13px">
            <span>{{ lock.label }}</span>
            <span style="display: flex; gap: 14px">
              <a v-if="lockupUrls[idx]" class="ra-link" :href="lockupUrls[idx]" target="_blank" rel="noopener">SVG</a>
              <span v-else style="color: #5a5e3a">SVG — coming soon</span>
            </span>
          </div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px; align-items: flex-start">
        <div style="flex: 1 1 280px; display: flex; justify-content: center">
          <div style="width: 280px; height: 396px; box-sizing: border-box; background: #2a1f3d; padding: 22px; display: flex; flex-direction: column; justify-content: space-between; color: #f3efe3" aria-label="Example poster showing where the credit goes">
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 46px; line-height: 0.9; text-transform: uppercase" v-html="example.title.replace(' ', '<br />')" />
            <div style="font-size: 12px; line-height: 1.5">
              <div v-for="(line, i) in example.lineup" :key="i">{{ line }}</div>
            </div>
            <div style="display: flex; flex-direction: column; gap: 10px">
              <div style="font-size: 11px">{{ example.date }}</div>
              <div style="border: 2px dashed #f2c230; padding: 8px 10px; display: flex; align-items: center; gap: 8px">
                <span style="font-size: 10px; letter-spacing: 1px; text-transform: uppercase">sound by</span>
                <span style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 24px; letter-spacing: 2px; color: #b798ee">RDNT</span>
              </div>
            </div>
          </div>
        </div>
        <div style="flex: 1 1 520px; display: flex; flex-direction: column; gap: 20px">
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.2rem, 4.6vw, 3.4rem); line-height: 1; color: #e6e8eb">{{ whereH2 }}</h2>
          <p style="margin: 0; color: #b4b8bf">{{ whereBody }}</p>
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 16px">
            <div style="border-top: 3px solid #5fbf7f; padding-top: 12px; display: flex; flex-direction: column; gap: 8px; font-size: 14px">
              <div style="font-weight: 600; color: #e6e8eb">{{ doH2 }}</div>
              <div v-for="(item, i) in doItems" :key="i">{{ item }}</div>
            </div>
            <div style="border-top: 3px solid #f2c230; padding-top: 12px; display: flex; flex-direction: column; gap: 8px; font-size: 14px">
              <div style="font-weight: 600; color: #e6e8eb">{{ dontH2 }}</div>
              <div v-for="(item, i) in dontItems" :key="i">{{ item }}</div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 1200px; margin: 0 auto; padding: 80px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 460px; display: flex; flex-direction: column; gap: 14px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ blurbT }}</div>
          <div style="border: 1px solid #3a3d44; background: #18191d; padding: 20px; font-size: 15px; color: #e6e8eb; line-height: 1.7">{{ blurbB }}</div>
          <div style="font-size: 12px; color: #7c808a">{{ blurbShort }}</div>
        </div>
        <div style="flex: 1 1 400px; display: flex; flex-direction: column; gap: 14px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ coloursH2 }}</div>
          <div style="display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px">
            <div style="display: flex; flex-direction: column; gap: 6px"><div style="height: 48px; background: #121214; border: 1px solid #3a3d44"></div><div style="font-size: 11px">#121214</div></div>
            <div style="display: flex; flex-direction: column; gap: 6px"><div style="height: 48px; background: #c9ccd1"></div><div style="font-size: 11px">#C9CCD1</div></div>
            <div style="display: flex; flex-direction: column; gap: 6px"><div style="height: 48px; background: #7b4fc4"></div><div style="font-size: 11px">#7B4FC4</div></div>
            <div style="display: flex; flex-direction: column; gap: 6px"><div style="height: 48px; background: #f2c230"></div><div style="font-size: 11px">#F2C230</div></div>
          </div>
          <div style="font-size: 13px; color: #9a9ea6">{{ coloursBody }}</div>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 16px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ photosH2 }}</div>
        <div style="height: 200px; border: 1px dashed #3a3d44; display: flex; align-items: center; justify-content: center; font-size: 13px; color: #7c808a">Photos coming soon. The admin will drop them in.</div>
      </div>
    </section>

  </main>
</template>
