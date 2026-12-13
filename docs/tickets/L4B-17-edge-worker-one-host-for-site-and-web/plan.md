# L4B-17: Edge Worker: one host for the site and the web app Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Serve the marketing site at `/` and `apps/web` under `/app` from one Cloudflare Worker on the web host, with no embed in the Go `api` (decisions 60, 63)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-17: Edge Worker: one host for the site and the web app (router, API origin, DNS, deploy)

Depends on: A-07b (CORS middleware), A-10 (Compose, Kamal values), L4B-03 (runtime), L4B-16 (the site) · Blocks: nothing (C-04a applies the DNS and Supabase URLs this ticket lists) · Size: 2.5 h

**Files**
- Modify: `apps/web/src/lib/runtime.ts` (or the file L4B-03 made for `getRuntime`): `serverUrl = import.meta.env.PUBLIC_API_URL ?? location.origin`; `apps/web/svelte.config.js`: `paths.base` from `PUBLIC_BASE_PATH`; `docs/self-host.md`.
- Create: `apps/edge/package.json`, `wrangler.jsonc`, `src/worker.ts`, `build.ts` (assembles `dist/`, writes `assetlinks.json` and `_headers`), `README.md`, `.github/workflows/web.yml`.

**Reuse checked:** the CORS rule in omkar273/snipple#199 (it uses A-02's `WebAppURL()`, no new env); L4B-03's `getRuntime` (one line); L7-10's `web_app_url` already in `GET /v1/config`; the two builds (`apps/site`, `apps/web`) are used as they are, only copied into one folder; the `webui` embed is gone (decision 60). Nothing else in the repo routes between a static site and an app or deploys to Cloudflare.

- [ ] **Step 1:** `PUBLIC_API_URL` and `PUBLIC_BASE_PATH` in `apps/web`; document both in `apps/edge/README.md` and `.env.example` (placeholders, not secrets). Every in-app link already goes through SvelteKit's `base`; check `/app/items/<id>` and the sign-in redirect keep the prefix.
- [ ] **Step 2:** CORS is already in omkar273/snipple#199 (`WebAppURL()`'s origin allowed next to the extension schemes). Only run the preflight check from the spec.
- [ ] **Step 3:** `apps/edge`: `wrangler.jsonc` with `assets.directory = dist`, `run_worker_first = ["/app/*", "/c/*", "/platform-icons/*"]`, `not_found_handling = "404-page"`, `env.staging` and `env.production` (name, route, `API_ORIGIN`). `worker.ts`: forward `/c/*` and `/platform-icons/*` to `API_ORIGIN`; for `/app/*` call `env.ASSETS.fetch`, and on a 404 for a path with no extension return `/app/index.html` with 200.
- [ ] **Step 4:** `build.ts`: build `apps/site` and `apps/web` (with `PUBLIC_API_URL`, `PUBLIC_BASE_PATH=/app`), copy them into `dist/` and `dist/app/`, write `/.well-known/assetlinks.json` and `_headers` (HSTS, `nosniff`, referrer policy, a CSP for `/app/*` built from the API, Supabase and PostHog origins). Check the app still loads Supabase and PostHog.
- [ ] **Step 5:** `web.yml`: install, build, `wrangler deploy --env staging`, then `wrangler deploy --env production` in the `production` GitHub environment; pull requests run `wrangler versions upload`. Separate from Kamal.
- [ ] **Step 6:** `apps/edge/README.md`: DNS table (root, `www`, the staging web host, the API hosts; real staging names stay in `.scratch/`), the Supabase Auth URL list for C-04a, the compatibility rule, the self-host notes; `docs/self-host.md` section.

**Done when:** as in [spec.md](spec.md): the five route checks pass under `wrangler dev`, the preflight returns 204 with the allow-origin for the configured web origin and none for another, and a build without `PUBLIC_API_URL` and `PUBLIC_BASE_PATH` still loads the sign-in page under `preview`.
