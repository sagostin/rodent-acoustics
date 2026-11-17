import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vitest/config";

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      // Go API (api/cmd/server) — same-origin in prod, proxied in dev.
      "/api": "http://localhost:8080",
    },
  },
  test: {
    environment: "node",
  },
});
