---
id: C-04c
title: "Monitoring, River dashboard and backups"
lane: phase-c-integrate-ship
size_h: 1.25
waits_for: [C-04a]
blocks: [C-05, C-09]
features: []
split_from: C-04
---

# C-04c: Monitoring, River dashboard and backups

## Why

A live instance must tell the operator when it is down or overspending, let them see stuck jobs, and survive losing its database. This ticket adds monitoring, the River dashboard and nightly backups, and proves a backup restores. Owner: the integration owner.

## What it must do

- PostHog (EU project, decision 35): session replay is off in the project settings. Turning "Share usage data" off for a test user stops their events. The `item_saved` and error-tracking checks need real traffic and are C-03's.
- UptimeRobot HTTP monitor on `https://snipple.caygnus.com/healthz` every 5 min, alerting the operator's email.
- `OPERATOR_TELEGRAM_CHAT_ID` set. Confirm Lane 3's `ops_alerts` fires: set `AI_DAILY_BUDGET_USD=0.000001` in Infisical `prod`, redeploy, wait for the alert, then restore the value and redeploy.
- River dashboard at `/admin/river/`, served by the api through a Phase C-owned `server/internal/service/admin/module.go`:
  - `admin.Module`, an `app.Route` wrapping `riverqueue.com/riverui` v0.23.0, added to the api mode list in `cmd/snipple/modes.go`;
  - in-app basic auth: user `admin`, password `ADMIN_PASSWORD`, both compared with `crypto/subtle.ConstantTimeCompare`;
  - 404 when `ADMIN_PASSWORD` is empty (self-host default).
- Backups: `deploy/backup.sh` writes two dumps to R2 (`r2:snipple-backups`), one of schema `app` (without `app.goose_db_version`) and one of `auth.users` data (D33).
  - They are two dumps because `pg_dump` ignores `-n` when `-t` is given: the single `-n app -t auth.users` command dumps only `auth.users`.
  - Nightly from root's crontab at `15 3 * * *` (UTC) under Infisical, keeping 30 days.
  - The R2 bucket, its API token and the `rclone-config` volume are made once in this ticket.
- Run `deploy/backup.sh` once by hand. Restore that dump into a fresh local Supabase with the exact commands in the plan; row counts match hosted.

## Gives

- `server/internal/service/admin/module.go`, `server/internal/service/admin/auth.go`, `server/internal/service/admin/auth_test.go`; `riverqueue.com/riverui v0.23.0` in `server/go.mod`/`go.sum`; `admin.Module` in the api mode list in `server/cmd/snipple/modes.go`.
- `deploy/backup.sh`; `deploy/README.md` sections "Monitoring", "River dashboard", "Backups" (setup, cron line) and "Restore" (the commands below).
- UptimeRobot monitor, `ops_alerts` confirmed, root crontab entry on the VPS.

## Uses

- The deploy job, `deploy/README.md` "Change an env value and redeploy" (C-01) and production settings from C-04a.
- `ops_alerts` from L3-09; config `ADMIN_PASSWORD` from A-02; the `/admin/river/` row from A-03; `app.Route` and the `routes` group from A-07; the River client the api mode already builds (A-07); `migrate:local` from A-04.

## Out of scope

- Deploy job and production settings: C-04a. Load check: C-04b.
- PostHog checks that need user traffic (`item_saved`, first server error): C-03.

## Done when

- `cd server && go test ./internal/service/admin/ ./cmd/... -count=1` passes.
- `curl -s -o /dev/null -w '%{http_code}' https://snipple.caygnus.com/admin/river/` → 401, and with `-u admin:$ADMIN_PASSWORD` → 200.
- UptimeRobot shows the monitor up.
- The `ops_alerts` message arrived and `AI_DAILY_BUDGET_USD` is back at its earlier value.
- `crontab -l` on the VPS shows the `15 3 * * *` line.
- Today's two dumps are listed by `rclone ls r2:snipple-backups`.
- The restore test's row counts match hosted.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Product analytics, errors and flags (PostHog); Tools and packages (Infrastructure and operations); Decision log 35, 39
- `docs/plans/README.md`: Decisions taken D33
