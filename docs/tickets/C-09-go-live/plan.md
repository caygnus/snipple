# C-09: Go-live Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Go-live

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-09: Go-live

Depends on: C-03, C-04b, C-04c, C-05, C-06b, C-07 · Size: 30 min

**Files:** Modify: `README.md` (root).

- [ ] **Step 1: Test accounts.** Delete the checkpoint and e2e test accounts and the `loadcheck` user from the hosted Supabase project (Authentication → Users → delete; app rows cascade). Keep the bench account (Infisical `/bench`).
  - Dashboard deletion skips the app's account-deletion flow (Dodo customer cancel, Telegram unlink). That is accepted, because these accounts only hold Dodo test-mode data.
  - Check: `psql "$MIGRATE_DATABASE_URL" -tAc "select email from auth.users"` lists only the bench account and real sign-ups.
- [ ] **Step 2: Launch settings** (D34).
  - `curl -s https://snipple.caygnus.com/v1/config | jq '{upgrade_enabled, telegram_bot_username}'` → `upgrade_enabled: false` (unless C-08d went live and passed its test), and the production bot's username.
  - In Infisical `prod`, check these values. If one differs, fix it and redeploy ("Change an env value and redeploy", `deploy/README.md`):
    - `LIMIT_FREE_SAVES=100`;
    - `LIMIT_PAID_DAILY_SAVES=300`;
    - `LIMIT_PAID_DAILY_AUDIO_SECONDS=7200`;
    - `AI_DAILY_BUDGET_USD` = the value C-04c noted;
    - `FETCHER_URL` = the `config/deploy.yml` value.
  - A fresh sign-up's `GET /v1/me` → `usage.limits.saves: 100`.
- [ ] **Step 3: Health.**
  - `kamal app details`: one `worker`, one `fetcher`, `api` healthy.
  - PostHog (EU project) → Error tracking, filter "last 1 hour": no new issue.
  - Stuck jobs: `psql "$MIGRATE_DATABASE_URL" -tAc "select count(*) from river.river_job where state = 'available' and scheduled_at < now() - interval '10 minutes'"` → 0 (also visible at `/admin/river/`).
  - AI spend: `psql "$MIGRATE_DATABASE_URL" -tAc "select coalesce((select usd_micros from app.ai_spend where day = (now() at time zone 'utc')::date), 0) / 1e6"` is below 0.2 × `AI_DAILY_BUDGET_USD`.
- [ ] **Step 4:** Root `README.md` points to the hosted instance (`https://snipple.caygnus.com`), `docs/self-host.md` and `bench/results.md`.
- [ ] **Step 5 (D1, after the user's review of these plans):** GitHub issues for every ticket were created at the start. Close the ones done, and file the post-v1 list: residential proxy (D6), phone-side metadata (D7), fully local self-host, WhatsApp, iOS.

**Done when:**
- A new person can sign up on the web app, save from Android and Telegram, find it by a vague memory, and see it in claude.ai over MCP.
  - The Android app is the APK attached to the `android-v1.0.0` GitHub release (C-08b), or a locally built debug build if that release isn't out yet.
- The uptime monitor is green for one hour.
- Step 2's `upgrade_enabled` is `false` (or C-08d is live).
