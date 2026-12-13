---
id: L6-01
title: "Lane 6 migration (digest scheduling, device claim)"
lane: lane-6-find-resurface
size_h: 1.0
waits_for: [A-GATE]
blocks: [L6-08a, L6-10]
features: [F13]
---

# L6-01: Lane 6 migration (digest scheduling, device claim)

## Why

The weekly digest and phone push each need one step that crosses users: finding everyone whose digest is due this hour, and moving a phone's push token when it signs into another account. This ticket adds the two locked-down database functions that do exactly that and nothing more.

## What it must do

- Add migration `server/internal/db/migrations/00600_lane6_resurface.sql` (goose Up/Down; Down drops both functions).
- `app.users_due_for_digest(p_now)` returns a user id when all of these hold:
  - `digest_enabled` is true;
  - in the user's timezone, the day of week equals `digest_dow` and the hour is at least `digest_hour` (so a missed hour catches up later the same local day);
  - no `digest_events` row was sent in the last 6 days;
  - the user has at least 3 processed, active items (`offset 2`, README D19).
- A timezone Postgres doesn't know is treated as UTC. One bad row never makes the whole call fail.
- `app.claim_device(p_token)` takes no user id. It inserts the token for `app.current_user_id()`, or moves an existing row to that user, sets `record_status = 'active'` and `last_seen_at = now()`. Called outside `WithUser` it raises.
- Both functions are `security definer`, `set search_path = app, pg_temp`, with `revoke execute … from public, anon, authenticated; grant execute … to app_rw`.
- Tests: `TestUsersDueForDigest`, `TestUsersDueSkipsBadTimezone`, `TestClaimDeviceMovesToken`; A-09's `TestSecurityDefinerFunctionsLocked` stays green.

## Gives

- `app.users_due_for_digest(p_now timestamptz) returns setof uuid`
- `app.claim_device(p_token text) returns void`
- `server/internal/service/resurface/migration_test.go` (L6-10 adds `TestAPITokensTable` to it)

## Uses

- Tables `users` (timezone, digest settings), `items`, `digest_events`, `devices` and `app.current_user_id()` from A-04.
- `db.WithUser`, `testdb.New`, `Env.NewUser`, `Env.Owner` from A-05.
- The `006xx` migration-number block and the SECURITY DEFINER rule from Phase A; the lock test from A-09.

## Out of scope

- Calling the functions: `registerDevice` in L6-08a, the digest tick in L6-09b.
- `app.user_for_api_token` and the `api_tokens` table: L6-10 (`00601`), only on S1 no-go.
- Writing the user's timezone and digest settings: Lane 1 (`updateMe`).

## Done when

`cd server && go test ./internal/service/resurface/ -run 'UsersDue|ClaimDevice' -count=1 && go test ./internal/db/ -run 'SecurityDefiner|Anon' -count=1` → `ok` twice.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Tenant isolation (applies to every component)", "Resurfacing", "Data model (schema `app`)"; decisions 37, 44.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "Migration-number blocks", "A-04: Migrations and the `migrate` mode", "A-09: Isolation tests (deploy gate)".
- [docs/plans/README.md](../../plans/README.md): D19.
