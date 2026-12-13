# L2-07: Migration 00200: attempts, import picking, finishing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Migration 00200: attempts, import picking, finishing

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-07: Migration 00200: attempts, import picking, finishing
Depends on: A-GATE · Blocks: L2-10, L2-12, L2-13a · Parallel with: L2-01…L2-04, L2-08 · Size: 0.75 h · Features: F02

**Files** Create `server/internal/db/migrations/00200_lane2_imports.sql` and `server/internal/service/imports/migration_test.go`.

The migration is additive. `app.fetch_pacing` holds the cross-worker pacing state (L2-12). `fetch_attempts` makes "3 attempts per link" exact across snoozes. `import_picked_at` tells "queued, not yet picked" import items apart from "queued, waiting for `process_item`". Platforms come in as lists from the caller's adapter capabilities: `include` null means any slug, which covers unknown slugs from post files; `include '{}'` picks nothing. `exclude` null is read as `'{}'` (without the `coalesce`, `x = any(null)` is null and every row would be filtered out). pgx encodes a nil Go slice as null, so callers pass `[]string{}` for "no slugs" (L2-14). `failed_count` matches L2-10's `failed` count: a `blocked` item that got `ProcessItem{text}` has `processed_at` set and counts as searchable in both, which is intended.

```sql
-- +goose Up
alter table app.items add column fetch_attempts smallint not null default 0,
                      add column import_picked_at timestamptz;
create index items_import_pending_idx on app.items (user_id, saved_at desc, id)
  where import_id is not null and import_picked_at is null and record_status = 'active';

-- global pacing state (decision 39): no user_id, no RLS (on Phase A's RLS allowlist)
create table app.fetch_pacing (
  platform text primary key,          -- adapter slug or '<slug>:meta'
  next_allowed_at timestamptz not null default '-infinity',
  paused_until timestamptz not null default '-infinity',
  backoff_seconds int not null default 0,
  metadata jsonb not null default '{}');  -- decision 44
grant select, insert, update on app.fetch_pacing to app_rw;

-- +goose StatementBegin
create function app.next_import_items(per_user int, max_total int, include text[], exclude text[], with_caption boolean)
returns table (item_id text, user_id uuid, platform text)
language plpgsql security definer set search_path = app, pg_temp as $$
#variable_conflict use_column
declare budget int := max_total;
begin
  if not with_caption then
    select max_total - count(*) into budget from app.items i
     where i.import_id is not null and i.status = 'fetching' and i.caption is null and i.record_status = 'active'
       and (include is null or i.platform = any(include)) and not (i.platform = any(coalesce(exclude, '{}')));
  end if;
  if budget <= 0 then return; end if;
  return query
  with cand as (
    select p.id, p.user_id, p.platform,
           row_number() over (partition by p.user_id order by p.saved_at desc, p.id) as rn
    from (select distinct im.user_id from app.imports im
           where im.status = 'running' and im.record_status = 'active') u
    cross join lateral (
      select i.id, i.user_id, i.platform, i.saved_at from app.items i
       where i.user_id = u.user_id and i.import_id is not null and i.import_picked_at is null
         and i.status = 'queued' and i.record_status = 'active'
         and (include is null or i.platform = any(include)) and not (i.platform = any(coalesce(exclude, '{}')))
         and (i.caption is not null) = with_caption
       order by i.saved_at desc, i.id
       limit per_user
       for update skip locked) p
  ), picked as (select c.id from cand c order by c.rn, random() limit budget)
  update app.items i
     set import_picked_at = now(), updated_at = now(),
         fetch_attempts = case when with_caption then i.fetch_attempts else 0 end,
         status = case when with_caption then i.status else 'fetching' end
    from picked where i.id = picked.id
  returning i.id, i.user_id, i.platform;
end $$;
-- +goose StatementEnd

create function app.finish_imports()
returns table (import_id text, user_id uuid, platform text, item_count int, failed_count int)
language sql security definer set search_path = app, pg_temp as $$
  with done as (
    update app.imports im set status = 'done', finished_at = now()
     where im.status = 'running' and im.record_status = 'active'
       and not exists (select 1 from app.items i where i.import_id = im.id and i.record_status = 'active'
                        and i.status in ('queued','fetching','processing'))
    returning im.id, im.user_id, im.platform)
  select d.id, d.user_id, d.platform,
         (select count(*)::int from app.items i where i.import_id = d.id and i.record_status = 'active'),
         (select count(*)::int from app.items i where i.import_id = d.id and i.record_status = 'active'
             and i.processed_at is null and i.status in ('failed','blocked','needs_retry'))
    from done d $$;

revoke execute on function app.next_import_items(int,int,text[],text[],boolean), app.finish_imports() from public, anon, authenticated;
grant execute on function app.next_import_items(int,int,text[],text[],boolean), app.finish_imports() to app_rw;
-- +goose Down
drop function app.finish_imports(); drop function app.next_import_items(int,int,text[],text[],boolean);
drop table app.fetch_pacing; drop index app.items_import_pending_idx; alter table app.items drop column import_picked_at, drop column fetch_attempts;
```

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (owner-pool fixtures; calls through `db.WithSystem`):
  - `TestNextImportItemsRoundRobin`: A has 30 queued `instagram` items with no caption, B has 2. The call `(10, 12, null, '{}', false)` returns 12 rows (10 A, 2 B), all `fetching`. A repeat returns 0.
  - `TestNextImportItemsCaptionLeavesStatus`: 3 rows, still `queued`.
  - `TestNextImportItemsExcludes`: `exclude '{instagram}'` picks only the `tiktok` items, and 40 `fetching` instagram items don't reduce the budget. `include '{youtube}'` picks only youtube. An item with platform `my-forum` is picked when `include` is null. `include '{}'` picks nothing. `exclude` null excludes nothing (the tiktok and instagram items are both picked).
  - `TestNextImportItemsSkipLocked`: two concurrent transactions get disjoint sets.
  - `TestArchivedItemsNotPicked`: an archived queued item is never returned and isn't counted.
  - `TestFinishImports`: one import with all items final → returns `(id, user, platform, 3, 1)`, status `done`. Another with an item `processing` → stays `running`.
  - `TestImportFunctionsLocked`: `anon` has no execute.
- [ ] Step 2: `bun run db:reset && cd server && go test ./internal/service/imports/ -run 'NextImport|FinishImports|ArchivedItemsNotPicked|ImportFunctions'` → FAIL.
- [ ] Step 3: Write the migration. **Step 4:** PASS; A-09 still passes.

**Done when:** that command → `ok` on a fresh `bun run db:reset`.
