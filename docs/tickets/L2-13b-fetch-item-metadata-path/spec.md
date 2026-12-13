---
id: L2-13b
title: "`fetch_item` worker: `MetadataSource` path"
lane: lane-2-fetcher-import
size_h: 0.5
waits_for: [L2-13a]
blocks: [L2-14]
features: [F02]
split_from: L2-13
---

# L2-13b: `fetch_item` worker: `MetadataSource` path

## Why

For some platforms an official, cheap source gives the title and caption for many items in one call (YouTube's Data API takes 50 ids at once). Using it makes large imports searchable fast without touching the fetcher or risking a block. This ticket adds that path to the `fetch_item` worker, with a fallback to the fetcher when the source can't answer.

## What it must do

- When `Want=metadata` and the item's adapter has a `MetadataSource` (found by type assertion), use key `<slug>:meta` with `Gap{1s,1s,true}`.
- Call `Lookup(ctx, hc, posts)` for the job's items, one input post per item: `{URL: item.url, Platform: item.platform, ExternalID: item.external_id}`.
- Returned posts are matched to items by `URL` (L7-12 returns each found post with its input `URL`). Found posts are written with `writePost`; each goes `queued` + `ProcessItem{Depth:"text", Live}`.
- Items whose `URL` is not returned → `failed gone`.
- `ErrNoMetadata` → `pacing.Block(ctx, "<slug>:meta")`, set the items back to `queued` with `fetch_attempts = 0` (so the fetcher gets all 3 tries) and `InsertManyTx` one `FetchItem{[id], Want, Live}` per item, in one tx, then return nil. These go to the fetcher, because the tick and this step skip a paused meta key.
- Any other error is treated as `fetch_failed` (L2-13a's outcome rules).
- No platform names in `internal/service/fetcher`.

## Gives

- `metaSource(slug) (sources.MetadataSource, bool)` and the metadata path of `FetchWorker`.

## Uses

- `FetchWorker`, `writePost` and the outcome rules from L2-13a.
- `Pacing.Acquire` and `Pacing.Block` from L2-12.
- The `MetadataSource` interface and `ErrNoMetadata` from A-08 (lane contract change 1). Tests register a fake adapter (slug `fakemeta`, implementing `sources.Adapter` and `MetadataSource`) in a test registry built with A-08's `sources.NewRegistry`; Lane 7's real adapters (L7-12) arrive at C-01.

## Out of scope

- The real YouTube, TikTok and Reddit metadata sources: L7-12.
- Batching import items into metadata jobs (≤50 ids per user and platform): L2-14.
- The fetcher path: L2-13a.

## Done when

`cd server && go test ./internal/service/fetcher/ -run 'FetchMetadataSourceBatch|FetchNoMetadataFallsBack' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Import", "Platform-neutral data layer"; decisions 1 and 34.
- README D45 in [docs/plans/README.md](../../plans/README.md) (why `MetadataSource` moved to Lane 7).
