# L7-06: `requeue_over_quota` worker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `requeue_over_quota` worker

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-06: `requeue_over_quota` worker

Depends on: L7-01, L7-03 · Blocks: L7-07, L7-09 · Parallel with: L7-04, L7-05a, L7-05b · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/service/billing/requeue.go`, `server/internal/service/billing/requeue_test.go`
- Modify: `server/internal/app/services.go` (an `app.WorkerReg` adding the worker)

**Interfaces**
- Consumes: `jobs.RequeueOverQuota{UserID}`, `jobs.ProcessItem{UserID, ItemID, Depth, Live}`, `river.ClientFromContext[pgx.Tx](ctx)`. The worker takes the River client from the job context rather than by injection: `WorkerModule` builds the client from the `workers` group, so injecting it would make an fx cycle.
- Produces:
  - `func (s *Service) requeueUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID, liveOnly bool) (int, error)`. L7-07 calls it with `liveOnly=true`.
  - `type requeueWorker struct { river.WorkerDefaults[jobs.RequeueOverQuota]; s *Service }`. Its `Work` calls `requeueUser(..., false)`: an upgrade requeues everything (D14).

`requeueUser` loop: start with `after := ""`. Each batch is its own `WithUser` transaction:
1. `ids := OverQuotaBatch(after, 100, liveOnly)`.
2. `RequeueItems(ids)`. Its row count equals `len(ids)`: `OverQuotaBatch` locked those rows in this transaction, so none can change in between. The logged `count` is the sum of these row counts.
3. `InsertManyTx` one `jobs.ProcessItem{UserID, ItemID, Depth: "text", Live: false}` per id (bulk, priority 3, through Phase A's `InsertOpts`).
4. Commit; then, if `s.afterBatch != nil`, call it (test-only hook, nil in production).
5. Set `after = ids[len-1]`.
6. Stop when `len(ids) < 100`.

A crash resumes safely, because items already set to `queued` are skipped. Log `billing_requeued` with `user_id` and `count`. `Depth: "text"` follows D15: the pipeline deleted the item's media when it set `over_quota` (lifecycle contract), and opening the item deepens it.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  Tests call `s.requeueUser(ctx, newRiverForTest(t, env.Pool), user.ID, liveOnly)` directly, except the first, which runs the job through `rivertest.NewWorker(t, riverpgxv5.New(env.Pool), &river.Config{Schema: "river"}, &requeueWorker{s: s})` so `Work` gets its client from the job context.
  - `TestRequeueMovesAllInBatches`: 250 `over_quota` items + 3 `ready`; run `jobs.RequeueOverQuota{UserID}` through the `rivertest` worker → 250 `queued`, 3 `ready`, 250 `process_item` jobs with `Depth == "text"`, `Live == false`, queue `bulk`, priority 3.
  - `TestRequeueLiveOnly`: `requeueUser(..., true)` with 2 app items and 2 import items → 2 `queued`; both imports still `over_quota`.
  - `TestRequeueVisitsEachItemOnce` (Review Focus 4): 150 `over_quota` items. `s.afterBatch` runs once (guard with a counter): as owner it sets the 100 items of the first batch back to `status='over_quota'`. After `requeueUser(..., false)` returns: the 50 of the second batch are `queued`, the first 100 are `over_quota` again, and `jobsFor` shows exactly 150 `process_item` jobs, one per item id (no id twice).
  - `TestRequeueOnlyOwnItems`: B's `over_quota` item stays `over_quota`.
  - `TestArchivedOverQuotaNotRequeued`: A has 2 active and 1 archived (`record_status='archived'`) `over_quota` items. Both `requeueUser(..., false)` and `requeueUser(..., true)` leave the archived item `over_quota`, with no `process_item` job for it. (The day-1 worker variant is in L7-07's `TestMonthlyResetDay1RequeuesLiveOnly`.)
  - `TestRequeueNothingToDo`: no items → nil, 0 jobs.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'Requeue|Archived' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/service/billing/ -run 'Requeue|Archived' -count=1` → `ok`.
