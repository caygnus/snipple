---
id: L1-05
title: "createItem and ItemSaver.SaveURL"
lane: lane-1-server-core
size_h: 2.5
waits_for: [L1-01]
blocks: [L1-06, L1-07a, L1-08b, L1-14]
features: [F05, F15]
---

# L1-05: createItem and ItemSaver.SaveURL

## Why

Saving a link is the core action: from the app, the extension or Telegram. One shared save path stores the post once per canonical URL, keeps any text already saved (so it survives the post being deleted) and queues the right first job.

## What it must do

- `save` runs in one `WithUser` transaction so the job commits with the row.
- Normalise the URL through `pkg/sources`: bad URL → 400 `bad_url`; bad slug → 422 `bad_platform`. Unknown slugs are accepted with web rules. `source = import` is refused.
- Map `SavedPost` to columns once, in `items.postColumns`, for both insert and fill (lane Global Constraints). `external_id` is a string. `relations` only when `card`, `quote` or `in_reply_to` is set. For Telegram, `SaveRequest.Note` wins over `Post.Note`.
- New row: status `queued`, write uploaded media, link collections (`collection_id` not the user's → 404 `collection_not_found`; up to 20 names upserted case-insensitively on A-04's `(user_id, lower(name))` index of active folders; 21 or more names → 422 from the contract's `collections` `maxItems: 20` (A-08), and `SaveURL`, which skips Huma validation, keeps the first 20), insert the first job; HTTP 201.
- Existing row: append the note on a new line (unless already the suffix); fill only empty fields, never overwrite stored text (F15); `sensitive` can turn on, never off. Status `failed`, `needs_retry` or `blocked` → `queued`, `error = null`, job inserted, `requeued = true`. Other statuses → no job, uploaded files discarded. HTTP 200, `duplicate = true`.
- Archived row: reactivate (`restored = true`), then as an existing row; a `ready` item is not reprocessed.
- First job (`firstJob`, no platform names): audio → `FetchItem{Want:"prepare", Live:true}`; frames only, or text and no media → `ProcessItem{Depth:"full", Live:true}`; else `FetchItem{Want:"media", Live:true}`.
- Per-user rate limit for createItem and uploadItem (`server.rate_limit_items_per_minute`, default 30) → 429 `rate_limited`. Telegram is not limited.
- 10 concurrent saves of one URL → one 201, nine 200, one row.
- Log `item_saved` (ids, no URL); `analytics.Track` `item_saved` with exactly `{platform, source}` for new and restored rows.

## Gives

- `items.NewSaver(pool *pgxpool.Pool, rc *river.Client[pgx.Tx], reg *sources.Registry, store *media.Store, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) *items.Saver` (frozen name), provided as `fx.As(new(ports.ItemSaver))` and `*items.Saver`.
- `(*Saver).SaveURL` (port, used by Lane 3's Telegram bot).
- `(*Saver).save(ctx, userID uuid.UUID, r saveInput) (ports.SaveResult, error)` with `saveInput` = `contract.CreateItemRequest` + `HasAudio`, `Frames`, `writeMedia` (used by L1-06).
- `firstJob(info sources.Info, hasText, hasAudio bool, frames int) river.JobArgs`, `newLimiter(perMinute int)`, `items.postColumns`.
- Handler `CreateItem` → `CreateItemResponse{item, duplicate, requeued, restored}`.

## Uses

- `items.Cards` and the migration from L1-01.
- `contract.CreateItemRequest`, `CreateItemResponse` from A-03; items and collections tables from A-04; `WithUser` from A-05; `jobs.FetchItem`, `jobs.ProcessItem`, `ports.ItemSaver`, `*media.Store` from A-07; `*sources.Registry`, `SavedPost` from A-08; `*analytics.Client` (`Track`; tests use `analytics.Nop()`) from A-02.

## Out of scope

- Multipart uploads (L1-06); reading, deleting and opening items (L1-07a).
- Fetching (Lane 2) and processing (L1-08b); Telegram message handling (Lane 3).

## Done when

`cd server && go test ./internal/service/items/ -run 'Create|Resave|SaveURL' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Platform-neutral data layer", "API server (`server/`, mode `api`)", "Tenant isolation (applies to every component)", "Folders and auto-filing", "Data model (schema `app`)"; decisions 34, 35, 37, 38, 45.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D43, P10.
