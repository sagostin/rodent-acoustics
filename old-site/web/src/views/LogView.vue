<script setup lang="ts">
// Public build log — list of published LOG/### posts, newest first.
// GET /api/v1/log → array. The list shows real posts only; an empty
// state is honest ("Nothing published yet"), the in-flight state is
// just "Loading…".
import { onMounted, ref } from "vue";
import { fetchLog, type ApiLogPost } from "../lib/api";

const posts = ref<ApiLogPost[] | null>(null);
onMounted(() => {
  fetchLog()
    .then((list) => { posts.value = list; })
    .catch(() => { posts.value = []; });
});

function fmtDate(iso: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleDateString("en-CA", { day: "numeric", month: "short", year: "numeric" });
}
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 72px 24px 32px; display: flex; flex-direction: column; gap: 14px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">03 / BUILD LOG</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(3.4rem, 9vw, 7rem); line-height: 0.88; color: #e6e8eb">BUILD LOG</h1>
      <p style="margin: 0; max-width: 40rem; color: #b4b8bf">
        What got built, what got measured, and what got fixed. Everything in the rig, written down so it can be argued with.
      </p>
    </section>

    <section style="max-width: 1200px; margin: 0 auto; padding: 0 24px 96px">
      <div v-if="posts && posts.length" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 16px">
        <RouterLink
          v-for="p in posts"
          :key="p.slug"
          class="ra-card"
          :to="`/log/${p.slug}`"
          style="text-decoration: none; border: 1px solid #2c2e34; padding: 24px; display: flex; flex-direction: column; gap: 12px"
        >
          <div style="display: flex; justify-content: space-between; font-size: 12px; letter-spacing: 2px; color: #7c808a">
            <span>{{ p.number }}</span><span>{{ fmtDate(p.publishedAt) }}</span>
          </div>
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.9rem; line-height: 1.05; color: #e6e8eb">{{ p.title }}</div>
          <div style="font-size: 14px; color: #9a9ea6">{{ p.summary }}</div>
          <div style="font-size: 12px; color: #f2c230; margin-top: auto">Read →</div>
        </RouterLink>
      </div>
      <div v-else-if="posts" style="border: 1px solid #2c2e34; padding: 32px; color: #9a9ea6; font-size: 14px">
        Nothing published yet. Check back after the next gig.
      </div>
      <p v-else style="color: #7c808a; font-size: 14px">Loading…</p>
    </section>
  </main>
</template>
