<script setup lang="ts">
// Admin chrome: slim header with section nav + logout. The route guard has
// already verified the session before this renders.
import { useRouter } from "vue-router";
import { useAuth } from "../../lib/auth";

const { user, logout } = useAuth();
const router = useRouter();

const sections = [
  { to: "/admin/bookings", label: "Bookings" },
  { to: "/admin/units", label: "Units" },
  { to: "/admin/models", label: "Models" },
  { to: "/admin/service", label: "Service" },
  { to: "/admin/fund", label: "Fund" },
  { to: "/admin/log", label: "Log" },
  { to: "/admin/stacks", label: "Stacks" },
  { to: "/admin/content", label: "Content" },
  { to: "/admin/faq", label: "FAQ" },
  { to: "/admin/files", label: "Files" },
];

async function signOut() {
  await logout();
  router.replace("/admin/login");
}
</script>

<template>
  <div style="min-height: 100vh; display: flex; flex-direction: column">
    <header style="position: sticky; top: 0; z-index: 10; background: rgba(18, 18, 20, 0.94); backdrop-filter: blur(8px); border-bottom: 1px solid #2c2e34">
      <div style="max-width: 1100px; margin: 0 auto; padding: 0 20px; display: flex; align-items: center; gap: 20px; height: 52px; flex-wrap: wrap">
        <span style="font-size: 11px; letter-spacing: 2px; text-transform: uppercase; color: #f2c230; flex: none">Burrow admin</span>
        <nav aria-label="Admin sections" style="display: flex; gap: 4px; flex: 1 1 auto; flex-wrap: wrap">
          <RouterLink
            v-for="s in sections" :key="s.to" :to="s.to"
            style="font-size: 13px; text-decoration: none; padding: 6px 10px; color: #9a9ea6"
            active-class="adm-nav-active"
          >{{ s.label }}</RouterLink>
        </nav>
        <span style="font-size: 12px; color: #6b6f76; flex: none">{{ user?.email }}</span>
        <button type="button" class="adm-btn adm-btn-ghost" style="padding: 6px 12px; font-size: 12px" @click="signOut">Log out</button>
      </div>
    </header>
    <main id="main" style="flex: 1 1 auto; max-width: 1100px; width: 100%; margin: 0 auto; padding: 32px 20px 64px">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.adm-nav-active {
  color: #f2c230 !important;
  box-shadow: inset 0 -2px 0 #f2c230;
}
</style>
