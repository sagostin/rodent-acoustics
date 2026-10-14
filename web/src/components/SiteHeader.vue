<script setup lang="ts">
// Shared site header, ported from initial/public. Two variants exist in the
// static site: the full nav (home + most pages) and the compact bar used on
// /scan and /b/<box-id>. `active` marks the current section (a link key).
export type NavKey = "" | "rig" | "stacks" | "scan" | "log" | "data" | "about";

withDefaults(defineProps<{ compact?: boolean; active?: NavKey }>(), {
  compact: false,
  active: "",
});

const links = [
  { key: "rig", label: "Rig", to: "/#rig" },
  { key: "stacks", label: "Stacks", to: "/stacks" },
  { key: "scan", label: "Scan", to: "/scan" },
  { key: "log", label: "Log", to: "/log" },
  { key: "data", label: "Data", to: "/method" },
  { key: "about", label: "About", to: "/about" },
];
</script>

<template>
  <header class="ra-header">
    <!-- Compact variant: /scan, /b/<box-id> -->
    <nav
      v-if="compact"
      aria-label="Main"
      style="max-width: 640px; margin: 0 auto; padding: 8px 20px; display: flex; justify-content: space-between; align-items: center"
    >
      <RouterLink
        to="/"
        aria-label="Rodent Acoustics home"
        style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 26px; letter-spacing: 2px; color: #7b4fc4; text-decoration: none; padding: 6px 0"
        >RDNT</RouterLink
      >
      <div style="display: flex; gap: 18px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase">
        <RouterLink class="ra-link" to="/scan" style="padding: 12px 0">Scan</RouterLink>
        <RouterLink class="ra-link" to="/#rig" style="padding: 12px 0">All boxes</RouterLink>
      </div>
    </nav>

    <!-- Full variant -->
    <nav
      v-else
      aria-label="Main"
      style="max-width: 1200px; margin: 0 auto; padding: 10px 24px; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 24px"
    >
      <RouterLink
        to="/"
        aria-label="Rodent Acoustics home"
        style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 30px; line-height: 1; letter-spacing: 2px; color: #7b4fc4; text-decoration: none; padding: 6px 0"
        >RDNT</RouterLink
      >
      <div style="display: flex; flex-wrap: wrap; align-items: center; gap: 2px 22px; font-size: 13px; letter-spacing: 1px; text-transform: uppercase">
        <RouterLink
          v-for="l in links"
          :key="l.key"
          class="ra-link"
          :to="l.to"
          :aria-current="active === l.key ? 'page' : undefined"
          :style="{
            textDecoration: 'none',
            padding: '11px 0',
            color: active === l.key ? '#f2c230' : '#c9ccd1',
            borderBottom: active === l.key ? '2px solid #f2c230' : '2px solid transparent',
          }"
          >{{ l.label }}</RouterLink
        >
        <RouterLink
          class="ra-btn"
          to="/#book"
          style="text-decoration: none; color: #121214; background: #f2c230; font-weight: 600; padding: 10px 16px; margin-left: 4px"
          >Book the rig</RouterLink
        >
      </div>
    </nav>
  </header>
</template>
