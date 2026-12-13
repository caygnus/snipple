---
id: L1-02
title: "Atomic quota reservation"
lane: lane-1-server-core
size_h: 1.5
waits_for: [L1-01]
blocks: [L1-04, L1-08b, L1-14]
features: []
---

# L1-02: Atomic quota reservation

## Why

Hosted users have monthly (and, on Paid, daily) limits on saves, audio seconds and asks. Many saves can be processed at once, so the check and the increment must be one statement, or users go over their limit.

## What it must do

- `Reserve` adds `n` to the counter only if the result stays within the limit, in one SQL statement per table (`app.usage` monthly, `app.usage_daily` daily). No row returned means over quota.
- `n > limit` returns false without touching the database. A first row is only inserted when `n <= limit`.
- Month is the first day of the UTC month, day is the UTC date, both from `Now()`.
- The plan is read in the same transaction from `app.users`; limits come from `cfg.PlanLimits(plan)` (monthly) and `cfg.Limits.PaidDaily` (daily, paid only), so limits are computed in one place (A-02).
- Free: monthly limit only. Paid: monthly then daily in the same transaction; a daily refusal rolls back the monthly increment.
- `ai_tokens` is never limited: `Reserve(ai_tokens)` acts as `Record` and returns true.
- `BILLING=off`: `Reserve` always returns true but still records.
- `Record` adds to monthly and daily counters with no limit.
- `ReserveTx` reserves inside the caller's transaction for the `userID` it is given: the plan read and the insert use that id, so another user's id fails through RLS (`with check`).
- On refusal: log `quota_refused` (warn) with `user_id`, `kind`, and `analytics.Track` `quota_refused` with props exactly `{kind}`.
- 20 goroutines at `limit-1` → exactly one succeeds (deploy gate).

## Gives

- `quota.New(cfg *config.Configuration, pool *pgxpool.Pool, an *analytics.Client, logger *zap.Logger) *quota.Service`, provided as `*quota.Service` and `fx.As(new(ports.Quota))`.
- `(*Service).Reserve`, `(*Service).Record` (port signatures).
- `(*Service).ReserveTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, kind ports.QuotaKind, n int64) (bool, error)`.
- Field `Now func() time.Time` for tests.

## Uses

- The L1-01 migration (this ticket runs after it so migrations apply in order).
- `cfg.PlanLimits(plan)`, `config.Configuration.Limits.PaidDaily`, `BillingEnabled()`, `*analytics.Client` (`Track`; tests use `analytics.Nop()` or a fake PostHog server) from A-02.
- `app.usage`, `app.usage_daily`, `app.users.plan` from A-04; `db.WithUser`, `testdb` from A-05; `ports.Quota` from A-07.

## Out of scope

- Monthly reset and requeue of `over_quota` items (Lane 7, L7-06, L7-07).
- Where the pipeline calls `ReserveTx` (L1-08b).

## Done when

`cd server && go test -race ./internal/service/quota/ -count=1` → `ok` (all tests). This ticket's `Concurrent` and `Isolation` tests are part of `GATE_QUOTA_COMMAND`, defined once in L1-14.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Billing and quotas (hosted only)", "Tenant isolation (applies to every component)", "Product analytics, errors and flags (PostHog)"; decisions 9, 28, 35.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D8.
