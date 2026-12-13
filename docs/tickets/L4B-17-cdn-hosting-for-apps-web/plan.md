# L4B-17: CDN hosting for apps/web (CORS, API origin, DNS, deploy) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Serve `apps/web` from Cloudflare on its own subdomain for hosted, keeping the embedded bundle as the self-host default

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-17: CDN hosting for apps/web (CORS, API origin, DNS, deploy)

Depends on: A-07b (CORS middleware, `webui` embed), A-10 (Compose, Kamal values), L4B-03 (runtime) · Blocks: nothing (C-04a applies the DNS and Supabase URLs this ticket lists) · Parallel with: L4B-16 · Size: 2.5 h

**Files**
- Modify: `apps/web/src/lib/runtime.ts` (or the file L4B-03 made for `getRuntime`): `serverUrl = import.meta.env.PUBLIC_API_URL ?? location.origin`; `server/internal/rest/middleware/cors.go` (the A-07b CORS middleware): add the web origin; `docs/self-host.md`.
- Create: `apps/web/public/_headers`, `apps/web/functions/c/[[path]].ts` and `apps/web/functions/platform-icons/[[path]].ts` (forward to the API origin), `apps/web/README.md`, `.github/workflows/web.yml`, the build step that writes `assetlinks.json`.

**Reuse checked:** A-07b's CORS middleware and A-02's `WebAppURL()` (extend, no new env); L4B-03's `getRuntime` (one line); L7-10's `web_app_url` already in `GET /v1/config`; the `webui` embed untouched. Nothing else sends CORS or deploys to a CDN.

- [ ] **Step 1:** `PUBLIC_API_URL` in the runtime; document it in `apps/web/README.md` and `.env.example` (placeholder, not a secret).
- [ ] **Step 2:** CORS: allowed origins = extension schemes plus `cfg.WebAppURL()`'s origin when it differs from `cfg.Server.PublicURL`'s origin; preflight 204 with the headers in the spec.
- [ ] **Step 3:** `_headers` with HSTS, `nosniff`, referrer policy and a CSP built from the three origins; check the app still loads Supabase and PostHog.
- [ ] **Step 4:** `assetlinks.json` build step and the two forwarding Functions; confirm `/c/<slug>` renders through the app host.
- [ ] **Step 5:** `web.yml`: install, build with `PUBLIC_API_URL`, deploy with wrangler; separate from Kamal.
- [ ] **Step 6:** README: DNS table (`app`, `api`, root, `www`), the Supabase Auth URL list for C-04a, the compatibility rule, the self-host opt-in; `docs/self-host.md` section.
- [ ] **Step 7 (proposed tests, only when asked, each justified in the PR):** `TestCORSAllowsConfiguredWebOrigin` over the real middleware: allowed origin gets the headers, another origin gets none, same-origin config sends no web origin. It would break if the origin comparison or the extension-only rule regressed. No test for `_headers`, the workflow or the README.

**Done when:** as in [spec.md](spec.md): the preflight returns 204 with the allow-origin for the configured web origin and none for another; a `PUBLIC_API_URL` build served by `preview` loads the sign-in page; the embedded build still works on one host.
