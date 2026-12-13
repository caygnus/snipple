---
id: C-04a
title: "Deploy job and production settings"
lane: phase-c-integrate-ship
size_h: 1.0
waits_for: [C-02]
blocks: [C-03, C-04b, C-04c, C-05, C-06b, C-07, C-08a]
features: []
split_from: C-04
---

# C-04a: Deploy job and production settings

## Why

C-01 set up the VPS and deployed by hand. From now on, every merge to `main` must deploy itself, and the hosted instance at `snipple.caygnus.com` must carry production settings before users and the end-to-end paths touch it. Owner: the integration owner.

## What it must do

- `.github/workflows/deploy.yml` runs on `workflow_run` of the CI workflow (the `name:` of A-11's `.github/workflows/ci.yml`), `types: [completed]`, `branches: [main]`. The job runs only when all three hold:
  - `github.event.workflow_run.conclusion == 'success'`;
  - `head_branch == 'main'`;
  - `event == 'push'`.
- One deploy at a time: `concurrency: {group: deploy, cancel-in-progress: false}`.
- The job builds and pushes both images to GHCR for `linux/amd64` and `linux/arm64` as one multi-arch tag (D58), so any server pulls the image for its own CPU; tagged with `github.event.workflow_run.head_sha`:
  - the server image;
  - the fetcher image, built with `--target final`.
- Then it runs `kamal deploy --skip-push --version=<that sha>`. The `images` job in CI only builds the images; this job pushes them, and that SHA tag is the version Kamal deploys.
- Kamal 2.12.0 is installed on the runner with `gem install kamal -v 2.12.0`, next to the Infisical CLI. Kamal's Docker image (`ghcr.io/basecamp/kamal:v2.12.0`) has no `infisical` binary, and `.kamal/secrets` calls it. The runner logs in through the Infisical machine identity.
- The pre-deploy hook runs `migrate` with owner credentials. A failed migration aborts before any container changes. Rollback is `kamal rollback <previous sha>`; migrations are additive (C-02).
- Production values in Infisical `prod` (C-01 filled the rest):
  - `POSTHOG_ENVIRONMENT=production`;
  - `SNIPPLE_ANDROID_PLAY_URL=https://play.google.com/store/apps/details?id=com.caygnus.snipple`, which `ServerConfig.play_url` reads (L7-10's `getConfig`);
  - `SNIPPLE_ANDROID_CERT_SHA256` with the upload key's SHA-256 from L4A-15.
- Values that stay as they are: the Telegram test bot until C-07; Dodo `test_mode` until C-03 Path 4 and C-08d.
- Supabase hosted settings:
  - Data API exposed schemas: `public`, `graphql_public` only;
  - Google provider and email (magic link), with "Confirm email" on;
  - Site URL and redirect URLs for web (the app host, `https://app.snipple.caygnus.com`, decision 58 and L4B-17), Android and both extensions (C-08c adds the store-assigned Chrome id later);
  - OAuth 2.1 server and dynamic registration, if S1 was go.
  - Re-run A-09's anon test against the hosted project.
- The benchmark account (for C-06b) is a hosted user on the paid plan, set by SQL as owner (`plan = 'paid'`, `paid_until = '2099-12-31'`):
  - The dashboard creates it with a password, auto-confirmed.
  - Its credentials go in Infisical `prod` under the folder `/bench` (`SNIPPLE_URL`, `SNIPPLE_EMAIL`, `SNIPPLE_PASSWORD`). That folder is not exported to the containers.
  - The free plan's 100 saves a month would stop the 200-post ingest.
- Smoke:
  - `/` → 200 HTML; `/healthz` → `{"ok":true}`; `/v1/nope` → JSON 404, not HTML;
  - `/.well-known/oauth-protected-resource` and `/.well-known/assetlinks.json` → JSON;
  - `/v1/config` has `play_url`; `/v1/items` without a token → 401;
  - one `worker`, one `fetcher`, and `api` healthy.

## Gives

- `.github/workflows/deploy.yml`.
- Multi-arch (`linux/amd64`, `linux/arm64`) images in GHCR, and `config/deploy.yml` `builder.arch: [amd64, arm64]` so a manual `kamal deploy` builds both too.
- `deploy/README.md` sections "Deploy job", "Rollback" (`kamal rollback <previous sha>`), "Logs" (`kamal app logs --roles=<role>`).
- The hosted instance with production settings, deploying itself from `main`.
- The paid benchmark account and its credentials in Infisical `/bench`.

## Uses

- Merged, gated, protected `main` from C-02.
- The VPS, Kamal setup, Infisical `prod`, `deploy/README.md` and the test bot from C-01.
- `config/deploy.yml`, `.kamal/secrets`, `.kamal/hooks/pre-deploy` from A-10; job names from A-11; the anon test from A-09; `assetlinks.json` and `getConfig` from L7-10; `.well-known/oauth-protected-resource` from L6-05; the upload key's SHA-256 from L4A-15; paid limits (`limits.paid.*`) from A-02; `IsPaid` from L7-03.

## Out of scope

- VPS, DNS and the first `kamal setup`: C-01.
- Load-tested deploys and rollback: C-04b. Monitoring, River dashboard, backups: C-04c.
- The user paths: C-03. Self-host docs: C-05.
- Switching the production Telegram bot: C-07. Play signing key and Dodo live keys: C-08b, C-08d.

## Done when

- Merging this ticket's PR runs `deploy.yml` green with no manual step, and `kamal app version` prints the merge commit's SHA.
- `docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>` and the same for `snipple-fetcher` list both `linux/amd64` and `linux/arm64`.
- All smoke checks pass.
- The anon test passes against the hosted project.
- The bench account's `GET /v1/me` shows `plan: "paid"`.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Deployment; Auth; Billing and quotas (hosted only); Decision log 39, 43
- `docs/plans/README.md`: Decisions taken D4, D41
- [A-10 plan](../A-10-kamal-hosted-compose-self-host/plan.md), [A-11 plan](../A-11-ci/plan.md)
