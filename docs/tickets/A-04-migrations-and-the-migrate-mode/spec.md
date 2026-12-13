---
id: A-04
title: "Migrations and the `migrate` mode"
lane: phase-a-foundation
size_h: 1.0
waits_for: [A-02]
blocks: [A-05, A-09, A-10, A-14]
features: []
---

# A-04: Migrations and the `migrate` mode

## Why

Every Phase A table exists from the start with real row-level security, so lanes write queries against the final schema. A query run outside a user's scope fails instead of leaking another user's rows.

## What it must do

- `db.Migrate` creates schema `app`, runs goose over the embedded migrations (version table `app.goose_db_version`, never in `public`), runs River's migrations in schema `river`, then sets the `app_rw` password with `format('%L')`. The password is never logged.
- `db.Migrate` can run twice safely and logs `migrate_done` with the goose version.
- `migrate` is a deploy step, not app start-up. `api` and `worker` never hold owner credentials. The mode (`server/cmd/snipple/migrate.go`) loads config, runs `Check("migrate")` and calls `db.Migrate` directly, with no fx graph.
- The local `app_rw` password is `app_rw_local`: `migrate:local` passes it, so every local tool and test connects as `postgresql://app_rw:app_rw_local@127.0.0.1:54322/postgres`. It is never a `config.yaml` default (a default would let a production `migrate` with a missing secret set a known password); production reads it from Infisical.
- Nine migrations, `00001` to `00009`, exactly as the plan lists: schema, role and helper functions; `users`; `imports`, `items`, `item_embeddings`; `collections`, `collection_items`; `usage`, `usage_daily`, `ai_spend`; `reminders`, `digest_events`, `devices`; `telegram_link_codes`; `payment_events`; the public view.
- `app_rw` is `NOBYPASSRLS`. Never use `FORCE ROW LEVEL SECURITY`.
- `app.current_user_id()` has no `missing_ok`, so it raises outside `WithUser`.
- Every entity id is `text` with no default: Go supplies it with `types.GenerateUIDWithPrefix` (decision 55). User ids and `devices.id` stay `uuid`; `app.uuid_v7()` remains only as the `devices.id` default.
- Every table has `metadata jsonb not null default '{}'`.
- Owner policies on every user table. `ai_spend` and `payment_events` are global, with no RLS and only the grants listed: the default privileges are revoked down to `select, insert, update` on `ai_spend` and `select, insert` on `payment_events`.
- A child row can only point at a parent with the same owner: references go through `(id, user_id)`.
- `record_status` (`active` | `archived`) on `items`, `collections`, `collection_items`, `imports`, `reminders`, `devices`.
- `app.public_collection_items` exposes exactly seven columns. A published empty collection still yields one row.
- Folder columns (decision 47): `collections.origin`, `collection_items.added_by`, `users.auto_file`, and the partial unique index `collections_active_name_key` on `(user_id, lower(name)) where record_status = 'active'`; every folder upsert uses that conflict target.
- `items.source_gone_at` (decision 48).
- Follow the SECURITY DEFINER rule: `set search_path = app, pg_temp`, revoke from `public, anon, authenticated`, grant to `app_rw`.
- `docs/metadata-keys.md` starts as an empty table.

## Gives

- `db.Migrate(ctx context.Context, ownerURL, appRWPassword string, logger *zap.Logger) error` and the `migrate` mode (`runMigrate(logger *zap.Logger) error` in `cmd/snipple/migrate.go`).
- The `migrate:local` script in `server/package.json` and the local `app_rw` password `app_rw_local`.
- Migrations `00001`-`00009`, `db.PhaseATables` (`[]string`), `app.current_user_id()`, `app.uuid_v7()`, `app.tags_text()`, the view `app.public_collection_items`.
- The SECURITY DEFINER rule every lane follows, and `docs/metadata-keys.md`.

## Uses

- `MIGRATE_DATABASE_URL`, `APP_RW_PASSWORD` and the mode switch in `main` from A-02.
- Local Supabase and the `db:reset` script from A-01.

## Out of scope

- `WithUser`, sqlc, the test harness: A-05.
- The isolation gate tests: A-09.
- Lane tables in their own migration-number blocks; the Lane 3 and Lane 6 SECURITY DEFINER functions (L3-01, L6-08).

## Done when

`bun run db:reset` succeeds; `cd server && go test ./internal/db/ -run 'Migrate|UUIDv7' -count=1` passes (`TestMigrateIdempotent` runs `db.Migrate` twice on the reset database); and `psql "postgresql://app_rw:app_rw_local@127.0.0.1:54322/postgres" -c "select count(*) from app.items"` fails with `unrecognized configuration parameter "app.user_id"` (RLS is live and fails closed).

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) (also "Migration-number blocks")
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Tenant isolation (applies to every component)", "Data model (schema `app`)", "Deployment"; decisions 5, 6, 8, 24, 32, 37, 38, 44, 47, 48.
