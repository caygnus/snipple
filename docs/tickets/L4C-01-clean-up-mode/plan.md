# L4C-01: Clean-up mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Clean-up mode

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket), plus the Lane 4c line in [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md) "Global Constraints".

---

### L4C-01: Clean-up mode

Depends on: L4A-02, L4A-06a, L4A-06b, L4A-09, L4A-10 · Blocks: L4C-03 · Size: 2.25 h · Features: backlog triage (D48)

**Files**
- Create: `$P/cleanup/CleanupViewModel.kt` (`CleanupState`, `CleanupAction`), `$P/cleanup/CleanupOffer.kt`, `$P/cleanup/CleanupRoute.kt`, `$P/cleanup/ui/CleanupScreen.kt`.
- Modify: `$P/item/Filters.kt` (`opened: Boolean? = null`, `oldestFirst: Boolean = false`, appended after `statuses`, so `toQuery()` ends `…, opened=false, sort=oldest`), `$P/item/ui/LibraryScreen.kt` (top-bar overflow menu with "Clean up" → `CleanupRoute`), `$P/find/ui/FindScreen.kt` (params `cleanupOffer: Boolean`, `onCleanup: () -> Unit`, `onDismissCleanup: () -> Unit`; the card on Find's home), `$P/home/ui/HomeScreen.kt` (runs `CleanupOffer.check()` once per process), `MainActivity.kt` (`composable<CleanupRoute>`).
- Test: `$T/cleanup/CleanupViewModelTest.kt`, `$T/cleanup/CleanupOfferTest.kt` (MockWebServer; fixtures `contract/bulk_result.json` `{"done":1,"reminder_ids":[]}` and `contract/bulk_result_remind.json` `{"done":1,"reminder_ids":["r1"]}`; the real server arrives at C-01, so no edge to L1-07b).

**Interfaces**
```kotlin
@Serializable data object CleanupRoute
class CleanupOffer(items: ItemsApi, preferences: DataStore<Preferences>, now: () -> Instant = Instant::now) {
    suspend fun check(): Boolean    // false within 30 days of "cleanup_offer_dismissed_at"; else list(Filters(to = now − 90 days, opened = false), null, limit = 51).items.size == 51
    suspend fun dismiss()           // stores now in "cleanup_offer_dismissed_at"
}
sealed interface CleanupAction { val item: ItemCard
    data class Archived(override val item: ItemCard); data class Kept(override val item: ItemCard)
    data class Reminded(override val item: ItemCard, val reminderIds: List<String>); data class Moved(override val item: ItemCard, val collectionId: String) }
data class CleanupState(val current: ItemCard? = null, val reviewed: Int = 0, val archived: Int = 0, val canUndo: Boolean = false,
                        val lastAction: CleanupAction? = null /* drives the 5 s snackbar */, val done: Boolean = false, val loading: Boolean = false, val failed: Boolean = false)
class CleanupViewModel(items: ItemsApi, collections: CollectionsApi, resurface: ResurfaceApi, preferences: DataStore<Preferences>) : ViewModel() {
    val state: StateFlow<CleanupState>
    fun archive(); fun keep(); fun remind(); fun move(collectionId: String); fun undo()
}
```
- Queue: `items.list(Filters(opened = false, oldestFirst = true), cursor, limit = 30)`, following `next_cursor`; cards with `openedAt != null` are skipped. Each action pushes onto an undo stack capped at 20 (the oldest drops) and advances; `reviewed` counts every action, `archived` counts archives.
- Requests: archive `{"item_ids":[id],"action":"archive"}`; remind `{"item_ids":[id],"action":"remind","days":7}`; move `{"item_ids":[id],"action":"move","collection_id":"<id>"}`; keep: none.
- Undo pops one action and goes back to its card: `Archived` → `{"item_ids":[id],"action":"restore"}`, `archived − 1`; `Moved` → `DELETE /v1/collections/<collectionId>/items/<id>`; `Reminded` → `DELETE /v1/reminders/<id>` for each stored id; `Kept` → no request; `reviewed − 1` in every case.
- Position: after every action `cleanup_page_cursor` (the cursor that loaded the current page; removed for the first page) and `cleanup_last_id` are written; on start the view model loads with the stored cursor and starts after `cleanup_last_id`; a 4xx answer clears both and reloads without a cursor; the end of the queue clears both and sets `done`.
- Copy (`strings.xml`): progress "{reviewed} reviewed · {archived} archived"; buttons "Remind me in a week", "Move to folder", "Undo"; snackbars "Archived", "Kept", "We'll remind you in a week", "Moved to {folder}", each with "Undo"; done "You're all caught up"; Find card "50+ old saves you never opened" / "Go through them one at a time: archive, keep or file each." / "Clean up" / "Not now"; Library menu "Clean up".

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `CleanupViewModelTest`: `queueAsksServer` (first request path `/v1/items?opened=false&sort=oldest&limit=30`); `archiveThenUndo` (bodies in order `{"item_ids":["a"],"action":"archive"}`, `{"item_ids":["a"],"action":"restore"}`; after undo `state.current.id == "a"`, `archived == 0`, `reviewed == 0`); `remindUndoDeletesReminders` (remind → `bulk_result_remind.json`; undo → `DELETE /v1/reminders/r1`); `moveUndoRemoves` (`move("c1")` → body with `"collection_id":"c1"`; undo → `DELETE /v1/collections/c1/items/a`); `keepSendsNothing` (0 requests after the list load; `reviewed == 1`); `undoLimit20` (21 keeps → 20 undos move back, the 21st does nothing, `canUndo == false`); `skipsOpened` (a page whose first card has `opened_at` set → `state.current.id` is the second card); `resumesAfterLastId` (stored `cleanup_page_cursor = "c2"`, `cleanup_last_id = "b"`, page a, b, c → first request has `cursor=c2`, `state.current.id == "c"`); `staleCursorRestarts` (stored cursor answers 422 → next request has no `cursor`, both keys cleared).
  - `CleanupOfferTest`: `offerNeeds51` (now = `2026-12-13T00:00:00Z` → path `/v1/items?to=2026-09-14T00:00:00Z&opened=false&limit=51`; 51 items → true; 50 → false); `dismissHides30Days` (`dismiss()`, then `check()` at now + 29 days → false with 0 requests; at now + 31 days → a request is made).
- [ ] Step 2: `./gradlew :app:testDebugUnitTest --tests '*Cleanup*'` → FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `./gradlew :app:testDebugUnitTest --tests '*Cleanup*'` passes, and on a phone against staging, archiving 3 items and undoing 3 leaves Library unchanged.
