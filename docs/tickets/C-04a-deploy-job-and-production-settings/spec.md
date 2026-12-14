---
id: C-04a
title: "Staging and production deploy pipeline, and production settings"
lane: phase-c-integrate-ship
size_h: 1.5
waits_for: [C-02, C-04d]
blocks: [C-03, C-04b, C-04c, C-05, C-06b, C-07, C-08a]
features: []
split_from: C-04
---

# C-04a: Staging and production deploy pipeline, and production settings

## Why

**Lean start (decision 67):** the first hosted deploy is one production environment, so the staging half of this ticket is built but stays off until the repository variable `API_STAGING=on` is set. With it off the pipeline is `build` → `migrate-production` → `deploy-production` → `smoke-production`, the last three waiting for the owner's approval; with it on, decision 62's chain applies as written below.

C-01 set up the VPS and deployed by hand (production only, decision 67). From now on, every green merge to `main` builds signed images and production gets them only when the owner approves; with `API_STAGING=on`, staging deploys first and automatically (decision 62). Production must carry production settings before users and the end-to-end paths touch it. Owner: the integration owner.

## What it must do

- `.github/workflows/deploy.yml` continues from C-04d's `build` and `digests` jobs with two environment chains, each `migrate` → `deploy` → `smoke`; the staging chain's jobs run only when the repository variable `API_STAGING` is `on`:
  - **Staging** (GitHub environment `staging`, runs automatically): `migrate-staging` runs `snipple migrate` from the new server digest with Infisical `staging` owner credentials; `deploy-staging` runs `kamal deploy -d staging --skip-push --version=<sha>` (and `kamal accessory reboot` for `fetcher`/`egress-proxy` only when their digest changed); `smoke-staging` runs the smoke list below against the staging host.
  - **Production** (GitHub environment `production`, required reviewer: the owner, `main` only): `migrate-production` `needs: smoke-staging` when `API_STAGING=on` (otherwise it needs only `digests`) and waits for the owner's approval before it starts; then `deploy-production` with `-d production`, then `smoke-production`. Without approval nothing in production changes; the images are already pushed and signed.
- One deploy per environment at a time: `concurrency: {group: deploy-<env>, cancel-in-progress: false}`.
- Infisical login uses GitHub OIDC (`infisical login --method=oidc-auth`), a separate machine identity per environment, each allowed only its own environment; no Infisical client secret is stored. Each GitHub environment holds the identity id and the project id as non-secret variables, `INFISICAL_IDENTITY_ID` and `INFISICAL_PROJECT_ID` (decision 65). The SSH deploy key is `DEPLOY_SSH_PRIVATE_KEY` in Infisical `/deploy`, one per environment; no deploy secret lives in GitHub (decision 66, `docs/secrets.md`).
- Kamal 2.12.0 is installed on the runner with `gem install kamal -v 2.12.0`, next to the Infisical CLI.
- `config/deploy.yml` keeps what is shared (and, from the load test, per-container resource limits: api 256 to 512 MB, worker 512 MB, fetcher 1 GB with its CPU cap, egress proxy 64 to 128 MB, none exist yet; and an explicit `pool_max_conns` on `DATABASE_URL`, see `deploy/README.md` "VPS size"); `config/deploy.staging.yml` and `config/deploy.production.yml` set the host, the service name (`snipple-staging`, `snipple`), the `fetchnet` network name, the `media` volume name and the resource limits. Staging's limits are low enough that production keeps its full budget.
- `.github/workflows/rollback.yml` (`workflow_dispatch`): inputs `environment` (`staging` or `production`) and `version` (a commit SHA whose images exist, checked against `^[0-9a-f]{40}$`); runs in that GitHub environment (so production rollback also needs approval); `kamal rollback -d <env> <version>`; no build, no migration. Migrations are additive (C-02), so an older version runs on the newer schema.
- Production values in Infisical `prod` (C-01 filled the rest):
  - `POSTHOG_ENVIRONMENT=production`;
  - `SNIPPLE_ANDROID_PLAY_URL=https://play.google.com/store/apps/details?id=com.caygnus.snipple`, which `getConfig` puts in `ServerConfig.play_url`;
  - `SNIPPLE_ANDROID_CERT_SHA256` with the upload key's SHA-256 from L4A-15.
- Values that stay as they are: the Telegram test bot until C-07; Dodo `test_mode` until C-03 Path 4 and C-08d.
- Supabase hosted settings:
  - Data API exposed schemas: `public`, `graphql_public` only;
  - Google provider and email (magic link), with "Confirm email" on;
  - Site URL and redirect URLs for web (the web app's base URL, `https://<web-host>/app` on production and the same path on the staging host for the staging project; decision 63), Android and both extensions (C-08c adds the store-assigned Chrome id later);
  - OAuth 2.1 server and dynamic registration, if S1 was go.
  - Re-run the isolation suite's anon test against the hosted project.
- The benchmark account (for C-06b) is a hosted user on the paid plan, set by SQL as owner (`plan = 'paid'`, `paid_until = '2099-12-31'`):
  - The dashboard creates it with a password, auto-confirmed.
  - Its credentials go in Infisical `prod`, in a folder that is not exported to the containers.
  - The free plan's 100 saves a month would stop the 200-post ingest.
- Smoke:
  - against the API host (`https://<api-host>`, and the staging API host for staging): `/healthz` → `{"ok":true}`; `/v1/nope` → JSON 404;
  - `/.well-known/oauth-protected-resource` → JSON;
  - `/v1/config` has `play_url`; `/v1/items` without a token → 401;
  - one `worker`, one `fetcher`, and `api` healthy.

## Gives

- The staging and production jobs of `.github/workflows/deploy.yml`, and `.github/workflows/rollback.yml`.
- `config/deploy.staging.yml`, `config/deploy.production.yml`.
- Multi-arch (`linux/amd64`, `linux/arm64`) images in GHCR, and `config/deploy.yml` `builder.arch: [amd64, arm64]` so a manual `kamal deploy` builds both too.
- `deploy/README.md` sections "Deploy job", "Rollback" (`kamal rollback <previous sha>`), "Logs" (`kamal app logs --roles=<role>`).
- The hosted instance with production settings, deploying itself from `main`.
- The paid benchmark account and its credentials in Infisical.

## Uses

- Merged, gated, protected `main` from C-02.
- The VPS, Kamal setup, Infisical `prod`, `deploy/README.md` and the test bot from C-01.
- `config/deploy.yml`, `.kamal/secrets`, `.kamal/hooks/pre-deploy`; job names; the anon test; `assetlinks.json` and `getConfig`; `.well-known/oauth-protected-resource`; the upload key's SHA-256 from L4A-15; paid limits (`limits.paid.*`); `IsPaid`.

## Out of scope

- VPS, DNS and the first `kamal setup`: C-01.
- Load-tested deploys and rollback: C-04b. Monitoring, River dashboard, backups: C-04c.
- The user paths: C-03. Self-host docs: C-05.
- Switching the production Telegram bot: C-07. Play signing key and Dodo live keys: C-08b, C-08d.

## Done when

- Merging this ticket's PR builds the images and waits on the `production` environment; after the owner approves, `kamal app version -d production` prints the merge SHA. With `API_STAGING=on`, staging deploys first with no manual step (`kamal app version -d staging` prints the same SHA and both run the same image digest).
- `rollback.yml` with `environment: production` and the previous SHA rolls production back (after approval; with `API_STAGING=on`, `environment: staging` does the same for staging).
- `docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>` and the same for `snipple-fetcher` list both `linux/amd64` and `linux/arm64`.
- All smoke checks pass.
- The anon test passes against the hosted project.
- The bench account's `GET /v1/me` shows `plan: "paid"`.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Deployment; Auth; Billing and quotas (hosted only); Decision log 39, 43
- `docs/plans/README.md`: Decisions taken D4, D41
