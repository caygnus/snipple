---
id: L1-06
title: "uploadItem (multipart)"
lane: lane-1-server-core
size_h: 1.25
waits_for: [L1-05]
blocks: [L1-14]
features: [F05, F07]
---

# L1-06: uploadItem (multipart)

## Why

When a client already has the audio or screenshots of a post (the extension, a phone share), it uploads them with the save. The server then needs no fetch, and frames give the pipeline on-screen text to read.

## What it must do

- Accept a multipart body: `meta` (the `CreateItemRequest` JSON), one `audio` part, up to 3 `frames` parts.
- Validate everything before any DB write:
  - `meta` must decode and pass the createItem checks with createItem's codes: not JSON or failing the schema → 422; bad URL → 400 `bad_url`; bad slug → 422 `bad_platform`; another user's `collection_id` → 404 `collection_not_found`;
  - more than 3 frames → 413 `too_many_frames`; audio over 25 MB → 413 `audio_too_large`; a frame over 5 MB → 413 `frame_too_large`;
  - sniff the first 512 bytes with `http.DetectContentType` and ignore the client's declared type. Audio: `audio/*`, `video/mp4`, `video/webm`, `application/ogg`, and any file with `ftyp` at bytes 4-8 (an MP4-family box, as `audio/mp4`): Go only says `video/mp4` when a brand starts with `mp4`, so a normal `.m4a` (brands `M4A isomiso2`) would otherwise sniff as `application/octet-stream`. Frames: `image/jpeg`, `image/png`, `image/webp`. Anything else → 415 `unsupported_media_type`.
- Write files through `media.Store` inside the save transaction: `items/<id>/upload-audio` (max 25 MB) and `frame-1.<ext>` … in part order (max 5 MB, extension from the sniffed type). `media.ErrTooLarge` → 413.
- A duplicate of a ready item writes no files and creates no directory.
- The first job comes from `firstJob` with `hasAudio` and the frame count.
- Shares the createItem rate limiter.

## Gives

- Handler `UploadItem` for `contract.UploadItemInput`, and the `writeMedia` function it passes to `save`.

## Uses

- `(*Saver).save`, `saveInput`, `firstJob` and the rate limiter from L1-05.
- `contract.UploadItemInput` from A-03; `*media.Store` (`Put`, `ErrTooLarge`) from A-07.

## Out of scope

- Turning `upload-audio` into `audio.m4a` (Lane 2's `fetch_item` with `Want: "prepare"`).
- The 10-minute audio limit: the API never runs ffmpeg (architecture "API server"), so it cannot read a duration; Lane 2's `/prepare` keeps only the first 600 s (`-t 600`, `prepareAudio` returns `truncated`, L2-03).
- Cleaning orphan files after a failed commit (Lane 2's `media_sweep`, L2-14).
- Processing the files (L1-08b).

## Done when

`cd server && go test ./internal/service/items/ -run Upload -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "API server (`server/`, mode `api`)", "Device-side capture", "Worker (mode `worker`)"; decision 14.
