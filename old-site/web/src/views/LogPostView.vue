<script setup lang="ts">
// Single build-log post. GET /api/v1/log/{slug} returns 404 for drafts and
// for missing slugs, so the page falls back to NotFoundView via the router.
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { fetchLogPost, type ApiLogPost } from "../lib/api";

const route = useRoute();
const router = useRouter();
const post = ref<ApiLogPost | null>(null);
const error = ref<string | null>(null);

async function load(slug: string) {
  post.value = null;
  error.value = null;
  try {
    post.value = await fetchLogPost(slug);
  } catch (e) {
    error.value = e instanceof Error ? e.message : "load failed";
  }
}

onMounted(() => load(String(route.params.slug)));
watch(
  () => route.params.slug,
  (s) => {
    if (s) load(String(s));
  },
);

const date = computed(() => {
  if (!post.value?.publishedAt) return "";
  const d = new Date(post.value.publishedAt);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleDateString("en-CA", { day: "numeric", month: "long", year: "numeric" });
});

function onBack() {
  if (window.history.length > 1) router.back();
  else router.push("/log");
}
</script>

<template>
  <main id="main">
    <article v-if="post" style="max-width: 720px; margin: 0 auto; padding: 64px 24px 96px; display: flex; flex-direction: column; gap: 18px">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">BUILD LOG · {{ post.number }}</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.6rem, 6vw, 4.2rem); line-height: 0.95; color: #e6e8eb">{{ post.title }}</h1>
      <div v-if="date" style="font-size: 13px; color: #9a9ea6">Published {{ date }}</div>
      <p v-if="post.summary" style="margin: 0; font-size: 1.1rem; color: #c9ccd1; border-left: 3px solid #f2c230; padding: 4px 0 4px 14px">{{ post.summary }}</p>
      <div v-if="post.body" style="font-size: 1rem; line-height: 1.65; color: #c9ccd1; white-space: pre-wrap">{{ post.body }}</div>
      <div v-else style="font-size: 1rem; color: #7c808a; font-style: italic">Body not written yet.</div>
      <div style="border-top: 1px solid #2c2e34; padding-top: 18px; font-size: 13px">
        <RouterLink class="ra-link" to="/log">← All build-log posts</RouterLink>
      </div>
    </article>
    <section v-else style="max-width: 720px; margin: 0 auto; padding: 96px 24px; display: flex; flex-direction: column; gap: 14px; align-items: flex-start">
      <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">404 / BUILD LOG</div>
      <h1 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.6rem, 6vw, 4.2rem); line-height: 0.95; color: #e6e8eb">No such post.</h1>
      <p style="margin: 0; color: #9a9ea6">
        Drafts are kept in the burrow until they ship.
      </p>
      <button class="ra-btn" type="button" style="background: transparent; border: 2px solid #c9ccd1; color: #e6e8eb; padding: 12px 18px; text-transform: uppercase; letter-spacing: 1px; cursor: pointer" @click="onBack">
        ← Back
      </button>
    </section>
  </main>
</template>
