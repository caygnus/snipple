# L4A-04c: "Why I saved this" chips (D48) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** "Why I saved this" chips (D48)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-04c: "Why I saved this" chips (D48)

Split from L4A-04 (part 3 of 3). Depends on: L4A-04a, L4A-04b · Blocks: L4A-16 · Parallel with: none · Size: 0.5 h · Features: F03

**Files** Modify `$P/share/ShareViewModel.kt`, `$P/share/ui/ShareSheet.kt`, `$P/share/ShareQueue.kt` (`QueuedShare` gains `val note: String? = null, val remindAt: Instant? = null`; `flush()` applies them after `createItem` returns the id). Uses `ItemsApi.updateNote` and `ResurfaceApi.createReminder` from L4A-02. Test: `$T/share/ShareChipsTest.kt`.

**"Why" chips (D48, architecture decision 48):**
- The `Add a note` action on the "Saved to Snipple" toast and on the offline toast (architecture decision 51; optional, D24): tapping it cancels the 2.5 s auto-close and shows the chips. Chips: "Recipe to try", "Place to visit", "Buy later", "Watch later", "Remind me this weekend". A chip's words go into the item's `note`; the remind chip also calls `createReminder` for the coming Saturday 10:00 local. One tap, then the screen closes.
- On a queued share there is no item id yet: the chip sets `note` (and `remindAt` = the coming Saturday 10:00 local, computed at tap time) on the `QueuedShare` entry, and `flush()` sends `PATCH /v1/items/<id>` and `POST /v1/reminders` after `createItem` returns the id.

- [ ] Step 1: Tests in `ShareChipsTest` (MockWebServer, `runTest`; added at the split so this part has its own check): `chipWritesNote` (after `Saved`, tapping "Recipe to try" → `PATCH /v1/items/<id>` body `{"note":"Recipe to try"}`); `remindChipSetsSaturday` (tapping "Remind me this weekend" on a Wednesday → also `POST /v1/reminders` body `{"item_id":"<id>","due_at":<the coming Saturday 10:00 local, as UTC>}`); `queuedChipAppliedAfterSave` (server down → `Queued(entryId)`; tap "Remind me this weekend" → 0 requests, the entry holds `note = "Remind me this weekend"` and `remindAt`; server back, `flush()` → recorded in order `POST /v1/items`, `PATCH /v1/items/<id from the 201 body>` `{"note":"Remind me this weekend"}`, `POST /v1/reminders` with that `item_id` and `due_at`; queue empty).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ShareChips*'` → FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Same command → PASS.

**Done when:** `./gradlew testDebugUnitTest --tests '*ShareChips*'` passes.
