# C-01: Day-1 checkpoint merge, first VPS setup and staging deploy Implementation Plan

**After D57:** there are no lane branches. Every lane ticket is already on `main` through its own PR, so read "merge the lane branches" below as "check the lane tickets are merged to `main`"; the rest of this ticket runs on `main`.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Day-1 checkpoint merge, first VPS and Kamal setup, first deploy

**Lean start (decision 67):** the first hosted deploy is one production environment on one dedicated VPS, with no staging; `deploy/README.md` has the owner's first-deploy checklist. Read "staging" below as the single hosted instance before go-live unless staging has been switched on (`API_STAGING=on`).

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-01: Day-1 checkpoint merge, first VPS setup and staging deploy

Depends on: lane tickets green at end of day 1 · Blocks: C-02, L4A-16, L4B-13, L4C-03, L5-10 · Size: 2.5 h (day 1 evening; was 2 h, +0.5 h for the first VPS and Kamal setup and the local migration check)

The checkpoint exists so the app and extension meet real endpoints on day 2 morning (D2). It merges only what is green; unfinished lanes merge at C-02. Nothing hosted exists before this ticket, so it also sets up the VPS once and deploys by hand. C-04a automates that deploy later; C-04 is not a prerequisite here.

**Files:** Modify: none by hand except merge conflicts in shared files (there should be none). Create: `docs/plans/checkpoint-day1.md` (what merged, what didn't, known gaps, `TestWorkerPeriodicKinds` output) and `deploy/README.md` (sections "Host" (VPS provider, region, IP), "First setup", "Manual deploy", "Change an env value and redeploy", with the exact commands below).

**Lane branches** (named after the lane overview files): `lane-1-server-core`, `lane-2-fetcher-import`, `lane-3-telegram-legacy`, `lane-4a-android`, `lane-4b-web`, `lane-4c-android-features`, `lane-5-extension`, `lane-6-find-resurface`, `lane-7-billing`. A branch is green when `gh run list --branch <branch> --workflow ci.yml --limit 1 --json conclusion --jq '.[0].conclusion'` prints `success`.

- [ ] **Step 0:** `git checkout main && git pull && BASE=$(git rev-parse HEAD)` (used by the additive check in Step 4).
- [ ] **Step 1: Server lanes.** For each server lane in the order 1, 2, 7, 6, 3 (Lane 1 first: other lanes' end-to-end paths need its `ports` implementations), and only if its branch is green: `git merge --no-ff <branch>`. After each merge, run `bun run gen:check && (cd server && go test ./... -skip TestWorkerPeriodicKinds -count=1)` (local Supabase running). A lane with a red branch is skipped, not fixed by the integration owner; a merge that turns the tests red is undone with `git reset --hard HEAD~1` and the lane is listed as not merged.
- [ ] **Step 2: Client lanes.** Lanes 4b and 5 merge if `turbo run check-types test --filter=web --filter=extension` is green on their branches. Lane 4a, then Lane 4c, merge if `turbo run test --filter=android` passes locally (push CI builds no Android, decision 31). Their directories don't overlap anything.
- [ ] **Step 3: Contract changes.** Apply pending contract-change requests (each lane plan's "Contract changes requested") in one commit on `main`, `bun run gen`, tell lanes to rebase. Nothing else to wire: every lane's constructor is already in `app.ServiceModule` (decision 57). `cd server && go test ./cmd/... -run TestModesResolve -count=1` must pass after each merge.
- [ ] **Step 4: Local migration check** (before anything touches the hosted project; Review Focus 1).
  - `supabase db reset`, then `bun run --cwd server migrate:local` twice. Both runs exit 0, and the second applies nothing.
  - Additive check. This command must print nothing:
    `for f in $(git diff --name-only --diff-filter=A $BASE..HEAD -- server/internal/db/migrations/); do awk '/^-- \+goose Down/{exit} {print FILENAME": "$0}' "$f"; done | grep -iE 'drop (table|column|type|view|function|schema)|alter column .* type|rename (to|column)'`
    Also, `git diff --name-only --diff-filter=MDR $BASE..HEAD -- server/internal/db/migrations/` prints nothing, because no merged lane edits an existing migration. A hit means the lane's merge is undone and the lane is listed as not merged.
  - Run `cd server && go test ./cmd/... -run TestWorkerPeriodicKinds -count=1` and paste its output into `checkpoint-day1.md`. It stays red until every lane merges (C-02 makes it green). It may fail only on periodic kinds owned by lanes that did not merge. A missing kind from a merged lane means that lane's merge is undone.
- [ ] **Step 5: First VPS and Kamal setup (once).** The "First deploy checklist" in `deploy/README.md` replaces the image and Kamal commands in this ticket: CI publishes the images, and Kamal runs as `bun run kamal`. Run everything from the integration owner's machine, logged in with `infisical login`. `.kamal/secrets` reads Infisical with `infisical export --env=prod`.
  1. VPS: Ubuntu 24.04, one dedicated host sized from the load test (`deploy/README.md` "VPS size"; RAM covers the container limits plus kamal-proxy; whether the fetcher runs at launch is an open owner choice), in the same region as the Supabase project, with a `deploy` user and Docker installed (`deploy/README.md` "First deploy checklist"). SSH key access only; inbound limited to SSH, HTTP and HTTPS. Provider, region, address and the exact setup commands are written in the owner's private notes (`.scratch/`, never committed), not in the repo.
  2. DNS: A record (and AAAA if the VPS has IPv6) `<api-host>` → the VPS (decision 63; the names are not written in the repo). Leave it DNS-only (not proxied). The web host is the edge Worker's. kamal-proxy gets the Let's Encrypt certificate on first deploy.
  3. Infisical `prod`: every variable in `deploy/.env.example`, with these hosted values:
     - `SNIPPLE_API_URL=https://<api-host>`; `WEB_APP_URL=https://<web-host>/app`; Supabase URL, anon key and JWT settings from the hosted project.
     - `DATABASE_URL` = session pooler (port 5432) as `app_rw.<project-ref>`, never the transaction pooler, with an explicit `pool_max_conns` (about 10 for the api, 6 for the worker).
     - `SNIPPLE_DATABASE_MIGRATE_URL` = the owner on the session pooler; `SNIPPLE_DATABASE_APP_RW_PASSWORD` from `openssl rand -hex 24`.
     - `AI_GATEWAY_API_KEY`.
     - `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` of a **test bot** the integration owner creates with @BotFather. The production token is never put in Infisical before C-07, which replaces these two values.
     - `SNIPPLE_PUSH_ENABLED=true`, `FIREBASE_PROJECT_ID` and `SNIPPLE_FIREBASE_SERVICE_ACCOUNT_BASE64`: a key with the Firebase Cloud Messaging API role, from the Firebase project the user made before hour 0.
     - `POSTHOG_KEY` and `POSTHOG_HOST`, with `POSTHOG_ENVIRONMENT=staging` until go-live (C-04a switches it to `production`).
     - `KAMAL_REGISTRY_PASSWORD`: a GitHub token with `read:packages`, for the VPS to pull from GHCR.
     - Everything else stays at its `.env.example` default. `ADMIN_PASSWORD` stays empty (C-04c), and so does `SNIPPLE_TELEGRAM_OPERATOR_CHAT_ID` (C-04c).
  4. Images: `SHA=$(git rev-parse HEAD)`. Log in with `echo $GHCR_TOKEN | docker login ghcr.io -u <github user> --password-stdin`, using a token with `write:packages`. Then build and push both images:
     - `docker buildx build --platform linux/amd64 -f deploy/server.Dockerfile -t ghcr.io/omkar273/snipple-server:$SHA --push .`
     - `docker buildx build --platform linux/amd64 -f deploy/fetcher.Dockerfile --target final -t ghcr.io/omkar273/snipple-fetcher:$SHA --push .`
  5. `kamal setup --skip-push --version=$SHA`. This installs Docker and kamal-proxy, creates `fetchnet`, boots the `egress-proxy` accessory, then deploys. The pre-deploy hook runs `migrate` with the owner credentials.
  Record steps 1–5 in `deploy/README.md`, with these two follow-up commands:
  - "Manual deploy": step 4, then `kamal deploy --skip-push --version=$SHA`.
  - "Change an env value and redeploy": edit the value in Infisical `prod`, then `kamal deploy --skip-push --version=<sha>`, where `<sha>` is the version `kamal app version` prints. Kamal re-reads `.kamal/secrets` on every deploy.
- [ ] **Step 6: Gate and first deploy.** Gate: the isolation tests (`cd server && go test ./internal/db/ -run 'RLS|CrossUser|Anon|SecurityDefiner|PublicView|BypassRLS' -count=1`) and every merged lane's gate tests (C-02 Step 3 table, rows of merged lanes) are green. Step 5's `kamal setup` is the first deploy. Later deploys today use "Manual deploy". If Lane 2's SSRF suite is not green yet, run `kamal app stop --roles=fetcher` after every deploy, and say so in `checkpoint-day1.md`:
  - On hosted, `fetcher` is a Kamal role, not a Compose service.
  - Every later `kamal deploy` boots it again, so repeat the stop until the gate passes.
  - While it is stopped, live saves of URL-only items stay `queued`; uploads with page text still process.
- [ ] **Step 6b: Supabase sign-in.** On the hosted Supabase project, turn on the Google provider with the Google OAuth web client id and secret from Infisical (Lane 4a overview: "web client id in Infisical", made before hour 0). Set Site URL `https://<web-host>/app`. Add the redirect URLs Lanes 4a, 4b and 5 post: `https://<web-host>/app/**`, `snipple://**`, the dev extension's `https://<id>.chromiumapp.org/**` and Firefox's `https://<hash>.extensions.allizom.org/**`. This lets day-2 testing sign in. Record the two extension redirect URLs in `checkpoint-day1.md`. The Firefox one stays the same for the store build, because the gecko id is fixed; C-05's self-host doc copies it. C-04a Step 3 re-checks them for launch.
- [ ] **Step 7: Telegram on the first instance.** Run the README "Cross-lane end-to-end paths" Telegram row ("link → save → ready reply with related saves → `/find`") with the test bot.
- [ ] **Step 8:** Post the instance URL, `/v1/config` output and `checkpoint-day1.md` to the team.

**Done when:** `curl -s https://<domain>/v1/config` returns the hosted Supabase URL, `curl -s https://<domain>/healthz` → `{"ok":true}`, `docs/plans/checkpoint-day1.md` lists every lane as merged or not with the reason (and holds the `TestWorkerPeriodicKinds` output), and `deploy/README.md` has the first-setup and manual-deploy commands that were run.
