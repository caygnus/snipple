# edge

The Cloudflare Worker that serves hosted Snipple on one host, the web host (decision 63): the marketing site (`apps/site`) at `/`, the web app (`apps/web`) under `/app`, `/.well-known/assetlinks.json`, and `/c/*` and `/platform-icons/*` forwarded to the API. The API itself stays on the VPS (`deploy/README.md`). The Worker holds no secrets and calls nothing but the API.

## Use it

```bash
bun run --cwd apps/edge build      # builds apps/site and apps/web (base /app), writes apps/edge/dist
bun run --cwd apps/edge dev        # wrangler dev on http://localhost:8787, forwards to http://localhost:8080
bunx wrangler dev --cwd apps/edge --var API_ORIGIN:http://localhost:9000   # another API
```

## How it routes

| Path | Served by |
|---|---|
| `/c/*`, `/platform-icons/*` | the Worker forwards the request to `API_ORIGIN` and returns the answer unchanged |
| `/app/*` | the asset; a path with no file and no extension gets `/app/index.html` with 200 (the SPA fallback) |
| anything else | the asset straight from the CDN, without the Worker; an unknown path gets the site's `404.html` |

`assets.run_worker_first` in `wrangler.jsonc` lists only the first two rows, so marketing pages never run the Worker.

## Build inputs

`build.ts` reads these from the environment. All are public values: they end up in the bundle or in served files.

| Variable | Used for | Default (local) |
|---|---|---|
| `PUBLIC_API_URL` | the API origin baked into the web app, and the CSP's `connect-src` | `http://localhost:8080` |
| `SNIPPLE_SUPABASE_URL` | the CSP's `connect-src` | `http://localhost:54321` |
| `SNIPPLE_POSTHOG_HOST` | the CSP's `connect-src` | `https://eu.i.posthog.com` |
| `PUBLIC_POSTHOG_KEY`, `PUBLIC_POSTHOG_HOST` | the marketing site's PostHog project key (public) and ingest host; with no key the site ships no analytics code and no consent banner | unset, `https://eu.i.posthog.com` |
| `SNIPPLE_ANDROID_PACKAGE_NAME`, `SNIPPLE_ANDROID_CERT_SHA256` | `/.well-known/assetlinks.json`, the same values the API serves (the certificate value may hold several fingerprints separated by commas); no file when it is unset | `com.caygnus.snipple`, unset |

`_headers` sets HSTS, `nosniff` and `Referrer-Policy: strict-origin-when-cross-origin` everywhere, and a CSP for `/app/*` that allows the app's inline start-up script by hash.

## Deploy

`.github/workflows/web.yml`, separate from Kamal. Every pull request and push that touches the site, the web app, `apps/edge`, `packages` or `api/openapi.yaml` builds `dist` and runs `wrangler deploy --dry-run`. Once turned on (decision 64):

- a push to `main` deploys Worker `snipple` (`--env production`) after the owner approves on the GitHub `production` environment. There is no staging Worker and there are no PR previews at first.
- with the repository variable `WEB_STAGING=on`, decision 62's chain is back: a push to `main` deploys Worker `snipple-staging` (`--env staging`) automatically, then production after approval, and a pull request from this repository uploads a preview version of the staging Worker (`wrangler versions upload`, alias `pr-<n>`); live traffic does not change.
  A preview shows the site and the app's pages, but its API calls and sign-in do not work: the API allows CORS only for the one web origin (decision 58) and Supabase redirects only to the configured URLs, and a preview has its own `workers.dev` origin. Test sign-in on staging.

Hostnames and the API origin are not in this repo: each GitHub environment holds them, and the workflow passes them as `--domain` and `--var API_ORIGIN:…`. The web build is made per environment because the API origin is baked into it.

### Turning it on

Until the repository variable `WEB_DEPLOY` is `on`, the workflow only builds and dry-runs; it never calls Cloudflare. The lean start is one environment, `production`. The API need not exist yet: the marketing site works, and the web app's API calls fail until the API is deployed (`deploy/README.md`).

1. Cloudflare: an API token for the account with **Workers Scripts: Edit** and, on the web host's zone, **Workers Routes: Edit** and **DNS: Edit** (custom domains need both). Note the account id.
2. GitHub: open the `production` environment (it exists) and set **Required reviewers** to the owner. Add the secrets `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`, and the variables `WEB_HOST` (the bare web host, `<web-host>`), `API_ORIGIN` (`https://<api-host>`; it may name a host that does not answer yet), `SUPABASE_URL`, and optionally `POSTHOG_HOST`, `SITE_POSTHOG_KEY` (the marketing site's public PostHog project key) and `ANDROID_CERT_SHA256`.
3. Set the repository variable `WEB_DEPLOY=on`. The next push to `main` that touches the paths above builds, then waits for approval on `production`; approve it in the run's **Review deployments** box. The first deploy creates Worker `snipple` and the custom domain.
4. In Cloudflare, add a redirect rule from `www.<web-host>` to `https://<web-host>` (keep path and query), with a proxied `www` DNS record.

Adding staging later (optional):

1. In Cloudflare, give the account a workers.dev subdomain, for preview URLs.
2. In GitHub, set up the `staging` environment (it exists) with the secrets of step 2 and the variables `WEB_HOST` (the staging web host), `API_ORIGIN` (the staging API), `SUPABASE_URL` and the optional ones. Create a `web-preview` environment with no branch rule and the same secrets, plus `API_ORIGIN`, `SUPABASE_URL` and the optional variables of staging.
3. Set the repository variable `WEB_STAGING=on`. A push to `main` then deploys staging first, and production waits for it; previews work only after staging's first deploy.

## DNS and URLs

Real names live in Infisical and the owner's private notes; C-01 and C-04a apply them.

| Name | Points to | Proxy |
|---|---|---|
| `<web-host>` (production) | Worker `snipple`, custom domain (created by `wrangler deploy --domain`) | proxied |
| `www.<web-host>` | redirect rule to `<web-host>` | proxied |
| staging web host | Worker `snipple-staging`, custom domain | proxied |
| `<api-host>`, staging API host | the VPS, A and AAAA | DNS only, so kamal-proxy gets its own Let's Encrypt certificates |

Per environment (C-04a sets these):

- `SNIPPLE_WEB_APP_URL=https://<web-host>/app`; the API allows CORS for its origin only.
- Supabase Auth: Site URL `https://<web-host>/app`; redirect URLs `https://<web-host>/app` and `https://<web-host>/app/**` (the sign-in callback is `/app/auth/callback`).
- Dodo return URL: `https://<web-host>/app/settings?billing=return`.
- OAuth consent page: `https://<web-host>/app/oauth/consent`.
- Android App Links: `https://<web-host>/app/items/*`, verified by this Worker's `assetlinks.json`.

## Compatibility across the deploy gap

The web and the API deploy separately, so for a while an old web build talks to a new API, and the other way round. API changes are additive first (new optional fields, new operations). A field or operation is removed or renamed only one release after the last web build that uses it has shipped. CI checks that `api/openapi.yaml` is current, and `api-breaking.yml` fails a pull request that breaks it.

## Self-host

Not needed: build `apps/web` yourself (see `docs/self-host.md`, "Web app").
