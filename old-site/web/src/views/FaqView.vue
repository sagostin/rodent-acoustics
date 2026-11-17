<script setup lang="ts">
// FAQ — typed Q&A rows from /api/v1/faq. Admin can add / edit / delete /
// reorder from AdminFAQ. The generator-size (kva) and lead-time scalars
// live in SiteContent because they apply to more than one answer.
import { computed, onMounted, ref } from "vue";
import { fetchFaq, type ApiFaqItem } from "../lib/api";
import { contentStr, useContent } from "../lib/content";

useContent();
const items = ref<ApiFaqItem[] | null>(null);
onMounted(() => {
  fetchFaq()
    .then((list) => { items.value = list; })
    .catch(() => { items.value = []; });
});

const kva = computed(() => contentStr("faq.kva"));
const leadTime = computed(() => contentStr("faq.leadTime"));
// Substitute {kva} and {leadTime} placeholders inside admin-edited answers.
const sub = (s: string) => s.replace(/\{kva\}/g, kva.value).replace(/\{leadTime\}/g, leadTime.value);
</script>

<template>
  <main id="main">
    <div style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 88px; display: flex; flex-wrap: wrap; gap: 56px">
      <section style="flex: 1 1 320px; display: flex; flex-direction: column; gap: 14px">
        <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">FOR PROMOTERS</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 8vw, 6rem); line-height: 0.88; color: #e6e8eb">ASKED BEFORE</h1>
        <p style="margin: 0; color: #b4b8bf">The stuff everyone DMs about. Didn't find yours?</p>
        <RouterLink class="ra-link" to="/#book" style="color: #f2c230">Ask the burrow →</RouterLink>
      </section>

      <section style="flex: 2 1 600px; border-top: 1px solid #2c2e34">
        <template v-if="items && items.length">
          <details
            v-for="i in items"
            :key="i.id"
            class="ra-q"
            :open="i.open"
          >
            <summary><span style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.7rem; line-height: 1.1; text-transform: uppercase">{{ i.question }}</span><svg class="ra-plus" width="22" height="22" viewBox="0 0 22 22" aria-hidden="true"><path d="M11 2 V20 M2 11 H20" stroke="currentColor" stroke-width="3"></path></svg></summary>
            <div style="padding: 0 4px 24px; max-width: 46rem; color: #b4b8bf" v-html="sub(i.answer).replace(/\n/g, '<br/>')" />
          </details>
        </template>
        <p v-else-if="items && items.length === 0" style="padding: 24px 4px; color: #7c808a">No FAQ items yet. Add them in Admin → FAQ.</p>
        <p v-else style="padding: 24px 4px; color: #7c808a">Loading…</p>
      </section>
    </div>
  </main>
</template>
