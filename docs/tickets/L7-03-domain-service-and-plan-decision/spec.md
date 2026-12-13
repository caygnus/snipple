---
id: L7-03
title: "Domain service and plan decision"
lane: lane-7-billing
size_h: 1.25
waits_for: [L7-01, L7-02a, L7-02b]
blocks: [L6-02b, L7-04, L7-05a, L7-06, L7-08]
features: []
---

# L7-03: Domain service and plan decision

## Why

Every billing handler and worker needs one shared `Service` and one rule that turns Dodo's subscription state into Snipple's plan. This ticket builds both, so a user is `paid` exactly while Dodo says they paid, and a subscription that never got paid stays free. It also gives the one paid check other lanes use (decision 51), so the paid rule lives in one place.

## What it must do

- `Service` holds the pool, config, `payments.Provider`, analytics client (`*analytics.Client`, before the logger), logger, a `now` clock and a `track` func (defaults to the method value `p.Analytics.Track`; tests pass `analytics.Nop()` and swap in a recorder).
- `NewAccount(p Params)` keeps the frozen constructor name. `internal/app/services.go` provides it, `ports.BillingAccount` (`func(s *Service) ports.BillingAccount { return s }`, replacing A-07's `fx.As` stub), and `paymentsConfig`.
- A stub `CancelSubscription` returning nil in `account.go` (replaced in L7-08), so the `ports.BillingAccount` binding compiles now.
- `paymentsConfig` maps `billing.dodo.api_key`, `webhook_key` and `environment` into `payments.Config`; the block never sees Snipple config.
- `decide(status, periodEnd, storedPaidUntil, now)` returns plan and `paid_until`:
  - `active` → `paid`, `paid_until = PeriodEnd` (the provider wins over a stored value).
  - `on_hold`, `cancelled`, `failed`, `expired`, `pending`, `paused`, `past_due`, and any other status including `""` → `paid` while `now < paid_until`, else `free`; `paid_until` unchanged.
  - Only `active` ever extends `paid_until` (Review Focus 5).
- `IsPaid(ctx, userID)` is the one paid check (decision 51): `true` when billing is off (self-host) without reading the DB; otherwise `true` only when the user's `plan` is `paid` and `paid_until` is null or after `now`. A `paid` row with NULL `paid_until` is only a manual grant without a date, which the next daily sync moves to free.
- Test helpers: `newServiceForTest` (real `payments.NewDodo` against `dodotest`, so domain tests run the real signature path), `newRiverForTest` (an insert-only `*river.Client[pgx.Tx]` on `Schema: "river"`) and `jobsFor` (reads `river.river_job` filtered by kind and user, because the local database is shared by parallel package tests).
- Tests: `TestDecide` table (eleven rows in the plan), `TestPaymentsConfigFromConfig`, `TestIsPaid` (billing off; paid and not past `paid_until`; paid but past `paid_until`, and free).

## Gives

- `type Service struct { ... }`, `type Params struct { fx.In; ... }`, `func NewAccount(p Params) *Service`.
- `func paymentsConfig(c *config.Configuration) payments.Config`.
- `func decide(status payments.Status, periodEnd time.Time, storedPaidUntil *time.Time, now time.Time) (plan string, paidUntil *time.Time)`.
- `func (s *Service) IsPaid(ctx context.Context, userID uuid.UUID) (bool, error)` (decision 51's `billing.IsPaid`; used by L6-02b's folder outcomes).
- `ports.BillingAccount` binding in `internal/app/services.go`, with a stub `CancelSubscription` (the real one comes in L7-08).
- Test helpers `newServiceForTest(t, env *testdb.Env, srv *dodotest.Server, enabled bool) *Service`, `newRiverForTest(t, pool *pgxpool.Pool) *river.Client[pgx.Tx]` and `jobsFor(t, pool, kind string, userID uuid.UUID) []*rivertype.JobRow`.

## Uses

- `app.users.paid_until` and the `GetBillingUser` query from L7-01.
- `payments.Provider`, `payments.Status`, `payments.Config`, `payments.NewDodo`, `dodotest.WebhookKey` from L7-02a; `dodotest.NewServer` and `payments.Module` from L7-02b.
- `config.Configuration` with `billing.*` keys, `internal/analytics` (`*analytics.Client` and its `Track` and `CaptureError` methods, `analytics.Nop()`) from A-02.
- `ports.BillingAccount`, fx groups, River from A-07; `testdb` from A-05.

## Out of scope

- Handlers and workers that use `decide`: L7-04, L7-05a, L7-06, L7-07.
- `CancelSubscription` itself: L7-08.

## Done when

`cd server && go test ./internal/service/billing/ -run 'Decide|PaymentsConfig|IsPaid' -count=1 && go test ./cmd/snipple -run TestModesResolve` → `ok` twice.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Review Focus" 5)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Blocks and layers", "Product analytics, errors and flags (PostHog)"; decisions 11, 33, 35, 51.
