---
id: L1-13
title: "Reembed worker"
lane: lane-1-server-core
size_h: 0.5
waits_for: [L1-08a]
blocks: [L1-14]
features: [F09]
---

# L1-13: Reembed worker

## Why

When a user edits a note, or the embedding model changes, the stored vectors go stale and search misses the item. This worker rebuilds the embeddings for one item or for all of a user's items.

## What it must do

- Handle `jobs.Reembed`. `ItemIDs` empty → all the user's active items with `understood_depth is not null`; given ids → active ones only. Missing ids are skipped.
- Work in batches of 64: read the `EmbedText` fields inside `WithUser`, call `Embed(texts, "document")`, upsert into `item_embeddings` with the item's `user_id` (composite FK) and the current `MODEL_EMBED`.
- 130 items → 3 `Embed` calls.
- `AIUnavailableError` → `JobSnooze`. Other errors → River retry; upserts already done stay done.
- Archived items are never reembedded. Another user's ids leave their vectors untouched.

## Gives

- The `reembed` worker (`reembedWorker`, for `jobs.Reembed`), registered in the pipeline module.

## Uses

- `pipeline.EmbedText` and `EmbedFields` from L1-08a.
- `ports.AI.Embed` and `ports.AIUnavailableError` from L1-04 (via A-07's ports; `portstest.FakeAI` in tests).
- `jobs.Reembed` from A-07 (enqueued by L1-07a's `updateItem`).

## Out of scope

- Enqueuing reembed on a note change (L1-07a).
- The first embedding of an item (L1-08b).

## Done when

`cd server && go test ./internal/service/pipeline/ -run Reembed -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Processing pipeline (`process_item`)", "Worker (mode `worker`)", "Search", "Tenant isolation (applies to every component)"; decisions 8, 22, 37.
