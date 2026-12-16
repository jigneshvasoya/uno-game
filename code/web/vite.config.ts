/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// During development Vite serves the client and passes /api and /healthz to
// the Go server (DES-001, Building the client). The build goes to dist/,
// which the Go program embeds when built with the "client" tag.
const api = process.env.API_URL ?? "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  build: { outDir: "dist", emptyOutDir: true },
  test: { environment: "jsdom", include: ["src/**/*.test.{ts,tsx}"] },
  server: {
    proxy: {
      "/api": api,
      "/healthz": api,
    },
  },
});
