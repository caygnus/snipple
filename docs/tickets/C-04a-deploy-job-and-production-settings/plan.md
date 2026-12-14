# C-04a: Staging and production deploy pipeline, and production settings Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deploy job and production settings (split from C-04: Production deploy and operations)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-04a: Staging and production deploy pipeline, and production settings

Split from C-04 · Depends on: C-02, C-04d · Blocks: C-03, C-04b, C-04c, C-05, C-06b, C-07, C-08a · Size: 1.5 h · Owner: integration owner

**Lean start (decision 67):** the first hosted deploy is one production environment, so the staging half of this ticket is built but stays off until the repository variable `API_STAGING=on` is set. With it off the pipeline is `build` → `migrate-production` → `deploy-production` → `smoke-production`, the last three waiting for the owner's approval; with it on, decision 62's chain applies as written below.

**Files:** Create: `.github/workflows/deploy.yml`. Modify: `deploy/README.md` (add "Deploy job", "Rollback", "Logs"). The change goes to `main` by PR (branch protection from C-02).

- [ ] **Step 1: Destinations.** Split `config/deploy.yml` into the shared file (add the per-container resource limits and the explicit `pool_max_conns` follow-ups from the load test, `deploy/README.md` "VPS size") plus `config/deploy.staging.yml` (`service: snipple-staging`, the staging host, its own network and volume names, and resource limits low enough that production keeps its full budget) and `config/deploy.production.yml` (`service: snipple`, the production host, the existing network, volume and limits). `.kamal/secrets.staging` and `.kamal/secrets.production` run `infisical export --env=staging|prod`. The pre-deploy hook takes the network name from the destination.
- [ ] **Step 2: Pipeline jobs.** In `.github/workflows/deploy.yml`, after C-04d's `digests`:
  - `migrate-staging` (`environment: staging`, `needs: digests`, `if: vars.API_STAGING == 'on'`) → `deploy-staging` → `smoke-staging`;
  - `migrate-production` (`environment: production`, `needs: smoke-staging` when `API_STAGING=on`, else `needs: digests`) → `deploy-production` → `smoke-production`.
  - Each `migrate-*`: Infisical OIDC login for that environment, then `docker run --rm -e SNIPPLE_MIGRATE_DATABASE_URL -e SNIPPLE_APP_RW_PASSWORD <server digest> migrate`.
  - Each `deploy-*`: `ruby/setup-ruby`, `gem install kamal -v 2.12.0`, Infisical CLI, `webfactory/ssh-agent` with `DEPLOY_SSH_PRIVATE_KEY` read from Infisical `/deploy`, `ssh-keyscan`, then `kamal deploy -d <env> --skip-push --version=$SHA`; `kamal accessory reboot fetcher -d <env>` / `egress-proxy` only when that digest differs from the running one.
  - Each `smoke-*`: the Step 4 checks against that environment's host; a failure fails the run and is visible on the commit.
  - `permissions: {contents: read, id-token: write}` per job; `concurrency: {group: deploy-<env>, cancel-in-progress: false}`.
- [ ] **Step 3: GitHub environments.** `staging` (created only when `API_STAGING` is turned on): deployment branches `main` only. `production`: required reviewer the owner, deployment branches `main` only. No environment secrets: the SSH deploy key is in Infisical `/deploy`. Infisical: one machine identity per environment, with OIDC auth bound to that GitHub environment (details in the owner's private notes (`.scratch/`, never committed)).
- [ ] **Step 3b: Rollback.** `.github/workflows/rollback.yml` as in the spec, plus `deploy/README.md` sections "Deploy pipeline", "Approve a production deploy", "Rollback", "Logs" (`kamal app logs -d <env> --roles=api|worker|fetcher`).
- [ ] **Step 4a: Production values.** In Infisical `prod`, set three values:
  - `POSTHOG_ENVIRONMENT=production`.
  - `SNIPPLE_ANDROID_PLAY_URL=https://play.google.com/store/apps/details?id=com.caygnus.snipple` (config `android.play_url`, read by `getConfig` into `ServerConfig.play_url`; the page shows the app to testers once C-08b's closed test is live).
  - `SNIPPLE_ANDROID_CERT_SHA256` = the upload key's SHA-256 from L4A-15 (C-08b adds the Play App Signing key's).

  Leave the rest alone. `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` stay on C-01's test bot until C-07. Dodo stays `test_mode` with `BILLING_UPGRADE_ENABLED=true` until C-03 Path 4; C-03 then turns the flag off and C-08d does the live switch. Check the host has memory headroom for the container limits (with staging on, for both environments').
- [ ] **Step 3: Supabase settings (hosted).**
  - Data API exposed schemas: `public` and `graphql_public` only (not `app`).
  - Auth providers:
    - Google, as C-01 Step 6b set it up.
    - Email, which serves magic links and password sign-in: "Confirm email" on, rate limits at defaults.
  - Site URL `https://<web-host>/app`. Redirect URLs:
    - web: `https://<web-host>/app/**`;
    - Android: `snipple://**`;
    - the dev Chrome extension: `https://<dev-id>.chromiumapp.org/**`;
    - Firefox: `https://<hash>.extensions.allizom.org/**` (L5-03 posts both values; C-08c adds the store-assigned Chrome id).
  - If S1 was go: OAuth 2.1 server on, dynamic client registration on, authorization URL `https://<web-host>/app/oauth/consent`.
  - Re-run the isolation suite's anon test against the hosted project with its anon key: `cd server && SUPABASE_URL=https://<ref>.supabase.co SUPABASE_ANON_KEY=… go test ./internal/db/ -run Anon -count=1` (the test reads the URL and key from env when set).
- [ ] **Step 3b: Benchmark account.** C-06b's account must not hit the free plan's `LIMIT_FREE_SAVES`, so it goes on the paid plan by SQL, with a far-future `paid_until` so the daily billing sync never downgrades it. Create the user in the Supabase dashboard (auto-confirmed, strong random password), keep its credentials only in Infisical in a folder the containers do not read, sign in once so the app row exists, then set `plan = 'paid'` as owner. Check `GET /v1/me` shows `plan: "paid"` and `usage.limits.saves: 2000`. The exact commands are in the owner's private notes (`.scratch/`, never committed).
- [ ] **Step 4: Smoke.**
  - `curl -sI https://snipple.caygnus.com/` and `https://<web-host>/app/` → 200, `content-type: text/html` (the edge Worker; its own deploy, so this only checks it is up).
  - `curl -s https://<api-host>/healthz` → `{"ok":true}`.
  - `curl -s -w '\n%{http_code}' https://<api-host>/v1/nope` → JSON `{"code":…}` with 404.
  - `curl -s https://<api-host>/.well-known/oauth-protected-resource` → JSON naming `<SUPABASE_URL>/auth/v1`.
  - `curl -s https://snipple.caygnus.com/.well-known/assetlinks.json` → JSON with `com.caygnus.snipple` and the fingerprints in `SNIPPLE_ANDROID_CERT_SHA256` (D41).
  - `curl -s https://<api-host>/v1/config | jq -r .play_url` → the Play URL above.
  - `curl -s -o /dev/null -w '%{http_code}' https://<api-host>/v1/items` → 401.
  - `kamal app details` shows one `worker` and one `fetcher` container, and `api` healthy behind kamal-proxy.

**Done when:**
- Merging this ticket's PR builds the images and waits on the `production` environment; after the owner approves, `kamal app version -d production` prints the merge SHA. With `API_STAGING=on`, staging deploys first with no manual step and prints the same SHA.
- `rollback.yml` with `environment: production` and the previous SHA rolls production back (after approval).
- `docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>` (and `snipple-fetcher`, `snipple-egress-proxy`) lists both `linux/amd64` and `linux/arm64`.
- Every Step 4 check passes.
- The Step 3 anon test passes against the hosted project.
- The bench account's `GET /v1/me` shows `plan: "paid"`.
