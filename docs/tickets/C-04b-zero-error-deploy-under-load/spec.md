---
id: C-04b
title: "Zero-error deploy under load"
lane: phase-c-integrate-ship
size_h: 0.75
waits_for: [C-04a]
blocks: [C-09]
features: []
split_from: C-04
---

# C-04b: Zero-error deploy under load

## Why

**Lean start (decision 67):** the first deploy is one production environment, so this check runs on that instance before go-live, when nobody else uses it. With `API_STAGING=on`, run it on staging first.

Architecture decision 39 picked Kamal so that a deploy drops no request and loses no job. This ticket proves that on the hosted instance before launch: one deploy and one rollback while traffic runs. Owner: the integration owner.

## What it must do

- `server/cmd/loadcheck` is a stdlib Go program in the one Go module, `server/`. It runs `-c` concurrent clients for `-d` against `-url`, hitting `/healthz`, `GET /v1/config` and an authenticated `GET /v1/items`. The bearer token comes from env `SNIPPLE_TOKEN`.
- It prints totals and every non-2xx response or connection error with its status. Exit 0: no errors. Exit 1: any error. Exit 2: a missing flag or token.
- The token belongs to a dedicated test user (credentials only in Infisical), minted before each run. C-09 deletes that user.
- Run `loadcheck -url https://<api-host> -c 20 -d 180s` while a `kamal deploy` runs. Pass when all of these hold:
  - exit 0;
  - every job that was running at SIGTERM finished or was rescued: the 3 items saved just before the deploy all reach a final status;
  - 10 min later, no item in `fetching`/`processing` and no River job `running` longer than 10 min;
  - exactly one Telegram poller: `/start` to the bot gets exactly one reply.
- Repeat once with `kamal rollback <previous sha>`.

## Gives

- `server/cmd/loadcheck/main.go` and `server/cmd/loadcheck/main_test.go`.
- `deploy/README.md` section "Load check" (the commands below).
- The load-check test user (deleted at C-09).

## Uses

- The deploy job, production settings and `deploy/README.md` from C-04a.
- Poller 409 backoff; `stop_wait_time: 120` on the worker role; River's job rescue.

## Out of scope

- The deploy job itself: C-04a. Monitoring and backups: C-04c.

## Done when

- `cd server && go test ./cmd/loadcheck/ -count=1` passes.
- Both runs (deploy and rollback) meet every pass condition above, with the loadcheck output recorded in `deploy/README.md` "Load check".

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: Deployment; Worker; Decision log 39
