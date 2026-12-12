---
id: L5-05a
title: "Save plan, audio rule and error codes"
lane: lane-5-extension
size_h: 1.25
waits_for: [L5-02, L5-04a]
blocks: [L5-05b, L5-06, L5-10]
features: [F04]
split_from: L5-05
---

# L5-05a: Save plan, audio rule and error codes

## Why

Before the background sends anything, it must turn what it read into a request the server accepts (one over-long field fails the whole save with 422), decide whether to send audio, and name what went wrong in a way the popup can show. These are pure functions, so they are built and tested first; L5-05b wires them to the tab and the server, and the popup uses the same audio rule.

## What it must do

- `src/lib/audio.ts` holds S2's result as code: `AUDIO_VERDICT` and `MAX_SCRIPT_RESULT_CHARS` copied from the block at the end of `docs/research/s2-extension-capture.md`; `MAX_AUDIO_BYTES = Math.min(LIMITS.audioBytes, Math.floor(MAX_SCRIPT_RESULT_CHARS * 3 / 4))` (base64 is 4 characters per 3 bytes).
- `wantsAudio(c)` is true only when the platform's verdict (`web` and unknown slugs count as `no`) is `yes` or `hard load only` and the capture has an `audio` or `video` hint. `hard load only` needs no extra check: L5-04b only reads a media URL from embedded JSON whose id matches the URL, which happens on a hard load. `audioHint(c)` is the first `audio` hint's URL, else the first `video` hint's.
- `planSave` builds a `CreateItemRequest` with `source = "extension"` and only the fields the lane allows, mapping `Capture`'s camelCase to snake_case (`externalId` → `external_id`, `publishedAt` → `published_at`, `thumbnailUrl` → `thumbnail_url`, `textPartial` → `text_partial`, `siteName` → `site_name`, `collectionId` → `collection_id`). `frame`, `isPost` and `restricted` are never sent. Empty strings and empty objects are left out. `note` and `collectionId` pass through.
- `planSave` is the one place limits apply: text fields clipped to `LIMITS` (`title`, `text`, `summary`, `site_name`, `note`, `author.name`, `author.handle`); `external_id` over 200, `language` over 35, `author.url`, `thumbnail_url` or a media hint URL over 2048 dropped; at most 5 hints; `url` through `fitUrl`, and `planSave` throws when `fitUrl` throws.
- `uploadItem` only when there is audio; frames go with the audio. Frames without audio are dropped and the plan is `create`. Audio over `MAX_AUDIO_BYTES` or a frame over `LIMITS.frameBytes` is dropped, not an error.
- `toSaveError`: 401 → `signed_out`, 429 → `rate_limited`, every other 4xx (400, 403, 404, 409, 413, 415, 422) → `rejected`, 5xx → `server_error`, network → `server_unreachable`. Branch on status and code, never on message text (P9).

## Gives

- `audio.ts`: `AUDIO_VERDICT`, `MAX_SCRIPT_RESULT_CHARS`, `MAX_AUDIO_BYTES`, `audioHint`, `wantsAudio` (no Supabase; L5-06 imports it).
- `plan.ts`: `SavePlan`, `planSave`, `toSaveError`.

## Uses

- `LIMITS`, `clip`, `fitUrl` from L5-04a.
- `Capture`, `SaveErrorCode` from L5-01.
- The `AUDIO_VERDICT` / `MAX_SCRIPT_RESULT_CHARS` block from L5-02.
- `components['schemas']['CreateItemRequest']` from `@snipple/api-client` (A-03).

## Out of scope

- Running the capture, fetching audio in the page, sending requests, state and badge (L5-05b).
- Showing results in the popup (L5-06).

## Done when

`bun run --cwd apps/extension test -- lib/plan lib/audio` passes.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/research/s2-extension-capture.md` (from L5-02).
- `docs/architecture.md` "Device-side capture", "Platform-neutral data layer" (decision 34).
- "Item lifecycle contract" in `docs/plans/phase-a-foundation.md`, and A-03's `createItem` / `uploadItem` rows.
- `docs/plans/README.md` D43, P9.
