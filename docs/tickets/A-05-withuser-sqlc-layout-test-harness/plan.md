# A-05: `WithUser`, sqlc layout, test harness Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `WithUser`, sqlc layout, test harness

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-05: `WithUser`, sqlc layout, test harness

Depends on: A-04 · Blocks: A-06, A-07a, A-09, A-14 · Parallel with: A-03, A-08, A-10 · Size: 45 min

**Files:**
- Modify: `server/package.json` script `gen` = `go tool sqlc generate && go run ./cmd/snipple openapi` (A-01 wrote only the `openapi` half).
- Create: `server/internal/db/db.go`, `server/internal/db/db_test.go` (package `db_test`: it imports `testdb`, which imports `db`), `server/sqlc.yaml`, `server/internal/testdb/testdb.go`, and for each lane package an initial `queries.sql` with one placeholder query (`-- name: Ping :one` / `select 1;`) so sqlc generates every package from day one: `internal/repository/postgres/{items,pipeline,search,quota,export,account,ai,fetcher,imports,telegram,ops,mcp,ask,resurface,collections,public,billing}/queries.sql` → `internal/repository/postgres/<pkg>/dbgen/` (package `dbgen`).

**Interfaces:**
- `db.Open(ctx context.Context, url string) (*pgxpool.Pool, error)` (registers pgvector types with `pgxvec.RegisterTypes` in `AfterConnect`). Provided to fx by `app.CoreModule` with a lifecycle hook closing the pool.
- `db.WithUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(tx pgx.Tx) error) error`: begin, `select set_config('app.user_id', $1, true)`, `fn(tx)`, commit; rollback on error or panic (re-panic after rollback).
- `db.WithSystem(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error`: a transaction with no user set, for global tables (`ai_spend`, `payment_events`), River inserts outside a user, and SECURITY DEFINER functions only.
- `testdb.New(t *testing.T) *testdb.Env` with `Env.Pool` (app_rw), `Env.Owner` (owner pool, fixtures only), `Env.NewUser(t) testdb.User` where `User{ID uuid.UUID; Email, AccessToken string}` (creates the auth user via the local admin API `POST /auth/v1/admin/users` with `email_confirm: true` and a random password, signs in with `POST /auth/v1/token?grant_type=password`, inserts `app.users` through `WithUser`). `Env.Pool` connects to `testdb.AppRWURL` = `postgresql://app_rw:app_rw_local@127.0.0.1:54322/postgres` (the local password A-04's `migrate:local` sets); `Env.Owner` to `DB_URL`, and `Env.SupabaseURL` / `Env.AnonKey` / `Env.ServiceKey` come from `API_URL` / `ANON_KEY` / `SERVICE_ROLE_KEY` in `supabase status -o env` (run once per test binary, cached; if CLI 3.6.0 prints `PUBLISHABLE_KEY` / `SECRET_KEY` instead, read those). Skips with "local Supabase is not running: run supabase start" when it isn't running, except when `CI=true` (then it fails). `testdb` never migrates: if `select to_regclass('app.users')` on the owner pool is null it fails with "schema not migrated: run bun run db:reset".
- `sqlc.yaml`: version 2, one `sql:` entry per lane package (`engine: postgresql`, `schema: internal/db/migrations`, `queries: internal/repository/postgres/<pkg>/queries.sql`, `gen.go: {package: dbgen, out: internal/repository/postgres/<pkg>/dbgen, sql_package: pgx/v5, emit_json_tags: true, emit_interface: true, emit_empty_slices: true, overrides: [{db_type: uuid, go_type: github.com/google/uuid.UUID}, {db_type: uuid, nullable: true, go_type: {import: github.com/google/uuid, type: NullUUID}}, {db_type: vector, go_type: github.com/pgvector/pgvector-go.Vector}, {db_type: extensions.vector, go_type: github.com/pgvector/pgvector-go.Vector}]}`; both vector spellings, since sqlc may report the type with or without its schema). The `uuid` overrides now cover only user ids and `devices.id`: entity id columns are `text` (decision 55), which sqlc emits as plain `string`, so queries and tests pass `string` ids made by `types.GenerateUIDWithPrefix(types.PrefixItem)` and never convert them. If `go tool sqlc generate` errors on `auth.users` or the `extensions` schema in the goose files, add `server/internal/db/sqlc_stub.sql` (`create schema auth; create table auth.users (id uuid primary key); create schema extensions;`) and set `schema: [internal/db/sqlc_stub.sql, internal/db/migrations]` in every entry; the stub is read by sqlc only, never applied.

- [ ] **Step 1: Failing tests** in `db_test.go`: `TestWithUserSetsSetting` (inside `WithUser(u1)`, `select app.current_user_id()` = u1); `TestWithUserIsTransactionScoped` (after `WithUser` returns, `select current_setting('app.user_id', true)` on the pool returns `""` or NULL); `TestWithUserRollsBackOnError` (insert an item with `types.GenerateUIDWithPrefix(types.PrefixItem)` then return an error → item absent); `TestOutsideWithUserFails` (fails closed in both pool states: (1) a fresh pool from `db.Open(ctx, testdb.AppRWURL+"?pool_max_conns=1")` that never ran `WithUser`: bare `select * from app.items` → error contains `unrecognized configuration parameter "app.user_id"`; (2) on that same one-connection pool after one `WithUser` call (the GUC now exists, reset to `''`): the same select → error contains `invalid input syntax for type uuid`; both are errors, never rows).
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [ ] **Step 5:** `bun run gen` generates all 17 `dbgen` packages.

**Done when:** `cd server && go test ./internal/db/` passes and `ls internal/repository/postgres/*/dbgen/querier.go | wc -l` = 17.
