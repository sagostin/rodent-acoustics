// Single-admin session state. The router guard calls ensureSession() before
// entering /admin/*; views call login/logout. The cookie is HttpOnly, so the
// only source of truth is /api/v1/auth/me.
import { ref } from "vue";

export interface AdminUser {
  email: string;
}

const user = ref<AdminUser | null>(null);
let checked = false;

async function me(): Promise<AdminUser | null> {
  try {
    const res = await fetch("/api/v1/auth/me", { headers: { Accept: "application/json" } });
    if (!res.ok) return null;
    return (await res.json()) as AdminUser;
  } catch {
    return null;
  }
}

/** ensureSession resolves the current admin once per page load (cached). */
export async function ensureSession(): Promise<AdminUser | null> {
  if (!checked) {
    user.value = await me();
    checked = true;
  }
  return user.value;
}

export async function login(email: string, password: string): Promise<void> {
  const res = await fetch("/api/v1/auth/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, password }),
  });
  if (!res.ok) throw new Error("invalid credentials");
  checked = false;
  await ensureSession();
}

export async function logout(): Promise<void> {
  await fetch("/api/v1/auth/logout", { method: "POST" });
  user.value = null;
  checked = true;
}

export function useAuth() {
  return { user, ensureSession, login, logout };
}
