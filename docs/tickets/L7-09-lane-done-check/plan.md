# L7-09: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-09: Lane done check

Depends on: L7-04, L7-05b, L7-06, L7-07, L7-08, L7-10, L7-11, L7-12 · Blocks: C-02 · Size: 1.5 h · Features: billing

Roadmap: "A free user hits the limit and items wait as `over_quota`; a Dodo test-mode upgrade lifts it; webhook signature, replay and reordering tests pass."

**Files**
- Create: `server/internal/service/billing/lane_done_test.go`

- [ ] Step 1: `TestLaneDoneOverQuotaUpgradeRequeues`, end to end inside the package:
  1. A free user from `env.NewUser(t)`, which has an email, so `createCheckoutSession` against `dodotest` creates and stores `dodo_customer_id` (with no email, checkout skips the customer step).
  2. Insert 2 items with `status='over_quota'` and `caption` set, as owner. This stands in for Lane 1's pipeline until C-01.
  3. Deliver a signed `subscription.active` through `humatest` (`newHandlers(s, newRiverForTest(t, env.Pool))`) → 200; `plan='paid'`.
  4. Run the inserted `requeue_over_quota` job with `rivertest.NewWorker(t, riverpgxv5.New(env.Pool), &river.Config{Schema: "river"}, &requeueWorker{s: s})` (`s.afterBatch` nil; the worker gets its client from the job context) → both items `queued`, 2 `process_item` jobs.
  5. Deliver `subscription.expired`, with the fake returning `expired` and `paid_until` already passed → `plan='free'`.
- [ ] Step 2: run the gate and both packages:
  `cd server && go test ./pkg/payments/... ./internal/service/billing/... ./internal/service/account/... ./internal/service/export/... -count=1 -race && go test ./pkg/sources/... -run 'Lookup|NoKey|Quota|OEmbed' -count=1 && go test ./internal/service/billing/ -run 'TestWebhook|TestIsolation' -count=1 && go test ./internal/db/ -run SecurityDefiner -count=1 && go test ./cmd/snipple -run TestModesResolve && golangci-lint run ./pkg/payments/... ./internal/service/billing/...`
  `TestWorkerPeriodicKinds` is not in this command: it stays red until every lane's periodic job is merged; C-01 and C-02 run it.
- [ ] Step 3 (owner-run, not part of Done when): manual smoke, Runbook part 1 steps 1-6, locally. It needs the owner's Dodo test-mode account: the product id (`DODO_PRODUCT_ID`), a test API key (`DODO_PAYMENTS_API_KEY`), and the Dodo CLI logged in for `dodo wh listen` (its secret → `DODO_PAYMENTS_WEBHOOK_KEY`). The builder hands the owner the branch; if the owner shares the signed sample bodies from the dashboard's **Send example**, they replace L7-02a's synthetic fixtures.

**Done when:** the Step 2 command prints `ok` for every package with no lint output. (Step 3 is the owner's check before C-01.)

**Verified in C-01/Phase C instead:**
- Lane 1's real pipeline setting `over_quota` and processing the requeued `process_item` (C-03 path 4).
- `deleteMe` erasing a real user end to end with Lane 1's workers running (C-03 path 7).
- The web app billing screen (Lane 4b).
- The hosted webhook endpoint and keys (C-03, C-08).
