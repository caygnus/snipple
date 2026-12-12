# L4A-09: Collections and public links Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Collections and public links

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-09: Collections and public links

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-07 · Blocks: L4A-14, L4A-16, L4C-01, L4C-02, L4C-03 · Parallel with: L4A-08, L4A-10 · Size: 1.75 h · Features: F17

**Files**
- Create `$P/collection/CollectionsApi.kt` (`Collection`, `CollectionOrigin`, `CollectionsApi`), `$P/collection/CollectionsViewModel.kt` (`CollectionsState`), `$P/collection/CollectionRoute.kt` (`CollectionsRoute`, `CollectionRoute`), `$P/collection/ui/CollectionsScreen.kt`, `$P/collection/ui/CollectionScreen.kt` (items via `listItems?collection_id=`), `$P/collection/ui/AddToCollectionSheet.kt`.
- Modify `$P/item/ui/LibraryScreen.kt` (top-bar "Folders" button → `CollectionsRoute`; selection bar "Move to folder" opens the sheet, pick → `addItems(id, selected)`, then `clearSelection()`), `$P/item/ui/ItemScreen.kt` (action "Move to folder" opens the sheet, pick → `addItems(id, listOf(itemId))` then `ItemViewModel.refresh()`; each folder row gets "Remove" → `removeItem(folderId, itemId)` then `refresh()`), `MainActivity.kt` (`composable<CollectionsRoute>`, `composable<CollectionRoute>`), `AppServices.kt` (`val collections by lazy { CollectionsApi(api) }`).
- Test: `$T/collection/CollectionsViewModelTest.kt`; add `roundTrips_collection` to `$T/api/ContractJsonTest.kt`.

**Interfaces**
```kotlin
@Serializable enum class CollectionOrigin { @SerialName("user") USER, @SerialName("auto") AUTO, @SerialName("import") IMPORT }
@Serializable data class Collection(val id: String, val name: String, @SerialName("item_count") val itemCount: Int, val origin: CollectionOrigin,
                                    @SerialName("public_slug") val publicSlug: String? = null, @SerialName("public_url") val publicUrl: String? = null,
                                    @SerialName("created_at") val createdAt: Instant)
class CollectionsApi(api: ApiClient) {
    suspend fun list(): List<Collection>                                   // GET /v1/collections
    suspend fun create(name: String): Collection                           // POST /v1/collections {"name"}; 409 → ApiError(409)
    suspend fun rename(id: String, name: String): Collection               // PATCH /v1/collections/{id} {"name"}
    suspend fun delete(id: String)                                         // DELETE /v1/collections/{id}
    suspend fun addItems(id: String, itemIds: List<String>)                // POST /v1/collections/{id}/items {"item_ids":[…]} → 204
    suspend fun removeItem(collectionId: String, itemId: String)           // DELETE /v1/collections/{collectionId}/items/{itemId} → 204
    suspend fun publish(id: String): Collection                            // POST /v1/collections/{id}/publish
    suspend fun unpublish(id: String): Collection                          // DELETE /v1/collections/{id}/publish
}
data class CollectionsState(val collections: List<Collection> = emptyList(), val loading: Boolean = false, val nameTaken: Boolean = false,
                            val confirmPublish: String? = null /* folder id awaiting the publish warning */, val failed: Boolean = false)
class CollectionsViewModel(api: CollectionsApi) : ViewModel() {   // L4A-14 appends `track: (AnalyticsEvent) -> Unit = Analytics::track`
    val state: StateFlow<CollectionsState>
    fun load(); fun create(name: String); fun rename(id: String, name: String); fun delete(id: String)
    fun addItems(id: String, itemIds: List<String>); fun removeItem(id: String, itemId: String)
    fun publish(id: String)          // sets confirmPublish = id, no request
    fun confirmPublish(); fun cancelPublish(); fun unpublish(id: String)
}
@Serializable data object CollectionsRoute
@Serializable data class CollectionRoute(val id: String)
@Composable fun AddToCollectionSheet(state: CollectionsState, onPick: (collectionId: String) -> Unit, onCreate: (name: String) -> Unit, onDismiss: () -> Unit)
```
`CollectionScreen` loads the folder's items with L4A-06a's `ItemsApi.list(Filters(collectionId = id), cursor)` and shows them as `ItemCardView`s. Rows in `CollectionsScreen`: name, `itemCount` saves, "Auto" label (Caption, `textSecondary`) when `origin == AUTO`, "Public" when `publicUrl != null`. Folder menu: Rename, Publish / Unpublish, Delete. Copy: 409 → "You already have a folder with that name"; delete dialog "Delete "{name}"?" / "The saves stay in your Library." / "Delete" / "Cancel"; publish warning (product.md §4) "Anyone with the link sees each save's title, summary, your note and the link. Never captions, transcripts or thumbnails." / "Publish" / "Cancel"; a published folder shows `public_url` as text with Copy and Share (`Links.copy`, `Links.share`, ← Runable `ui/Links.kt`).

- [ ] Step 1: Tests (MockWebServer, `runTest`): `createConflict` (409 → `state.nameTaken`); `rename` (PATCH `/v1/collections/c1` body `{"name":"Recipes"}`); `deleteFolder` (DELETE `/v1/collections/c1` → c1 gone from `state.collections`); `addItems` (POST `/v1/collections/c1/items` body `{"item_ids":["a","b"]}`); `removeItem` (DELETE `/v1/collections/c1/items/a`); `publishAsksFirst` (`publish("c1")` → `state.confirmPublish == "c1"`, 0 requests; `cancelPublish()` → null, 0 requests); `publishShowsUrl` (`publish("c1")`, `confirmPublish()` → POST `/v1/collections/c1/publish` → `state.collections[0].publicUrl == ` the fixture's `public_url`); `unpublishClears` (DELETE `/v1/collections/c1/publish` → `publicUrl == null`); `autoOrigin` (`collection.json` with `"origin":"auto"` → `origin == AUTO`). `ContractJsonTest.roundTrips_collection`.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*CollectionsViewModel*' --tests '*ContractJsonTest*'` → FAIL. **Step 3:** Implement. **Step 4:** Same command → PASS.

**Folders (D46):** the screen is titled "Folders" (API `collections`); auto-created folders show a small "Auto" label; removing a save from a folder in the item view means the server never auto-files it back. The "Auto-file new saves into folders" switch is in You (L4A-13a).

**Done when:** `./gradlew testDebugUnitTest --tests '*CollectionsViewModel*' --tests '*ContractJsonTest*'` passes.
