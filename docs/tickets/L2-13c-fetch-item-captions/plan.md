# L2-13c: `fetch_item` worker: captions before transcription Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `fetch_item` worker: captions before transcription

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-13c: `fetch_item` worker: captions before transcription
Split from L2-13 (part 3 of 3). Depends on: L2-13a · Blocks: L2-14 · Parallel with: L2-13b · Size: 0.5 h · Features: F02

**Files** Modify `server/internal/service/fetcher/{worker.go,worker_test.go}` (created in L2-13a).

**Interfaces:** uses `client.Caption` (L2-01's `CaptionRequest`/`CaptionResponse`) and L2-13a's fetcher path and outcome tx.

`Work`, step 5, fetcher path, addition:
- **Captions before transcription.** When `Want` is `media`, the outcome is ok, the item's `transcript` is null and `post.Captions` (else the stored `caption_hints`) is not empty, call `client.Caption({url: captions[0].url, item_id})` before opening the outcome tx (no tx is held across it). Its text → `transcript`, and the track's `language` → `language` when empty, in the outcome tx. Lane 1's pipeline then skips transcription and charges no audio seconds (L1-08). A caption error changes nothing else, so the audio is transcribed as before; `fetch_done` gets `caption: "ok" | "failed" | "none"`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb`, `rivertest`, an httptest fetcher using L2-01's types, `NewPacing` on `testdb`, the worker's `GapFor` set to L2-13a's 1 ns gap, a zap observer):
  - `TestFetchCaptionsBeforeTranscription`: a youtube `Want:"media"` whose entry has an `en-orig` track → `/caption` called once with that URL; `transcript` = its text, `language "en"`, `caption_hints` stored, `ProcessItem{full}`. A failing `/caption` → `transcript` null, still `ProcessItem{full}`. An item that already has a transcript → no `/caption` call. A `Want:"metadata"` fetch → no `/caption` call.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/fetcher/ -run 'FetchCaptionsBeforeTranscription' -count=1` → `ok`.
