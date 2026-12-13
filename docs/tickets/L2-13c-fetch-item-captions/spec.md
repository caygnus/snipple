---
id: L2-13c
title: "`fetch_item` worker: captions before transcription"
lane: lane-2-fetcher-import
size_h: 0.5
waits_for: [L2-13a]
blocks: [L2-14]
features: [F02]
split_from: L2-13
---

# L2-13c: `fetch_item` worker: captions before transcription

## Why

Many YouTube videos already have a caption track in their own language. Using it as the transcript gives the user the same searchable text without paying for transcription or charging their audio minutes. This ticket makes the `fetch_item` worker fetch that track before the item goes to processing.

## What it must do

- Only when `Want` is `media`, the outcome is ok, the item's `transcript` is null, and `post.Captions` (else the stored `caption_hints`) is not empty.
- Call `client.Caption({url: captions[0].url, item_id})` before opening the outcome tx; no tx is held across the call.
- In the outcome tx, its text → `transcript`, and the track's `language` → `language` when empty.
- Lane 1's pipeline then skips transcription and charges no audio seconds (L1-08).
- A caption error changes nothing else: the audio is transcribed as before.
- `fetch_done` gets `caption: "ok" | "failed" | "none"`.
- No `/caption` call for an item that already has a transcript or for a `Want:"metadata"` fetch.

## Gives

- The captions step inside `FetchWorker`'s fetcher path. Nothing other tickets call directly; L1-08 relies on the non-null `transcript` it leaves.

## Uses

- `FetchWorker`, the fetcher path and the outcome tx from L2-13a.
- `Client.Caption`, `CaptionRequest`, `CaptionResponse` from L2-01; the `/caption` endpoint from L2-03 (tests use a fake fetcher).
- YouTube `captions[]` and `language` from L2-16's `MapFetch`.

## Out of scope

- Turning WebVTT into text: L2-03.
- Skipping transcription and the audio charge: L1-08.
- The rest of the fetcher path and outcomes: L2-13a.

## Done when

`cd server && go test ./internal/service/fetcher/ -run 'FetchCaptionsBeforeTranscription' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Processing pipeline (`process_item`)", "Platform-neutral data layer"; decisions 28 and 45.
- README D43 in [docs/plans/README.md](../../plans/README.md).
