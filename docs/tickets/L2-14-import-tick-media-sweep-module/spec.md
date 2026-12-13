---
id: L2-14
title: "`import_tick`, `media_sweep`, module wiring"
lane: lane-2-fetcher-import
size_h: 1.25
waits_for: [L2-11, L2-13a, L2-13b, L2-13c]
blocks: [L2-15]
features: [F02]
---

# L2-14: `import_tick`, `media_sweep`, module wiring

## Why

Imported items should become searchable steadily and fairly across users, without starving live saves or a paused platform holding up the rest. This ticket adds the 30-second tick that feeds imported items to the workers and finishes imports, the hourly sweep that clears old media files, and wires all Lane 2 workers and routes into the app.

## What it must do

- `ImportTickWorker`, every 30 s with `RunOnStart: true`, in one `db.WithSystem` tx using `InsertManyTx`:
  1. `next_import_items(20, 100, null, '{}', true)` → one `ProcessItem{text, Live:false}` per row (posts that already have text).
  2. `next_import_items(50, 200, metaSlugs, paused, false)` → one `FetchItem{metadata, Live:false}` per (user, platform), ≤50 ids each.
  3. `next_import_items(10, 40, null, metaSlugs ∪ paused, false)` → one `FetchItem{metadata, Live:false}` per item (never `media`: an import doesn't download video).
  4. `select * from app.finish_imports()`.
  5. After commit, track `import_finished` `{platform, count: item_count, failed: failed_count}` per finished import and log `import_tick`.
- `metaSlugs` = slugs whose adapter has a `MetadataSource` and whose `<slug>:meta` key isn't paused; `paused` = slugs whose fetch key is paused. Paused keys are read with `select platform from app.fetch_pacing where paused_until > now()`, so `imports` needs no `fetcher` import. All three lists are passed as non-nil slices (`[]string{}` when empty): pgx sends a nil slice as SQL null, and a null `include` means "any slug" (L2-07), so a nil `metaSlugs` would send every item down the metadata path.
- `MediaSweepWorker`, hourly: `store.Sweep(mediaRetention, …)` with `const mediaRetention = 24 * time.Hour` (the open retention window of decision 61: the owner may change the number; it is a backstop for failed or abandoned jobs, since finished jobs delete their own files) on `items/`, `imports/` and `tmp/`, then log `media_swept {removed}`. This also removes the audio of an `over_quota` item older than 24 h that waits for a requeue; that is Phase A's media-volume rule, kept as is.
- `fetcher.Module`: `fetch.Module`, `newFetchConfig`, `NewPacing` (L2-12), `NewFetchWorker` (L2-13a), `newSweepWorker`; `WorkerReg` for `fetch_item` and `media_sweep`.
- `imports.Module`: handlers, the icon route returned from `provideRoutes`, `WorkerReg` for `import_file` and `import_tick`.
- Both periodic jobs are provided as `[]*river.PeriodicJob` returned from `providePeriodic`, even when single.
- A-07's `TestModesResolve` passes. `TestWorkerPeriodicKinds` stays red until every lane merges and is run by C-01 and C-02, not here; `TestImportTickPeriodic` and `TestMediaSweepPeriodic` check this lane's two periodic jobs instead.

## Gives

- `ImportTickWorker`, `MediaSweepWorker`.
- Complete `fetcher.Module` and `imports.Module` wiring.

## Uses

- `app.next_import_items` and `app.finish_imports` from L2-07; `app.fetch_pacing` (L2-07, filled by L2-12).
- `ImportFileWorker` from L2-11; `FetchWorker` from L2-13a, with its metadata path (L2-13b) and captions step (L2-13c).
- Handlers and icon route from L2-10; `media.Store.Sweep`, `WorkerReg`, periodic groups from A-07; `sources.NewRegistry` (A-08) for the tests' fake adapters.

## Out of scope

- The end-to-end 300-link run: L2-15.
- `process_item`: L1-08.

## Done when

`cd server && go test ./internal/service/imports/ ./internal/service/fetcher/ ./cmd/... -run 'ImportTick|MediaSweep|ModesResolve' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Import", "Worker (mode `worker`)", "Product analytics, errors and flags (PostHog)", "Logging"; decisions 1, 14 and 35.
