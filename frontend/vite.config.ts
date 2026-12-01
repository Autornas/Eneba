import { readFileSync } from "node:fs";
import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// The security headers Vercel sends in production (vercel.json). `vite preview` sends the same
// ones, so the production build can be checked locally (CSP reports appear in the console).
// Not applied to `vite dev`: the dev server injects inline scripts for hot reload.
function productionHeaders(): Record<string, string> {
  const config = JSON.parse(readFileSync(new URL("./vercel.json", import.meta.url), "utf8")) as {
    headers?: { source: string; headers: { key: string; value: string }[] }[];
  };
  const all = config.headers?.find((h) => h.source === "/(.*)")?.headers ?? [];
  return Object.fromEntries(all.map((h) => [h.key, h.value]));
}

// In dev, /api is proxied to the Go server so the browser only ever talks to one origin.
// In production, frontend/vercel.json does the same rewrite to Render.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const proxy = {
    "/api": {
      target: env.API_PROXY_TARGET || "http://localhost:8080",
      changeOrigin: true,
    },
  };
  return {
    plugins: [react(), tailwindcss()],
    server: { port: 5173, proxy },
    preview: { port: 4173, proxy, headers: productionHeaders() },
  };
});
