---
id: L1-03a
title: "`pkg/ai` block: Gateway client and prices"
lane: lane-1-server-core
size_h: 1.75
waits_for: [A-GATE]
blocks: [L1-03b, L1-04, L1-14]
features: [F05, F06, F07]
split_from: L1-03
---

# L1-03a: `pkg/ai` block: Gateway client and prices

## Why

Every AI call in Snipple (understand, OCR, embeddings, transcription, Ask) goes through one Vercel AI Gateway key. This block is the one client for it, with a price table so each call's cost is known. It is generic and imports nothing from Snipple, so it can be swapped or published later.

## What it must do

- `Complete` and `Understand` call Claude through anthropic-sdk-go v2 with the Gateway base URL, 1 SDK retry and a 90 s timeout. Images go first as base64 blocks, then one text block.
- `Understand` requires a JSON schema (error and no request without it); the first text block comes back as `JSON`.
- Refusal → `Refused: true`, nil error. `max_tokens` stop or invalid JSON → `ErrPermanent` (`invalid output`).
- `Embed` posts to `{base}/v1/embeddings`, at most 128 inputs per request, 30 s timeout; every vector must be 1024 long (else `ErrPermanent`) and is normalised to unit length.
- `Transcribe` posts to `{base}/v4/ai/transcription-model` with headers `ai-model-id` and `ai-transcription-model-specification-version: 4`, 120 s timeout; `Seconds = ceil(durationInSeconds)`.
- Error classes: network, timeout, 408, 429, 5xx, 529, 401, 403 are transient; other 4xx are `ErrPermanent` with the status.
- Every call with usage adds its cost to the `SpendStore` for today (UTC).
- `DefaultPrices`: Haiku 5.5 0.10/0.50 (0.50/2.50 above 100k input tokens), Sonnet 5.5 2/10, `voyage/voyage-4` 0.06, `openai/gpt-transcribe` 0.000075 per second. A provider prefix is stripped. Unknown models use Sonnet rates and are marked `unpriced:`.
- No Snipple imports, no DB, no logger (depguard clean). Own `fx.Module` and `README.md`.

## Gives

- `Config`, `Price`, `SpendStore`, `Request`, `Usage`, `Response`, `Transcript` types.
- `New(cfg Config, spend SpendStore) (*Client, error)`.
- `(*Client).Complete`, `(*Client).Understand`, `(*Client).Embed`, `(*Client).Transcribe`.
- `ErrDisabled`, `ErrPermanent`, `UnavailableError{RetryAt, Reason}` (declared here; returned by the guard in L1-03b).
- `DefaultPrices`, `func Module() fx.Option { return fx.Module("ai", fx.Provide(New)) }`.

## Uses

- Repo skeleton, `pkg/ai/module.go` stub and depguard rules from Phase A (A-01, A-07, A-11).
- Gateway request and response shapes from the S1 spike (A-12, `docs/research/s1-results.md`).

## Out of scope

- Kill switch, spend cap and circuit breaker checks (L1-03b).
- The Snipple adapter, `app.ai_spend` store and logging (L1-04).

## Done when

`cd server && go test -race ./pkg/ai/ -run 'Understand|Complete|Embed|Transcribe|ErrorClasses|UnknownModel' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Blocks and layers", "AI failure handling", "AI (all through the Vercel AI Gateway, one key)", "Cost (list prices, 2026-12)"; decisions 17, 22, 33.
