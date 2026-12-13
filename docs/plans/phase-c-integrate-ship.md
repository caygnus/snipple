# Phase C: Integrate and Ship Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Merge the lanes, prove the security gates, put the hosted instance live (web app, Telegram, MCP), confirm self-hosting works, publish fresh benchmark results, and start every store submission.

**After D57:** there are no lane branches; every ticket merges to `main` through its own PR, so C-01 and C-02 merge nothing and work on `main` directly.

**After decision 62:** staging and production share the VPS as two Kamal destinations. Every green `main` builds signed images once (C-04d) and deploys them to staging; production gets the same digests only after the owner approves (C-04a).

**Architecture:** One integration owner merges lane branches into `main` twice: a checkpoint at the end of day 1 (C-01, user decision D2), which also sets up the VPS and Kamal once and deploys by hand, and the final merge on day 2 (C-02). Lanes never touched wiring (Phase A pre-wired every package), so merges are mostly lane directories plus migration files in separate number blocks. Hosted deploy is CI → signed images built once (C-04d) → migrate, `kamal deploy` and smoke per environment (C-04a), with production behind the owner's approval; kamal-proxy switches traffic after `/healthz` passes and drains requests. C-04b proves it under load and C-04c adds monitoring and backups. The operator guide, `deploy/README.md`, is the one place that describes the flow. Self-host stays on Docker Compose.

**Tech Stack:** GitHub Actions, GHCR, Kamal 2.12.0 (hosted; architecture decision 39; installed as a gem in the deploy job, because Kamal's Docker image has no `infisical` CLI for `.kamal/secrets`), Docker Compose + Caddy 2 (self-host), Supabase (hosted project), PostHog (EU project), UptimeRobot, `pg_dump` + `rclone` to Cloudflare R2, Gradle (Android release builds in GitHub Actions), Chrome Web Store, Firefox Add-ons, Google Play Console, Dodo Payments, Infisical, Firebase (FCM); benchmark runner in Python (`uv`, `httpx`).

**Spec:** `docs/roadmap.md` Phase C and "Risks accepted"; `docs/architecture.md` Deployment, Tools and packages (Infrastructure and operations), Calls made for the builder (Benchmark); `bench/PROTOCOL.md`; `docs/plans/README.md` (decisions D1-D9, cross-lane paths).

## Global Constraints

- `<domain>` in this plan is the hosted web host, `<web-host>` (architecture decisions 43, 58, 63: one Cloudflare Worker with the marketing site at `/` and the web app at `/app`); the API, `/mcp` and OAuth redirects are on `<api-host>`. Hostnames are config, not written in the repo: code and config read the API host from `SNIPPLE_PUBLIC_URL` and the web app's from `SNIPPLE_WEB_APP_URL`; nothing hard-codes them.
- **Deploy is blocked until the gate tests pass** (roadmap): isolation, SSRF, quota concurrency, payment webhook, MCP/REST token separation, public page fields. No manual override.
- Database connection: Supabase session pooler or direct; never the transaction pooler.
- Migrations run as a deploy step, never at app start (D4): Kamal's pre-deploy hook on hosted, `docker compose --profile tools run --rm migrate` on self-host.
- Secrets: Infisical on hosted (`.kamal/secrets` reads them with `infisical export` through a machine identity in CI); `deploy/.env` only for self-host; never committed.
- Lane branches are named after the lane overview files: `lane-1-server-core`, `lane-2-fetcher-import`, `lane-3-telegram-legacy`, `lane-4a-android`, `lane-4b-web`, `lane-4c-android-features`, `lane-5-extension`, `lane-6-find-resurface`, `lane-7-billing`. A branch is green when its latest `ci.yml` run concluded `success` (`gh run list --branch <branch> --workflow ci.yml --limit 1 --json conclusion --jq '.[0].conclusion'`).
- Hosted ops commands are Kamal 2 (`kamal deploy`, `kamal app exec`, `kamal app stop --roles=…`); Compose and `infisical run` are self-host or local only. Changing a hosted env value always means: edit it in Infisical `prod`, then `kamal deploy --skip-push --version=<the sha kamal app version prints>` (`deploy/README.md` "Change an env value and redeploy", C-01). Every temporary change is restored by the same ticket, and C-09 checks the defaults.
- Infisical `prod` carries C-01's **test** Telegram bot until C-07 replaces it with the production token, and Dodo `test_mode` keys with `BILLING_UPGRADE_ENABLED=true` until C-03 Path 4; C-03 then turns the flag off (D34) and C-08d does the live switch.
- `TestWorkerPeriodicKinds` stays red until every lane has merged: C-01 records its output, C-02 requires it green; no lane or Phase A Done-when runs it.
- Exactly one `worker` role container (Telegram long-poller); during a Kamal deploy the old and new pollers overlap briefly and the poller backs off on Telegram's 409 (Lane 3); the Python bot is stopped before the Go worker first polls.
- Benchmark: public posts only; Python-era results archived, not compared (architecture).
- Store reality (roadmap): new personal Play accounts need a 14-day closed test with 12+ testers before production; extension reviews take days. "Ship" at the end of day 2 means the hosted instance is live and every submission has started.

## Review Focus

1. Running migrations against the hosted project with a lane migration that conflicts with another lane's (same object name in two blocks), or one that is not additive: C-01 Step 4 and C-02 Step 2 apply all merged migrations to a fresh local Supabase twice and run the additive check before anything touches hosted.
2. Two Telegram consumers on one token (Python bot still running) → `409 Conflict` from `getUpdates` and lost messages: C-07 stops the Python bot first and checks `getWebhookInfo`/logs.
3. Unknown API routes return JSON 404, since the api serves no web app (decision 60): C-04a smoke checks that `GET /v1/nope` returns JSON 404.
4. A test account, test data or a temporary setting (quota, budget, billing flag) left in the hosted project at launch: C-09 deletes test users and checks every default.
5. Backups that can't be restored: C-04c restores the first dumps into a scratch local Supabase once. `pg_dump` ignores `-n` when `-t` is given, so D33's single `-n app -t auth.users` command would dump only `auth.users`; C-04c writes two dumps.

---

## Ticket graph

```mermaid
graph LR
  C01[C-01 checkpoint merge + VPS setup + staging deploy] --> C02[C-02 final merge + all gates]
  C02 --> C04d[C-04d build, sign and publish images]
  C04d --> C04a[C-04a staging and production pipeline + production settings]
  C02 --> C04a
  C04a --> C04b[C-04b zero-error deploy under load]
  C04a --> C04c[C-04c monitoring, River, backups]
  C04a --> C03[C-03 end-to-end paths]
  C04a --> C05[C-05 self-host check]
  C04c --> C05
  C04a --> C06[C-06b benchmark]
  C04a --> C07[C-07 Telegram cutover + legacy move]
  C04a --> C08a[C-08a privacy page]
  C08a --> C08bc[C-08b Play, C-08c extensions]
  C03 --> C08d[C-08d Dodo live]
  C03 --> C09[C-09 go-live]
  C04b --> C09
  C04c --> C09
  C05 --> C09
  C06 --> C09
  C07 --> C09
```

| Track | Tickets, in order | Who |
|---|---|---|
| Integration (critical path) | C-01 → C-02 → C-04a → C-03 → C-09; C-04b and C-04c after C-04a | integration owner (C-03 can split across two people) |
| Integration owner during Phase B (D45) | L2-05 (fetcher and egress-proxy images, day 1), L2-06 (SSRF gate suite, day 2 morning on the C-01 checkpoint) | integration owner |
| Parallel after C-04a | C-05 (also after C-04c), C-06b, C-07 | lane owners freed after C-02 (Lane 2 owner → C-05, Lane 1 owner → C-06b, Lane 3 owner → C-07) |
| Parallel after C-04a | C-08a → C-08b, C-08c; C-08d after C-03 | Lane 4a owner (Play), Lane 4b owner (privacy page), Lane 5 owner (Chrome, Firefox), Lane 7 owner (Dodo live) |

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [C-01](../tickets/C-01-day-1-checkpoint-merge-and/spec.md) | Day-1 checkpoint merge, first VPS setup and staging deploy | 2.5 h | A-GATE |
| [C-02](../tickets/C-02-final-merge-and-every-gate/spec.md) | Final merge and every gate test | 2.0 h | C-01, L1-14, L2-06, L2-15, L3-10, L4A-17, L4B-13, L5-10, L6-11, L7-09 |
| [C-03](../tickets/C-03-end-to-end-paths-on/spec.md) | End-to-end paths on the deployed instance | 2.5 h | C-04a |
| [C-04a](../tickets/C-04a-deploy-job-and-production-settings/spec.md) | Deploy job and production settings | 1.0 h | C-02 |
| [C-04b](../tickets/C-04b-zero-error-deploy-under-load/spec.md) | Zero-error deploy under load | 0.75 h | C-04a |
| [C-04c](../tickets/C-04c-monitoring-river-dashboard-and-backups/spec.md) | Monitoring, River dashboard and backups | 1.25 h | C-04a |
| [C-05](../tickets/C-05-self-host-check/spec.md) | Self-host check | 1.5 h | C-04a, C-04c |
| [C-06b](../tickets/C-06b-benchmark-runner-and-results/spec.md) | Benchmark runner and results | 2.5 h | C-04a, L1-10 |
| [C-07](../tickets/C-07-telegram-cutover-and-legacy-move/spec.md) | Telegram cutover and legacy move | 0.75 h | C-04a, L3-10 |
| [C-08a](../tickets/C-08a-privacy-policy-page/spec.md) | Privacy policy page | 0.5 h | C-04a |
| [C-08b](../tickets/C-08b-google-play-closed-test/spec.md) | Google Play closed test | 2.0 h | C-08a |
| [C-08c](../tickets/C-08c-chrome-firefox-submissions/spec.md) | Chrome and Firefox submissions | 0.5 h | C-08a |
| [C-08d](../tickets/C-08d-dodo-live/spec.md) | Dodo live | 0.75 h | C-03 |
| [C-09](../tickets/C-09-go-live/spec.md) | Go-live | 0.5 h | C-03, C-04b, C-04c, C-05, C-06b, C-07 |

Phase C sums to 19.0 h (was 15.75 h). C-04 (2.5 h) split into C-04a–c (3.0 h), after C-01 took the first VPS and Kamal setup. Raised: C-01 +0.5, C-03 +1.0, C-06b +0.5, C-08b +0.75.

## Decisions (README)

- D33: nightly backups dump `app` plus `auth.users`.
- D34: before Dodo approves the account, hosted runs free-only (`BILLING=on`, `BILLING_UPGRADE_ENABLED=false`) with "Paid plan coming soon".
- Benchmark account: a hosted user on the paid plan, set by SQL (`plan = 'paid'`, `paid_until = '2099-12-31'`, C-04a Step 3b). The paid daily caps are lifted only during C-06b's ingest, and restored after it.

## Open decisions for the owner

- **Support contact address** for the privacy policy (C-08a) and the Play listing (C-08b). `docs/brand/strategy.md` says only "support from a Snipple address". Recommended: `support@snipple.caygnus.com`, forwarded to the owner.
- **VPS provider and plan** for C-01 Step 5 (x86-64, ≥ 4 GB RAM, same region as the Supabase project). No document names one, and C-08a's privacy policy must name it. Recommended: Hetzner Cloud CX32 (4 vCPU, 8 GB) in the EU region closest to the Supabase project.
