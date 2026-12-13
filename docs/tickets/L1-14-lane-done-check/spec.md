---
id: L1-14
title: "Lane done check"
lane: lane-1-server-core
size_h: 1.0
waits_for: [L1-01, L1-02, L1-03a, L1-03b, L1-04, L1-05, L1-06, L1-07a, L1-07b, L1-08a, L1-08b, L1-08c, L1-09, L1-13, L1-15]
blocks: [C-02]
features: []
---

# L1-14: Lane done check

## Why

Before Lane 1 merges at the day-1 checkpoint (C-01), one test proves the whole path works end to end: a shared reel's audio and frames become a summarised, searchable item, Hindi and Marathi included. Then every lane gate runs once.

## What it must do

- `TestLaneDoneReelToSearch`: real `pkg/ai` client and `internal/service/ai` adapter against an `httptest` Gateway (`/v1/messages`, `/v1/embeddings`, `/v4/ai/transcription-model`); real quota, items and search; Lane 2 simulated.
  - The fake Gateway is specified in the plan: scripted Hindi transcript and understand JSON, embeddings from the same SHA-256 rule as `portstest.FakeAI`.
  - `uploadItem` with synthetic files the test builds in memory (an MP4 `ftyp` header plus padding as audio, a 1×1 JPEG from `image/jpeg` as the frame) → `FetchItem{Want:"prepare"}` inserted. No recordings and no key are needed.
  - The test plays Lane 2: copies `upload-audio` to `audio.m4a`, sets `audio_seconds = 10` and status `queued`, then runs `processWorker`.
  - Result: `ready`, `language = "hi"`, `summary_original` has a Devanagari rune, `ocr_text` set, media directory removed.
  - Search in `keyword`, `embedding` and `hybrid` with an English word from the summary → item in the top 3 (the user has only this item, so the vector modes prove the path runs, not ranking quality); `platform=instagram` finds it, `platform=youtube` is empty.
- `TestLiveHindiMarathi`: skipped unless `SNIPPLE_LIVE_AI=1` and `AI_GATEWAY_API_KEY` are set and `testdata/hi-10s.m4a`, `testdata/mr-10s.m4a` and `testdata/frame-devanagari.jpg` exist. Run by the team member who holds the Gateway key and records the files. Same flow on the real Gateway for `hi-10s.m4a` and `mr-10s.m4a`; `language` `hi` and `mr`, English summary, Devanagari `summary_original`, hybrid search with an English paraphrase finds each; prints `ai_call` costs.
- The live test's audio and frame are recorded and photographed by that team member and committed with the live run; no third-party content. The engineer building this ticket writes `live_test.go` without them.
- Run the lane suite and gates listed in the plan (race tests, `Isolation`, `Archived`, `TestQueriesFilterArchived`, spend cap and breaker, depguard, `TestModesResolve`, the live run).

## Gives

- Nothing other tickets use: `lanedone_test.go`, `live_test.go` and the test data; a green lane for C-01.

## Uses

- Every Lane 1 ticket listed in `waits_for`: `pkg/ai` (L1-03a, L1-03b), the adapter (L1-04), quota (L1-02), upload (L1-06), the worker (L1-08b), search (L1-09, L1-15).
- The Gateway key from Infisical for the live run (team member only).

## Out of scope

- Rerank (L1-10, Phase C after C-02); export (L7-11) and account deletion (L7-10), moved to Lane 7 (D45).
- A real `fetch_item`, Android share, Telegram reply, over-quota upgrade and benchmark: verified in C-01, C-03 and C-06.

## Done when

every command in the plan's Step 3 prints `ok`, `golangci-lint` reports no depguard finding, and `TestModesResolve` is green with both blocks and all five Lane 1 domain modules (`ai`, `items`, `pipeline`, `search`, `quota`; `export` and `account` moved to Lane 7, D45) filled. The live run (Hindi and Marathi items both found) is done by the team member holding the key before C-01, and its output is pasted into the PR.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) (Review Focus)
- Plan: [plan.md](plan.md) (the commands "above" are in its Step 3)
- Architecture ([docs/architecture.md](../../architecture.md)): "Processing pipeline (`process_item`)", "Search", "AI failure handling", "Tenant isolation (applies to every component)"; decisions 9, 10, 29, 37.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D45.
