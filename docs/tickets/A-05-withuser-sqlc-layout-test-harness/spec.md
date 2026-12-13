---
id: A-05
title: "`WithUser`, sqlc layout, test harness"
lane: phase-a-foundation
size_h: 0.75
waits_for: [A-04]
blocks: [A-06, A-07a, A-09, A-14]
features: []
---

# A-05: `WithUser`, sqlc layout, test harness

## Why

Every user query must run inside one helper that sets the user for RLS. Every lane also needs generated query code and a real test database from day one, so this ticket gives them all three.

## What it must do

- `db.Open` registers the pgvector types on each connection.
- `db.WithUser` begins a transaction, runs `select set_config('app.user_id', $1, true)`, calls `fn`, then commits. On error or panic it rolls back, and after a panic it panics again.
- The user setting lasts only for that transaction.
- `db.WithSystem` is a transaction with no user. Use it only for global tables (`ai_spend`, `payment_events`), River inserts outside a user, and SECURITY DEFINER functions.
- `testdb.New(t)` gives an `app_rw` pool (`postgresql://app_rw:app_rw_local@127.0.0.1:54322/postgres`, the local password A-04's `migrate:local` sets), an owner pool (fixtures only) and `NewUser(t)`. `NewUser` creates an auth user through the local admin API, signs in, and inserts `app.users`.
- `testdb` reads the owner URL, API URL, anon key and service key from `supabase status -o env` and exposes the keys on `Env` (A-07b's api-graph test and A-09's anon test use them).
- `testdb` does not migrate: when `app.users` is missing it fails with "schema not migrated: run bun run db:reset".
- When the local Supabase is down, `testdb` skips with a clear message, but fails when `CI=true`.
- `sqlc.yaml`: one entry per lane package, `pgx/v5`, `emit_interface: true` (so each `dbgen` has `querier.go`), `uuid` → `github.com/google/uuid.UUID` (nullable → `NullUUID`; only user ids and `devices.id` are `uuid` columns, since entity ids are `text` and come out as Go `string` with no override, decision 55), `vector` / `extensions.vector` → `pgvector-go.Vector`.
- The `server` `gen` script becomes `go tool sqlc generate && go run ./cmd/snipple openapi`.
- A placeholder `queries.sql` (`-- name: Ping :one`) in each of the 17 lane packages, so `bun run gen` makes all 17 `dbgen` packages.

## Gives

- `db.Open(ctx context.Context, url string) (*pgxpool.Pool, error)`.
- `db.WithUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(tx pgx.Tx) error) error`.
- `db.WithSystem(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error`.
- `testdb.New(t *testing.T) *testdb.Env` with `Env.Pool`, `Env.Owner`, `Env.SupabaseURL`, `Env.AnonKey`, `Env.ServiceKey`, `Env.NewUser(t) testdb.User` (`User{ID uuid.UUID; Email, AccessToken string}`); `testdb.AppRWURL = "postgresql://app_rw:app_rw_local@127.0.0.1:54322/postgres"`.
- `server/sqlc.yaml`; `internal/{items,pipeline,search,quota,export,account,ai,fetcher,imports,telegram,ops,mcp,ask,resurface,collections,public,billing}/queries.sql` and their `dbgen` packages.

## Uses

- The schema and `app.current_user_id()` from A-04 (`db:reset` runs `db.Migrate`).
- The `gen` script and sqlc tool directive from A-01.

## Out of scope

- Giving the pool to fx (`app.CoreModule`): A-07.
- The cross-user isolation gate: A-09.
- Real queries: each lane in its own package.

## Done when

`cd server && go test ./internal/db/` passes and `ls internal/repository/postgres/*/dbgen/querier.go | wc -l` = 17.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Tenant isolation (applies to every component)", "Data model (schema `app`)", "Server (Go 1.27.1)"; decisions 6, 15, 32.
