# C-04a: Deploy job and production settings Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deploy job and production settings (split from C-04: Production deploy and operations)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-04a: Deploy job and production settings

Split from C-04 · Depends on: C-02 · Blocks: C-03, C-04b, C-04c, C-05, C-06b, C-07, C-08a · Size: 1 h · Owner: integration owner

**Files:** Create: `.github/workflows/deploy.yml`. Modify: `deploy/README.md` (add "Deploy job", "Rollback", "Logs"). The change goes to `main` by PR (branch protection from C-02).

- [ ] **Step 1: Deploy job.** Write `.github/workflows/deploy.yml`:
  - Trigger: `on: workflow_run: {workflows: [<the name: of .github/workflows/ci.yml>], types: [completed], branches: [main]}`.
  - Job `deploy`, `runs-on: ubuntu-24.04`, with:
    - `if: github.event.workflow_run.conclusion == 'success' && github.event.workflow_run.head_branch == 'main' && github.event.workflow_run.event == 'push'`;
    - `concurrency: {group: deploy, cancel-in-progress: false}`;
    - `permissions: {contents: read, packages: write}`;
    - `env: SHA: ${{ github.event.workflow_run.head_sha }}`.
  - Steps:
    1. `actions/checkout` with `ref: ${{ env.SHA }}`.
    2. `docker/login-action` to `ghcr.io` with `GITHUB_TOKEN`.
    3. `docker/setup-qemu-action` and `docker/setup-buildx-action`, then build and push both images as multi-arch tags `:$SHA` (D58). The Go stages cross-compile on the runner's platform; only the fetcher's download-and-copy stages run under emulation:
       - `docker buildx build --platform linux/amd64,linux/arm64 -f deploy/server.Dockerfile -t ghcr.io/omkar273/snipple-server:$SHA --push .`
       - `docker buildx build --platform linux/amd64,linux/arm64 -f deploy/fetcher.Dockerfile --target final -t ghcr.io/omkar273/snipple-fetcher:$SHA --push .`
       - The same for `deploy/egress-proxy` → `ghcr.io/omkar273/snipple-egress-proxy:$SHA`.
       - In `config/deploy.yml`, set `builder: arch: [amd64, arm64]` so a manual `kamal deploy` builds both as well.
    4. `ruby/setup-ruby` (Ruby 3.4), then `gem install kamal -v 2.12.0`. Kamal's Docker image is not used: it has no `infisical` binary, and `.kamal/secrets` calls `infisical export`.
    5. Install the Infisical CLI from Infisical's apt repository. Then set `INFISICAL_TOKEN` in `$GITHUB_ENV` from `infisical login --method=universal-auth --client-id=${{ secrets.INFISICAL_CLIENT_ID }} --client-secret=${{ secrets.INFISICAL_CLIENT_SECRET }} --silent --plain`.
    6. `webfactory/ssh-agent` with `secrets.KAMAL_SSH_PRIVATE_KEY`, plus `ssh-keyscan <VPS IP from deploy/README.md> >> ~/.ssh/known_hosts`.
    7. `kamal deploy --skip-push --version=$SHA`.
  - The pre-deploy hook (A-10) runs `migrate` with the owner credentials only; a failed migration aborts before any container changes. Rollback is `kamal rollback <previous sha>`: migrations are additive, and C-02 refuses one that is not.
  - Actions secrets to add: `KAMAL_SSH_PRIVATE_KEY` (a deploy key in the VPS's `root` `authorized_keys`), `INFISICAL_CLIENT_ID` and `INFISICAL_CLIENT_SECRET` (a machine identity with read access to `prod`).
  - `deploy/README.md` gains three sections:
    - "Deploy job": what triggers it, and where its logs are.
    - "Rollback": `kamal rollback <previous sha>`, where the SHAs come from `kamal app containers` or the GHCR tags.
    - "Logs": `kamal app logs --roles=api|worker|fetcher`.
- [ ] **Step 2: Production values.** In Infisical `prod`, set three values:
  - `POSTHOG_ENVIRONMENT=production`.
  - `SNIPPLE_ANDROID_PLAY_URL=https://play.google.com/store/apps/details?id=com.caygnus.snipple` (config `android.play_url`, read by L7-10's `getConfig` into `ServerConfig.play_url`; the page shows the app to testers once C-08b's closed test is live).
  - `SNIPPLE_ANDROID_CERT_SHA256` = the upload key's SHA-256 from L4A-15 (C-08b adds the Play App Signing key's).

  Leave the rest alone. `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` stay on C-01's test bot until C-07. Dodo stays `test_mode` with `BILLING_UPGRADE_ENABLED=true` until C-03 Path 4; C-03 then turns the flag off and C-08d does the live switch. `ssh root@<VPS> free -m`: "available" ≥ 2,600 MB, which covers the `config/deploy.yml` limits (api 512, worker 768, fetcher 1,024, proxy 128) plus headroom.
- [ ] **Step 3: Supabase settings (hosted).**
  - Data API exposed schemas: `public` and `graphql_public` only (not `app`).
  - Auth providers:
    - Google, as C-01 Step 6b set it up.
    - Email, which serves magic links and password sign-in: "Confirm email" on, rate limits at defaults.
  - Site URL `https://snipple.caygnus.com`. Redirect URLs:
    - web: `https://snipple.caygnus.com/**`;
    - Android: `snipple://**`;
    - the dev Chrome extension: `https://<dev-id>.chromiumapp.org/**`;
    - Firefox: `https://<hash>.extensions.allizom.org/**` (L5-03 posts both values; C-08c adds the store-assigned Chrome id).
  - If S1 was go: OAuth 2.1 server on, dynamic client registration on, authorization URL `https://snipple.caygnus.com/oauth/consent`.
  - Re-run A-09's anon test against the hosted project with its anon key: `cd server && SUPABASE_URL=https://<ref>.supabase.co SUPABASE_ANON_KEY=… go test ./internal/db/ -run Anon -count=1` (the test reads the URL and key from env when set).
- [ ] **Step 3b: Benchmark account.** C-06b's account must not hit the free plan's `LIMIT_FREE_SAVES` (100 a month), so it goes on the paid plan by SQL.
  1. Supabase dashboard → Authentication → Users → Add user → Create new user: the email `<integration owner's address with +bench>` and a password from `openssl rand -base64 24`, with "Auto Confirm User" on. No mail is sent.
  2. Infisical `prod`, folder `/bench`: `SNIPPLE_URL=https://snipple.caygnus.com`, `SNIPPLE_EMAIL`, `SNIPPLE_PASSWORD`. `.kamal/secrets` exports the root folder only, so the containers never see these.
  3. Sign in once so the app row exists:
     `TOKEN=$(curl -s "https://<ref>.supabase.co/auth/v1/token?grant_type=password" -H "apikey: $SUPABASE_ANON_KEY" -H 'content-type: application/json' -d "{\"email\":\"$SNIPPLE_EMAIL\",\"password\":\"$SNIPPLE_PASSWORD\"}" | jq -r .access_token)`
     then `curl -s https://snipple.caygnus.com/v1/me -H "Authorization: Bearer $TOKEN"`.
  4. As owner: `psql "$MIGRATE_DATABASE_URL" -c "update app.users set plan = 'paid', paid_until = '2099-12-31' where id = (select id from auth.users where email = '<bench email>')"`.
     - A far-future `paid_until` keeps the user out of `app.users_due_billing_sync()` (L7-01), so the daily sync never downgrades it.
     - L7-03's `IsPaid` returns true.
  5. Check: `GET /v1/me` → `plan: "paid"`, `usage.limits.saves: 2000`.
- [ ] **Step 4: Smoke.**
  - `curl -sI https://snipple.caygnus.com/` → 200, `content-type: text/html`.
  - `curl -s https://snipple.caygnus.com/healthz` → `{"ok":true}`.
  - `curl -s -w '\n%{http_code}' https://snipple.caygnus.com/v1/nope` → JSON `{"code":…}` with 404, not the web app's HTML.
  - `curl -s https://snipple.caygnus.com/.well-known/oauth-protected-resource` → JSON naming `<SUPABASE_URL>/auth/v1`.
  - `curl -s https://snipple.caygnus.com/.well-known/assetlinks.json` → JSON with `com.caygnus.snipple` and the fingerprints in `SNIPPLE_ANDROID_CERT_SHA256` (D41).
  - `curl -s https://snipple.caygnus.com/v1/config | jq -r .play_url` → the Play URL above.
  - `curl -s -o /dev/null -w '%{http_code}' https://snipple.caygnus.com/v1/items` → 401.
  - `kamal app details` shows one `worker` and one `fetcher` container, and `api` healthy behind kamal-proxy.

**Done when:**
- Merging this ticket's PR runs `deploy.yml` green with no manual step, and `kamal app version` prints the merge commit's SHA.
- `docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>` (and `snipple-fetcher`, `snipple-egress-proxy`) lists both `linux/amd64` and `linux/arm64`.
- Every Step 4 check passes.
- The Step 3 anon test passes against the hosted project.
- The bench account's `GET /v1/me` shows `plan: "paid"`.
