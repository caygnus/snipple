import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { loadEnv } from "vite";
import { defineConfig } from "vitest/config";

export default defineConfig(({ mode }) => {
  const api =
    loadEnv(mode, ".", "SNIPPLE_").SNIPPLE_API ?? "http://localhost:8080";
  return {
    plugins: [
      tailwindcss(),
      sveltekit({
        preprocess: vitePreprocess(),
        adapter: adapter({ fallback: "index.html" }),
      }),
    ],
    server: {
      port: 5173,
      strictPort: true,
      proxy: { "/v1": api, "/healthz": api },
    },
    test: { include: ["src/**/*.test.ts"], environment: "node" },
  };
});
