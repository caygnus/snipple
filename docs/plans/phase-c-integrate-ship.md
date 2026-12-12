# Phase C: Integrate and Ship Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Merge the seven lanes, prove the security gates, put the hosted instance live (web app, Telegram, MCP), confirm self-hosting works, publish fresh benchmark results, and start every store submission.

**Architecture:** One integration owner merges lane branches into `main` twice: a checkpoint at the end of day 1 (C-01, user decision D2) and the final merge on day 2 (C-02). Lanes never touched wiring (Phase A pre-wired every package), so merges are mostly lane directories plus migration files in separate number blocks. Hosted deploy is CI → GHCR images → `kamal deploy` (its pre-deploy hook runs `migrate`; kamal-proxy switches traffic after `/healthz` passes and drains requests); self-host stays on Docker Compose.

**Tech Stack:** GitHub Actions, GHCR, Kamal 2.12.0 (hosted; architecture decision 39), Docker Compose + Caddy 2 (self-host), Supabase (hosted project), PostHog (EU project), UptimeRobot, `pg_dump` + `rclone` to Cloudflare R2, Gradle (Android release builds in GitHub Actions), Chrome Web Store, Firefox Add-ons, Google Play Console, Dodo Payments, Infisical, Firebase (FCM); benchmark runner in Python (`uv`, `httpx`).

**Spec:** `docs/roadmap.md` Phase C and "Risks accepted"; `docs/architecture.md` Deployment, Tools and packages (Infrastructure and operations), Calls made for the builder (Benchmark); `bench/PROTOCOL.md`; `docs/plans/README.md` (decisions D1-D9, cross-lane paths).

## Global Constraints

- `<domain>` in this plan is the hosted domain `snipple.caygnus.com` (architecture decision 43: web, API, `/mcp`, public pages, OAuth redirects, App Links). Code and config read it from `SNIPPLE_PUBLIC_URL`; nothing hard-codes it.
- **Deploy is blocked until the gate tests pass** (roadmap): isolation, SSRF, quota concurrency, payment webhook, MCP/REST token separation, public page fields. No manual override.
- Database connection: Supabase session pooler or direct; never the transaction pooler.
- Migrations run as a deploy step, never at app start (D4): Kamal's pre-deploy hook on hosted, `docker compose --profile tools run --rm migrate` on self-host.
- Secrets: Infisical on hosted (`.kamal/secrets` reads them with `infisical export` through a machine identity in CI); `deploy/.env` only for self-host; never committed.
- Exactly one `worker` role container (Telegram long-poller); during a Kamal deploy the old and new pollers overlap briefly and the poller backs off on Telegram's 409 (Lane 3); the Python bot is stopped before the Go worker first polls.
- Benchmark: public posts only; Python-era results archived, not compared (architecture).
- Store reality (roadmap): new personal Play accounts need a 14-day closed test with 12+ testers before production; extension reviews take days. "Ship" at the end of day 2 means the hosted instance is live and every submission has started.

## Review Focus

1. Running migrations against the hosted project with a lane migration that conflicts with another lane's (same object name in two blocks): C-02 Step 2 applies all migrations to a fresh local Supabase before anything touches hosted.
2. Two Telegram consumers on one token (Python bot still running) → `409 Conflict` from `getUpdates` and lost messages: C-07 stops the Python bot first and checks `getWebhookInfo`/logs.
3. The api's web-bundle fallback serving `index.html` for API 404s (route order): C-04 smoke checks that `GET /v1/nope` returns JSON 404, not HTML.
4. A test account or test data from the checkpoint left in the hosted project at launch: C-09 lists and deletes checkpoint users.
5. Backups that can't be restored: C-04 restores the first dump into a scratch local Supabase once.

---

## Ticket graph

```mermaid
graph LR
  C01[C-01 day-1 checkpoint merge + staging deploy] --> C02[C-02 final merge + all gates]
  C02 --> C03[C-03 end-to-end paths]
  C02 --> C04[C-04 production deploy + ops]
  C04 --> C03
  C03 --> C09[C-09 go-live]
  C04 --> C05[C-05 self-host check]
  C04 --> C06[C-06 benchmark]
  C04 --> C07[C-07 Telegram cutover + legacy move]
  C02 --> C08[C-08 store submissions]
  C07 --> C09
  C05 --> C09
```

| Track | Tickets, in order | Who |
|---|---|---|
| Integration (critical path) | C-01 → C-02 → C-04 → C-03 → C-09 | integration owner |
| Integration owner during Phase B (D45) | L2-05 (fetcher and egress-proxy images, day 1), L2-06 (SSRF gate suite, day 2 morning on the C-01 checkpoint) | integration owner |
| Parallel after C-04 | C-05, C-06, C-07 | lane owners freed after C-02 (Lane 2 owner → C-05, Lane 1 owner → C-06, Lane 3 owner → C-07) |
| Parallel after C-02 | C-08 | Lane 4a owner (Play), Lane 4b owner (privacy page), Lane 5 owner (Chrome, Firefox), Lane 7 owner (Dodo live) |

---

### C-01: Day-1 checkpoint merge and staging deploy

Depends on: lane tickets green at end of day 1 · Blocks: C-02, Lanes 4 and 5 day-2 testing · Size: 2 h (day 1 evening)

The checkpoint exists so the app and extension meet real endpoints on day 2 morning (D2). It merges only what is green; unfinished lanes merge at C-02.

**Files:** Modify: none by hand except merge conflicts in shared files (there should be none). Create: `docs/plans/checkpoint-day1.md` (what merged, what didn't, known gaps).

- [ ] **Step 1:** For each server lane in the order 1, 2, 7, 6, 3 (Lane 1 first: other lanes' end-to-end paths need its `ports` implementations), and only if its branch CI is green: `git merge --no-ff lane-<n>-<name>`; after each, `bun run gen:check && bun run --cwd server test`. A lane with a red branch is skipped, not fixed by the integration owner.
- [ ] **Step 2:** Lanes 4b and 5 merge if `turbo run check-types test --filter=web --filter=extension` is green, and Lane 4a if `turbo run test --filter=android` passes locally (push CI builds no Android, decision 31) (their directories don't overlap anything).
- [ ] **Step 3:** Apply pending contract-change requests (each lane plan's "Contract changes requested") in one commit on `main`, `bun run gen`, tell lanes to rebase. Nothing else to wire: every lane's `fx.Module` is already listed in `cmd/snipple` (A-07); `TestModesResolve` must pass after each merge.
- [ ] **Step 4:** Deploy to the VPS as **staging** (the real domain, not announced, `BILLING=on` with Dodo **test_mode** keys, hosted Supabase project): the C-04 deploy job with the migrate step. Gate for this deploy: A-09 isolation tests and every merged lane's gate tests green. If Lane 2's SSRF suite is not green yet, set `docker compose up -d --scale fetcher=0` and say so in `checkpoint-day1.md` (live saves then stay `queued` for URL-only items; uploads with page text still process).
- [ ] **Step 4b:** On the hosted Supabase project used for staging, turn on the Google provider and add the redirect URLs Lanes 4a, 4b and 5 post (web origin, `snipple://auth`, the extension's `https://<id>.chromiumapp.org/` and Firefox equivalent), so day-2 testing can sign in. C-04 Step 3 re-checks them for launch.
- [ ] **Step 5:** Run the Telegram path from README "Cross-lane end-to-end paths" against staging with a test bot token (not the production bot; C-07 switches the real one).
- [ ] **Step 6:** Post the staging URL, `/v1/config` output and `checkpoint-day1.md` to the team.

**Done when:** `curl -s https://<domain>/v1/config` returns the hosted Supabase URL, `curl -s https://<domain>/healthz` → `{"ok":true}`, and `docs/plans/checkpoint-day1.md` lists every lane as merged or not with the reason.

---

### C-02: Final merge and every gate test

Depends on: C-01, all lanes' last tickets · Blocks: C-03, C-04, C-08 · Size: 2 h (day 2, from midday)

- [ ] **Step 1:** Merge the remaining lane branches in the C-01 order; `bun run gen:check`; `cd server && go test ./cmd/... -run TestModesResolve`.
- [ ] **Step 2:** `supabase db reset && go run ./cmd/snipple migrate` twice on a fresh local Supabase: all migration blocks (Phase A, lanes 1, 2, 3, 6, 7) apply and re-apply cleanly.
- [ ] **Step 3:** Run every gate explicitly and record the output in the PR description:

| Gate | Command | Owner of the tests |
|---|---|---|
| Isolation: RLS catalog, cross-user, anon key, SECURITY DEFINER locked, public view columns | `cd server && go test ./internal/db/ -run 'RLS|CrossUser|Anon|SecurityDefiner|PublicView|BypassRLS' -count=1` | Phase A (A-09) |
| Per-package isolation (each lane's "other user's id → not found" tests) | `cd server && go test ./internal/... -run Isolation -count=1` | Lanes 1, 2, 3, 6, 7 |
| Token separation (REST vs MCP) | `cd server && go test ./pkg/authjwt/ ./internal/auth/ ./pkg/mcpgw/ -count=1` | Phase A (A-06), Lane 6 |
| Metadata column (decision 44): every `app` table has `metadata jsonb`, no query filters, joins or sorts on a key | `cd server && go test ./internal/db/ -run 'Metadata' -count=1` | Phase A (A-09), every server lane |
| Soft delete: every read query filters archived rows | `cd server && go test ./internal/db/ -run 'SoftDelete|QueriesFilterArchived' -count=1 && go test ./internal/... -run Archived -count=1` | Phase A (A-09), every server lane |
| Block boundaries (no `pkg` → `internal`, no block → block) | `cd server && golangci-lint run ./...` (depguard) | Phase A (A-01) |
| SSRF suite (proxy, redirects, rebinding, schemes, yt-dlp generic, ffmpeg playlists) | `docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate` | Lane 2 |
| Quota concurrency, spend cap, kill switch, circuit breaker | `cd server && go test -race ./internal/quota/ -run 'Concurrent' -count=1 && go test -race ./pkg/ai/ -count=1` | Lane 1 |
| Payment webhook (Dodo): signature, stale timestamp, replay, reordering | `cd server && go test ./pkg/payments/... -count=1 && go test ./internal/billing/ -run 'TestWebhook|TestIsolation' -race -count=1` | Lane 7 |
| Public page shows only title, summary, note, link | `cd server && go test ./internal/public/ -run 'PublicPage' -count=1` | Lane 6 |

- [ ] **Step 4:** Full suites: `bun run ci` without `--affected` (`turbo run check-types test --filter='!android'`), Android unit tests locally (`turbo run test --filter=android`; push CI has no Android build, decision 31), `go test -race ./...`, both Docker images build.
- [ ] **Step 5:** Turn on branch protection for `main`: required checks `ci`, `images`, `ssrf` (A-11); no direct pushes.
- [ ] **Step 6:** Delete `spikes/` (S1/S3 throwaway code; results stay in `docs/research/`).

**Done when:** CI on `main` is green and every row of the gate table has a passing run linked in the merge PR.

---

### C-03: End-to-end paths on the deployed instance

Depends on: C-04 (deployed with test keys) · Blocks: C-09 · Size: 1.5 h

Each path from README "Cross-lane end-to-end paths", run by hand on the deployed instance with a fresh test account, results written to `docs/plans/e2e-day2.md` (pass/fail and what was seen).

- [ ] **Path 1, live save:** share a public Hindi or Marathi reel from a locally built debug APK on a real phone → item goes `queued → fetching → processing → ready` within 2 min; detail shows transcript in the original language, English summary plus original-language summary, on-screen text, tags, and up to 3 related saves; search by a vague English phrase finds it in `hybrid` mode.
- [ ] **Path 2, import:** upload a real Instagram export (team member's own, "All time") through the web app → progress counts climb; items become searchable from captions before any transcript exists; opening one shows "deepening" and then a transcript; a live save made during the import is processed first.
- [ ] **Path 3, Telegram:** link with the code from Settings; forward two links in one message → two saves; plain text → note on the last; `/find` → top 3; "ready" reply lists related saves; `/remind 1` → reminder appears in the app.
- [ ] **Path 4, quota and billing:** set `LIMIT_FREE_SAVES=3` on staging; save 5 items → 2 are `over_quota` and searchable by caption; upgrade through Dodo's test-mode checkout with a test card → both process; cancel in Dodo's customer portal → plan back to free after the webhook (Lane 7's runbook).
- [ ] **Path 5, MCP:** add the connector in claude.ai (and ChatGPT developer mode) with `https://<domain>/mcp` → consent page in the web app → approve → ask "find my save about <topic>" → `search_saves` result links open the original post. If S1 was no-go: Claude Desktop with an API token instead (Lane 6 fallback).
- [ ] **Path 6, resurfacing and sharing:** set the digest to the current local hour → within the hour an FCM push arrives on Android in the `digest` channel and a Telegram message arrives; muting the `digest` channel in Android settings still lets a reminder through in `reminders`; opening it logs `digest_events.opened_at`; publish a collection → `/c/<slug>` in a private window shows title, summary, note and link only.
- [ ] **Path 7, keep and leave:** export JSON and CSV; delete the account from the web (and, with a second account, from the Android app) → the Supabase auth user and all rows are gone and the Dodo subscription is cancelled; the same token now gets 401.

**Done when:** `docs/plans/e2e-day2.md` shows all seven paths passing, or each failure has an owner and a fix merged and re-run.

---

### C-04: Production deploy and operations

Depends on: C-02 · Blocks: C-03, C-05, C-06, C-07, C-09 · Size: 2.5 h

**Files:** Create: `.github/workflows/deploy.yml`, `deploy/loadcheck/main.go` (a stdlib Go program: N concurrent clients for D seconds hitting `/healthz`, `GET /v1/config` and an authenticated `GET /v1/items`, printing totals and every non-2xx with its status; exits 1 on any error), `deploy/backup.sh`, `deploy/README.md` (operator runbook: deploy, `kamal rollback <version>`, `kamal app logs`, restore).

Firebase (before Step 1): the Firebase project's Android app uses Lane 4a's `applicationId`; its `google-services.json` is stored in Infisical and written into `apps/android/app/` by Lane 4a's release workflow (never committed); a service-account key with the Firebase Cloud Messaging API role goes into Infisical as `FIREBASE_SERVICE_ACCOUNT_JSON`.

- [ ] **Step 1: Images and deploy job.** `deploy.yml` on push to `main` after CI passes (`workflow_run` on CI success): build and push both images to GHCR tagged with the commit SHA (the server image embeds the web build, A-07; the fetcher built with `--target final`); then run `kamal deploy --version=<sha>` from Kamal's Docker image (`ghcr.io/basecamp/kamal:v2.12.0`) with the SSH key and Infisical machine identity from Actions secrets. The pre-deploy hook runs `migrate` with the owner credentials only; a failed migration aborts before any container changes. Rollback is `kamal rollback <previous sha>` (migrations are additive; a lane migration that is not additive is refused at C-02 review).
- [ ] **Step 2: VPS.** Docker + Kamal's prerequisites (`kamal setup` once: installs kamal-proxy, creates the `fetchnet` network, boots the `egress-proxy` accessory); every variable from `deploy/.env.example` set in Infisical `prod` (including `FIREBASE_PROJECT_ID`, `FIREBASE_SERVICE_ACCOUNT_JSON`, `PUSH=on`, `DODO_PAYMENTS_*`, `POSTHOG_*`); DNS A/AAAA records for the domain (kamal-proxy gets the Let's Encrypt certificate); firewall: 22, 80, 443 only. Supabase project in the same region; `DATABASE_URL` = session pooler (port 5432) as `app_rw.<project-ref>`; `MIGRATE_DATABASE_URL` = owner on the session pooler. Check the VPS's free memory against the limits in `config/deploy.yml` (api 512 MB, worker 768 MB, fetcher 1 GB, proxy 128 MB).
- [ ] **Step 2b: Zero-error deploy under load** (architecture decision 39). On the hosted instance before launch: start `go run ./deploy/loadcheck -c 20 -d 180s` against `https://<domain>` with a test user's token, and while it runs, `kamal deploy` a new build. Pass: loadcheck exits 0 (no non-2xx, no connection errors); the worker log shows `job_finished` for every job that was running at SIGTERM, or River's rescue re-runs it; no item is left in `fetching` or `processing` for more than 10 min afterwards; exactly one Telegram poller is active after the deploy (the old one stopped, the new one got past any 409). Repeat once with `kamal rollback`.
- [ ] **Step 3: Supabase settings (hosted).** Data API exposed schemas: `public`, `graphql_public` only (not `app`); Auth: Google provider, email magic link, Site URL and redirect URLs for web (`https://<domain>/**`), Android (`snipple://**`) and the extension (`https://<extension-id>.chromiumapp.org/**`, Firefox's `https://<id>.extensions.allizom.org/**`); email verification on; rate limits at defaults; OAuth 2.1 server on, dynamic client registration on, authorization URL `https://<domain>/oauth/consent` (if S1 was go). Re-run A-09's anon test against the hosted project with its anon key: `SUPABASE_URL=https://<ref>.supabase.co SUPABASE_ANON_KEY=… go test ./internal/db/ -run Anon -count=1` (the test reads the URL and key from env when set).
- [ ] **Step 4: Observability.** PostHog (EU project, architecture decision 35): `POSTHOG_KEY`, `POSTHOG_HOST`, `POSTHOG_PERSONAL_API_KEY` and `POSTHOG_ENVIRONMENT=production` in Infisical for api and worker (the fetcher sends nothing). Check: an `item_saved` event from C-03 appears with no content properties; the first server error during C-03 appears under Error tracking (if none occurs, temporarily point `FETCHER_URL` at a closed port on staging and save one URL); session replay is off in the project settings; turning "Share usage data" off for a test user stops their events. UptimeRobot HTTP monitor on `https://<domain>/healthz` every 5 min with alert to the operator's email. `OPERATOR_TELEGRAM_CHAT_ID` set; confirm Lane 3's `ops_alerts` fires by temporarily setting `AI_DAILY_BUDGET_USD=0.000001` on staging for one run, then restoring it. River dashboard at `https://<domain>/admin/river/`, protected by basic auth inside the app (user `admin`, password from `ADMIN_PASSWORD` in Infisical, compared in constant time; there is no Caddy on hosted); the api serves riverui at that prefix: a Phase C-owned `server/internal/admin/module.go` provides an `app.Route` for `/admin/river/` (riverui handler) and the integration owner adds `admin.Module` to the api mode list in `cmd/snipple/modes.go`.
- [ ] **Step 5: Backups.** `deploy/backup.sh`: `docker run --rm postgres:<major matching Supabase> pg_dump "$MIGRATE_DATABASE_URL" -n app -t auth.users -Fc` (user decision D33: without `auth.users` a restore fails the `app.users` foreign key) piped into `docker run --rm -i -v rclone-config:/config/rclone rclone/rclone rcat r2:snipple-backups/app-$(date -u +%F).dump`; root crontab `15 3 * * *` running it under `infisical run --env=prod --`; keep 30 days (`rclone delete --min-age 30d`). Restore test once: download the first dump and `pg_restore` it into a fresh local Supabase (`auth.users` first, then `app`); row counts match hosted.
- [ ] **Step 6: Smoke.** `curl -sI https://<domain>/` → 200 HTML; `curl -s https://<domain>/healthz` → `{"ok":true}`; `curl -s https://<domain>/v1/nope` → JSON `{"code":…}` with 404 (not the web app's HTML); `curl -s https://<domain>/.well-known/oauth-protected-resource` → JSON naming `<SUPABASE_URL>/auth/v1`; `curl -s https://<domain>/.well-known/assetlinks.json` → JSON with `com.caygnus.snipple` and the fingerprints in `SNIPPLE_ANDROID_CERT_SHA256` (D41); `curl -s -o /dev/null -w '%{http_code}' https://<domain>/v1/items` → 401; `kamal app details` shows one `worker` and one `fetcher` container, and `api` healthy behind kamal-proxy.

**Done when:** a push to `main` deploys without manual steps, all Step 6 checks pass, UptimeRobot shows the monitor up, and the first nightly dump exists in R2.

---

### C-05: Self-host check

Depends on: C-04 · Blocks: C-09 · Size: 1.5 h · Owner: Lane 2 owner after C-02

**Files:** Modify: `README.md` (root: new product description and a "Self-host" section; the Python-bot text moves to `legacy/python/README.md` in C-07). Create: `docs/self-host.md`.

- [ ] **Step 1:** Write `docs/self-host.md`: prerequisites (a machine with Docker, a domain, a free Supabase project, a Vercel AI Gateway key with transcription enabled; optional Telegram bot token, YouTube Data API key); Supabase settings exactly as C-04 Step 3; `deploy/.env` with `BILLING=off`; `docker compose --profile tools run --rm migrate`; `docker compose up -d` (Compose + Caddy for TLS; the hosted instance uses Kamal, and CI's parity check keeps both on the same images and variable names); connecting the Android app, web app or extension by entering only the server URL (P6); Google sign-in on Android needs the published app's Google client id added to the self-hoster's Supabase Google provider (D25), while magic links work without it; `PUSH=off`: only the published app's Firebase project can push to it, so digests and reminders go to Telegram (architecture "Push notifications"); backups: run `deploy/backup.sh` or use export.
- [ ] **Step 2:** A team member who did not build the server follows the doc on a fresh machine (or a fresh VM) with a **new** Supabase project, without help.
- [ ] **Step 3:** On that install: sign in on the web app, save a YouTube link, search it, connect Claude Desktop over MCP, confirm `/v1/me` shows unlimited limits (`-1`) and no billing screens.

**Done when:** Step 2-3 succeed with no undocumented step; every question the tester asked is now answered in `docs/self-host.md`.

---

### C-06: Benchmark against the new server

Depends on: C-04 · Blocks: C-09 (the default search mode) · Size: 3 h (2 h benchmark + 1 h rerank, D45) · Owner: Lane 1 owner after C-02

The runner keeps `bench/metrics.py` and the protocol; it stops importing the Python bot and calls the API instead.

- [ ] **Step 0 (rebalance, D45): build rerank first.** Lane 1's L1-10 moved out of Phase B: the Lane 1 owner builds it on a branch from `main` after C-02 (its tests in `lane-1-server-core.md`), the integration owner merges it, and CI deploys it with no downtime (Kamal). Until then `mode=rerank` answers as `hybrid`. If time runs out, the benchmark runs three modes and rerank stays off; the default mode is chosen from those three.

**Files:** Modify: `bench/run.py`, `bench/export.py`, `bench/PROTOCOL.md` ("Before you re-run": needs a Snipple server with a Gateway key, and a bench account). Create: `bench/pyproject.toml` (`httpx`, `pytest`; Python ≥3.12), `bench/client.py`, `bench/archive/python-era/` (move the old `bench/results.md` and `data/smoke-results.md` if present). Move: `tests/test_metrics.py`, `tests/test_bench_run.py`, `tests/test_bench_export.py` → `bench/tests/`.

**Interfaces:**
- `bench/client.py`: `class Client(base_url: str, email: str, password: str)` with `sign_in()` (Supabase password grant `POST <supabase_url>/auth/v1/token?grant_type=password` using `/v1/config`), automatic refresh on 401, `save(url) -> str` (item id), `wait(item_id, timeout_s=600) -> dict` (polls `GET /v1/items/{id}` until status not in `queued|fetching|processing`), `search(q, mode, k=10) -> list[str]` (item ids), `usage() -> dict` (`/v1/me`), `items() -> list[dict]` (`/v1/items` all pages).
- Env: `SNIPPLE_URL`, `SNIPPLE_EMAIL`, `SNIPPLE_PASSWORD` (a dedicated bench account with email+password enabled in that Supabase project).

- [ ] **Step 1: Failing tests** in `bench/tests/test_bench_run.py` with `httpx.MockTransport`: `test_wait_stops_on_terminal_status` (`ready`, `failed`, `blocked`, `over_quota` all stop); `test_search_passes_mode` (request has `mode=rerank`); `test_cost_from_usage_delta` (ai_tokens 1,000 → 3,000 over 10 queries at the configured price → cost per query computed from the delta); `test_refuses_without_queries` (existing behaviour kept).
- [ ] **Step 2:** Implement: ingest every `posts.csv` URL through `save` + `wait`; map bench ids to item ids by canonical URL (server returns `duplicate`); for each mode in `keyword, embedding, hybrid, rerank` run every query, record hit@1, hit@3, MRR@10 via `bench/metrics.py`, median latency, cost per query from the `/v1/me` `ai_tokens` delta × the model price passed on the CLI (`--price-in`, `--price-out`, defaults for Haiku 5.5); platform extraction table from item statuses and `error`; header with date, server version (`/v1/config`), models (CLI flags, defaults from architecture decision 17). Keep "refuse to publish if any rerank fell back" using `fell_back_to_keyword` and a rerank-fallback flag if Lane 1 exposes one (else drop that rule and say so in the header).
- [ ] **Step 3:** `bench/export.py` reads the bench account's items via `items()` instead of SQLite and appends to `posts.csv` (existing ids kept).
- [ ] **Step 4:** Run on the hosted instance with the public `bench/posts.csv` and `queries.jsonl` (if fewer than ~200 posts / 50 queries exist yet, run `bench/seed/` as a smoke test and publish nothing as results).
- [ ] **Step 5:** Set `DEFAULT_SEARCH_MODE` on the VPS to the mode with the best MRR@10 (rerank only if it wins, architecture decision 14); redeploy.

**Done when:** `cd bench && uv run pytest` passes and `bench/results.md` exists with the new header (models, date) and four rows, or the seed smoke result is recorded with "not published: dataset incomplete".

---

### C-07: Telegram cutover and legacy move

Depends on: C-04, Lane 3 done · Blocks: C-09 · Size: 45 min · Owner: Lane 3 owner after C-02

- [ ] **Step 1:** Stop the Python bot wherever it runs; confirm with `curl https://api.telegram.org/bot<token>/getWebhookInfo` (no webhook) and that no `getUpdates` caller remains (the old process is gone).
- [ ] **Step 2:** Put the production `TELEGRAM_BOT_TOKEN` and `TELEGRAM_BOT_USERNAME` in Infisical `prod`; `kamal deploy` (or `kamal app boot --roles=worker`); worker logs show the poller started; send `/start` from an unlinked chat → linking instructions.
- [ ] **Step 3:** Move the Python bot: `git mv snipple legacy/python/savebench`, `git mv tests legacy/python/tests` (bench tests already moved in C-06), `git mv pyproject.toml uv.lock legacy/python/`, old README text into `legacy/python/README.md` with "superseded by the Go server; deleted after a week of parity". Check `cd legacy/python && uv run pytest` still passes.
- [ ] **Step 4:** Open a follow-up issue "Delete legacy/python after parity" dated one week out (D3: there is no data to migrate).

**Done when:** a link sent to the production bot from a linked chat becomes an item in the web app, and `git ls-files snipple tests pyproject.toml` prints nothing.

---

### C-08: Store submissions and Dodo live

Depends on: C-02 (store builds), C-04 (privacy and deletion URLs live) · Blocks: nothing on day 2 (reviews finish later) · Size: 3 h across three owners

**Files:** Modify: `apps/web` `/privacy` route content (Lane 4b provides the route) with the privacy policy; `docs/store/play-data-safety.md` (answers given in the form, so they can be reviewed and kept in sync).

- [ ] **Privacy policy** (all stores need it): what is stored (links, captions, transcripts, summaries, notes; no media files), processors (Supabase, Vercel AI Gateway and its model providers, Dodo Payments, Firebase Cloud Messaging, Telegram, PostHog (product analytics and error reports, by user id only, with an opt-out switch)), retention, export and deletion, contact. Served at `https://<domain>/privacy`.
- [ ] **Google Play** (Lane 4a owner): publish a GitHub release tagged `android-v1.0.0` (architecture decision 31) → Lane 4a's release workflow builds the signed AAB and APK (versionName from the tag, versionCode from the run number, signing key and `google-services.json` from Infisical) and attaches the APK to the release for sideloading; upload the AAB to Play Console; Play Console app; content rating; data-safety form (from `docs/store/play-data-safety.md`); account-deletion URL `https://<domain>/delete-account` (Lane 4b's signed-out-reachable route); closed testing track with 12+ testers invited (team and friends) — production access only after 14 days.
  - App Links (D41): copy the Play App Signing key's SHA-256 (Play Console → App integrity) into Infisical `SNIPPLE_ANDROID_CERT_SHA256` next to the upload key's, `kamal deploy`; on a phone with the Play build, `adb shell pm get-app-links com.caygnus.snipple` shows `snipple.caygnus.com: verified`, and tapping `https://snipple.caygnus.com/items/<id>` in a chat opens the app on that item.
- [ ] **Chrome Web Store** (Lane 5 owner): upload the Chrome zip from `apps/extension/.output/`, listing and permission justifications from `apps/extension/store/`, privacy practices tab, privacy policy URL.
- [ ] **Firefox Add-ons** (Lane 5 owner): upload the Firefox zip and the sources zip (`wxt zip -b firefox` produces both), reviewer notes with build steps.
- [ ] **Dodo live** (Lane 7 owner, following Lane 7's go-live steps): when the Dodo account is approved: live product, live webhook endpoint `https://<domain>/v1/payments/webhook` with the events Lane 7 handles, live keys, `DODO_PRODUCT_ID` and `DODO_PAYMENTS_ENVIRONMENT=live_mode` in Infisical `prod`, redeploy; one real upgrade and refund by the owner; set `BILLING_UPGRADE_ENABLED=true`. Until the account is approved, hosted runs with `BILLING=on` and `BILLING_UPGRADE_ENABLED=false`: limits apply and the upgrade button says "Paid plan coming soon" (D34).

**Done when:** Play closed test is published with the tester list, the Chrome and Firefox submissions show "pending review", and Dodo is either live-and-tested or hosted runs with `BILLING_UPGRADE_ENABLED=false` (D34).

---

### C-09: Go-live

Depends on: C-03, C-05, C-06, C-07 · Size: 30 min

- [ ] **Step 1:** Delete checkpoint and e2e test accounts from the hosted Supabase project (Auth → users; rows cascade), except the bench account.
- [ ] **Step 2:** Final `kamal app details`, PostHog error tracking quiet, River dashboard shows no stuck `available` jobs, today's AI spend below 20% of `AI_DAILY_BUDGET_USD`.
- [ ] **Step 3:** Root `README.md` points to the hosted instance, the self-host doc and the benchmark results.
- [ ] **Step 4 (D1, after the user's review of these plans):** GitHub issues for every ticket were created at the start; close the ones done, and file the post-v1 list (residential proxy D6, phone-side metadata D7, fully local self-host, WhatsApp, iOS).

**Done when:** a new person can sign up on the web app, save from Android (sideloaded APK) and Telegram, find it by a vague memory, and see it in claude.ai over MCP; uptime monitor green for one hour.

## Decisions (README)

- D33: nightly backups dump `app` plus `auth.users`.
- D34: before Dodo approves the account, hosted runs free-only (`BILLING=on`, `BILLING_UPGRADE_ENABLED=false`) with "Paid plan coming soon".
