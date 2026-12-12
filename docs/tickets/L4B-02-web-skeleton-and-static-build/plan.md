# L4B-02: Web skeleton and static build Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Web skeleton and static build

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-02: Web skeleton and static build

Depends on: A-GATE · Blocks: L4B-03, L4B-13 · Parallel with: none · Size: 1 h · Features: none

**Files**
- Replace: A-01's placeholder `apps/web/package.json` (its stub `build` script goes; delete any other placeholder file A-01 created under `apps/web`, such as the script that wrote the stub `build/index.html`).
- Create: `apps/web/package.json` (name `web`; `imports` `#lib/*` → `./src/lib/*`, `#modules/*` → `./src/modules/*`; deps `@snipple/api-client`, `@snipple/ui` (`workspace:*`), `@supabase/supabase-js` 2.120.0, `@tanstack/svelte-query` 6.4.10, `@lucide/svelte` 1.91.0, `posthog-js` 1.458.9; devDeps `@sveltejs/kit` 3.5.2, `@sveltejs/adapter-static` 4.0.1, `@sveltejs/vite-plugin-svelte` 7.3.3, `@tailwindcss/vite` + `tailwindcss` 4.3.5, `svelte` 5.60.2, `svelte-check` 4.8.0, `typescript`, `vite` 8.4.2, `vitest` 5.1.2; scripts `prepare` = `svelte-kit sync`, `dev` = `vite dev`, `build` = `vite build`, `preview` = `vite preview --port 5173 --strictPort`, `check-types` = `svelte-kit sync && svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`, `test` = `vitest run`), `apps/web/tsconfig.json`, `apps/web/vite.config.ts`, `apps/web/src/app.html`, `apps/web/src/styles/globals.css`, `apps/web/src/routes/+layout.ts`, `apps/web/src/routes/+layout.svelte`, `apps/web/src/routes/(public)/+layout.ts`, `apps/web/src/lib/query-client.ts`, `apps/web/src/no-html.test.ts`, `apps/web/README.md`.

**Interfaces**
- `vite.config.ts`: `plugins: [tailwindcss(), sveltekit({ preprocess: vitePreprocess(), adapter: adapter({ fallback: "index.html" }) })]`; `server: { port: 5173, strictPort: true, proxy: { "/v1": process.env.SNIPPLE_API ?? "http://localhost:8080", "/healthz": same } }` (same origin in dev, no CORS); `test: { include: ["src/**/*.test.ts"], environment: "node" }` (no jsdom: not in the package list, so tests cover logic only).
- `query-client.ts`: `export const queryClient = new QueryClient({ queryCache: new QueryCache(), defaultOptions: { queries: { retry: 1, staleTime: 30_000 } } })`. No `onError` here: L4B-04 adds the 401 handler once `ApiError` (L4B-03) and `signOut` (L4B-04) exist.

- [ ] Step 1: Write `no-html.test.ts` (paths relative to `apps/web/src/`, so the repo root is `../../../`): `const files = import.meta.glob(["/src/**/*.svelte", "../../../packages/ui/src/**/*.svelte"], { query: "?raw", import: "default", eager: true })`; test `no svelte file renders raw html` asserts no value contains `{@html`; `finds svelte files` asserts at least 1 key starts with `/src/`; `packages/ui path resolves` asserts `Object.keys(import.meta.glob("../../../packages/ui/package.json", { query: "?raw", eager: true })).length` = 1 (proves the `packages/ui` prefix is right before L5-11 adds its first `.svelte` file). Run `bun run --cwd apps/web test` → FAIL (no svelte files yet).
- [ ] Step 2: Write the files above from kip; `+layout.svelte` wraps children in `QueryClientProvider`, imports `../styles/globals.css`, `<title>Snipple</title>`.
- [ ] Step 3: `test` → PASS; `bun run --cwd apps/web build` writes `apps/web/build/index.html`.
- [ ] Step 4: README "Use it": `bun run --cwd apps/web dev`, `… check-types`, `… test`, `… build`, and a "Decisions" line: the bundle is not copied anywhere by hand; `deploy/server.Dockerfile` runs the same build and copies `apps/web/build/` into `server/internal/webui/dist/`, which the Go `api` embeds (`//go:embed all:dist`) and serves with the `index.html` fallback (A-07, decision 39), on hosted and self-host alike (self-host puts Caddy in front of the `api`).

**Done when:** `bun run --cwd apps/web test && bun run --cwd apps/web check-types && bun run --cwd apps/web build && test -f apps/web/build/index.html` exits 0.
