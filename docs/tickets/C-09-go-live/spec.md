---
id: C-09
title: "Go-live"
lane: phase-c-integrate-ship
size_h: 0.5
waits_for: [C-03, C-04b, C-04c, C-05, C-06b, C-07]
blocks: []
features: []
---

# C-09: Go-live

## Why

The last check before Snipple is announced: test data is gone, temporary settings are back at their defaults, the instance is quiet and healthy, and the README tells a newcomer where to go. After this, a new person can sign up and use it.

## What it must do

- Delete checkpoint, e2e and `loadcheck` test accounts from the hosted Supabase project (Auth → users; rows cascade). Keep the bench account.
  - Deleting in the dashboard skips the app's account deletion (Dodo customer, Telegram unlink). That is accepted here, because those test accounts only hold Dodo test-mode data.
- Settings back at launch values (D34):
  - `GET /v1/config` shows `upgrade_enabled: false`, unless C-08d went live and tested;
  - a fresh account's `/v1/me` shows `usage.limits.saves: 100`;
  - Infisical `prod` holds the defaults for `LIMIT_FREE_SAVES` (100), `LIMIT_PAID_DAILY_SAVES` (300), `LIMIT_PAID_DAILY_AUDIO_SECONDS` (7200), and the `AI_DAILY_BUDGET_USD` value noted in C-04c;
  - `FETCHER_URL` is the `config/deploy.yml` value;
  - `TELEGRAM_BOT_USERNAME` is the production bot.
- Final `kamal app details`: one `worker`, one `fetcher`, `api` healthy.
- PostHog Error tracking is quiet: no new issue in the last hour.
- No stuck jobs: `river.river_job` has no `available` job scheduled more than 10 min ago.
- Today's AI spend (`app.ai_spend` for today, UTC) is below 20% of `AI_DAILY_BUDGET_USD`.
- Root `README.md` points to the hosted instance, the self-host doc and the benchmark results.
- GitHub issues (D1): close the ones done; file the post-v1 list: residential proxy (D6), phone-side metadata (D7), fully local self-host, WhatsApp, iOS.

## Gives

- A launched hosted instance, free of test accounts, with launch settings.
- Root `README.md` with links to the hosted instance, `docs/self-host.md` and `bench/results.md`.
- The post-v1 issue list.

## Uses

- `docs/plans/e2e-day2.md` and its test accounts from C-03; checkpoint users from C-01; the `loadcheck` user from C-04b.
- `docs/self-host.md` from C-05.
- `bench/results.md`, the default search mode and the restored paid daily limits from C-06b.
- The production Telegram bot from C-07.
- River dashboard, PostHog, UptimeRobot and the noted `AI_DAILY_BUDGET_USD` from C-04c; "Change an env value and redeploy" from C-01's `deploy/README.md`.
- The `android-v1.0.0` release APK from C-08b, or a debug build.

## Out of scope

- Store reviews finishing (Play 14-day closed test, extension reviews): C-08a to C-08d, after day 2.
- Deleting `legacy/python`: the follow-up issue from C-07.

## Done when

- A new person can sign up on the web app, save from Android and Telegram, find it by a vague memory, and see it in claude.ai over MCP.
  - The Android app is the APK from the `android-v1.0.0` GitHub release (C-08b), or a locally built debug build if that release isn't out yet.
- The uptime monitor is green for one hour.
- `curl -s https://<domain>/v1/config | jq .upgrade_enabled` prints `false` (or C-08d is live).

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Deployment; AI failure handling; Product analytics, errors and flags (PostHog); Billing and quotas (hosted only)
- `docs/plans/README.md`: Decisions taken D1, D6, D7, D34
- `docs/roadmap.md`: Risks accepted with the 2-day target
