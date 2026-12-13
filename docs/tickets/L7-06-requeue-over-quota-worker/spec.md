---
id: L7-06
title: "`requeue_over_quota` worker"
lane: lane-7-billing
size_h: 1.5
waits_for: [L7-01, L7-03]
blocks: [L7-07, L7-09]
features: []
---

# L7-06: `requeue_over_quota` worker

## Why

Items a free user saves past the limit wait as `over_quota`. When the user upgrades, they should all get processed. This worker moves them back to `queued` and enqueues their processing, in small safe batches.

## What it must do

- `requeueUser(ctx, rc, userID, liveOnly)` loops from `after := ""`, each batch in its own `WithUser` transaction:
  1. `OverQuotaBatch(after, 100, liveOnly)`.
  2. `RequeueItems(ids)`.
  3. `InsertManyTx` one `jobs.ProcessItem{UserID, ItemID, Depth: "text", Live: false}` per id (queue `bulk`, priority 3, D15).
  4. Commit, then call the test-only hook `s.afterBatch` when set.
  5. `after = ids[len-1]`; stop when fewer than 100 came back.
- A crash resumes safely: items already `queued` are skipped. Each item gets at most one `process_item` job per run, even if the pipeline flips it back to `over_quota` mid-run (Review Focus 4).
- Archived items (`record_status='archived'`) are never requeued (architecture decision 37).
- `requeueWorker.Work` calls `requeueUser(..., false)`: an upgrade requeues everything, imports included (D14).
- The worker takes the River client from the job context (`river.ClientFromContext`), not by injection, to avoid an fx cycle.
- Log `billing_requeued` with `user_id` and `count`.
- Tests: `TestRequeueMovesAllInBatches` (through `rivertest.NewWorker`), `TestRequeueLiveOnly`, `TestRequeueVisitsEachItemOnce` (150 items; the hook flips the first 100 back after the first batch; exactly 150 jobs), `TestRequeueOnlyOwnItems`, `TestArchivedOverQuotaNotRequeued` (`liveOnly` false and true), `TestRequeueNothingToDo`. Other tests pass `newRiverForTest` as `rc`.

## Gives

- `func (s *Service) requeueUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID, liveOnly bool) (int, error)` (L7-07 calls it with `liveOnly=true`).
- `type requeueWorker struct { river.WorkerDefaults[jobs.RequeueOverQuota]; s *Service }`, registered through an `app.WorkerReg` in `internal/app/services.go` (L7-09 runs it).
- Test-only hook `s.afterBatch func()`.

## Uses

- `OverQuotaBatch`, `RequeueItems`, index `items_over_quota_idx` from L7-01.
- `Service`, `newServiceForTest`, `newRiverForTest`, `jobsFor` from L7-03.
- `jobs.RequeueOverQuota`, `jobs.ProcessItem`, `InsertOpts`, `app.WorkerReg`, the `workers` group from A-07.

## Out of scope

- Enqueuing `requeue_over_quota` on upgrade: L7-05a. The day-1 live-only requeue: L7-07.
- Processing the requeued items and setting `over_quota`: Lane 1 (checked in C-03 path 4).

## Done when

`cd server && go test ./internal/service/billing/ -run 'Requeue|Archived' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": requeue, soft delete; "Review Focus" 4)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Processing pipeline (`process_item`)", "Worker (mode `worker`)"; decisions 32, 37.
- docs/plans/README.md: D14, D15.
