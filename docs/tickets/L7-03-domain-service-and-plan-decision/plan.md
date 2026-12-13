# L7-03: Domain service and plan decision Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Domain service and plan decision

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-03: Domain service and plan decision

Depends on: L7-01 (`paid_until`, `GetBillingUser` for `IsPaid`), L7-02a, L7-02b · Blocks: L6-02b, L7-04, L7-05a, L7-06, L7-08 · Size: 1.25 h · Features: billing

**Files**
- Create: `server/internal/service/billing/service.go`, `server/internal/service/billing/account.go` (stub, see below), `server/internal/service/billing/decide.go`, `server/internal/service/billing/decide_test.go`, `server/internal/service/billing/ispaid.go`, `server/internal/service/billing/ispaid_test.go`, `server/internal/service/billing/helpers_test.go`
- Modify: `server/internal/app/services.go`

**Interfaces**
- Produces:
  - `type Service struct { pool *pgxpool.Pool; cfg *config.Configuration; pay payments.Provider; an *analytics.Client; log *zap.Logger; now func() time.Time; track func(ctx context.Context, userID uuid.UUID, event string, props map[string]any) }`. `track` defaults to the method value `p.Analytics.Track` (A-02: `func (c *analytics.Client) Track(ctx context.Context, userID uuid.UUID, event string, props map[string]any)`); webhook code calls `s.an.CaptureError(ctx, err, tags)`. Tests pass `analytics.Nop()` (A-02) and swap `track` for a recorder.
  - `type Params struct { fx.In; Cfg *config.Configuration; Pool *pgxpool.Pool; Pay payments.Provider; Analytics *analytics.Client; Logger *zap.Logger }`
  - `func NewAccount(p Params) *Service` keeps the frozen constructor name.
  - `func paymentsConfig(c *config.Configuration) payments.Config` maps `billing.dodo.api_key`, `webhook_key` and `environment`. Domain code owns the translation, so the block never sees Snipple config.
  - `internal/app/services.go` provides `NewAccount`, `func(s *Service) ports.BillingAccount { return s }` and `paymentsConfig`, replacing A-07's `fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount)))` stub (with `fx.As`, `*Service` itself would not be in the graph for the handlers).
  - `account.go`: `func (s *Service) CancelSubscription(ctx context.Context, userID uuid.UUID) error { return nil } // replaced in L7-08`, so `*Service` satisfies A-07's `ports.BillingAccount` and `TestModesResolve` passes in this ticket.
  - `func decide(status payments.Status, periodEnd time.Time, storedPaidUntil *time.Time, now time.Time) (plan string, paidUntil *time.Time)`
  - `func (s *Service) IsPaid(ctx context.Context, userID uuid.UUID) (bool, error)`: the one paid check (decision 51, `billing.IsPaid`). `!s.cfg.BillingEnabled()` → `true, nil` with no DB read (self-host). Else `db.WithUser(ctx, s.pool, userID, …)` runs L7-01's `dbgen.GetBillingUser` (the columns of `GetBillingUserForUpdate`, `plan` and `paid_until` included, without the lock) and returns `u.Plan == "paid" && (!u.PaidUntil.Valid || s.now().Before(u.PaidUntil.Time))`; a query error (no row included) is returned as is. The webhook and the daily sync keep `plan` current; the `paid_until` check covers the gap before the daily sync (L7-07) moves a lapsed user to free. `paid` with NULL `paid_until` is only transient: hosted `decide` never writes it, and an owner-set manual grant without a date is moved to free by the next daily sync (`users_due_billing_sync` includes NULL), so a manual grant must set `paid_until`.
  - Test helpers: `newServiceForTest(t, env *testdb.Env, srv *dodotest.Server, enabled bool) *Service` builds `payments.NewDodo(payments.Config{BaseURL: srv.URL, APIKey: "test", WebhookKey: dodotest.WebhookKey, Environment: "test_mode"})` and `analytics.Nop()`, so domain tests run the real signature path. `newRiverForTest(t, pool *pgxpool.Pool) *river.Client[pgx.Tx]` returns `river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: "river"})` with no `Queues` and no `Workers`: insert-only, like api mode (A-07); L7-05a, L7-06, L7-07 and L7-09 pass it as `rc`. Workers run through `rivertest.NewWorker(t, riverpgxv5.New(pool), &river.Config{Schema: "river"}, w)`; its `Work` puts its client in the job context, so `river.ClientFromContext[pgx.Tx](ctx)` works inside a worker under test. `jobsFor(t, pool, kind string, userID uuid.UUID) []*rivertype.JobRow` runs `select … from river.river_job where kind = $1 and args::text like '%' || $2 || '%'`. The local database is shared by every package's tests running in parallel, so `rivertest.RequireInserted`, which looks at every job of a kind, would see other packages' jobs. `rivertest.NewWorker` runs the workers.

Status mapping, after the re-fetch. Architecture "Billing and quotas" fixes it, and `paid_until` implements "at period end":

| `payments.Status` | `plan` | `paid_until` |
|---|---|---|
| `active` | `paid` | set to `PeriodEnd` |
| `on_hold` | `paid` while `now < paid_until`, else `free` | unchanged (never extended) |
| `cancelled`, `failed`, `expired` | as `on_hold` | unchanged |
| `pending`, `paused`, `past_due` (in the SDK enum; not in the architecture's list) | as `on_hold` | unchanged |
| any other value, including `""` (L7-07 passes `""` for a user with no subscription) | as `on_hold` | unchanged |

Only `active` ever extends `paid_until`, so a subscription that never paid stays free (Review Focus 5). The daily sync (L7-07) moves the user to free once `paid_until` passes.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `decide_test.go`. `TestDecide` table with `now = 2027-01-15T00:00Z`, `next = 2027-02-15T00:00Z`, `past = 2027-01-10T00:00Z`:
  - `active`, stored nil → `paid`, `next`.
  - `on_hold`, stored `next` → `paid`, `next`.
  - `on_hold`, stored `past` → `free`, `past`.
  - `cancelled`, stored `next` → `paid`.
  - `expired`, stored `past` → `free`.
  - `pending`, stored nil → `free`, nil.
  - `failed`, stored nil → `free`, nil.
  - `active`, stored `next+30d` → `paid`, `next` (the provider wins).
  - `""`, stored `next` → `paid`, `next`; `""`, stored nil → `free`, nil.
  - `"brand_new"`, stored `past` → `free`, `past`.

  Also `TestIsPaid` (table, `s.now` fixed at `now`): billing off (`newServiceForTest(…, enabled=false)`), user `plan = 'free'` → `true`; billing on, `plan = 'paid'`, `paid_until = next` → `true`; billing on, `plan = 'paid'`, `paid_until = past` → `false`; billing on, `plan = 'free'`, `paid_until` null → `false`.

  Also `TestPaymentsConfigFromConfig`: `DODO_PAYMENTS_ENVIRONMENT=live_mode` → `Environment == "live_mode"`, keys copied.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'Decide|PaymentsConfig|IsPaid' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS. `go test ./cmd/snipple -run TestModesResolve` → PASS.

**Done when:** `cd server && go test ./internal/service/billing/ -run 'Decide|PaymentsConfig|IsPaid' -count=1 && go test ./cmd/snipple -run TestModesResolve` → `ok` twice.
