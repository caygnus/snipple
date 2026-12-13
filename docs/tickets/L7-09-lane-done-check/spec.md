---
id: L7-09
title: "Lane done check"
lane: lane-7-billing
size_h: 1.5
waits_for: [L7-04, L7-05b, L7-06, L7-07, L7-08, L7-10, L7-11, L7-12]
blocks: [C-02]
features: []
---

# L7-09: Lane done check

## Why

Before Lane 7 merges at C-01, the team needs proof that the roadmap promise holds: a free user hits the limit, items wait as `over_quota`, a Dodo test-mode upgrade lifts it, and the webhook tests pass. This ticket runs that proof end to end and runs every lane test once.

## What it must do

- `TestLaneDoneOverQuotaUpgradeRequeues`, inside `internal/service/billing`:
  1. A free user from `env.NewUser(t)` (it has an email, which checkout needs to create the customer) whose `dodo_customer_id` is set through `createCheckoutSession` against `dodotest`.
  2. Two items inserted as owner with `status='over_quota'` and a caption (stands in for Lane 1's pipeline until C-01).
  3. A signed `subscription.active` through `humatest` → 200, `plan='paid'`.
  4. Run the inserted `requeue_over_quota` job with `rivertest.NewWorker` → both items `queued`, 2 `process_item` jobs.
  5. A `subscription.expired`, with the fake returning `expired` and `paid_until` passed → `plan='free'`.
- Run the full lane command (Step 2 of the plan): payments, billing, account, export, the sources metadata tests, the webhook gate, the SECURITY DEFINER catalog test, `TestModesResolve`, and `golangci-lint` on the payments and billing packages, all with `-race` where the plan says.
- `TestWorkerPeriodicKinds` is not run here; C-01 and C-02 run it once every lane has merged.
- Owner-run, outside Done when: Runbook part 1, steps 1-6, locally against the owner's Dodo test-mode account (product id, test API key, `dodo wh listen` secret). Signed sample bodies from it replace L7-02a's synthetic fixtures.

## Gives

- Nothing other tickets use. A green lane for C-01.

## Uses

- `createCheckoutSession` from L7-04; `dodoWebhook` from L7-05a (gate from L7-05b); `requeueWorker` from L7-06; the daily job from L7-07; `CancelSubscription` from L7-08.
- Account endpoints from L7-10, export from L7-11, `MetadataSource` adapters from L7-12 (their tests run in Step 2).
- `dodotest` from L7-02a/L7-02b; `newRiverForTest` from L7-03; `testdb` (`env.NewUser`) from A-05; `rivertest` with River from A-07.

## Out of scope

- Lane 1's real pipeline setting `over_quota` and processing requeued items (C-03 path 4).
- `deleteMe` end to end with Lane 1's workers (C-03 path 7).
- The web billing screen (Lane 4b); hosted webhook endpoint and keys (C-03, C-08).

## Done when

the Step 2 command prints `ok` for every package with no lint output. (The owner-run runbook smoke is the owner's check before C-01.)

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Runbook" part 1)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Account deletion"; decisions 11, 19.
- docs/roadmap.md: "Phase B: parallel lanes (day 1 afternoon to day 2 midday)" (Lane 7 row).
