---
id: A-07b
title: "Lane modules, HTTP and worker wiring, modes"
lane: phase-a-foundation
size_h: 1.25
waits_for: [A-06, A-07a]
blocks: [A-10, A-14]
features: []
split_from: A-07
---

# A-07b: Lane modules, HTTP and worker wiring, modes

## Why

Every lane package must already be listed in the binary, with the HTTP and worker wiring in place, before lanes start. Then a lane adds provides to its own `module.go` and never edits `cmd/snipple` or `internal/app`.

## What it must do

- fx groups: `"handlers"`, `"routes"`, `"workers"`, `"periodic,flatten"`, `"background"`.
- `app.ConfigModule(mode)`: config (`config.New` then `Check(mode)`), plus the block configs several modes share: `sources.Config` (from `youtube.api_key`) and `media.Config` (from `media.dir`). Every mode that builds an fx graph includes it, the fetcher too.
- `app.CoreModule`: pool, verifier, `authjwt.Config` (from `auth.JWTConfig`), analytics (closed on stop), and the real `analytics.UsageOptOut` (`app.NewUsageOptOut`), which reads `app.users.share_usage_data` inside `db.WithUser`.
- `app.HTTPModule`: Huma API with auth, merged handlers, raw routes, `/healthz`, request log, and `middleware.Recover`.
- CORS on `/v1/*` allows only `chrome-extension://*` and `moz-extension://*` origins.
- An insert-only River client; server timeouts 5 / 60 / 60 / 60 s; no global body limit.
- `app.WorkerModule`: full River client with the four queues and `jobs.LoggingMiddleware`. On stop it waits 110 s, then cancels; the worker stop timeout is 115 s.
- The embedded web bundle is the catch-all `GET /`. API and other routes win. Any method on an unknown `/v1/…` path returns JSON 404 `{status: 404, code: "not_found", message: "not found"}`, never HTML.
- A `module.go` for each of the 17 lane packages, with the frozen `Module` name and stub port constructors from the plan's table.
- Modes `api`, `worker`, `fetcher` (no DB, no secrets), `migrate` (A-04's `runMigrate`, no fx graph), `openapi` (A-03, no fx graph), each with the module list in the plan.
- `TestWorkerPeriodicKinds` exists but skips unless `SNIPPLE_ALL_LANES=1`: it can only pass once every lane has merged, so no Phase A or lane Done-when runs it; C-01 and C-02 run it with that variable set.

## Gives

- `app.ConfigModule(mode string) fx.Option`, `app.CoreModule`, `app.HTTPModule`, `app.WorkerModule`, `app.Route`, `app.WorkerReg`, `app.Background`, `app.NewUsageOptOut(pool *pgxpool.Pool) analytics.UsageOptOut`.
- `internal/webui`; `internal/<pkg>/module.go` for every lane package; `cmd/snipple/modes.go` (`apiOptions()`, `workerOptions()`, `fetcherOptions()`).

## Uses

- `api.NewAPI`, `Merge`, `Register`, `Handlers` from A-03.
- `db.Open`, `db.WithUser`, `testdb` from A-05; `runMigrate` from A-04.
- `auth.NewVerifier`, `auth.JWTConfig`, `auth.HumaMiddleware`, `authjwt.Module` from A-06.
- `config`, `analytics` (`analytics.New`, `analytics.UsageOptOut`), `middleware.RequestLog`, `middleware.Recover`, `v1.Health`, `run` from A-02.
- `builtin.Module` and `sources.Config` from A-08.
- `jobs`, `ports`, `media.Module`, `media.Config`, the empty block modules and `pkg/notifications/{fcm,telegram}` modules from A-07a.

## Out of scope

- Workers, handlers, periodic jobs and real port bodies: the owning lanes.
- The server Dockerfile: A-10. The riverui route: Phase C.

## Done when

`cd server && go build ./... && go test ./cmd/... ./internal/app/ ./internal/webui/ -count=1` passes with local Supabase running (`TestWorkerPeriodicKinds` reports SKIP without `SNIPPLE_ALL_LANES=1`; that is expected).

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Shared files")
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Blocks and layers", "API server (`server/`, mode `api`)", "Worker (mode `worker`)", "Deployment"; decisions 27, 33, 39.
