<script setup lang="ts">
// Found a box? / 404 fallback. The 404-specific copy (heading + lede) is
// admin-editable so a real "we're down" message can be swapped in; the
// "found one of our boxes somewhere odd?" callout at the bottom is also
// editable. The decorative wobble SVG is part of the visual identity.
import { computed } from "vue";
import { contentStr, useContent } from "../lib/content";

useContent();
const heading = computed(() => contentStr("found.heading"));
const lede = computed(() => contentStr("found.lede"));
const calloutTitle = computed(() => contentStr("found.callout.title"));
const calloutBody = computed(() => contentStr("found.callout.body"));
const email = computed(() => contentStr("found.email"));
const mailto = computed(() => `mailto:${email.value}`);
</script>

<template>
  <main id="main">
    <section style="max-width: 1200px; margin: 0 auto; padding: 96px 24px; display: flex; flex-wrap: wrap; align-items: center; gap: 56px">
      <svg width="260" height="260" viewBox="0 0 300 300" aria-hidden="true" style="flex: none; max-width: 100%; height: auto">
        <g class="ra-wobble">
          <path d="M150 8 A142 142 0 1 1 30 74" fill="none" stroke="#c9ccd1" stroke-width="6"></path>
          <path d="M150 28 A122 122 0 1 1 46 86" fill="none" stroke="#c9ccd1" stroke-width="6"></path>
          <g stroke="#c9ccd1" stroke-width="5">
            <line x1="150" y1="272" x2="150" y2="292"></line><line x1="272" y1="150" x2="292" y2="150"></line>
            <line x1="236.3" y1="236.3" x2="250.4" y2="250.4"></line><line x1="250.4" y1="49.6" x2="236.3" y2="63.7"></line>
            <line x1="63.7" y1="236.3" x2="49.6" y2="250.4"></line><line x1="8" y1="150" x2="28" y2="150"></line>
          </g>
          <line x1="44" y1="60" x2="22" y2="44" stroke="#f2c230" stroke-width="5"></line>
          <line x1="56" y1="78" x2="40" y2="96" stroke="#f2c230" stroke-width="5"></line>
        </g>
        <circle cx="150" cy="150" r="42" fill="#7b4fc4"></circle>
      </svg>
      <div style="flex: 1 1 480px; display: flex; flex-direction: column; gap: 18px">
        <div style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(6rem, 16vw, 12rem); line-height: 0.8; color: #e6e8eb">404</div>
        <h1 style="margin: 0; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: clamp(2rem, 4vw, 3rem); line-height: 1.05; text-transform: uppercase; color: #e6e8eb">{{ heading }}</h1>
        <p style="margin: 0; max-width: 34rem; color: #9a9ea6">{{ lede }}</p>
        <div style="display: flex; flex-wrap: wrap; gap: 12px">
          <RouterLink class="ra-btn" to="/scan" style="text-decoration: none; background: #f2c230; color: #121214; font-weight: 600; padding: 14px 20px; text-transform: uppercase; letter-spacing: 1px">Check a serial</RouterLink>
          <RouterLink class="ra-btn" to="/coi" style="text-decoration: none; border: 2px solid #c9ccd1; padding: 12px 18px; text-transform: uppercase; letter-spacing: 1px">Production register</RouterLink>
          <RouterLink class="ra-btn" to="/" style="text-decoration: none; border: 2px solid #3a3d44; padding: 12px 18px; text-transform: uppercase; letter-spacing: 1px">Home</RouterLink>
        </div>
      </div>
    </section>

    <section style="border-top: 1px solid #2c2e34; background: #18191d">
      <div style="max-width: 1200px; margin: 0 auto; padding: 56px 24px; display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 24px">
        <div style="display: flex; flex-direction: column; gap: 6px; max-width: 40rem">
          <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.8rem; line-height: 1; color: #e6e8eb">{{ calloutTitle }}</div>
          <div style="font-size: 14px; color: #9a9ea6">{{ calloutBody }}</div>
        </div>
        <a class="ra-btn" :href="mailto" style="text-decoration: none; background: #e6e8eb; color: #121214; font-weight: 600; padding: 14px 20px; text-transform: uppercase; letter-spacing: 1px">Report a box</a>
      </div>
    </section>

  </main>
</template>
