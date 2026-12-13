# L1-02: Atomic quota reservation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Atomic quota reservation

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-02: Atomic quota reservation

Depends on: L1-01 · Blocks: L1-04, L1-08b, L1-14 · Parallel with: L1-03a, L1-03b, L1-05 · Size: 1.5 h · Features: quotas

**Files**
- Create: `server/internal/service/quota/quota.go`, `server/internal/service/quota/quota_test.go`, `server/internal/service/quota/isolation_test.go`
- Modify: `server/internal/repository/postgres/quota/queries.sql`, `server/internal/app/services.go`

**Interfaces**
- Consumes: `cfg.PlanLimits(plan)` (monthly limits, `-1` = unlimited, all `-1` when `BILLING=off`), `config.Configuration.Limits.PaidDaily` (daily limits, paid only), `BillingEnabled()`; `*analytics.Client` (`Track`) from A-02.
- Produces: `quota.New(cfg *config.Configuration, pool *pgxpool.Pool, an *analytics.Client, logger *zap.Logger) *quota.Service` (provided `fx.As(new(ports.Quota))` and as `*quota.Service`); `(*Service).Reserve`, `(*Service).Record` (ports signatures); `(*Service).ReserveTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, kind ports.QuotaKind, n int64) (bool, error)` (pipeline reserves and marks the item in one transaction; `Reserve` is `db.WithUser(ctx, pool, userID, func(tx) { return s.ReserveTx(ctx, tx, userID, kind, n) })`); no `Limits` method (callers use `cfg.PlanLimits`); field `Now func() time.Time` (tests).
- Rules: month = first day of the UTC month, day = UTC date, both from `Now()`. `ai_tokens` is never limited: `Reserve(ai_tokens)` behaves as `Record` and returns true. Plan read in the same tx: `select plan from app.users where id = @user_id` (no row → `pgx.ErrNoRows` returned as an error; under `WithUser(A)` user B's row is invisible, so B's id errors here). Free: monthly limit only. Paid: monthly then daily in the same tx; daily refusal rolls back the monthly increment. `Record` upserts monthly and daily without a limit.

One statement per table (`ReserveMonthly`; `ReserveDaily` is the same over `app.usage_daily`/`day`). `$limit < 0` = unlimited. A fresh row is inserted with `n` only when `n <= limit`, checked in Go before the call (`n > limit` → false without touching the DB):

```sql
-- name: ReserveMonthly :one
insert into app.usage (user_id, month, saves, audio_seconds, asks)
values (@user_id, @month,
  case when @kind::text = 'saves' then @n::bigint else 0 end,
  case when @kind::text = 'audio_seconds' then @n::bigint else 0 end,
  case when @kind::text = 'asks' then @n::bigint else 0 end)
on conflict (user_id, month) do update set
  saves = usage.saves + excluded.saves,
  audio_seconds = usage.audio_seconds + excluded.audio_seconds,
  asks = usage.asks + excluded.asks
where @lim::bigint < 0 or
  (case @kind::text when 'saves' then usage.saves when 'audio_seconds' then usage.audio_seconds else usage.asks end) + @n::bigint <= @lim::bigint
returning 1;
```

No row returned (`pgx.ErrNoRows`) = over quota. `@user_id` is the `ReserveTx` argument, so the RLS `with check` on `app.usage` rejects any id other than `app.current_user_id()` (error, not `false`).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb`, `Now` fixed at 2026-12-13T10:00Z):
  - `TestReserveFreeLimit`: free limit saves 3 (config override) → three `Reserve(saves,1)` true, fourth false; `usage.saves = 3`.
  - `TestReserveConcurrentAtLimit` (deploy gate): usage at `limit-1`; 20 goroutines `Reserve(saves,1)` → exactly 1 true; final `saves = limit`. Same for a paid user at daily `limit-1` with monthly room.
  - `TestReserveFirstRowRespectsLimit`: no usage row, limit 0 → false and no row inserted.
  - `TestPaidDailyRollsBackMonthly`: paid, daily at limit → false and the monthly counter unchanged.
  - `TestBillingOffAlwaysOkAndRecords`: `BILLING=off`, 5 × `Reserve(audio_seconds, 600)` true; `usage.audio_seconds = 3000`.
  - `TestAITokensNeverLimited`: `Reserve(ai_tokens, 1e9)` true; `Record` adds to monthly and daily `ai_tokens`.
  - `TestMonthBoundary`: `Now` 2026-12-31T23:59Z then 2027-01-01T00:00Z → two rows, months `2026-12-01`, `2027-01-01`.
  - `isolation_test.go` `TestIsolationQuota`: Reserve for A leaves B's usage rows absent; `ReserveTx` inside `WithUser(A)` with `userID = B` → non-nil error, and B still has no `app.usage` row (checked by owner pool).
- [ ] Step 2: `go test ./internal/service/quota/` → FAIL.
- [ ] Step 3: implement; module provides `quota.New` both as `*quota.Service` and `ports.Quota`. On refusal log `quota_refused` (warn) with `user_id`, `kind` and `s.an.Track(ctx, userID, "quota_refused", map[string]any{"kind": string(kind)})`. Test `TestQuotaRefusedTracked` (`analytics.New` against a fake PostHog server: one event, props exactly `{kind}`). Other tests pass `analytics.Nop()` and `zap.NewNop()`.
- [ ] Step 4: `go test -race ./internal/service/quota/ -count=1` → PASS.

**Done when:** `cd server && go test -race ./internal/service/quota/ -count=1` → `ok`. This ticket's `Concurrent` and `Isolation` tests are part of `GATE_QUOTA_COMMAND`, defined once in L1-14.
