---
id: L2-13a
title: "`fetch_item` worker: fetcher path and outcomes"
lane: lane-2-fetcher-import
size_h: 2.25
waits_for: [L2-01, L2-07, L2-12, L2-16]
blocks: [L2-13b, L2-13c, L2-14]
features: [F02]
split_from: L2-13
---

# L2-13a: `fetch_item` worker: fetcher path and outcomes

## Why

A saved or imported link only becomes useful once we know what it is: its caption, author, page text, audio and frames. This worker sends each item to the fetcher at a safe pace, writes what comes back without overwriting what the user sent, and moves the item on to processing, or marks it failed or blocked with a clear reason. Live saves and imports both go through it.

## What it must do

- Load only the user's active items; another user's ids and archived items are no-ops. An item not `queued` or `fetching` was finished by an earlier run → nil, before any pacing.
- Pace on key `<slug>` with `GapFor(slug)` (an exported field; nil means `policyGap`, tests set a near-zero gap), no pacing for `prepare`. A refused acquire → `JobSnooze(wait)`, with nothing written and no attempt counted. A granted acquire is released exactly once on every return (`defer`), `ok` only for outcome ok.
- Start the attempt in one tx: `queued` → `fetching` with `fetch_attempts = 1`, `fetching` → `+1`; no row matched (finished meanwhile) → nil.
- Short links: resolve through the fetcher and update `canonical_url` and `external_id`. On a `23505` collision, merge A into B as the plan says (links, note, archive A, requeue B if it failed); an archived B stays archived.
- `prepare` path: `client.Prepare({item_id})`, no mapping and no `writePost`; ok → `audio_seconds = DurationSeconds`; `Error: "unsupported_media"` → `failed unsupported_media`.
- Fetcher path: `media` for an adapter without media is sent as `metadata`. Build `base` from the item and `Page`, map it with the adapter's `FetchMapper`, write it with `writePost` (fills only empty columns, never overwrites the user's title or language), plus `page_text`, `thumbnail_url` and `audio_seconds = min(duration, 600)`.
- Outcomes: ok → `queued` + `ProcessItem{Depth}`, backoff reset, where `Depth` is `full` when the job's `Want` is `media` or `prepare` (a `media` request sent as `metadata` for an adapter without media stays `full`: Phase A gives `HasMedia == false` posts `full`) and `text` for `metadata`; too_large → metadata kept, `ProcessItem{text}`; gone, private, unsupported, no_text, unsupported_media → `failed <code>`.
- blocked → pause the key and log `fetch_paused`; under 3 attempts snooze until the pause ends, else `blocked` (`error = "blocked: <reason>"`), with `ProcessItem{text}` if a caption or page text exists.
- timeout, fetch_failed → snooze `2^attempts` min, on the third `failed` + `CaptureError`. Transport error or 5xx → return the error; on the last River attempt `failed fetcher_unavailable` + `CaptureError`.
- `gone` on an item that already has text (caption, transcript or page text) sets `source_gone_at` once (D48); the item goes `ready` when `processed_at` is set, else `queued` + `ProcessItem{text, Live}`.
- A final status with no `process_item` on a `source = 'telegram'` item inserts `TelegramItemReady` in the same tx.
- Delete `items/<id>/` after commit whenever the job ends in a final status without queuing `ProcessItem` (`failed`, `blocked` with no text); with `ProcessItem` queued, the pipeline deletes it (L1-08b); snoozes keep it (decision 61).
- Live jobs at priority 1 in queue `live`, imports priority 3 in `bulk`; `ProcessItem.Live` copies `FetchItem.Live`.
- Per-call timeouts come from `fetch.Client` (L2-01); the worker sets none.
- Log `fetch_done` with no URLs; its `outcome` is `ok`, `blocked`, `gone` or `too_large`, and `error` for every other code (`private`, `unsupported`, `no_text`, `unsupported_media`, `timeout`, `fetch_failed`, `fetcher_unavailable`). No platform names anywhere in `internal/service/fetcher` or `internal/service/imports`.

## Gives

- `FetchWorker` for `jobs.FetchItem` (6 min timeout), its exported `GapFor func(slug string) fetch.Gap` field, `NewFetchWorker(pool, client, reg, pacing, hc, an, logger) *FetchWorker` (exported for L2-14 and L2-15), and its queries in `internal/repository/postgres/fetcher/queries.sql`.
- Helpers `policyGap`, `hasMedia`, `mapper`, `writePost(tx, item, p sources.SavedPost)`, used by L2-13b and L2-13c.

## Uses

- `fetch.Client`, `FetchRequest`/`FetchResponse`, `Page` from L2-01.
- `fetch_attempts` and migration 00200 from L2-07; `Pacing`, `NewPacing` and `fetch.Gap` from L2-12.
- `FetchMapper` on each adapter from L2-16; `FetchPolicy` from L2-04 (tests use fakes).
- `jobs.FetchItem`, `ProcessItem`, `TelegramItemReady`, the item lifecycle and A-04's column mapping from Phase A.

## Out of scope

- The `MetadataSource` batch path: L2-13b. Captions before transcription: L2-13c.
- Picking import items and wiring the worker into `fetcher.Module`: L2-14.
- Processing the item after fetch: L1-08.

## Done when

`cd server && go test ./internal/service/fetcher/ -run 'Fetch|ShortLink|Archived|NoPlatformNames|TelegramFinal|GoneAfterSave' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Fetcher (mode `fetcher`, own image)", "Platform-neutral data layer", "Clean-up, folder outcomes, offline saves, \"original deleted\" (decision 48)", "Telegram bot (inside the worker)", "Product analytics, errors and flags (PostHog)", "Logging"; decisions 1, 7, 34, 35, 37 and 48.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "Item lifecycle contract".
