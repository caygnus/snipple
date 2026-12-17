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

**Lean start (decision 67):** monitoring, the River dashboard and backups are set up for the one production environment; staging gets none of it unless `API_STAGING=on` is turned on later.

A live instance must tell the operator when it is down or overspending, let them see stuck jobs, and survive losing its database. This ticket adds monitoring, the River dashboard and nightly backups, and proves a backup restores. Owner: the integration owner.

## What it must do

- PostHog (EU project, decision 35): session replay is off in the project settings. Turning "Share usage data" off for a test user stops their events. The `item_saved` and error-tracking checks need real traffic and are C-03's.
- UptimeRobot HTTP monitor on `https://<api-host>/healthz` every 5 min, alerting the operator's email.
- `SNIPPLE_TELEGRAM_OPERATOR_CHAT_ID` set. Confirm Lane 3's `ops_alerts` fires: set `AI_DAILY_BUDGET_USD=0.000001` in Infisical `prod`, redeploy, wait for the alert, then restore the value and redeploy.
- River dashboard on an admin route, served by the api through a Phase C-owned `server/internal/app/services.go`:
  - `admin.Module`, an `app.Route` wrapping `riverqueue.com/riverui` v0.23.0, added to the api mode list in `cmd/snipple/modes.go`;
  - in-app basic auth: user `admin`, password `ADMIN_PASSWORD`, both compared with `crypto/subtle.ConstantTimeCompare`;
  - 404 when `ADMIN_PASSWORD` is empty (self-host default).
- Backups: `deploy/backup.sh` writes two dumps to off-site object storage, one of schema `app` (without `app.goose_db_version`) and one of `auth.users` data (D33).
  - They are two dumps because `pg_dump` ignores `-n` when `-t` is given: the single `-n app -t auth.users` command dumps only `auth.users`.
  - Nightly from a scheduled job on the host, under Infisical, with a retention window.
  - The bucket, its API token and the host's credentials are made once in this ticket; their names and commands stay in the owner's private notes (`.scratch/`, never committed).
- Run `deploy/backup.sh` once by hand. Restore that dump into a fresh local Supabase with the exact commands in the plan; row counts match hosted.

## Gives

- `server/internal/app/services.go`, `server/internal/service/admin/auth.go`, `server/internal/service/admin/auth_test.go`; `riverqueue.com/riverui v0.23.0` in `server/go.mod`/`go.sum`; `admin.Module` in the api mode list in `server/cmd/snipple/modes.go`.
- `deploy/backup.sh`; `deploy/README.md` sections "Monitoring", "River dashboard", "Backups" (setup, cron line) and "Restore" (the commands below).
- UptimeRobot monitor, `ops_alerts` confirmed, the scheduled backup job on the VPS.

## Uses

- The deploy job, `deploy/README.md` "Change an env value and redeploy" (C-01) and production settings from C-04a.
- `ops_alerts`; config `ADMIN_PASSWORD`; the `/admin/river/` row; `app.Route` and the `routes` group; the River client the api mode already builds; `migrate:local`.

## Out of scope

- Deploy job and production settings: C-04a. Load check: C-04b.
- PostHog checks that need user traffic (`item_saved`, first server error): C-03.

## Done when

- `cd server && go test ./internal/service/admin/ ./cmd/... -count=1` passes.
- The admin route answers 401 without credentials and 200 with them.
- UptimeRobot shows the monitor up.
- The `ops_alerts` message arrived and `AI_DAILY_BUDGET_USD` is back at its earlier value.
- The host's scheduled job list shows the nightly backup.
- Today's two dumps are listed in the bucket.
- The restore test's row counts match hosted.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Product analytics and errors (PostHog); Tools and packages (Infrastructure and operations); Decision log 35, 39
- `docs/plans/README.md`: Decisions taken D33
