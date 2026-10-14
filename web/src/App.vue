<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import SiteHeader from "./components/SiteHeader.vue";
import SiteFooter from "./components/SiteFooter.vue";
import WipGate from "./components/WipGate.vue";

// Each route declares its chrome in meta: "full" (default), "compact"
// (/scan, /b/*), or "none" (print-oriented pages like /coi/:serial).
const route = useRoute();
const chrome = computed(() => (route.meta.chrome as string | undefined) ?? "full");
const active = computed(() => (route.meta.active as "" | "rig" | "data" | undefined) ?? "");
</script>

<template>
  <a class="ra-skip" href="#main">Skip to content</a>
  <SiteHeader v-if="chrome !== 'none'" :compact="chrome === 'compact'" :active="active" />
  <RouterView />
  <SiteFooter v-if="chrome !== 'none'" :compact="chrome === 'compact'" />
  <!-- Under-construction splash: full-chrome pages only, so QR scans
       (/b/<box-id>, /scan), print pages and /admin never hit the wall. -->
  <WipGate v-if="chrome === 'full'" />
</template>
