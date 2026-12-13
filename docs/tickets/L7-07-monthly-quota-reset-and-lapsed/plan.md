# L7-07: `monthly_quota_reset` and lapsed-plan sync Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `monthly_quota_reset` and lapsed-plan sync

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-07: `monthly_quota_reset` and lapsed-plan sync

Depends on: L7-05a, L7-06 · Blocks: L7-09 · Parallel with: L7-08 · Size: 1.75 h · Features: billing

**Files**
- Create: `server/internal/service/billing/periodic.go`, `server/internal/service/billing/periodic_test.go`
- Modify: `server/internal/service/billing/module.go`. Add `var periodicOption = fx.Provide(fx.Annotate(periodicJobs, fx.ResultTags(`group:"periodic,flatten"`)))` and include it in the module: a single `*river.PeriodicJob`, or the group without `flatten`, is silently ignored (Phase A pins this; `TestPeriodicJobsShape` checks it here, `TestWorkerPeriodicKinds` in C-01/C-02). Add the worker into `"workers"`.

**Interfaces**
- Produces:
  - `type dailyAt struct{ hour, minute int }` implementing `river.PeriodicSchedule`: `Next(t) time.Time` returns the next `hour:minute` UTC strictly after `t`.
  - `func monthlyResetArgs() (river.JobArgs, *river.InsertOpts) { return jobs.MonthlyQuotaReset{}, nil }`.
  - `periodicJobs()` returns `[]*river.PeriodicJob{river.NewPeriodicJob(dailyAt{0, 5}, monthlyResetArgs, &river.PeriodicJobOpts{RunOnStart: false})}`.
  - `func (s *Service) syncUser(ctx context.Context, rc *river.Client[pgx.Tx], userID uuid.UUID) error`: the lapse sync for one user (steps 1-4 below; `rc` goes to `applySubscription`); `Work` loops over it with `river.ClientFromContext[pgx.Tx](ctx)`.
  - `type monthlyResetWorker struct{ river.WorkerDefaults[jobs.MonthlyQuotaReset]; s *Service }`.

`Work` does two things:
- **Lapse sync, every run, only when billing is on.** For each id from `app.users_due_billing_sync()`, `syncUser` runs in its own `WithUser` transaction:
  1. Run `GetBillingUserForUpdate`.
  2. If `dodo_subscription_id` is set, call `pay.Subscription`, then `applySubscription`. This also catches a missed `renewed` webhook. `ErrNotFound` (the subscription is gone) → step 3.
  3. Otherwise, `plan, paidUntil := decide("", time.Time{}, storedPaidUntil, s.now())` and `UpdatePlan(plan, u.SubscriptionStatus.String, u.DodoSubscriptionID.String, u.DodoCustomerID.String, paidUntil)`: the stored values go back unchanged (a NULL's `.String` is `""`, which `UpdatePlan` stores as NULL).
  4. Track `plan_changed` after each user's commit when the plan changed. Log per-user errors as `billing_sync_failed`. The job returns `errors.Join` of them so River retries; every step is idempotent.
- **Day 1 requeue (UTC), live saves only (D14).** If `now.UTC().Day() == 1`, call `s.requeueUser(ctx, river.ClientFromContext[pgx.Tx](ctx), id, true)` for each id from `app.users_with_live_over_quota()`, joining per-user errors as above.
  - It does not enqueue `RequeueOverQuota`: that job means "everything", and its args carry no live-only flag.
  - Imports wait for an upgrade; they stay searchable from their text and deepen when opened.
  - It runs whether billing is on or off; with `BILLING=off` there are normally no `over_quota` items.
  - Usage needs no reset here: `app.usage` is keyed by month, so a new month starts at zero (Lane 1).

`// shortcut: if the worker is down for all of 00:05-23:59 UTC on day 1, that month's requeue is skipped until upgrade or next month; upgrade to "last requeue month" state if it ever happens.`

- [ ] Step 1: failing tests:
  - `TestDailyAtNext`: `2027-01-31T23:59Z` → `2027-02-01T00:05Z`; `2027-02-01T00:05Z` → `2027-02-02T00:05Z`.
  Clock rules: `app.users_due_billing_sync()` compares with the database `now()`, so lapse tests keep `s.now = time.Now` and set `paid_until` relative to real time. Day-1 tests fix `s.now` and build the service with billing **off**, so the lapse sync is skipped. Lapse tests call `s.syncUser` for their own user: the local database is shared with other packages' tests, so `Work`'s joined error over every due user is not asserted. Workers run through `rivertest.NewWorker(t, riverpgxv5.New(env.Pool), &river.Config{Schema: "river"}, &monthlyResetWorker{s: s})`, which puts the client in the job context for `river.ClientFromContext`.
  - `TestMonthlyResetDay1RequeuesLiveOnly`: billing off, `s.now = 2027-02-01T00:05Z`. A has 2 `over_quota` app items, 3 `over_quota` import items and 1 archived (`record_status='archived'`) `over_quota` app item; B has none. After `Work`, A's 2 app items are `queued` with 2 `process_item` jobs, A's 3 imports and the archived item are still `over_quota` with no job, and no `requeue_over_quota` job exists for A or B.
  - `TestMonthlyResetOtherDayNoRequeue`: billing off, `s.now = 2027-02-02T00:05Z` → A's items unchanged, 0 `process_item` jobs for A.
  - `TestLapseSyncDowngrades`: A is `paid`, `cancelled`, `sub_A`, `paid_until = now() - interval '1 hour'`; the fake returns `cancelled` for `sub_A` → `s.syncUser(ctx, newRiverForTest(t, env.Pool), id)` → `plan='free'`, and `plan_changed {from: "paid", to: "free"}` is tracked.
  - `TestLapseSyncNoSubscription`: C is `paid`, no `dodo_subscription_id`, `paid_until = now() - interval '1 hour'` → `s.syncUser(ctx, newRiverForTest(t, env.Pool), id)` → `plan='free'`, `dodo_subscription_id`, `subscription_status` and `dodo_customer_id` still NULL, 0 provider calls.
  - `TestLapseSyncKeepsRenewed`: B is `paid`, `active`, `sub_B`, `paid_until = now() - interval '1 hour'`; the fake returns `active` with period end `time.Now().Add(30*24*time.Hour)` → still `paid`, `paid_until` moved to that end.
  - `TestLapseSyncBillingOffSkips`: billing off, a due user exists → `Work` → 0 provider calls.
  - `TestPeriodicJobsShape`: `fx.New(periodicOption, fx.Invoke(fx.Annotate(func(js []*river.PeriodicJob) { got = js }, fx.ParamTags(`group:"periodic"`))))` → `len(got) == 1`; `args, _ := monthlyResetArgs()` → `args.Kind() == "monthly_quota_reset"`.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'DailyAt|MonthlyReset|LapseSync|PeriodicJobsShape' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS. `go test ./cmd/snipple -run TestModesResolve` → PASS. Do not run `TestWorkerPeriodicKinds` here: it needs every lane's periodic job and stays red until C-01/C-02 run it.

**Done when:** `cd server && go test ./internal/service/billing/ -run 'DailyAt|MonthlyReset|LapseSync|PeriodicJobsShape' -count=1 && go test ./cmd/snipple -run TestModesResolve` → `ok` twice.
