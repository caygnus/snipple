---
id: A-09
title: "Isolation tests (deploy gate)"
lane: phase-a-foundation
size_h: 0.75
waits_for: [A-04, A-05]
blocks: [A-11, A-14]
features: []
---

# A-09: Isolation tests (deploy gate)

## Why

These tests prove that no user can see, change or link to another user's rows, and that anonymous clients see nothing. They read the database catalog, so tables and functions lanes add later are covered without editing this file. Phase C does not deploy until they pass.

## What it must do

- `TestEveryAppTableHasRLS`: every `app` table has RLS on and at least one policy, except `ai_spend`, `payment_events`, `fetch_pacing`, `goose_db_version`.
- `TestAppRWCannotBypassRLS`: `app_rw` has no bypass and no superuser, and owns no `app` table.
- `TestCrossUserRowsInvisible`: inside `WithUser(A)`, B's rows in every user table are invisible. Updates and deletes of them change 0 rows, and inserting as B fails with `new row violates row-level security policy`. A table with no fixture fails with "add a fixture for <table>".
- `TestEveryAppTableHasMetadata`: every `app` table except `goose_db_version` has `metadata jsonb not null default '{}'::jsonb`.
- `TestSoftDeleteColumns`: exactly the six soft-delete tables have `record_status`.
- `TestQueriesFilterArchived` reads every `internal/repository/postgres/*/queries.sql`. A query that reads one of the six tables must mention `record_status` or carry `-- reads-archived: <reason>`.
- `TestQueriesNoMetadataPredicates`: no `metadata` key operator in `where`, `join … on`, `order by`, `group by` or `having`. This covers queries and SECURITY DEFINER bodies; select-list reads and `||` writes pass.
- `TestPublicViewColumns`: exactly `slug, collection_name, title, summary, note, url, added_at`, with the visibility rules in the plan.
- `TestCrossUserForeignKeysRefused`: linking to another user's item or collection fails.
- `TestSecurityDefinerFunctionsLocked`: `anon` and `authenticated` can't execute; `app_rw` can.
- `TestAnonKeySeesNothing`: `Accept-Profile: app` → 406; each table and function through PostgREST → 404.
- `TestAnonKeySeesNothing` uses `SUPABASE_URL`/`SUPABASE_ANON_KEY` from env when set, so C-04 can run it against hosted.

## Gives

- `server/internal/db/isolation_test.go` and `server/internal/db/anon_test.go`: the gate CI and Phase C run.

## Uses

- The migrations, view and SECURITY DEFINER rule from A-04.
- `db.WithUser` and `testdb` from A-05.
- Auth and the wired packages from A-06 and A-07.

## Out of scope

- Running the gate in CI: A-11.
- Per-lane `TestArchived…` behaviour tests: each lane; C-02 runs them all.
- Running the anon test against hosted Supabase: C-04.

## Done when

`go test ./internal/db/ -run 'RLS|CrossUser|Anon|PublicView|SecurityDefiner|BypassRLS|Metadata' -count=1` passes on a fresh `bun run db:reset`.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Review Focus", "Global Constraints")
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Tenant isolation (applies to every component)", "Data model (schema `app`)"; decisions 5, 6, 30, 37, 44.
