<script setup lang="ts">
// Work-in-progress splash — full-screen overlay shown once per browser on
// full-chrome pages while the site.mode SiteContent key is "wip". App.vue
// only renders it when chrome === "full", so QR-scan routes (/b/<box-id>,
// /scan), print pages and the admin portal never see it. Dismissal is
// remembered in localStorage (no cookies — the privacy page's claim holds).
// Copy comes from the site.wip.* SiteContent keys, flippable without a
// redeploy from /admin/content. The seed is "wip", so the splash paints
// immediately and only drops if the live API says "live".
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { contentStr, useContent } from "../lib/content";
import { WIP_DISMISS_KEY, shouldShowGate } from "../lib/wip";

useContent();

function readDismissed(): boolean {
  try {
    return localStorage.getItem(WIP_DISMISS_KEY) === "1";
  } catch {
    return false; // storage blocked — show the gate, just don't persist
  }
}

const dismissed = ref(readDismissed());
const show = computed(() => shouldShowGate(contentStr("site.mode"), dismissed.value));

const enterBtn = ref<HTMLButtonElement | null>(null);

function dismiss() {
  dismissed.value = true;
  try {
    localStorage.setItem(WIP_DISMISS_KEY, "1");
  } catch {
    // Non-persistent dismissal is fine — splash returns next visit.
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === "Escape") dismiss();
}

watch(
  show,
  async (v) => {
    if (v) {
      window.addEventListener("keydown", onKeydown);
      await nextTick();
      enterBtn.value?.focus(); // keyboard visitors land on the way in
    } else {
      window.removeEventListener("keydown", onKeydown);
    }
  },
  { immediate: true },
);

onBeforeUnmount(() => window.removeEventListener("keydown", onKeydown));
</script>

<template>
  <div v-if="show" class="wip-gate" role="dialog" aria-modal="true" aria-labelledby="wip-heading">
    <div class="wip-panel ra-rise">
      <p class="wip-kicker">RDNT · Work in progress</p>
      <h1 id="wip-heading" class="wip-heading">{{ contentStr("site.wip.heading") }}</h1>
      <p class="wip-body">{{ contentStr("site.wip.body") }}</p>
      <button ref="enterBtn" class="ra-btn wip-btn" type="button" @click="dismiss">
        {{ contentStr("site.wip.button") }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.wip-gate {
  position: fixed;
  inset: 0;
  z-index: 50; /* above the sticky header (10), below the skip link (100) */
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(18, 18, 20, 0.97);
  -webkit-backdrop-filter: blur(6px);
  backdrop-filter: blur(6px);
}
.wip-panel {
  max-width: 560px;
  width: 100%;
  border: 1px solid #2c2e34;
  background: #121214;
  padding: 40px 36px 36px;
  text-align: center;
}
.wip-kicker {
  margin: 0 0 14px;
  font-size: 11px;
  letter-spacing: 2px;
  text-transform: uppercase;
  color: #f2c230;
}
.wip-heading {
  margin: 0 0 16px;
  font-family: "Big Shoulders Stencil Display", sans-serif;
  font-weight: 900;
  font-size: clamp(44px, 9vw, 72px);
  line-height: 0.95;
  letter-spacing: 1px;
  text-transform: uppercase;
  color: #7b4fc4;
}
.wip-body {
  margin: 0 auto 26px;
  max-width: 42ch;
  font-size: 15px;
  color: #c9ccd1;
}
.wip-btn {
  background: #f2c230;
  color: #121214;
  border: 0;
  font-weight: 600;
  padding: 12px 22px;
  text-transform: uppercase;
  letter-spacing: 1px;
  cursor: pointer;
}
@media (prefers-reduced-motion: reduce) {
  .wip-panel { animation: none; }
}
</style>
