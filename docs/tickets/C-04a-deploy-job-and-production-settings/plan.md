# C-04a: Staging and production deploy pipeline, and production settings Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deploy job and production settings (split from C-04: Production deploy and operations)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-04a: Staging and production deploy pipeline, and production settings

Split from C-04 · Depends on: C-02, C-04d · Blocks: C-03, C-04b, C-04c, C-05, C-06b, C-07, C-08a · Size: 1.5 h · Owner: integration owner

**Files:** Create: `.github/workflows/deploy.yml`. Modify: `deploy/README.md` (add "Deploy job", "Rollback", "Logs"). The change goes to `main` by PR (branch protection from C-02).

- [ ] **Step 1: Destinations.** Split `config/deploy.yml` into the shared file plus `config/deploy.staging.yml` (`service: snipple-staging`, staging host, `fetchnet-staging`, volume `media-staging`, limits api 256 MB, worker 384 MB, fetcher 512 MB, proxy 64 MB, CPU 0.5 each) and `config/deploy.production.yml` (`service: snipple`, production host, `fetchnet`, `media`, the A-10 limits). `.kamal/secrets.staging` and `.kamal/secrets.production` run `infisical export --env=staging|prod`. The pre-deploy hook takes the network name from the destination.
- [ ] **Step 2: Pipeline jobs.** In `.github/workflows/deploy.yml`, after C-04d's `digests`:
  - `migrate-staging` (`environment: staging`, `needs: digests`) → `deploy-staging` → `smoke-staging`;
  - `migrate-production` (`environment: production`, `needs: smoke-staging`) → `deploy-production` → `smoke-production`.
  - Each `migrate-*`: Infisical OIDC login for that environment, then `docker run --rm -e SNIPPLE_MIGRATE_DATABASE_URL -e SNIPPLE_APP_RW_PASSWORD <server digest> migrate`.
  - Each `deploy-*`: `ruby/setup-ruby`, `gem install kamal -v 2.12.0`, Infisical CLI, `webfactory/ssh-agent` with `secrets.KAMAL_SSH_PRIVATE_KEY`, `ssh-keyscan`, then `kamal deploy -d <env> --skip-push --version=$SHA`; `kamal accessory reboot fetcher -d <env>` / `egress-proxy` only when that digest differs from the running one.
  - Each `smoke-*`: the Step 4 checks against that environment's host; a failure fails the run and is visible on the commit.
  - `permissions: {contents: read, id-token: write}` per job; `concurrency: {group: deploy-<env>, cancel-in-progress: false}`.
- [ ] **Step 3: GitHub environments.** `staging`: deployment branches `main` only. `production`: required reviewer the owner, deployment branches `main` only. Environment secrets: `KAMAL_SSH_PRIVATE_KEY` in both. Infisical: one machine identity per environment with OIDC auth bound to `repo:omkar273/snipple:environment:<env>`.
- [ ] **Step 3b: Rollback.** `.github/workflows/rollback.yml` as in the spec, plus `deploy/README.md` sections "Deploy pipeline", "Approve a production deploy", "Rollback", "Logs" (`kamal app logs -d <env> --roles=api|worker|fetcher`).
- [ ] **Step 4a: Production values.** In Infisical `prod`, set three values:
  - `POSTHOG_ENVIRONMENT=production`.
  - `SNIPPLE_ANDROID_PLAY_URL=https://play.google.com/store/apps/details?id=com.caygnus.snipple` (config `android.play_url`, read by L7-10's `getConfig` into `ServerConfig.play_url`; the page shows the app to testers once C-08b's closed test is live).
  - `SNIPPLE_ANDROID_CERT_SHA256` = the upload key's SHA-256 from L4A-15 (C-08b adds the Play App Signing key's).

  Leave the rest alone. `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` stay on C-01's test bot until C-07. Dodo stays `test_mode` with `BILLING_UPGRADE_ENABLED=true` until C-03 Path 4; C-03 then turns the flag off and C-08d does the live switch. `ssh root@<VPS> free -m`: "available" ≥ 2,600 MB, which covers the `config/deploy.yml` limits (api 512, worker 768, fetcher 1,024, proxy 128) plus headroom.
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
  - Re-run A-09's anon test against the hosted project with its anon key: `cd server && SUPABASE_URL=https://<ref>.supabase.co SUPABASE_ANON_KEY=… go test ./internal/db/ -run Anon -count=1` (the test reads the URL and key from env when set).
- [ ] **Step 3b: Benchmark account.** C-06b's account must not hit the free plan's `LIMIT_FREE_SAVES` (100 a month), so it goes on the paid plan by SQL.
  1. Supabase dashboard → Authentication → Users → Add user → Create new user: the email `<integration owner's address with +bench>` and a password from `openssl rand -base64 24`, with "Auto Confirm User" on. No mail is sent.
  2. Infisical `prod`, folder `/bench`: `SNIPPLE_URL=https://<api-host>`, `SNIPPLE_EMAIL`, `SNIPPLE_PASSWORD`. `.kamal/secrets` exports the root folder only, so the containers never see these.
  3. Sign in once so the app row exists:
     `TOKEN=$(curl -s "https://<ref>.supabase.co/auth/v1/token?grant_type=password" -H "apikey: $SUPABASE_ANON_KEY" -H 'content-type: application/json' -d "{\"email\":\"$SNIPPLE_EMAIL\",\"password\":\"$SNIPPLE_PASSWORD\"}" | jq -r .access_token)`
     then `curl -s https://<api-host>/v1/me -H "Authorization: Bearer $TOKEN"`.
  4. As owner: `psql "$MIGRATE_DATABASE_URL" -c "update app.users set plan = 'paid', paid_until = '2099-12-31' where id = (select id from auth.users where email = '<bench email>')"`.
     - A far-future `paid_until` keeps the user out of `app.users_due_billing_sync()` (L7-01), so the daily sync never downgrades it.
     - L7-03's `IsPaid` returns true.
  5. Check: `GET /v1/me` → `plan: "paid"`, `usage.limits.saves: 2000`.
- [ ] **Step 4: Smoke.**
  - `curl -sI https://snipple.caygnus.com/` and `https://<web-host>/app/` → 200, `content-type: text/html` (the edge Worker, L4B-17; its own deploy, so this only checks it is up).
  - `curl -s https://<api-host>/healthz` → `{"ok":true}`.
  - `curl -s -w '\n%{http_code}' https://<api-host>/v1/nope` → JSON `{"code":…}` with 404.
  - `curl -s https://<api-host>/.well-known/oauth-protected-resource` → JSON naming `<SUPABASE_URL>/auth/v1`.
  - `curl -s https://snipple.caygnus.com/.well-known/assetlinks.json` → JSON with `com.caygnus.snipple` and the fingerprints in `SNIPPLE_ANDROID_CERT_SHA256` (D41).
  - `curl -s https://<api-host>/v1/config | jq -r .play_url` → the Play URL above.
  - `curl -s -o /dev/null -w '%{http_code}' https://<api-host>/v1/items` → 401.
  - `kamal app details` shows one `worker` and one `fetcher` container, and `api` healthy behind kamal-proxy.

**Done when:**
- Merging this ticket's PR deploys to staging with no manual step (`kamal app version -d staging` prints the merge SHA), then waits on the `production` environment; after the owner approves, `kamal app version -d production` prints the same SHA.
- `rollback.yml` with `environment: staging` and the previous SHA rolls staging back.
- `docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>` (and `snipple-fetcher`, `snipple-egress-proxy`) lists both `linux/amd64` and `linux/arm64`.
- Every Step 4 check passes.
- The Step 3 anon test passes against the hosted project.
- The bench account's `GET /v1/me` shows `plan: "paid"`.
