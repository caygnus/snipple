# L6-01: Lane 6 migration (digest scheduling, device claim) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane 6 migration (digest scheduling, device claim)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-01: Lane 6 migration (digest scheduling, device claim)
Depends on: A-GATE · Blocks: L6-08a, L6-10 · Parallel with: L6-02a, L6-02b, L6-04, L6-06, L6-07 · Size: 1 h · Features: F13

**Files:** create `server/internal/db/migrations/00600_lane6_resurface.sql` and `server/internal/service/resurface/migration_test.go`.

**Interfaces:** Produces two SQL functions, `app.users_due_for_digest(p_now timestamptz) returns setof uuid` and `app.claim_device(p_token text) returns void`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) in `migration_test.go` (fixtures inserted as owner):
  - `TestUsersDueForDigest`: at `p_now = 2026-12-13T03:30Z` (a Sunday; 09:00 in `Asia/Kolkata`), a user with `timezone 'Asia/Kolkata'`, `digest_dow 0`, `digest_hour 9` and 3 processed items is returned. The same user is not returned when any of these holds: `digest_enabled = false`; `digest_hour = 10`; a `digest_events` row exists with `sent_at = p_now - 5 days`; only 2 processed items exist; 3 processed items exist but one is archived. It is returned again at `p_now + 2 h` (catch-up later the same local day).
  - `TestUsersDueSkipsBadTimezone`: one user with `timezone 'Mars/Olympus'` plus one valid due user → the call does not error and returns the valid user. The bad-timezone user is treated as UTC.
  - `TestClaimDeviceMovesToken`: A claims token `t1`, then B claims `t1` inside `WithUser(B)` → exactly one `devices` row, with `user_id = B`. An archived `t1` row is reactivated (`record_status = 'active'`) by a new claim. Calling outside `WithUser` raises (contains `app.user_id`).
- [ ] **Step 2:** `cd server && go test ./internal/service/resurface/ -run 'UsersDue|ClaimDevice' -count=1` → FAIL.
- [ ] **Step 3:** Write the migration (goose Up/Down; Down drops both functions):

```sql
create function app.users_due_for_digest(p_now timestamptz) returns setof uuid
language sql stable security definer set search_path = app, pg_temp as $$
  select u.id
  from app.users u
  left join pg_catalog.pg_timezone_names tz on tz.name = u.timezone
  cross join lateral (select p_now at time zone coalesce(tz.name, 'UTC') as local) l
  where u.digest_enabled
    and extract(dow from l.local) = u.digest_dow
    and extract(hour from l.local) >= u.digest_hour
    and not exists (select 1 from app.digest_events d
                    where d.user_id = u.id and d.sent_at > p_now - interval '6 days')
    and exists (select 1 from app.items i
                where i.user_id = u.id and i.processed_at is not null
                  and i.record_status = 'active' offset 2)
$$;

-- No user parameter: the caller can only claim the token for the user its WithUser set.
create function app.claim_device(p_token text) returns void
language sql security definer set search_path = app, pg_temp as $$
  insert into app.devices (user_id, fcm_token) values (app.current_user_id(), p_token)
  on conflict (fcm_token) do update
    set user_id = excluded.user_id, record_status = 'active', last_seen_at = now()
$$;
```
  Then the revoke and grant lines for both functions. The `offset 2` sets the minimum at 3 processed items (README D19).
- [ ] **Step 4:** `bun run db:reset`, then run the tests again → PASS. A-09's `TestSecurityDefinerFunctionsLocked` also passes.

**Done when:** `cd server && go test ./internal/service/resurface/ -run 'UsersDue|ClaimDevice' -count=1 && go test ./internal/db/ -run 'SecurityDefiner|Anon' -count=1` → `ok` twice.
