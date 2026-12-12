/// <reference types="vitest/config" />
import { defineConfig, type ProxyOptions } from "vite";
import react from "@vitejs/plugin-react";

const apiTarget = process.env.MNEME_API ?? "http://localhost";
const apiOrigin = new URL(apiTarget).origin;

const backend: ProxyOptions = {
  target: apiTarget,
  changeOrigin: true,
  configure: (proxy) => {
    proxy.on("proxyReq", (req) => {
      if (req.getHeader("origin")) req.setHeader("origin", apiOrigin);
    });
  },
};

const proxy = { "/api": backend, "/auth": backend };

export default defineConfig({
  plugins: [react()],
  build: {
    assetsInlineLimit: (file) => (/\.(woff2?|ttf|otf)$/.test(file) ? false : undefined),
  },
  test: {
    include: ["src/**/*.test.ts"],
    css: { include: [/src\/styles\.css/] },
  },
  server: { port: 5173, proxy },
  preview: { proxy },
});
