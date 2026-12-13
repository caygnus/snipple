---
id: L1-08b
title: "Pipeline (process_item) worker"
lane: lane-1-server-core
size_h: 2.5
waits_for: [L1-08a, L1-02, L1-04, L1-05, L1-07a]
blocks: [L1-08c, L1-14]
features: [F05, F06, F07, F08, F15]
split_from: L1-08
---

# L1-08b: Pipeline (process_item) worker

## Why

This is where a saved post becomes a summarised, searchable item: transcript, understanding, embedding. It charges quota once, saves each step before the next so a retry never pays twice, and keeps working through AI outages and refusals.

## What it must do

- Each step is its own short `WithUser` transaction; no transaction is open during an AI call.
- Load the active item; missing (archived, erased user, other user) → `river.JobCancel`. Keep `blocked` items blocked; others go to `processing`.
- Inputs: up to 3 sorted frames and `audio.m4a` (depth full only), caption, source summary, page text, transcript. Nothing: depth text → `ready` without AI; depth full → `failed`, `no_content`.
- Charge `saves` once (`saves_charged_at`), except text-only import processing (D31). Refused → `over_quota`.
- Audio with no transcript: charge `audio_seconds` once (`audio_charged_at`; 600 when `audio_seconds` is null, logged `audio_seconds_missing` (warn) with `item_id`), transcribe, save transcript and `audio_seconds`; `language` only when empty. A source transcript skips this step and its charge.
- Understand unless already done at this depth; refusal → `needs_retry`, `refusal`. Save the capped output; keep a source `title` and `language` (P10). Set `understood_depth` to the effective depth: `text` when the job was full but found no audio, frames or transcript (the same rule Finalise uses for `depth`), so a later deepen with audio understands again.
- Embed `EmbedText` as `document`; upsert `item_embeddings` with the item's `user_id` and `MODEL_EMBED`; finalise `ready` (or `blocked`).
- Finalise: status, `error`, `depth` (`text` if full found no media but the adapter has media), `processed_at`; Telegram items in a final status get `TelegramItemReady`; delete `items/<id>/` after commit in every final status (decision 61: media is a cache; uploads are deleted too), never on a snooze or retry. A later step that needs a file already deleted (audio for a re-transcribe of an upload) finishes `failed`, `no_content`.
- Log `item_processed`; `analytics.Track` with exactly `{status, depth, duration_ms}` through the `*analytics.Client` passed to the worker's constructor.
- `AIUnavailableError` → back to `queued`, snooze until `RetryAt`, media kept. `ErrAIDisabled` → same, 30 min (D17). `ErrAIPermanent` → `failed`. Other errors → River retry; on the last attempt (6) → `failed`, `ai_unavailable`.

## Gives

- Worker `processWorker` (`river.WorkerDefaults[jobs.ProcessItem]`, `Timeout()` 5 min), built by `newProcessWorker(pool *pgxpool.Pool, ai ports.AI, q *quota.Service, rc *river.Client[pgx.Tx], store *media.Store, reg *sources.Registry, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) *processWorker` and registered via `app.WorkerReg`.

## Uses

- `UnderstandInput`, `buildUnderstandPrompt`, `understandSchema`, `capUnderstand`, `EmbedFields` and `EmbedText` from L1-08a.
- `*analytics.Client` (`Track`; tests use `analytics.Nop()`) from A-02.
- `(*quota.Service).ReserveTx` from L1-02; `ports.AI` from L1-04; saving and requeue on re-save from L1-05; charge columns from L1-01.
- `jobs.ProcessItem`, `jobs.TelegramItemReady`, `*media.Store`, `portstest.FakeAI` from A-07; `*sources.Registry` from A-08.
- L1-07a's `deepen_item` worker, which `TestErasedUserJobsCancel` also runs.

## Out of scope

- Auto-filing into folders (L1-08c); the reembed worker (L1-13).
- Fetching media and writing `audio.m4a` (Lane 2, L2-13a); the Telegram reply (Lane 3, L3-08); requeue of `over_quota` (Lane 7, L7-06, L7-07).

## Done when

`cd server && go test ./internal/service/pipeline/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) (Review Focus 1 and 5)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Processing pipeline (`process_item`)", "AI failure handling", "Billing and quotas (hosted only)", "Worker (mode `worker`)", "Tenant isolation (applies to every component)"; decisions 1, 8, 9, 10, 17, 37.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D8, D17, D31, P10.
