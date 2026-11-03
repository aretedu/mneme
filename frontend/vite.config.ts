import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The Go API has no CORS, so the dev server proxies /api to it.
const apiTarget = process.env.MNEME_API ?? "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: { "/api": { target: apiTarget, changeOrigin: true } },
  },
  preview: {
    proxy: { "/api": { target: apiTarget, changeOrigin: true } },
  },
});
