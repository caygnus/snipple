---
id: L4B-17
title: "CDN hosting for apps/web (CORS, API origin, DNS, deploy)"
lane: lane-4b-web
size_h: 2.5
waits_for: [A-07b, A-10, L4B-03]
blocks: []
features: []
---

# L4B-17: CDN hosting for apps/web (CORS, API origin, DNS, deploy)

## Why

Architecture decision 58: for the hosted offering the web app is served from Cloudflare on `app.snipple.caygnus.com`, with the API on the VPS at `api.snipple.caygnus.com`, so the app shell loads even while the VPS is down or deploying. The Go `api` does not embed or serve the web app (decision 60, which supersedes the embed part of decision 58); self-hosters build and host `apps/web` themselves.

## What it must do

- **API origin in the build.** `getRuntime()` (L4B-03) uses `serverUrl = location.origin`. Add a build-time `PUBLIC_API_URL`: when set, `serverUrl` is that value; when unset it stays `location.origin` (used by `dev` and `preview` behind the Vite proxy). One line in L4B-03's module, nothing else in the app changes. `GET /v1/config` is then fetched cross-origin.
- **CORS on the API** (extends A-07b's middleware): when `cfg.WebAppURL()` has a different origin from `cfg.Server.PublicURL`, `/v1/*` also allows that one origin, with methods `GET, POST, PUT, PATCH, DELETE, OPTIONS`, headers `Authorization, Content-Type`, `Access-Control-Max-Age: 600`, and no credentials (the API uses Bearer tokens, no cookies). A server with no `SNIPPLE_WEB_APP_URL` of its own origin sends no web origin. No new env variable. `GET /v1/config`, `/healthz` and the multipart upload routes are covered.
- **Hosting config.** `apps/web` builds with `adapter-static` unchanged; Cloudflare Pages project `snipple-web`, output `apps/web/build`, SPA fallback through the existing `index.html` (Pages serves it for unknown paths when there is no `404.html`). Security headers (`_headers`): HSTS, `nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, a CSP whose `connect-src` is the API origin, the Supabase URL and PostHog's host.
- **Routes that belong to the API on the app host.** Item links shared from the web are `app.…/items/<id>`, so Android App Links (D41) need `/.well-known/assetlinks.json` on the app host: the build writes a static `assetlinks.json` from `SNIPPLE_ANDROID_PACKAGE_NAME` and `SNIPPLE_ANDROID_CERT_SHA256` (same values the API serves). Public folder pages (`/c/<slug>`, Go-rendered) default to the app host: a Pages Function (or Worker route) forwards `/c/*` and `/platform-icons/*` to `https://api.snipple.caygnus.com`. If the owner decides otherwise (open question in the plans README), only this forwarding rule changes.
- **DNS and subdomain plan** in `apps/web/README.md`: `app` → Pages custom domain; `api` → the VPS (A/AAAA, proxied by Cloudflare only if kamal-proxy's certificate flow is unaffected, otherwise DNS-only); `snipple.caygnus.com` and `www` → L4B-16. List the Supabase Auth Site URL and redirect URLs for the app host (C-04a applies them), the Dodo return URL (already `<WEB_APP_URL>/settings?billing=return`), and the L4B-11 consent page host.
- **Deploy workflow** `.github/workflows/web.yml`: on push to `main` touching `apps/web/**`, `packages/**`, or `api/openapi.yaml`, build with `PUBLIC_API_URL=https://api.snipple.caygnus.com` and deploy to Cloudflare Pages; independent of Kamal. Secrets `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID` are GitHub Actions secrets.
- **Compatibility rule across the deploy gap.** The web and API deploy separately, so for a window an old web build talks to a new API and the reverse. API changes are additive first (new optional fields, new operations); a field or operation is removed or renamed only one release after the last web build that uses it has shipped. CI already checks `api/openapi.yaml` is current (A-11); the PR template for contract changes names this rule. The rule is stated in `apps/web/README.md` and decision 58; adding it to the lane's Global Constraints is left to the integration owner.
- **Self-host opt-in.** `docs/self-host.md` gains a short section: the `api` image holds the API only; build `apps/web` with `PUBLIC_API_URL`, set `SNIPPLE_WEB_APP_URL` to its origin, and the API then sends CORS for it.

## Gives

- A `PUBLIC_API_URL` build option, the CORS rule, `apps/web/public/_headers`, the Pages Function for `/c/*`, `apps/web/README.md` (DNS plan, compatibility rule), `.github/workflows/web.yml`, the `docs/self-host.md` section.

## Uses

- The CORS middleware and config helpers from A-07b and A-02 (`WebAppURL()`); the runtime from L4B-03; Compose and Kamal values from A-10; `GET /v1/config` and `web_app_url` from L7-10.

## Out of scope

- The embed (`server/internal/webui`, A-10's Dockerfile web stage) is removed by decision 60, not here.
- The marketing site: L4B-16. A status page or outage banner: open question.
- Production DNS records and Supabase dashboard changes: applied in C-04a from the plan this ticket writes.

## Done when

With the API running and `SNIPPLE_WEB_APP_URL=http://localhost:4173` set against a different `SNIPPLE_PUBLIC_URL`: `curl -si -X OPTIONS -H 'Origin: http://localhost:4173' -H 'Access-Control-Request-Method: GET' -H 'Access-Control-Request-Headers: authorization' $SNIPPLE_PUBLIC_URL/v1/config` answers 204 with `Access-Control-Allow-Origin: http://localhost:4173`, and the same request with `Origin: https://evil.example` carries no allow-origin header; a build with `PUBLIC_API_URL=$SNIPPLE_PUBLIC_URL` served by `bun run --cwd apps/web preview` loads the sign-in page; the embedded build (no `PUBLIC_API_URL`) still works on one host.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- Architecture: decision 58, "Web app", "API server" (CORS bullet), "Deployment"; D41 in [docs/plans/README.md](../../plans/README.md).
