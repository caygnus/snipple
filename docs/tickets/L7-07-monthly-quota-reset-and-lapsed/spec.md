---
id: L7-07
title: "`monthly_quota_reset` and lapsed-plan sync"
lane: lane-7-billing
size_h: 1.75
waits_for: [L7-05a, L7-06]
blocks: [L7-09]
features: []
---

# L7-07: `monthly_quota_reset` and lapsed-plan sync

## Why

A cancelled user stays paid until the period they paid for ends, and then must turn free even if no webhook arrives. Free users' waiting live saves should get another chance each month. One daily job does both.

## What it must do

- A periodic job, daily at 00:05 UTC, kind `monthly_quota_reset`, provided through `periodicOption` with result tag `group:"periodic,flatten"` (a single job, or the group without `flatten`, is silently ignored). `RunOnStart: false`. `TestPeriodicJobsShape` checks the shape here; `TestWorkerPeriodicKinds` stays red until every lane merges and is run by C-01/C-02.
- `dailyAt{hour, minute}.Next(t)` returns the next `hour:minute` UTC strictly after `t`.
- **Lapse sync, every run, only when billing is on.** For each user from `app.users_due_billing_sync()`, `syncUser(ctx, rc, id)` runs in its own `WithUser` transaction:
  1. `GetBillingUserForUpdate`.
  2. With a stored subscription id: `pay.Subscription`, then `applySubscription` (this also catches a missed `renewed` webhook). `ErrNotFound` → step 3.
  3. Without one: `decide("", time.Time{}, stored paid_until, now)`, then `UpdatePlan` with the stored `subscription_status`, `dodo_subscription_id` and `dodo_customer_id` passed back unchanged (NULL stays NULL).
  4. Track `plan_changed` after each user's commit when the plan changed.
  - Per-user errors are logged `billing_sync_failed` and returned joined (`errors.Join`) so River retries; every step is idempotent.
- **Day-1 requeue (UTC), live saves only (D14).** On day 1, call `requeueUser(..., true)` for each user from `app.users_with_live_over_quota()`. Do not enqueue `RequeueOverQuota` (that means "everything"). Runs whether billing is on or off.
- Usage needs no reset: `app.usage` is keyed by month.
- Keep the `// shortcut:` comment about a worker down all of day 1.
- Tests: `TestDailyAtNext`, `TestMonthlyResetDay1RequeuesLiveOnly` (an archived `over_quota` item is not requeued), `TestMonthlyResetOtherDayNoRequeue`, `TestLapseSyncDowngrades`, `TestLapseSyncNoSubscription`, `TestLapseSyncKeepsRenewed`, `TestLapseSyncBillingOffSkips`, `TestPeriodicJobsShape`. Lapse tests use the real clock (the SQL function uses the database `now()`) and call `syncUser`; day-1 tests fix `s.now` and run with billing off.

## Gives

- `type dailyAt struct{ hour, minute int }` (a `river.PeriodicSchedule`).
- `func periodicJobs() []*river.PeriodicJob` and `func monthlyResetArgs() (river.JobArgs, *river.InsertOpts)`, provided by `var periodicOption` in group `"periodic"`.
- `func (s *Service) syncUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID) error`.
- `type monthlyResetWorker struct{ river.WorkerDefaults[jobs.MonthlyQuotaReset]; s *Service }` in group `"workers"`.

## Uses

- `applySubscription` from L7-05a; `requeueUser` from L7-06.
- `app.users_due_billing_sync()`, `app.users_with_live_over_quota()`, `GetBillingUserForUpdate`, `UpdatePlan` from L7-01.
- `decide`, `track`, `Service` from L7-03; `payments.Provider.Subscription` from L7-02b.
- `jobs.MonthlyQuotaReset`, the `periodic` and `workers` groups from A-07; `newRiverForTest`, `rivertest.NewWorker` as in L7-03.

## Out of scope

- Upgrade-time requeue of everything: L7-05a and L7-06.
- Monthly usage counters and quota checks: Lane 1.

## Done when

`cd server && go test ./internal/service/billing/ -run 'DailyAt|MonthlyReset|LapseSync|PeriodicJobsShape' -count=1 && go test ./cmd/snipple -run TestModesResolve` → `ok` twice.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": `monthly_quota_reset`)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Worker (mode `worker`)"; decisions 9, 28, 37.
- docs/plans/README.md: D14.
