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

`_headers` sets HSTS, `nosniff` and `Referrer-Policy: strict-origin-when-cross-origin` everywhere, and a CSP for `/app/*` that allows the app's inline start-up script by hash. The docs' Markdown copies (`/docs/*.md`) also get `text/markdown`, `X-Robots-Tag: noindex` and a `Link` header naming the HTML page as canonical, one rule per file (Cloudflare allows 100 rules).

## Deploy

`.github/workflows/web.yml`, separate from Kamal. Every pull request and push that touches the site, the web app, `apps/edge`, `packages` or `api/openapi.yaml` builds `dist` and runs `wrangler deploy --dry-run`. Once turned on (decision 64):

- a push to `main` deploys Worker `snipple` (`--env production`) after the owner approves on the GitHub `production` environment. There is no staging Worker and there are no PR previews at first.
- with the repository variable `WEB_STAGING=on`, decision 62's chain is back: a push to `main` deploys Worker `snipple-staging` (`--env staging`) automatically, then production after approval, and a pull request from this repository uploads a preview version of the staging Worker (`wrangler versions upload`, alias `pr-<n>`); live traffic does not change.
  A preview shows the site and the app's pages, but its API calls and sign-in do not work: the API allows CORS only for the one web origin (decision 58) and Supabase redirects only to the configured URLs, and a preview has its own `workers.dev` origin. Test sign-in on staging.

Hostnames, the API origin and the Cloudflare credentials are not in this repo, and not in GitHub either: they live in Infisical (decision 65). Each deploy job logs in to Infisical with GitHub OIDC, reads them into the job's environment (masked), and passes them to the build and to `wrangler` (`--domain`, `--var API_ORIGIN:…`). The web build is made per environment because the API origin is baked into it. GitHub keeps only the switches `WEB_DEPLOY` and `WEB_STAGING` and, on each environment, two pointers: `INFISICAL_PROJECT_ID` and `INFISICAL_IDENTITY_ID`. `check` never talks to Infisical, so pull requests validate without secrets.

### Turning it on

Until the repository variable `WEB_DEPLOY` is `on`, the workflow only builds and dry-runs; it never calls Cloudflare or Infisical. The lean start is one environment, `production`. The API need not exist yet: the marketing site works, and the web app's API calls fail until the API is deployed (`deploy/README.md`).

Infisical is the single source of truth (decision 65). A job gets its values like this: GitHub issues the job an OIDC token (only after the `production` approval), `Infisical/secrets-action` trades it for a short-lived Infisical token, and exports the values in the web folder as masked environment variables. No Infisical client secret exists. Do the steps in this order; `<...>` marks a value you fill in, and none of them belongs in git.

1. **Cloudflare.** Create an API token for the account with **Workers Scripts: Edit** and, on the web host's zone, **Workers Routes: Edit** and **DNS: Edit** (custom domains need both). Note the account id.
2. **Infisical project and values.** Use the project the server deploy already uses (`.kamal/secrets`), or create one, and note its **Project ID**. In its `prod` environment (create it if missing) make a folder `/web` and add these eight secrets to it. The names are the ones `web.yml` already mapped; the workflow reads them as environment variables of the same name.

   | Name | Value |
   |---|---|
   | `CLOUDFLARE_API_TOKEN` | the token from step 1 |
   | `CLOUDFLARE_ACCOUNT_ID` | the account id from step 1 |
   | `WEB_HOST` | the bare web host, `<web-host>` |
   | `API_ORIGIN` | `https://<api-host>`; it may name a host that does not answer yet |
   | `SUPABASE_URL` | the Supabase project URL |
   | `POSTHOG_HOST` | optional: the PostHog ingest host |
   | `SITE_POSTHOG_KEY` | optional: the marketing site's public PostHog project key |
   | `ANDROID_CERT_SHA256` | optional: the upload key's SHA-256 fingerprint(s) |

   The folder is a choice made here: the action exports every secret in the path it reads, so `/web` keeps the server's secrets (the database URL, API keys) out of the web job. An optional value you leave out is simply empty, as an unset GitHub variable was.
3. **Machine identity with OIDC.** In Infisical, **Access Control > Machine Identities > Create**, name it `snipple-web-production`. Remove its default Universal Auth and add **OIDC Auth** with the values Infisical documents for GitHub:
   - OIDC Discovery URL and Issuer: `https://token.actions.githubusercontent.com`; CA certificate: blank.
   - Subject: `<sub-claim-prefix>:environment:production`. Get the prefix with `gh api repos/<owner>/<repo>/actions/oidc/customization/sub` and copy `sub_claim_prefix`. A repository created after 15 July 2026 (or renamed or transferred after it) has an immutable prefix with numeric ids, `repo:<owner>@<owner-id>/<repo>@<repo-id>`; an older one has `repo:<owner>/<repo>`. A subject without the ids fails with 403 for a repository of the first kind.
   - Audiences: `https://github.com/<owner>`, the repository owner's URL, which is GitHub's default audience and the one the action sends.
   - Access Token TTL and Max TTL: one hour (the documented default is 30 days).
   - Leave Claims empty, and use hard-coded values, no globs.
4. **Read-only access.** Add the identity to the project with a role that can only read secrets, limited to environment `prod` and secret path `/web`. It must not read `/` or write anything.
5. **GitHub.** Open the `production` environment (it exists) and set **Required reviewers** to the owner. Add two environment variables, not secrets: `INFISICAL_PROJECT_ID` (the project id from step 2) and `INFISICAL_IDENTITY_ID` (the identity's id from step 3). Set the repository variable `WEB_DEPLOY=on`.
6. **First run.** The next push to `main` that touches the paths above builds, then waits for approval on `production`; approve it in the run's **Review deployments** box. The first deploy creates Worker `snipple` and the custom domain. Check three things:
   - the OIDC subject: if the login step fails with 403, the subject or audience in step 3 does not match the token. Read the real claims with `github/actions-oidc-debugger` in a throwaway workflow on the `production` environment, or from the failing step's output, and correct the identity. Check the subject once even when the login works.
   - the values are masked: the log shows `***` where `WEB_HOST`, `API_ORIGIN` and the token would print, and no step echoes them.
   - the approval gate holds: the job waits before the Infisical step starts, and rejecting the deployment ends the run without a Cloudflare call.
7. **Clean up.** Once a deploy has worked, delete the old GitHub `production` secrets (`CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`) and variables (`WEB_HOST`, `API_ORIGIN`, `SUPABASE_URL`, `POSTHOG_HOST`, `SITE_POSTHOG_KEY`, `ANDROID_CERT_SHA256`). The workflow no longer reads them.
8. In Cloudflare, add a redirect rule from `www.<web-host>` to `https://<web-host>` (keep path and query), with a proxied `www` DNS record.

Infisical Cloud in the EU, a dedicated instance or a self-hosted one needs the workflow's `domain` input set to its URL; the default is `https://app.infisical.com`.

Adding staging later (optional):

1. In Cloudflare, give the account a workers.dev subdomain, for preview URLs.
2. In Infisical, create the `staging` environment with a `/web` folder holding the eight values of step 2 for the staging hosts and projects. Create two more identities with the same OIDC settings and read-only access to `staging` and `/web`: `snipple-web-staging` with subject `<sub-claim-prefix>:environment:staging`, and `snipple-web-preview` with subject `<sub-claim-prefix>:environment:web-preview`. Separate identities keep a preview job away from production, and a staging job too.
3. In GitHub, set `INFISICAL_PROJECT_ID` and the matching `INFISICAL_IDENTITY_ID` as variables on the `staging` environment (it exists) and on a new `web-preview` environment with no branch rule. Staging gets no required reviewer.
4. Set the repository variable `WEB_STAGING=on`. A push to `main` then deploys staging first, and production waits for it; previews work only after staging's first deploy.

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
- OAuth consent page: `https://<web-host>/app/oauth/consent`.
- Android App Links: `https://<web-host>/app/items/*`, verified by this Worker's `assetlinks.json`.

## Compatibility across the deploy gap

The web and the API deploy separately, so for a while an old web build talks to a new API, and the other way round. API changes are additive first (new optional fields, new operations). A field or operation is removed or renamed only one release after the last web build that uses it has shipped. CI checks that `api/openapi.yaml` is current, and `api-breaking.yml` fails a pull request that breaks it.

## Self-host

Not needed: build `apps/web` yourself (see `docs/self-host.md`, "Web app").
