---
id: L4B-02
title: "Web skeleton and static build"
lane: lane-4b-web
size_h: 1.0
waits_for: [A-GATE]
blocks: [L4B-03, L4B-13]
features: []
---

# L4B-02: Web skeleton and static build

## Why

The team gets an empty SvelteKit app in `apps/web` that builds to a static bundle, laid out like kip's web app. Every other web ticket adds screens to it. It also adds the test that stops anyone rendering raw HTML.

## What it must do

- Replace A-01's placeholder `apps/web` (a `package.json` whose `build` script writes a stub `build/index.html`, so the server image builds in Phase A): overwrite its `package.json` and delete every other placeholder file A-01 put there.
- Create `apps/web` with the exact package versions, scripts and `#lib/*` / `#modules/*` imports listed in the plan.
- `vite.config.ts`: Tailwind and SvelteKit plugins, `adapter({ fallback: "index.html" })`, dev server on port 5173 (strict), `/v1` and `/healthz` proxied to `SNIPPLE_API` (default `http://localhost:8080`).
- Vitest runs `src/**/*.test.ts` in the `node` environment (no jsdom: tests cover logic only).
- `src/routes/+layout.ts` sets `ssr = false`; `(public)/+layout.ts` sets `prerender = true` and `ssr = true`.
- `+layout.svelte` wraps children in `QueryClientProvider`, imports `globals.css`, sets `<title>Snipple</title>`.
- `query-client.ts`: queries retry once, `staleTime` 30 s, and a plain `new QueryCache()` with no `onError`. L4B-04 adds the 401 handler (`ApiError` is L4B-03's and `signOut` is L4B-04's, so neither exists yet).
- `no-html.test.ts` fails if any `.svelte` file in `apps/web/src` or `packages/ui/src` contains `{@html`, checks it read at least one `apps/web` file, and checks the `packages/ui` glob path resolves (`packages/ui` has no `.svelte` file until L5-11, so it globs that package's `package.json` with the same prefix).
- README "Use it": dev, check-types, test and build, and how the bundle ships: the server Dockerfile builds `apps/web` and copies `apps/web/build/` into `server/internal/webui/dist/`, which the Go `api` embeds and serves (A-07, decision 39). No copy step by hand.

## Gives

- The `apps/web` package (name `web`) and its scripts `dev`, `build`, `preview`, `check-types`, `test`.
- `apps/web/src/lib/query-client.ts`: `queryClient`.
- The route layouts `src/routes/+layout.ts`, `+layout.svelte`, `(public)/+layout.ts`.
- `apps/web/src/no-html.test.ts` (covers every later web ticket).
- Build output in `apps/web/build/`.

## Uses

- Repo skeleton, bun workspaces and Turborepo from A-01; `@snipple/ui` package skeleton and the placeholder `apps/web` from A-01 (replaced here).
- `@snipple/api-client` from A-03 (declared as a dependency here, used from L4B-03).

## Out of scope

- Runtime config, Supabase and API clients: L4B-03.
- The 401 sign-out redirect logic: L4B-04.
- UI components (`Button`, `Input`, `Card`, `Alert`, `Spinner`): L5-11.
- Embedding and serving the bundle: A-07 (`internal/webui`) and A-10 (server Dockerfile); deploying the image: C-04.

## Done when

`bun run --cwd apps/web test && bun run --cwd apps/web check-types && bun run --cwd apps/web build && test -f apps/web/build/index.html` exits 0.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Web app (`apps/web`, SvelteKit)", "Tools and packages (final, 2026-12-13)" > "Web app (`apps/web`, as kip's `apps/web`)", "Monorepo and tooling"; decisions 21, 39.
- Lane overview sections "Global Constraints" and "Kip files each Snipple file follows".
