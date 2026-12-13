---
id: L4B-17
title: "Edge Worker: one host for the site and the web app (router, API origin, DNS, deploy)"
lane: lane-4b-web
size_h: 2.5
waits_for: [A-07b, A-10, L4B-03, L4B-16]
blocks: []
features: []
---

# L4B-17: Edge Worker: one host for the site and the web app (router, API origin, DNS, deploy)

## Why

Architecture decision 63: hosted web is one Cloudflare deployment on the web host (`<web-host>`). The marketing site (L4B-16) sits at the root and the web app under `/app`, behind one small router, so there is one host, one deploy and one set of Supabase redirect URLs. The API stays on the VPS at `<api-host>`. Both static parts load even while the VPS is down or deploying. The Go `api` does not embed or serve the web app (decision 60); self-hosters build and host `apps/web` themselves.

## What it must do

- **`apps/edge`**: a Cloudflare Worker with static assets (`wrangler.jsonc`), a bun workspace like the other apps.
  - `assets.run_worker_first` lists only `/app/*`, `/c/*` and `/platform-icons/*`; every other path is served straight from the assets, and `not_found_handling` is `404-page`, so an unknown marketing path gets the site's `404.html`.
  - `/c/*` and `/platform-icons/*`: the Worker forwards the request to `API_ORIGIN` (a Worker variable per environment) and returns the response unchanged. This is how public folder pages (`/c/<slug>`, rendered by the Go api) appear on `snipple.caygnus.com/c/<slug>`.
  - `/app/*`: the Worker serves the asset; for a path with no file and no extension it serves `/app/index.html` with 200 (the SPA fallback), so the fallback never reaches marketing paths.
  - The Worker holds no secrets and calls no other service.
- **`apps/edge` build**: one script assembles `apps/edge/dist`: `apps/site`'s build at the root, `apps/web`'s build under `/app`, and `/.well-known/assetlinks.json` written from `SNIPPLE_ANDROID_PACKAGE_NAME` and `SNIPPLE_ANDROID_CERT_SHA256` (the same values the API serves), plus a `_headers` file: HSTS, `nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`; for `/app/*` a CSP whose `connect-src` is the API origin, the Supabase URL and PostHog's host.
- **Base path and API origin in the web build.** `apps/web` reads `PUBLIC_BASE_PATH` (SvelteKit `paths.base`; hosted `/app`, unset for a self-hoster's own host) and `PUBLIC_API_URL`. `getRuntime()` (L4B-03) uses `serverUrl = import.meta.env.PUBLIC_API_URL ?? location.origin`, so `GET /v1/config` is fetched cross-origin on hosted; with neither set it works as before. Item links shared from the web are `https://<web-host>/app/items/<id>`, which is what Android App Links verify (D41).
- **CORS on the API: already done.** The web origin (`https://<web-host>`) differs from the API origin, so `middleware.CORS` allows the origin of `cfg.WebAppURL()` next to the extension origins (omkar273/snipple#199). Hosted `SNIPPLE_WEB_APP_URL` is `https://<web-host>/app`; only its origin is used for CORS, and return URLs append to it. This ticket checks it with the preflight in "Done when".
- **Environments.** Worker `snipple` (production, custom domain `<web-host>`; `www` redirects to it) and Worker `snipple-staging` (its own custom domain and `API_ORIGIN`, from the staging values in Infisical, not written in the repo), declared as `env.production` and `env.staging` in `wrangler.jsonc`.
- **DNS and subdomain plan** in `apps/edge/README.md`: root, `www` and the staging web host → the Workers; the API hosts → the VPS (A/AAAA, DNS-only, so kamal-proxy's certificate flow is unaffected). List the Supabase Auth Site URL and redirect URLs for each environment (`https://<web-host>/app`, `…/app/**`; C-04a applies them), the Dodo return URL (`<WEB_APP_URL>/settings?billing=return`) and the consent page URL (`https://<web-host>/app/oauth/consent`, L4B-11).
- **Deploy workflow** `.github/workflows/web.yml`, independent of Kamal: on push to `main` touching `apps/site/**`, `apps/web/**`, `apps/edge/**`, `packages/**` or `api/openapi.yaml`, build and run `wrangler deploy --env staging` automatically, then `wrangler deploy --env production` in the GitHub `production` environment, so the owner's approval rule is the same as for the API (decision 62). Pull requests get a preview version (`wrangler versions upload`). `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` are environment secrets of `staging` and `production`, never committed.
- **Compatibility rule across the deploy gap.** The web and API deploy separately, so for a window an old web build talks to a new API and the reverse. API changes are additive first (new optional fields, new operations); a field or operation is removed or renamed only one release after the last web build that uses it has shipped. CI already checks `api/openapi.yaml` is current (A-11). The rule is stated in `apps/edge/README.md` and decision 58.
- **Self-host opt-in.** `docs/self-host.md` gains a short section: the `api` image holds the API only; build `apps/web` with `PUBLIC_API_URL` (and `PUBLIC_BASE_PATH` if it is not at the host root), set `SNIPPLE_WEB_APP_URL`, and the API then sends CORS for that origin.

## Gives

- `apps/edge/` (Worker, build script, `wrangler.jsonc`, README with the DNS plan and the compatibility rule), the `PUBLIC_API_URL` and `PUBLIC_BASE_PATH` options in `apps/web`, `.github/workflows/web.yml`, the `docs/self-host.md` section.

## Uses

- The CORS middleware and config helpers from A-07b and A-02 (`WebAppURL()`); the runtime from L4B-03; the site from L4B-16; Compose and Kamal values from A-10; `GET /v1/config` and `web_app_url` from L7-10.

## Out of scope

- The embed (`server/internal/webui`, A-10's Dockerfile web stage) is removed by decision 60, not here.
- The marketing site's pages: L4B-16. A status page or outage banner: open question.
- Production DNS records and Supabase dashboard changes: applied in C-04a from the plan this ticket writes.

## Done when

- `bun run --cwd apps/edge build` succeeds, and `bunx wrangler dev --cwd apps/edge` serves: `/` and `/pricing` (marketing), `/app/` and an unknown `/app/x/y` (the web app's `index.html`, 200), an unknown `/nope` (the site's 404 page, not the web app), `/.well-known/assetlinks.json` (JSON), and `/c/<slug>` as the API answers it when `API_ORIGIN` points at a running API.
- With the API running and `SNIPPLE_WEB_APP_URL=http://localhost:8787/app` against a different `SNIPPLE_PUBLIC_URL`: `curl -si -X OPTIONS -H 'Origin: http://localhost:8787' -H 'Access-Control-Request-Method: GET' -H 'Access-Control-Request-Headers: authorization' $SNIPPLE_PUBLIC_URL/v1/config` answers 204 with `Access-Control-Allow-Origin: http://localhost:8787`, and the same request with `Origin: https://evil.example` carries no allow-origin header.
- A build with neither `PUBLIC_API_URL` nor `PUBLIC_BASE_PATH`, served by `bun run --cwd apps/web preview`, still loads the sign-in page.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- Architecture: decisions 58, 60, 63; "Web app", "API server" (CORS bullet), "Deployment"; D41 in [docs/plans/README.md](../../plans/README.md).
