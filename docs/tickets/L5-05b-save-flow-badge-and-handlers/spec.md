---
id: L5-05b
title: "Save flow, badge and message handlers"
lane: lane-5-extension
size_h: 1.75
waits_for: [L5-03a, L5-03b, L5-04a, L5-05a]
blocks: [L5-06, L5-07, L5-10]
features: [F04]
split_from: L5-05
---

# L5-05b: Save flow, badge and message handlers

## Why

This is the save itself: the background captures the tab, fetches the audio inside the page when L5-05a's rule says so, calls the server and keeps the result where the popup and the badge can show it. A save must degrade to "just the URL" rather than fail.

## What it must do

- `captureTab` runs `/extract.js` with `executeScript`; a refused injection gives `{ url: <tab URL>, isPost: true, restricted: true }`.
- Every save first calls `ensureServer()` (L5-03a).
- Audio: when `wantsAudio(capture)`, run `fetchMedia` in the tab with `executeScript({ target: { tabId }, func: fetchMedia, args: [audioHint(capture), MAX_AUDIO_BYTES] })` (no `world` key: the default isolated world, which has Firefox's `content.fetch`). A `{ base64, type }` result becomes the upload's `audio` Blob; `{ error }` or a rejected call means no audio. The capture's `frame` becomes a `image/jpeg` Blob. Then `planSave` (L5-05a).
- `planSave` throwing (the URL can't fit 2048) ends as `rejected` with no request.
- An upload answered 413 or 415 is retried once as `createItem` with the plan's `meta`.
- A `restricted` capture still saves the tab URL with `createItem` when it is `http(s)`; other schemes end as `unsupported_page` with no request.
- A saved state carries `itemId`, `savedAt` (`item.saved_at`), `duplicate`, `requeued` and `withAudio`; `restored` is ignored.
- State in `storage.session` under `save:<tabId>`. Badge per tab: `…` saving, `✓` saved, `!` error. `saveUrl` without a tab id saves with no state and no badge.
- Multipart: `meta` is a text field holding the request JSON; the browser sets the boundary (`bodySerializer: (b) => b`).
- `handleMessage` (L5-03b) gains `capture` and `save`. Nothing in the save path writes capture fields or tokens to `console.*`.

## Gives

- `save.ts`: `captureTab`, `saveTab`, `saveUrl` (URL-only save for the context menu).
- `SaveState` in `storage.session` key `save:<tabId>`, and the per-tab badge.
- The `capture` and `save` message handlers.

## Uses

- `backgroundApi`, `handleMessage` from L5-03b; `ensureServer` from L5-03a.
- `/extract.js`, `fetchMedia` from L5-04a.
- `planSave`, `toSaveError`, `wantsAudio`, `audioHint`, `MAX_AUDIO_BYTES` from L5-05a.
- `Capture`, `SaveState`, `SaveErrorCode`, `Msg` from L5-01.
- `createItem` and `uploadItem` (A-03 contract, Lane 1 handlers); tests stub `fetch`.

## Out of scope

- Mapping and limits, the audio rule and the error map (L5-05a).
- Showing the state in the popup and polling the item (L5-06).
- The right-click menu entry (L5-07).
- Fetching audio the page can't give us: the server's fetcher does it (Lane 2).

## Done when

`bun run --cwd apps/extension test -- save.flow handlers` passes.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md` "Device-side capture", "Logging".
- "Item lifecycle contract" in `docs/plans/phase-a-foundation.md`, and A-03's `uploadItem` row.
- `docs/plans/README.md` D27, P9.
