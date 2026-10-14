<script setup lang="ts">
// Burrow login — single admin account (see api/internal/auth).
import { reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useAuth } from "../../lib/auth";

const { login } = useAuth();
const router = useRouter();
const route = useRoute();
const form = reactive({ email: "", password: "" });
const state = ref<"idle" | "sending" | "error">("idle");

async function submit() {
  if (state.value === "sending") return;
  state.value = "sending";
  try {
    await login(form.email.trim(), form.password);
    const next = typeof route.query.next === "string" && route.query.next.startsWith("/admin")
      ? route.query.next
      : "/admin";
    router.replace(next);
  } catch {
    state.value = "error";
  }
}
</script>

<template>
  <main id="main" style="min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 40px 20px">
    <form class="ra-rise" style="width: 100%; max-width: 400px; display: flex; flex-direction: column; gap: 18px; border: 1px solid #2c2e34; padding: 32px" @submit.prevent="submit" @input="state = 'idle'">
      <div>
        <div style="font-size: 11px; letter-spacing: 2px; text-transform: uppercase; color: #f2c230">Burrow admin</div>
        <h1 style="margin: 6px 0 0; font-size: 22px; font-weight: 600; color: #e6e8eb">Sign in</h1>
      </div>
      <label class="adm-label">Email<input v-model="form.email" required type="email" name="email" autocomplete="username" class="adm-input" /></label>
      <label class="adm-label">Password<input v-model="form.password" required type="password" name="password" autocomplete="current-password" class="adm-input" /></label>
      <button class="adm-btn" type="submit" :disabled="state === 'sending'">
        {{ state === "sending" ? "Checking…" : "Enter the burrow" }}
      </button>
      <div v-if="state === 'error'" aria-live="polite" class="adm-note">Wrong email or password.</div>
      <RouterLink to="/" style="font-size: 13px; color: #9a9ea6">← Back to the site</RouterLink>
    </form>
  </main>
</template>
