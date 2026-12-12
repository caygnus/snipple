# L4A-10: Reminders and digest Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reminders and digest

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-10: Reminders and digest

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-07 · Blocks: L4A-11, L4A-13a, L4C-01, L4C-03 · Parallel with: L4A-08, L4A-09 · Size: 1 h · Features: F13

**Files** Modify `$P/resurface/ResurfaceApi.kt` (add `Digest`; `listReminders`, `deleteReminder`, `getLatestDigest`, `markDigestOpened`), `MainActivity.kt` (`composable<RemindersRoute>`, `composable<DigestRoute>`); create `$P/resurface/RemindersViewModel.kt`, `$P/resurface/DigestViewModel.kt`, `$P/resurface/ResurfaceRoute.kt`, `$P/resurface/ui/{RemindersScreen,DigestScreen}.kt`. Test: `$T/resurface/{RemindersViewModelTest,DigestViewModelTest}.kt`; add `roundTrips_digest` to `$T/api/ContractJsonTest.kt`.

**Interfaces**
```kotlin
@Serializable data class Digest(val id: String, @SerialName("sent_at") val sentAt: Instant, val items: List<ItemCard>)
class ResurfaceApi {   // adds to L4A-02's createReminder
    suspend fun listReminders(): List<Reminder>          // GET /v1/reminders
    suspend fun deleteReminder(id: String)               // DELETE /v1/reminders/{id}
    suspend fun getLatestDigest(): Digest?               // GET /v1/digests/latest; 404 → null
    suspend fun markDigestOpened(id: String)             // POST /v1/digests/{id}/opened → 204
}
@Serializable data object RemindersRoute
@Serializable data class DigestRoute(val id: String? = null)
data class RemindersState(val reminders: List<Reminder> = emptyList(), val loading: Boolean = false, val failed: Boolean = false)
class RemindersViewModel(api: ResurfaceApi) : ViewModel() { val state: StateFlow<RemindersState>; fun load(); fun delete(id: String) } // delete runs after the dialog
data class DigestState(val digest: Digest? = null, val empty: Boolean = false, val loading: Boolean = false, val failed: Boolean = false, val reminded: Set<String> = emptySet()) {
    val items get() = digest?.items.orEmpty().take(5)
}
class DigestViewModel(linkId: String?, api: ResurfaceApi) : ViewModel() { val state: StateFlow<DigestState>; fun load(); fun remind(itemId: String) } // remind = createReminder(itemId, days = 7)
```
`DigestViewModel.load()` calls `getLatestDigest`; the first successful load posts `markDigestOpened(linkId ?: digest.id)` once per view model. A null digest (404) → `empty`, no POST. Copy (`strings.xml`): reminder row "Due {d MMMM}" (`Locale.ENGLISH`, device zone), "Delete", dialog "Delete this reminder?" / "Delete" / "Cancel", empty "No reminders yet" / "Tap Remind on any save to bring it back later."; digest heading "This week" + `sent_at` `d MMMM`, card action "Remind me", snackbar "We'll remind you in a week", empty "Your first digest comes on your digest day.". Card tap → `ItemRoute(id)`.

- [ ] Step 1: Tests: `remindersListed` (2 rows in fixture order); `deleteReminder` (DELETE `/v1/reminders/<id>`, row gone); `digestMarksOpenedOnce` (load twice → exactly one `POST /v1/digests/<latest id>/opened`); `marksLinkId` (`linkId = "d-old"` → POST `/v1/digests/d-old/opened`); `noDigestYet` (404 → `state.empty`, no POST); `atMostFive` (a digest with 7 items → `state.items.size == 5`); `remindFromDigest` (`remind("i1")` → POST `/v1/reminders` body `{"item_id":"i1","days":7}`, `"i1" in state.reminded`). `ContractJsonTest.roundTrips_digest`.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*RemindersViewModel*' --tests '*DigestViewModel*' --tests '*ContractJsonTest*'` → FAIL. **Step 3:** Implement. **Step 4:** Same command → PASS.

**Done when:** `./gradlew testDebugUnitTest --tests '*RemindersViewModel*' --tests '*DigestViewModel*' --tests '*ContractJsonTest*'` passes.
