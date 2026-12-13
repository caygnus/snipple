# A-09: Isolation tests (deploy gate) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Isolation tests (deploy gate)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-09: Isolation tests (deploy gate)

Depends on: A-04, A-05, A-06, A-07 · Blocks: A-11, A-14 · Parallel with: A-10 · Size: 45 min

**Files:** Create `server/internal/db/isolation_test.go`, `server/internal/db/anon_test.go`.

These are the architecture's required tests. They read the catalog, so tables and functions lanes add later are covered without editing this file.

- [ ] **Step 1: Write the tests:**
  - `TestEveryAppTableHasRLS`: every table in `pg_tables where schemaname='app'` except `ai_spend`, `payment_events`, `fetch_pacing` (Lane 2's global pacing state), `goose_db_version` has `relrowsecurity = true` and at least one policy.
  - `TestAppRWCannotBypassRLS`: `rolbypassrls = false` and `rolsuper = false` for `app_rw`; `app_rw` owns no table in `app`.
  - `TestCrossUserRowsInvisible`: users A and B; as owner, insert one row for B into every user-scoped table (fixture builder keyed by table name; a table without a fixture fails with "add a fixture for <table>"); inside `WithUser(A)`: `select count(*) … where user_id = B` = 0 (`users`: `where id = B`), `update … where user_id = B` affects 0 rows, `delete … where user_id = B` affects 0 rows, an insert with `user_id = B` fails with `new row violates row-level security policy`.
  - `TestEveryAppTableHasMetadata`: every table in `pg_tables where schemaname='app'` except `goose_db_version` has a column `metadata` of type `jsonb`, `not null`, default `'{}'::jsonb` (so a lane table without it fails the gate).
  - `TestSoftDeleteColumns`: exactly `items`, `collections`, `collection_items`, `imports`, `reminders`, `devices` have `record_status` with the check and default `active`; none of `usage`, `usage_daily`, `ai_spend`, `payment_events`, `digest_events`, `telegram_link_codes` has it.
  - `TestQueriesFilterArchived` (static, the decision-37 gate): parses every `server/internal/repository/postgres/*/queries.sql`; each query that reads one of the six tables (`from`/`join app.<t>`) must mention `record_status` or carry a `-- reads-archived: <reason>` comment; a failure names the file and query. Each lane adds behavioural tests named `TestArchived…` (archive a row, call its read paths, expect it gone); C-02 runs `go test ./internal/... -run Archived`.
  - `TestQueriesNoMetadataPredicates` (static, decision 44, same parser): in every `server/internal/repository/postgres/*/queries.sql` query and every `security definer` function body in `migrations/*.sql`, a `metadata` reference followed by `->`, `->>`, `#>`, `#>>`, `@>`, `?`, `?|` or `?&` inside a `where`, `join … on`, `order by`, `group by` or `having` clause fails, naming the file and query. Reading keys in the select list and writing with `metadata || jsonb_build_object(…)` pass. Fixtures: `where metadata->>'x' = 'y'` fails, `order by metadata->'n'` fails, `select metadata->>'x'` passes.
  - `TestPublicViewColumns`: the view's columns are exactly `slug, collection_name, title, summary, note, url, added_at`; rows only for collections with a slug; B's unpublished collection invisible; a published empty collection yields one row with null item columns; an archived item or link is not in the view; an archived collection's slug yields no rows.
  - `TestCrossUserForeignKeysRefused`: inside `WithUser(A)`, inserting `collection_items` with A's collection and B's item, `collection_items` with B's collection and A's item, a `reminders` row for B's item, and an `item_embeddings` row for B's item each fail with a foreign-key violation.
  - `TestSecurityDefinerFunctionsLocked`: for every `app` function with `prosecdef`, `has_function_privilege('anon' | 'authenticated', oid, 'execute')` false, `('app_rw', …)` true.
  - `TestAnonKeySeesNothing` (`anon_test.go`): with the anon key (from env `SUPABASE_URL`/`SUPABASE_ANON_KEY` when set, else the local ones, so C-04 can run it against hosted): `GET /rest/v1/items` with `Accept-Profile: app` → 406; for each `app` table, `GET` and `POST /rest/v1/<t>` → 404; `GET /rest/v1/` lists none of them; `POST /rest/v1/rpc/<each app function>` → 404.
- [ ] **Step 2:** `go test ./internal/db/ -run 'RLS|CrossUser|Anon|PublicView|SecurityDefiner|BypassRLS|Metadata' -count=1` → PASS (A-04 wrote the policies; a failure here is a real hole to fix before A-14).

**Done when:** that command passes on a fresh `bun run db:reset`.
