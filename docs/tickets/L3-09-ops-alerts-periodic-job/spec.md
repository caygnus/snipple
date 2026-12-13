---
id: L3-09
title: "`ops_alerts` periodic job"
lane: lane-3-telegram-legacy
size_h: 2.5
waits_for: [L3-03a]
blocks: [L3-10]
features: []
---

# L3-09: `ops_alerts` periodic job

## Why

The operator needs to hear when jobs pile up, fail too often, or AI spend nears the daily budget, without watching dashboards. This job checks every 5 minutes and messages the operator's Telegram chat.

## What it must do

- Runs every 5 minutes on queue `periodic`, also on start (`RunOnStart: true`).
- `readMetrics` runs in `db.WithSystem`. River counts use raw `tx.QueryRow` on `river.river_job` (sqlc can't see River's tables); spend uses `SpendToday`.
- Alerts, with exact text:
  - `queue_depth` when `Available > 500`: `snipple alert: 812 jobs waiting (threshold 500)`.
  - `failure_rate` when `Finished >= 20 && Discarded*10 > Finished`: `snipple alert: 7 of 50 jobs failed in the last hour (14%)`.
  - `spend_80` at ≥ 80 % and below 100 % of `ai.daily_budget_usd`: `snipple alert: AI spend today $4.10 of $5.00 (82%)`.
  - `spend_100` at ≥ 100 %: `snipple alert: AI spend today $5.02 reached the $5.00 budget; AI jobs wait until 00:00 UTC`. Only this one fires at 100 %.
- Percentages are `fmt.Sprintf("%.0f", 100*part/whole)` (rounded, so $4.10 of $5.00 is `82%`); dollar amounts are `%.2f` of `SpendMicros/1e6` and the budget.
- Each kind is sent at most once an hour (in memory).
- For each alert: always log `ops_alert` (warn) with `kind` and the numbers, and `CaptureError` with `{"kind": kind}`.
- Then, if `chatID != 0` and the sender is enabled, send it. `chatID` is `cfg.Telegram.OperatorChatID` and the budget `cfg.AI.DailyBudgetUSD`. Anything but `delivered` is a failed send.
- `last[kind]` is recorded only after a good send, or after logging when sending is off, so a failed send retries next run.
- Send and `readMetrics` errors are logged and sent to `CaptureError` with `{"component": "ops_alerts"}`. `Work` always returns nil.
- `ops` never imports `internal/service/telegram`; it takes the block's `*tgnotify.Sender` through a local `notifier` interface.
- `TestModesResolve` stays green. `TestWorkerPeriodicKinds` stays red until every lane merges; C-01 and C-02 run it, not this ticket.

## Gives

- `opsWorker` (`river.WorkerDefaults[jobs.OpsAlerts]`) as `WorkerReg`, and a `[]*river.PeriodicJob` returned from `providePeriodic` (`internal/app/services.go`).
- `metrics`, `readMetrics`, `evaluate(m metrics, budgetUSD decimal.Decimal) []alert`, `alerter`, `newAlerter(n notifier, chatID int64, an *analytics.Client, logger *zap.Logger) *alerter`. Nothing other tickets use.

## Uses

- `*tgnotify.Sender` (`Send`, `Enabled`) from L3-03a.
- `jobs.OpsAlerts`, the `periodic` group, `TestWorkerPeriodicKinds` from A-07; `app.ai_spend` from A-04; config `cfg.AI.DailyBudgetUSD decimal.Decimal` (key `ai.daily_budget_usd`, env `SNIPPLE_AI_DAILY_BUDGET_USD`) and `cfg.Telegram.OperatorChatID int64` (key `telegram.operator_chat_id`, env `SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID`) from A-02; `*analytics.Client` and `analytics.Nop()` from A-02.
- The `tgnotify.Config` provider L3-03a adds, so `*tgnotify.Sender` resolves.
- Rows in `app.ai_spend`: Lane 1 `ai` (tests upsert their own).

## Out of scope

- Firing a real alert in production with a tiny budget: C-04 Step 4.
- The AI spend cap itself: Lane 1.

## Done when

`cd server && go test ./internal/service/ops/ -count=1 && go test ./cmd/snipple/ -run TestModesResolve -count=1` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Infrastructure and operations" (Alerts row), "Deployment" (Observability), "Logging", "Product analytics, errors and flags (PostHog)".
- Decisions 9 (global daily AI spend cap), 15 (alerts on queue, failures and spend), 35 (PostHog errors).
