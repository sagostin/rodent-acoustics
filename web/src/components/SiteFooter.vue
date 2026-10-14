<script setup lang="ts">
// Shared site footer, ported from initial/public. The full footer (4 nav
// columns + giant RDNT watermark) is used on most pages; the compact 3-line
// footer is used on /scan and /b/<box-id>.
// The "The rig" column's model links are generated from the live register
// (admin-controlled via /admin/models — showInRig toggles the link); the
// seed register stands in until the API answers.
import { computed } from "vue";
import { useRegister } from "../lib/register";

withDefaults(defineProps<{ compact?: boolean }>(), { compact: false });

const { models } = useRegister();

const modelLinks = computed(() =>
  models.value
    .filter((m) => m.showInRig !== false && m.status !== "retired")
    .sort((a, b) => a.series.localeCompare(b.series) || a.sort - b.sort || a.slug.localeCompare(b.slug))
    .map((m) => ({ label: m.name, to: `/m/${m.slug}` })),
);

const columns = computed(() => [
  {
    label: "The rig",
    links: [
      { label: "Series M · A · B", to: "/#rig" },
      ...modelLinks.value,
      { label: "Stack configs", to: "/stacks" },
      { label: "Scan a box", to: "/scan" },
      { label: "Production register", to: "/coi" },
    ],
  },
  {
    label: "Data",
    links: [
      { label: "Open data", to: "/#data" },
      { label: "Methodology", to: "/method" },
      { label: "Service log", to: "/service" },
      { label: "Wear fund", to: "/fund" },
      { label: "Build log", to: "/log" },
    ],
  },
  {
    label: "Promoters",
    links: [
      { label: "Book the rig", to: "/#book" },
      { label: "Booking terms", to: "/terms" },
      { label: "Promoter kit", to: "/kit" },
      { label: "FAQ", to: "/faq" },
    ],
  },
  {
    label: "The burrow",
    links: [
      { label: "About", to: "/about" },
      { label: "Join the burrow", to: "/crew" },
      { label: "Ear care", to: "/ear-care" },
      { label: "Privacy", to: "/privacy" },
      { label: "Found a box?", to: "/found" },
    ],
  },
]);
</script>

<template>
  <!-- Compact variant: /scan, /b/<box-id> -->
  <footer
    v-if="compact"
    style="max-width: 640px; margin: 0 auto; padding: 18px 20px 28px; border-top: 1px solid #2c2e34; font-size: 12px; color: #7c808a; display: flex; flex-direction: column; gap: 4px"
  >
    <div>Unlicensed reproduction. Fully licensed rodents.</div>
    <div>
      Found this box somewhere it shouldn't be?
      <a href="mailto:found@rodentacoustics.ca">found@rodentacoustics.ca</a>
    </div>
    <div>
      <RouterLink class="ra-link" to="/ear-care">Ear care</RouterLink> ·
      <RouterLink class="ra-link" to="/privacy">Privacy</RouterLink> ·
      <RouterLink class="ra-link" to="/">Rodent Acoustics</RouterLink>
    </div>
  </footer>

  <!-- Full variant -->
  <footer v-else style="border-top: 1px solid #2c2e34; overflow: hidden">
    <div style="max-width: 1200px; margin: 0 auto; padding: 56px 24px 0; display: flex; flex-direction: column; gap: 40px">
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 32px; font-size: 14px">
        <nav
          v-for="col in columns"
          :key="col.label"
          :aria-label="col.label"
          style="display: flex; flex-direction: column; gap: 8px"
        >
          <div style="font-size: 11px; letter-spacing: 3px; color: #7c808a; text-transform: uppercase; margin-bottom: 4px">
            {{ col.label }}
          </div>
          <RouterLink
            v-for="l in col.links"
            :key="l.label"
            class="ra-link"
            :to="l.to"
            style="text-decoration: none; padding: 2px 0"
            >{{ l.label }}</RouterLink
          >
        </nav>
      </div>
      <div style="display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px; font-size: 12px; color: #7c808a; border-top: 1px solid #2c2e34; padding-top: 18px">
        <span>Rodent Acoustics · Kelowna, BC · Est. 2026</span>
        <span>Unlicensed reproductions. Fully licensed rodents.</span>
      </div>
      <div
        aria-hidden="true"
        style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(6rem, 24vw, 20rem); line-height: 0.8; letter-spacing: 6px; color: #1c1d22; margin-bottom: -0.12em"
      >
        RDNT
      </div>
    </div>
  </footer>
</template>
