---
id: A-02
title: "Config, logging, fx modes"
lane: phase-a-foundation
size_h: 0.75
waits_for: [A-01]
blocks: [A-03, A-04, A-10, A-14]
features: []
---

# A-02: Config, logging, fx modes

## Why

Every mode of the one binary needs the same config loading, logging and start/stop, and every lane reads config and sends product events through one place. Config errors name the variable and never its value, so secrets never reach logs.

## What it must do

- `config.New()` works exactly as kip's: embedded `config.yaml` defaults, then env vars, then the validator.
- Every env name carries the `SNIPPLE_` prefix (`SNIPPLE_PUBLIC_URL`, `SNIPPLE_DATABASE_URL`, …).
- Every key in the plan's table, with its exact env name, default and rule, including `android.cert_sha256` (env `SNIPPLE_ANDROID_CERT_SHA256`) and `android.play_url` (env `SNIPPLE_ANDROID_PLAY_URL`). Examples: `HTTP_PORT` 8080, `RATE_LIMIT_ITEMS_PER_MINUTE` 30, `AI_DAILY_BUDGET_USD` 5, free limits 100 saves / 3600 audio seconds / 30 asks, paid 2000 / 36000 / 500, paid daily 300 / 7200 / 100, `BILLING` off, `PUSH` off.
- `Check(mode)` checks only what that mode needs (the plan's mode matrix). `fetcher` and `openapi` need no env at all; `BILLING=on` requires the Dodo keys; `AI_ENABLED` requires the Gateway key.
- Errors are `ErrMissingEnv` / `ErrInvalidEnv` and name variables only, by their full env name (`SNIPPLE_DATABASE_URL`, never the key path).
- `PlanLimits(plan)` returns `-1` for unlimited, and all `-1` when `BILLING=off`.
- `main` builds one zap production logger (stdout) and runs the mode with fx: stop timeout 10 s, errors via `dig.RootCause`.
- `middleware.RequestLog`: takes `X-Request-ID` or makes one (16 random bytes, hex), echoes it, puts a `*reqctx.Info` holder in the request context, and logs one `http_request` line with `request_id`, `method`, `route`, `status`, `duration_ms`, `user_id`. `user_id` comes from that holder, which A-06's auth middleware fills further down the chain (an outer middleware can't see context values added deeper in).
- `middleware.Recover`, a recover-and-report middleware, sends panics and 5xx causes to PostHog, tagged with `request_id`, and answers a generic 500.
- `internal/analytics` does nothing when there is no PostHog key. `analytics.Nop()` is a no-op client for tests; every method is also safe on a nil `*Client`.
- `Track` sends only the events in `analytics.Events` with only their allowed props, drops the rest (logs `analytics_prop_dropped`), and skips users who opted out (`share_usage_data = false`). It reads that through an injected `analytics.UsageOptOut` function, not a DB pool, because the table (A-04) and the pool (A-05) come later; the answer is cached 5 min, and a lookup error skips the event. It never sends user content.
- Flags fall back to the coded default on any PostHog error, and never gate security, billing, quotas or the AI kill switch.
- `v1.Health(api huma.API)` registers `GET /healthz` → `200 {"ok":true}`.

## Gives

- `config.New() (*config.Configuration, error)`, `(*Configuration).Check(mode string) error`, `BillingEnabled()`, `PushEnabled()`, `WebAppURL()`, `cfg.PlanLimits(plan string) (saves, audioSeconds, asks int64)`.
- `server/internal/config/config.yaml` with every key in the plan's table.
- `run(mode, logger)` in `cmd/snipple/main.go`.
- `middleware.RequestLog(logger *zap.Logger) func(http.Handler) http.Handler`, `middleware.Recover(an *analytics.Client, logger *zap.Logger) func(http.Handler) http.Handler`, `v1.Health(api huma.API)`.
- `internal/reqctx`: `type Info struct{ RequestID, UserID string }`, `reqctx.With(ctx context.Context, requestID string) (context.Context, *Info)`, `reqctx.From(ctx context.Context) *Info` (nil when absent). A-06 sets `UserID`.
- `type analytics.UsageOptOut func(ctx context.Context, userID uuid.UUID) (optedOut bool, err error)`.
- `analytics.New(cfg *config.Configuration, optOut analytics.UsageOptOut, logger *zap.Logger) *analytics.Client`, `analytics.Nop() *analytics.Client`, `Track`, `CaptureError`, `FlagBool`, `FlagString`, `Close() error` (flushes; A-07 calls it on stop), and the frozen `analytics.Events` list.

## Uses

- Repo skeleton, `server/go.mod` and `cmd/snipple/main.go` from A-01.

## Out of scope

- Which modules each mode starts, and the 115 s worker stop timeout: A-07.
- The real `analytics.UsageOptOut` (reads `app.users.share_usage_data` inside `db.WithUser`): A-07 provides it in `app.CoreModule`. This ticket's tests use a fake.
- The `migrate` mode: A-04. The `openapi` mode: A-03.
- Emitting the events: the owning lanes (L1, L2, L3, L6, L7).

## Done when

`go test ./internal/config/ ./internal/rest/middleware/ ./internal/api/v1/ ./internal/analytics/` passes.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Naming (decided 2026-12-13)", "Logging", "Product analytics, errors and flags (PostHog)", "Billing and quotas (hosted only)", "Tools and packages (final, 2026-12-13)"; decisions 17, 18, 28, 35, 43.
- Plans README decisions D34 and D45: [docs/plans/README.md](../../plans/README.md).
