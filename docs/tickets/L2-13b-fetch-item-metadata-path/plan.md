# L2-13b: `fetch_item` worker: `MetadataSource` path Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `fetch_item` worker: `MetadataSource` path

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-13b: `fetch_item` worker: `MetadataSource` path
Split from L2-13 (part 2 of 3). Depends on: L2-13a (the A-08 `MetadataSource` interface with a fake source in tests; Lane 7's real adapters, L7-12, arrive at C-01) · Blocks: L2-14 · Parallel with: L2-13c · Size: 0.5 h · Features: F02

**Files** Modify `server/internal/service/fetcher/{worker.go,worker_test.go}`, `server/internal/repository/postgres/fetcher/queries.sql` (created in L2-13a).

**Interfaces:** a helper on `FetchWorker` that reads the capability by type assertion:
- `metaSource(slug) (sources.MetadataSource, bool)`

It writes with L2-13a's `writePost` and acquires through L2-13a's pacing step.

`Work` additions:
2. **Choose the path.**
   - `Want=metadata` and the adapter has a `MetadataSource` → key `<slug>:meta`, `Gap{1s,1s,true}`.
5. **Fetch and record.**
   - **Metadata path:** `Lookup(ctx, hc, posts)` with one input per item, in `ItemIDs` order: `sources.SavedPost{URL: item.url, Platform: item.platform, ExternalID: item.external_id}`.
     - Returned posts are matched to items by `URL` (L7-12's contract: each found post comes back with its input `URL`). Found posts are written with `writePost`. Each goes `queued` + `ProcessItem{Depth:"text", Live}`.
     - Items whose `URL` is not among the returned posts → `failed gone`.
     - `ErrNoMetadata` → `pacing.Block(ctx, "<slug>:meta")`, then one tx: `update app.items set status = 'queued', fetch_attempts = 0` for the job's items (step 3 already counted attempt 1; the fetcher should get all 3) and `InsertManyTx` one `FetchItem{[id], Want, Live}` per item. These go to the fetcher, because the tick and this step skip a paused meta key. Return nil.
     - Any other error → treated as `fetch_failed`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb`, `rivertest`, `NewPacing` on `testdb`). The worker gets a test registry, `sources.NewRegistry(fakeMeta{})`, where `fakeMeta` is a test type with slug `fakemeta` that implements `sources.Adapter` (matching `https://fake.test/p/<id>`) and `MetadataSource` with a scripted `Lookup` (`posts` recorded, returns set per test). No real adapter and no HTTP is involved:
  - `TestFetchMetadataSourceBatch`: 3 `fakemeta` items in one `FetchItem{metadata}`; `Lookup` gets 3 posts with their `URL`s and returns 2 of them (same `URL`, plus `Title` and `Text`) → those 2 `queued` with `title` and `caption` and a `ProcessItem{text}` each, the third `failed gone`.
  - `TestFetchNoMetadataFallsBack`: `Lookup` returns `sources.ErrNoMetadata` → 3 single `FetchItem`s inserted, the 3 items `queued` with `fetch_attempts 0`, and `fakemeta:meta` paused.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/fetcher/ -run 'FetchMetadataSourceBatch|FetchNoMetadataFallsBack' -count=1` → `ok`.
