# L2-15: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-15: Lane done check
Depends on: L2-14, L7-12 (L2-06's gate is checked again at C-02) · Size: 1 h · Features: F02

Roadmap: "SSRF tests pass (private IPs, redirects, rebinding, ffmpeg playlists refused); the four parsers pass fixtures for both Instagram dialects; a 300-link export becomes searchable from metadata with live progress; live saves jump the queue".

**Files** Create `server/internal/service/imports/lanedone_test.go` (`package imports`: an internal test, so it builds the unexported import handlers and workers directly; it imports `internal/service/fetcher` for `NewPacing` and `NewFetchWorker`, test only and no cycle, since `fetcher` doesn't import `imports`).

- [ ] Step 1: `TestLaneDone300LinkImport`.
  - **Setup.**
    - A real River client on `testdb` with queues `fetch` 4, `bulk` 3, `periodic` 2 and `live` 8, and `SchedulerInterval: 100 * time.Millisecond` (snoozed jobs become available quickly).
    - The registry from `builtin.NewRegistry(sources.Config{})`.
    - The real `import_file`, `import_tick` (1 s interval) and `fetch_item` workers. The fetch worker comes from `fetcher.NewFetchWorker(pool, fetch.NewClient(fetch.Config{ServiceURL: fakeFetcher.URL}), reg, fetcher.NewPacing(pool), hc, an, logger)`, where `an` is A-02's `analytics.Client` pointed at an httptest PostHog that records events (as in L2-10's tests) and shared by every worker. Then `w.GapFor = func(string) fetch.Gap { return fetch.Gap{Max: time.Nanosecond} }`. The TikTok oEmbed fake is an httptest server that the tiktok package's oEmbed base-URL variable (L7-12) points at.
    - A fake `process_item` that records the order and sets `processed_at` and `ready` (keeping `blocked`).
  - **Load.**
    - A uploads a 300-link Instagram new-dialect zip through `humatest`: 150 with captions, 150 without. The fake fetcher keys on the request URL: the caption-less posts with shortcodes `BLOCK01`…`BLOCK05` are answered `{blocked: true, block_reason: "platform_block"}` on every call, `GONE01`…`GONE05` `{error: "gone"}`, every other URL ok with one entry.
    - B uploads a 20-link TikTok export at the same time.
    - When A's `searchable` is ≥50, insert a live instagram item and `FetchItem{media, Live:true}`.
  - **Unpause.** Each block pauses `instagram` for 30 min, and `FetchWorker` snoozes for that long, so the blocked items could never reach a third attempt in 60 s. On every 200 ms poll the test runs, through the owner pool:
    - `update app.fetch_pacing set paused_until = '-infinity', next_allowed_at = '-infinity'`
    - `update river_job set scheduled_at = now() where state = 'scheduled' and kind = 'fetch_item'`
  - **Expect.**
    - Poll `getImport` every 200 ms; `searchable` never decreases.
    - Each `BLOCK0n` item ends `blocked` with `fetch_attempts 3`; each `GONE0n` item ends `failed gone`.
    - Within 60 s, A is `done` with `total 300`, `searchable 290`, `failed 10`, `waiting 0`, and B is `done` with `searchable 20`.
    - The live item is processed before at least 100 of A's items, and B's first item before A's 100th.
    - Two `import_finished` events reach the fake PostHog.
- [ ] Step 2: `cd server && go test ./internal/service/imports/ -run TestLaneDone300LinkImport -count=1` → PASS.
- [ ] Step 3: Run the parser commands from L2-08 and L2-16 → PASS, both Instagram dialects included.
- [ ] Step 4: Run the SSRF gate command from L2-06 if the integration owner has merged it → PASS; otherwise it runs at C-02.
- [ ] Step 5: `cd server && go test ./pkg/fetch/... ./pkg/sources/... ./internal/service/fetcher/... ./internal/service/imports/... -count=1 && go test ./internal/... -run 'Isolation|Archived' -count=1 && golangci-lint run ./pkg/...` → `ok`, with no depguard violation.

**Done when:** Steps 2-5 pass.

Verified at C-01 / Phase C instead:
- The real Lane 1 `process_item`, run on imported items.
- C-03 path 2: a real Instagram "All time" export uploaded through the web app, with progress, deepen on open, and a live save made during the import.
- C-03 path 1: a live reel fetched from the VPS through the proxy (S3 block rates).
- C-02: the `ssrf` CI job (A-11) passing on the deploy commit.
