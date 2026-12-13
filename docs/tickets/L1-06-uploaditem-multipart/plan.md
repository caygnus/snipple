# L1-06: uploadItem (multipart) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** uploadItem (multipart)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-06: uploadItem (multipart)

Depends on: L1-05 · Blocks: L1-14 · Parallel with: L1-07a, L1-08a, L1-08b · Size: 1.25 h · Features: F05, F07

**Files**
- Create: `server/internal/service/items/upload.go`, `server/internal/service/items/upload_test.go`
- Modify: `server/internal/api/v1/items/handlers.go`

**Interfaces**
- Consumes `dto.UploadItemInput` (`meta` text field with the `CreateItemRequest` JSON, `audio` file part, `frames` file parts) and `*media.Store`.
- Validation before any DB write: `meta` decodes into `dto.CreateItemRequest` and passes the same checks as createItem with the same codes (bad JSON or schema → 422; bad URL → 400 `bad_url`; bad slug → 422 `bad_platform`; `collection_id` not the user's → 404 `collection_not_found`, raised inside `save` so the tx rolls back); frames > 3 → 413 `too_many_frames`; audio > 25 MB → 413 `audio_too_large`; any frame > 5 MB → 413 `frame_too_large`; sniff the first 512 bytes with `http.DetectContentType` (client-declared types ignored): audio accepted if the result has prefix `audio/` or is `video/mp4`, `video/webm`, `application/ogg`, or if `len(head) >= 8 && bytes.Equal(head[4:8], []byte("ftyp"))` (treated as `audio/mp4`; Go's sniffer only returns `video/mp4` for brands starting `mp4`, so an ffmpeg `.m4a` with brands `M4A isomiso2` would be `application/octet-stream`); frames accepted if `image/jpeg`, `image/png`, `image/webp`; else 415 `unsupported_media_type`.
- `writeMedia(id)`: `store.Put(ctx, "items/<id>/upload-audio", io.MultiReader(head, rest), 25<<20)`; frames → `items/<id>/frame-1.jpg|png|webp` … in part order with `maxBytes` 5<<20, extension from the sniffed type; `media.ErrTooLarge` → 413 (the size checks above usually fire first). Runs inside the save tx before commit, so a job never sees missing files; an orphan after a failed commit is left for Lane 2's `media_sweep`.
- First job via `firstJob(…, hasAudio, frames)`.
- Duration (architecture: audio ≤10 min) is not checked here: the API never runs ffmpeg, so it has no probe. Lane 2's `/prepare` cuts `audio.m4a` at 600 s (`-t 600`; L2-03 `prepareAudio` returns `truncated`), so a longer upload is kept as its first 10 minutes and charged at most 600 `audio_seconds`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`humatest` multipart bodies built with `mime/multipart`, `media.New(t.TempDir())`):
  - `TestUploadAudioAndFrames`: 1 KB MP4 header bytes (`\x00\x00\x00\x18ftypmp42…`) + 2 JPEGs → 201; files `upload-audio`, `frame-1.jpg`, `frame-2.jpg` exist; `FetchItem{Want:"prepare", Live:true}` inserted.
  - `TestUploadM4A`: audio part starting `\x00\x00\x00\x1cftypM4A \x00\x00\x02\x00M4A isomiso2` (major brand `M4A `, no `mp4` brand) → 201, `upload-audio` exists, `FetchItem{Want:"prepare"}` inserted.
  - `TestUploadMetaErrors`: `meta` not JSON → 422; `meta.url = "javascript:alert(1)"` → 400 `bad_url`; `meta.platform = "Bad Slug"` → 422; `meta.collection_id` = B's collection → 404 `collection_not_found`; no item row in any case.
  - `TestUploadFramesOnly`: 3 PNGs → `ProcessItem{Depth:"full", Live:true}`, files `frame-1.png` … `frame-3.png`.
  - `TestUploadSniffRejects`: part declared `audio/mpeg` containing `<html><script>` → 415, no row, no directory; an SVG declared `image/png` → 415.
  - `TestUploadLimits`: 4 frames → 413 `too_many_frames`; 5 MB + 1 byte frame → 413 `frame_too_large`; 25 MB + 1 byte audio (valid MP4 header) → 413 `audio_too_large`; no row in any case.
  - `TestUploadDuplicateReadyDiscardsFiles`: ready item, upload same URL → 200 duplicate, no `items/<id>/` directory created.
  - `TestUploadRateLimited`: shares the createItem limiter.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/items/ -run Upload -count=1` → `ok`.
