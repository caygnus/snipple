# L4A-04b: Offline share queue (D48) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Offline share queue (D48)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-04b: Offline share queue (D48)

Split from L4A-04 (part 2 of 3). Depends on: L4A-04a · Blocks: L4A-04c, L4A-16 · Parallel with: none · Size: 0.75 h · Features: F03

**Files** Create `$P/share/ShareQueue.kt` (`QueuedShare`, `ShareQueue`), `$P/share/ShareSyncWorker.kt`; modify `$P/share/ShareViewModel.kt`, `$P/share/ui/ShareSheet.kt`. Test: `$T/share/ShareQueueTest.kt`.

**Interfaces**
```kotlin
@Serializable data class QueuedShare(val id: String /* UUID */, val url: String, val text: String?)   // L4A-04c adds note, remindAt
class ShareQueue(preferences: DataStore<Preferences>, items: ItemsApi) {
    suspend fun add(share: SharedText): String          // returns the entry id
    suspend fun flush(): Boolean                         // sends each entry with createItem, drops it on 2xx or 400/422; keeps it and returns false on no network, 401, 429 or 5xx
}
class ShareSyncWorker : CoroutineWorker               // doWork = if (queue.flush()) Result.success() else Result.retry()
// ShareState gains: data class Queued(val entryId: String)
```
`ShareSyncWorker` is enqueued as unique work `share-sync` (`ExistingWorkPolicy.KEEP`) with `NetworkType.CONNECTED` and exponential backoff from 30 s, using `androidx.work:work-runtime-ktx` from L4A-01's catalog.

**Offline queue (D48, architecture decision 48):**
- Offline: a share with no network (or a 5xx) is stored in a small Room-free queue (DataStore JSON list) and sent by `ShareSyncWorker`; the share screen shows "Saved. Snipple will finish it when you're back online." Tests: airplane-mode share → queued; network back → `createItem` called once, queue empty.

- [ ] Step 1: Tests in `ShareQueueTest` (MockWebServer, `runTest`; the worker body is `flush()`, so no Robolectric): `offlineShareQueued` (server shut down → state `Queued(entryId)`, the queue holds one entry with that id, 0 recorded requests); `flushSendsOnce` (server back → `flush()` is true, exactly one `POST /v1/items` with body `{"url":…,"text":…,"source":"app"}`, queue empty; a second `flush()` sends nothing); `serverErrorKeeps` (503 → `flush()` false, entry kept).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ShareQueue*'` → FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Same command → PASS.

**Done when:** `./gradlew testDebugUnitTest --tests '*ShareQueue*'` passes.
