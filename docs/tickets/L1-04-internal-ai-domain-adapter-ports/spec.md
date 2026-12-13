---
id: L1-04
title: "`internal/service/ai` domain adapter (ports.AI)"
lane: lane-1-server-core
size_h: 1.0
waits_for: [L1-03a, L1-03b, L1-02]
blocks: [L1-08b, L1-10, L1-14]
features: []
---

# L1-04: `internal/service/ai` domain adapter (ports.AI)

## Why

The generic `pkg/ai` block knows nothing about Snipple. This adapter connects it to the app: it stores daily spend in `app.ai_spend`, records each user's AI tokens, logs every call and turns block errors into the `ports` errors the pipeline and search understand.

## What it must do

- `SpendStore` on `app.ai_spend` through `db.WithSystem`: `SpentOn` reads the day (0 when no row); `Add` upserts and sums.
- `Complete`: calls `Understand` when `Purpose == "understand"` and images or a schema are set, else `Complete`. Effort `low` for `understand` and `rerank`; model default otherwise; model from the request.
- `Embed` uses `MODEL_EMBED` with `input_type` = the `EmbedKind`. `Transcribe` reads the audio file path, media type `audio/mp4`, model `MODEL_TRANSCRIBE`.
- After each call with `UserID != uuid.Nil`: `Quota.Record(user, ai_tokens, in+out)`.
- Log `ai_call` with `model`, `purpose`, `input_tokens`, `output_tokens`, `seconds`, `cost_usd_micros`, `duration_ms`, `outcome` (`ok|refused|transient|permanent|unavailable|disabled`). Never prompt text.
- Log `ai_price_unknown` (error) for `unpriced:` models.
- Errors: `ErrDisabled` → `ports.ErrAIDisabled`; `*UnavailableError` → `&ports.AIUnavailableError{RetryAt, Reason}` plus, once per `RetryAt`, `ai_spend_cap_reached` (error) or `ai_circuit_open` (warn); `ErrPermanent` → wrapped `ports.ErrAIPermanent`; others unchanged.
- The Phase A stub now returns this adapter; `TestModesResolve` passes with both AI modules.

## Gives

- `ai.NewClient(c *aigw.Client, cfg *config.Configuration, q ports.Quota, logger *zap.Logger) *ai.Client`, provided as `fx.As(new(ports.AI))` (frozen name; `aigw` = `pkg/ai`).
- `newGatewayConfig(cfg *config.Configuration) aigw.Config` and `newSpendStore(pool *pgxpool.Pool) aigw.SpendStore`, provided in the module for `pkg/ai.Module`.

## Uses

- `pkg/ai` client, types and errors from L1-03a; guard errors from L1-03b.
- `ports.Quota` (`Record`) from L1-02.
- `ports.AI`, `ports.ErrAIDisabled`, `ports.AIUnavailableError`, `ports.ErrAIPermanent` from A-07; `app.ai_spend` from A-04; `db.WithSystem` from A-05; model config keys from A-02.

## Out of scope

- The Gateway HTTP calls, prices, spend cap and breaker themselves (L1-03a, L1-03b).
- Snoozing or failing jobs on these errors (L1-08b, L1-13); search fallback (L1-09).

## Done when

`cd server && go test ./internal/service/ai/ -count=1 && go test ./cmd/snipple/ -run TestModesResolve` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Blocks and layers", "AI failure handling", "Logging", "Billing and quotas (hosted only)"; decisions 9, 17, 22, 28, 33.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D8.
