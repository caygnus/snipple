# L2-14: `import_tick`, `media_sweep`, module wiring Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `import_tick`, `media_sweep`, module wiring

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-14: `import_tick`, `media_sweep`, module wiring
Depends on: L2-11, L2-13a, L2-13b, L2-13c · Blocks: L2-15 · Parallel with: L2-06 · Size: 1.25 h · Features: F02

**Files** Create `server/internal/service/imports/{tick.go,tick_test.go}` and `server/internal/service/fetcher/{sweep.go,sweep_test.go}`. Modify both `internal/app/services.go` files.

**Interfaces:**
- `ImportTickWorker`. Inputs:
  - `metaSlugs` = registry slugs whose adapter has a `MetadataSource` and whose `<slug>:meta` key isn't paused.
  - `paused` = slugs whose fetch key is paused.
  - Paused keys come from `select platform from app.fetch_pacing where paused_until > now()`, run in the tick's own `WithSystem` tx. `fetch_pacing` belongs to Lane 2, so `imports` needs no `fetcher` import.
  - `metaSlugs`, `paused` and `metaSlugs ∪ paused` are always built as non-nil slices (`make([]string, 0)`, then appended): pgx encodes a nil slice as SQL null, and a null `include` means "any slug" (L2-07), so a nil `metaSlugs` in call 2 would pick every item for the metadata path.

  One `db.WithSystem` tx, using `river.ClientFromContext[pgx.Tx](ctx).InsertManyTx`:
  1. `next_import_items(20, 100, null, '{}', true)` → one `ProcessItem{text, Live:false}` per row.
  2. `next_import_items(50, 200, metaSlugs, paused, false)` → one `FetchItem{metadata, Live:false}` per (user, platform), ≤50 ids each.
  3. `next_import_items(10, 40, null, metaSlugs ∪ paused, false)` → one `FetchItem{ItemIDs: [id], Want: "metadata", Live: false}` per item. Never `media`: a 20,000-item import must not download video.
  4. `select * from app.finish_imports()`.
  5. After commit, `Track(user, "import_finished", {platform, count: item_count, failed: failed_count})` per finished import, and log `import_tick`.
- `MediaSweepWorker`: `store.Sweep(24h, "items/")`, `Sweep(24h, "imports/")` and `Sweep(24h, "tmp/")`, then log `media_swept {removed}`. `import_file` deletes finished uploads (L2-11); the sweep is the backstop. It also removes the `items/<id>/audio.m4a` of an `over_quota` item older than 24 h that waits for a requeue; that is Phase A's media-volume rule, kept as is.
- `fetcher.Module`:
  - `fetch.Module`, plus `fx.Provide(newFetchConfig, NewPacing, NewFetchWorker, newSweepWorker)` (`NewPacing` from L2-12, `NewFetchWorker` from L2-13a).
  - `WorkerReg` entries for `fetch_item` and `media_sweep`.
  - Periodic: `media_sweep` every hour, provided as `[]*river.PeriodicJob` returned from `providePeriodic` (`internal/app/services.go`) even though it is a single job (`providePeriodic` returns the list; `TestWorkerPeriodicKinds` checks it).
- `imports.Module`:
  - Handlers.
  - The icon route returned from `provideRoutes`.
  - `WorkerReg` entries for `import_file` and `import_tick`.
  - Periodic: `import_tick` every 30 s, `RunOnStart: true`, provided the same way as `[]*river.PeriodicJob` returned from `providePeriodic`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR). The tick gets a test registry, `sources.NewRegistry(fakeMeta{}, fakePlain{})` (A-08): `fakemeta` implements `MetadataSource`, `fakeplain` doesn't (L7-12's real metadata adapters arrive only at C-01):
  - `TestImportTickEnqueues`: a running import with 3 caption items, 2 `fakemeta` and 2 `fakeplain` → 3 `ProcessItem{text}`, 1 `FetchItem{metadata}` with 2 ids, 2 single `FetchItem{metadata}`s (none `media`). Caption items stay `queued`; the others become `fetching`.
  - `TestImportTickNoPausesNoMetadata`: registry `sources.NewRegistry(fakePlain{})`, no `app.fetch_pacing` rows, 3 `fakeplain` items → call 2 picks nothing, call 3 picks all 3.
  - `TestImportTickSkipsPaused`: `fakeplain` paused → no `fakeplain` picks.
  - `TestImportTickMetaPausedGoesToFetcher`: `fakemeta:meta` paused → `fakemeta` items are picked by call 3.
  - `TestImportTickFinishes`: all items final → `done`, plus one `import_finished` with exactly `{platform, count, failed}`.
  - `TestMediaSweep`: 25 h-old `items/a`, `imports/c` and `tmp/x` are removed; 1 h-old `items/b` is kept.
  - `TestImportTickPeriodic`: the `[]*river.PeriodicJob` provider in `imports` returns 1 job of kind `import_tick`, every 30 s, `RunOnStart` true. `TestMediaSweepPeriodic`: the `fetcher` one returns 1 job of kind `media_sweep`, every hour.
  - A-07's `TestModesResolve` passes. `TestWorkerPeriodicKinds` is not run here: it stays red until every lane merges, and C-01 and C-02 run it.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/imports/ ./internal/service/fetcher/ ./cmd/... -run 'ImportTick|MediaSweep|ModesResolve' -count=1` → `ok`.
