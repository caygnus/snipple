# L3-09: `ops_alerts` periodic job Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `ops_alerts` periodic job

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-09: `ops_alerts` periodic job

Depends on: L3-03a · Blocks: L3-10 · Parallel with: L3-03b, L3-05a … L3-08 · Size: 2.5 h · Features: operator alerts

**Files**
- Create `server/internal/service/ops/alerts.go`, `server/internal/service/ops/alerts_test.go`.
- Modify `server/internal/repository/postgres/ops/queries.sql` (`SpendToday :one`: `select coalesce((select usd_micros from app.ai_spend where day = (now() at time zone 'utc')::date), 0)::bigint`).
- Modify `server/internal/app/services.go`.

**Interfaces**
- `type metrics struct { Available int64; Finished, Discarded int64; SpendMicros int64 }`.
- `readMetrics(ctx, pool) (metrics, error)`. It runs inside `db.WithSystem`, with the River counts as raw `tx.QueryRow`. River's tables are created by `rivermigrate`, not goose, so sqlc can't see them.
  ```sql
  select count(*) filter (where state = 'available'),
         count(*) filter (where state in ('completed','discarded') and finalized_at > now() - interval '1 hour'),
         count(*) filter (where state = 'discarded' and finalized_at > now() - interval '1 hour')
  from river.river_job
  ```
- `evaluate(m metrics, budgetUSD decimal.Decimal) []alert`, with `type alert struct{ Kind, Text string }`. Thresholds (planner's choice):

  | Kind | Fires when | Text |
  |---|---|---|
  | `queue_depth` | `Available > 500` | `snipple alert: 812 jobs waiting (threshold 500)` |
  | `failure_rate` | `Finished >= 20 && Discarded*10 > Finished` (over 10 %) | `snipple alert: 7 of 50 jobs failed in the last hour (14%)` |
  | `spend_80` | `SpendMicros >= 0.8 × budget × 1e6` and below 100 % | `snipple alert: AI spend today $4.10 of $5.00 (82%)` |
  | `spend_100` | `SpendMicros >= budget × 1e6` | `snipple alert: AI spend today $5.02 reached the $5.00 budget; AI jobs wait until 00:00 UTC` |

  Why these numbers: imports enter River only a few at a time through `import_tick`, so more than 500 available jobs means the workers are stuck, not busy. "Failed" means discarded after all retries. The 20-job floor stops one failure in a quiet hour from paging.

  Formatting: percentages are `decimal.NewFromInt(100).Mul(decimal.NewFromInt(part)).Div(decimal.NewFromInt(whole)).StringFixed(0)` + `%` (7 of 50 → `14%`, $4.10 of $5.00 → `82%`); dollars are `decimal.NewFromInt(SpendMicros).Div(decimal.NewFromInt(1_000_000)).StringFixed(2)` and `budgetUSD.StringFixed(2)` (no `float64`; lint rejects it).
- `type alerter struct { n notifier; chatID int64; tr tracker; logger *zap.Logger; mu sync.Mutex; last map[string]time.Time; now func() time.Time }`, where `notifier interface{ Send(context.Context, notifications.Recipient, notifications.Message) (notifications.Outcome, error); Enabled() bool }` and `tracker interface{ CaptureError(ctx context.Context, err error, tags map[string]string) }` (holds `an`). fx supplies the block's `*tgnotify.Sender` (`pkg/notifications/telegram`), so `ops` never imports `internal/service/telegram`.
- `newAlerter(n notifier, chatID int64, an *analytics.Client, logger *zap.Logger) *alerter` sets `tr: an`, `last: map[string]time.Time{}`, `now: time.Now`. Tests call it with a fake notifier and `analytics.Nop()`, then overwrite `now` and `tr` (a local `recTracker` in `alerts_test.go`).
- Config fields: `cfg.Telegram.OperatorChatID int64` (key `telegram.operator_chat_id`, env `SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID`) and `cfg.AI.DailyBudgetUSD decimal.Decimal` (key `ai.daily_budget_usd`, env `SNIPPLE_AI_DAILY_BUDGET_USD`), A-02.
- `type opsWorker struct{ river.WorkerDefaults[jobs.OpsAlerts]; a *alerter; pool *pgxpool.Pool; cfg *config.Configuration }`. `Work`:
  1. `readMetrics`, then `evaluate(m, cfg.AI.DailyBudgetUSD)`.
  2. For each alert not sent within the last 1 h: always log `ops_alert` (warn) with `kind` and the numbers, and `CaptureError(ctx, fmt.Errorf("ops alert %s", kind), {"kind": kind})`. That way PostHog also sees it when no chat is set.
  3. Then, if `chatID != 0 && n.Enabled()`, call `n.Send(ctx, notifications.Recipient{Channel: "telegram", Address: strconv.FormatInt(chatID, 10)}, notifications.Message{Body: text})`; any outcome other than `delivered` counts as a failed send. Record `last[kind]` only after a successful send, or after logging when sending is off, so a failed send is tried again next run.
  4. A send failure or a `readMetrics` error is logged and goes to `CaptureError` with `{"component": "ops_alerts"}`. The job returns nil, so a periodic job never piles up retries.
- Module: `fx.Provide(func(cfg *config.Configuration, n *tgnotify.Sender, an *analytics.Client, logger *zap.Logger) *alerter { return newAlerter(n, cfg.Telegram.OperatorChatID, an, logger) })` (the `chatID` comes from config here), `WorkerReg` for `opsWorker`, plus `[]*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) { return jobs.OpsAlerts{}, nil }, &river.PeriodicJobOpts{RunOnStart: true})}`, returned from `providePeriodic` (`internal/app/services.go`). Without `flatten`, the slice is silently ignored. Phase A's `TestWorkerPeriodicKinds` checks that `ops_alerts` is registered; it stays red until every lane merges, so only C-01 and C-02 run it.

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR):**
  - `TestEvaluateThresholds` (table): `Available` 500 → none; 501 → `queue_depth`. `Finished` 19 with `Discarded` 19 → none; 50/5 → none; 50/6 → `failure_rate`. Budget 5 with spend $3.99 → none; $4.00 → `spend_80`; $5.00 → `spend_100` only. The exact text for 812 jobs is as in the table.
  - `TestAlertDedupeOneHour` (fake sender, fake clock): the same kind at t0, t0 + 59 min and t0 + 61 min → 2 sends.
  - `TestAlertRetriesAfterFailedSend`: the first send errors → the next run sends again.
  - `TestAlertLogOnlyWhenChatZero`: `chatID = 0` → 0 sends and 1 `ops_alert` log entry.
  - `TestReadMetricsDeltas` (`testdb`): insert 3 available jobs with an insert-only River client, mark 2 as `discarded` with `finalized_at = now()` through `Env.Owner`, and upsert +1,000,000 µ$ into today's `ai_spend` → `Available` grew by ≥ 1, `Discarded` by ≥ 2, and `SpendMicros` by ≥ 1,000,000. Deltas are used because the database is shared with other tests.
- [ ] **Step 2:** `go test ./internal/service/ops/ -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS. `go test ./cmd/snipple/ -run TestModesResolve` stays green.

**Done when:** `cd server && go test ./internal/service/ops/ -count=1 && go test ./cmd/snipple/ -run TestModesResolve -count=1` passes.
