import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { loadEnv, type Plugin } from "vite";
import { defineConfig } from "vitest/config";

// Temporary: answers GET /v1/config until the server's getConfig lands; deleted in L4B-13.
const devConfig = (env: Record<string, string>): Plugin => ({
  name: "snipple-dev-config",
  configureServer(server) {
    if (env.SNIPPLE_DEV_CONFIG !== "1") return;
    server.middlewares.use("/v1/config", (req, res, next) => {
      if (req.method !== "GET") return next();
      const body = {
        supabase_url: env.API_URL,
        supabase_anon_key: env.ANON_KEY,
        telegram_bot_username: env.SNIPPLE_DEV_TELEGRAM_BOT?.length
          ? env.SNIPPLE_DEV_TELEGRAM_BOT
          : undefined,
        web_app_url: "http://localhost:5173",
        billing_enabled: false,
        upgrade_enabled: false,
        push_enabled: false,
        play_url: "",
        mcp_url: "http://localhost:8080/mcp",
        version: "dev",
      };
      res.setHeader("content-type", "application/json");
      res.end(JSON.stringify(body));
    });
  },
});

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, ".", ["SNIPPLE_", "API_URL", "ANON_KEY"]);
  const api = env.SNIPPLE_API ?? "http://localhost:8080";
  return {
    plugins: [
      devConfig(env),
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
