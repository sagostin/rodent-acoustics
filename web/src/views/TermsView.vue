<script setup lang="ts">
// Booking terms — every section reads from SiteContent (terms.* keys).
// Cost & cancellation also pulls three scalars (terms.cost.community,
// terms.cost.ticketed, terms.cancelDays) for inline interpolation.
// The Agreement PDF link reads from terms.agreementPdfUrl; the file
// itself is uploaded via /admin/files.
import { computed } from "vue";
import { contentJson, contentStr, useContent } from "../lib/content";

useContent();

interface ShortItem { lead: string; body: string }
interface Article { title: string; body: string }

const kicker = computed(() => contentStr("terms.kicker"));
const heading = computed(() => contentStr("terms.heading"));
const lede = computed(() => contentStr("terms.lede"));
const shortH2 = computed(() => contentStr("terms.shortVersion.h2"));
const shortItems = computed(() => contentJson<ShortItem[]>("terms.shortVersion", []));
const articles = computed(() => contentJson<Article[]>("terms.articles", []));
const pdfUrl = computed(() => contentStr("terms.agreementPdfUrl"));
const pdfLabel = computed(() => contentStr("terms.agreementPdfLabel"));
const footerNote = computed(() => contentStr("terms.footerNote"));
const costCommunity = computed(() => contentStr("terms.cost.community"));
const costTicketed = computed(() => contentStr("terms.cost.ticketed"));
const cancelDays = computed(() => contentStr("terms.cancelDays"));
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 40px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 24px">
      <div style="display: flex; flex-direction: column; gap: 14px; max-width: 44rem">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ kicker }}</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">{{ heading }}</h1>
        <p style="margin: 0; color: #b4b8bf">{{ lede }}</p>
      </div>
      <a
        v-if="pdfUrl"
        class="ra-btn"
        :href="pdfUrl"
        target="_blank"
        rel="noopener"
        style="text-decoration: none; border: 2px solid #c9ccd1; padding: 13px 18px; text-transform: uppercase; letter-spacing: 1px"
      >{{ pdfLabel }}</a>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 64px">
      <div style="border: 2px solid #f2c230; padding: 28px; display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 20px">
        <div style="grid-column: 1 / -1; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #f2c230">{{ shortH2 }}</div>
        <div v-for="(s, idx) in shortItems" :key="idx" style="font-size: 14px">
          <span style="color: #e6e8eb; font-weight: 600">{{ s.lead }}</span> {{ s.body }}
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34">
      <div style="max-width: 820px; margin: 0 auto; padding: 72px 24px; display: flex; flex-direction: column; gap: 40px">

        <article v-for="(a, idx) in articles" :key="idx" style="display: flex; gap: 20px">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2.4rem; line-height: 1; color: #7b4fc4; flex: none; width: 56px">{{ String(idx + 1).padStart(2, "0") }}</div>
          <div style="display: flex; flex-direction: column; gap: 8px">
            <h2 style="margin: 0; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1.1; color: #e6e8eb; text-transform: uppercase">{{ a.title }}</h2>
            <p style="margin: 0; color: #b4b8bf">
              <template v-if="a.title.toLowerCase().includes('cost & cancellation') || a.title.toLowerCase().includes('cost and cancellation')">
                Community and free nights: a wear fund contribution of <strong>{{ costCommunity }}</strong>. Ticketed nights: <strong>{{ costTicketed }}</strong>. Cancel more than <strong>{{ cancelDays }} days</strong> out and there's nothing to pay. Inside that, the deposit is non-refundable. Cancelled for weather on the night: no charge.
              </template>
              <template v-else>{{ a.body }}</template>
            </p>
          </div>
        </article>

      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 56px 24px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 20px">
        <div style="font-size: 13px; color: #7c808a; max-width: 40rem">{{ footerNote }}</div>
        <RouterLink class="ra-btn" to="/#book" style="text-decoration: none; background: #f2c230; color: #121214; font-weight: 600; padding: 14px 20px; text-transform: uppercase; letter-spacing: 1px">Sounds fair, book it</RouterLink>
      </div>
    </section>

  </main>
</template>
