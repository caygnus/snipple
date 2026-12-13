---
id: L2-15
title: "Lane done check"
lane: lane-2-fetcher-import
size_h: 1.0
waits_for: [L2-14, L7-12]
blocks: [C-02]
features: [F02]
---

# L2-15: Lane done check

## Why

Before Lane 2 is called done, the team needs proof that the whole import path works end to end: a large export becomes searchable from metadata with live progress, two users share the queue fairly, and live saves jump ahead. This ticket runs that proof and every lane test once more.

## What it must do

- `TestLaneDone300LinkImport` lives in `server/internal/service/imports/lanedone_test.go`, `package imports` (an internal test, so it uses the unexported import handlers and workers); it imports `internal/service/fetcher` for `NewPacing` and `NewFetchWorker` (test only, no cycle: `fetcher` doesn't import `imports`).
- It runs on `testdb` with a real River client (queues `fetch` 4, `bulk` 3, `periodic` 2, `live` 8; `SchedulerInterval` 100 ms), the registry from `builtin.NewRegistry(sources.Config{})`, the real `import_file`, `import_tick` (1 s) and `fetch_item` workers (`GapFor` set to L2-13a's 1 ns gap, httptest fetcher, httptest TikTok oEmbed) and a fake `process_item` that records the order and sets `processed_at` and `ready` (keeping `blocked`).
- User A uploads a 300-link Instagram new-dialect zip through `humatest`: 150 with captions, 150 without. The fake fetcher keys on the URL: the 5 caption-less posts with shortcodes `BLOCK01`…`BLOCK05` are answered `blocked` (`platform_block`) every time, `GONE01`…`GONE05` are answered `gone`, the rest ok. User B uploads a 20-link TikTok export at the same time.
- A block pauses `instagram` for 30 min and the worker snoozes for that long, so every 200 ms poll also clears the pauses (`update app.fetch_pacing set paused_until = '-infinity', next_allowed_at = '-infinity'`) and wakes snoozed jobs (`update river_job set scheduled_at = now() where state = 'scheduled' and kind = 'fetch_item'`). Each blocked item then reaches its third attempt within the run.
- When A's `searchable` reaches 50, a live instagram item is saved with `FetchItem{media, Live:true}`.
- Polling `getImport` every 200 ms, `searchable` never goes down.
- Within 60 s: A is `done` with `total 300`, `searchable 290`, `failed 10`, `waiting 0`; B is `done` with `searchable 20`.
- The live item is processed before at least 100 of A's items, and B's first item before A's 100th.
- Two `import_finished` events are tracked.
- Re-run the parser commands from L2-08 and L2-16 (both Instagram dialects).
- Run the SSRF gate from L2-06 if the integration owner has merged it; otherwise it runs at C-02.
- Run every lane package's tests, the `Isolation|Archived` tests across `internal/...`, and `golangci-lint run ./pkg/...` with no depguard violation.

## Gives

Nothing other tickets use: `server/internal/service/imports/lanedone_test.go` and a green lane.

## Uses

- Everything in the lane: L2-01 to L2-04, L2-08, L2-10, L2-11, L2-13a to L2-13c, L2-14, L2-16; L2-06's gate command when merged.
- A TikTok `MetadataSource` with a replaceable base URL (L7-12: "Base URLs are package variables") for the oEmbed fake; the test points the tiktok package's oEmbed base-URL variable at its httptest server.
- `NewPacing` (L2-12), `NewFetchWorker` and its `GapFor` field (L2-13a).

## Out of scope

- The real Lane 1 `process_item` on imported items: C-01.
- A real Instagram export through the web app and a live reel from the VPS: C-03.
- The `ssrf` CI job on the deploy commit: C-02.

## Done when

Steps 2-5 pass.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Import", "Fetcher (mode `fetcher`, own image)"; decision 1.
- [docs/roadmap.md](../../roadmap.md) (Lane 2's done line).
