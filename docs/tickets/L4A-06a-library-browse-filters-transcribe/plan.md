# L4A-06a: Library: browse, filters, "transcribe these" Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Library: browse, filters, "transcribe these"

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-06a: Library: browse, filters, "transcribe these"

**Owner: Lane 4c (second Android developer, D48).**

Split from L4A-06 (part 1 of 2). Depends on: L4A-02 · Blocks: L4A-06b, L4A-07, L4A-12, L4C-01, L4C-03 · Parallel with: L4A-03, L4A-04a · Size: 2 h · Features: F10, F05

**Files**
- Create `$P/item/Filters.kt` (`Filters`, `toQuery()`, `withDates`), `$P/item/LibraryViewModel.kt` (`LibraryState`, `LibraryMessage`), `$P/item/ItemRoute.kt`, `$P/item/ui/LibraryScreen.kt` (filter chips, list, selection bar, delete dialog), `$P/item/ui/ItemCardView.kt`, `$P/item/ui/Thumbnail.kt`, `$P/item/Thumb.kt`, `$P/item/ui/FilterSheet.kt`, `$P/platform/PlatformsApi.kt` (`PlatformInfo`, `listPlatforms`), `$P/platform/PlatformsRepository.kt`, `$P/platform/ui/PlatformIcon.kt` (`PlatformIcons`), `res/drawable/ic_platform_{instagram,tiktok,youtube,linkedin,x,reddit,web,generic}.xml` (Material Symbols-weight outlines, as Runable's icon rule).
- Modify `item/ItemsApi.kt` (`list`, `transcribe`, `bulk`, `TranscribeResult`, `BulkRequest`, `BulkResult`), `AppServices.kt` (`val platforms by lazy { PlatformsRepository(PlatformsApi(api), preferences, connection.config, appScope) }`), `SnippleApplication.kt` (touch `services.platforms` in `onCreate` so the first fetch starts at app start).
- Test: `$T/item/LibraryViewModelTest.kt`, `$T/item/FiltersTest.kt`, `$T/item/ThumbTest.kt`, `$T/platform/PlatformsRepositoryTest.kt`, `$T/platform/PlatformIconsTest.kt`; add `roundTrips_platforms` to `$T/api/ContractJsonTest.kt`.

**Interfaces**
```kotlin
data class Filters(val platforms: Set<String> = emptySet(), val author: String? = null, val collectionId: String? = null,
                   val from: Instant? = null, val to: Instant? = null, val statuses: Set<ItemStatus> = emptySet()) {
    fun toQuery(): List<Pair<String, String>>   // field order above; platform/status repeated in set iteration order; Instant.toString()
    fun withDates(first: LocalDate?, last: LocalDate?, zone: ZoneId): Filters   // from = first.atStartOfDay(zone); to = last.plusDays(1).atStartOfDay(zone) − 1 ms
}
@Serializable data class TranscribeResult(val queued: Int, val skipped: Int)
@Serializable data class BulkRequest(@SerialName("item_ids") val itemIds: List<String>, val action: String /* archive|restore|remind|move */,
                                     val days: Int? = null, @SerialName("collection_id") val collectionId: String? = null)
@Serializable data class BulkResult(val done: Int, @SerialName("reminder_ids") val reminderIds: List<String>)
class ItemsApi {
    suspend fun list(filters: Filters, cursor: String?, limit: Int = 30): ItemPage      // GET /v1/items, query = filters.toQuery() + cursor + limit
    suspend fun transcribe(ids: List<String>): TranscribeResult                         // POST /v1/items/transcribe {"item_ids":[…]}
    suspend fun bulk(request: BulkRequest): BulkResult                                  // POST /v1/items/bulk
}
@Serializable data class PlatformInfo(val slug: String, val name: String, @SerialName("icon_url") val iconUrl: String)
class PlatformsRepository(api: PlatformsApi, preferences: DataStore<Preferences>, config: StateFlow<ServerConfig?>, scope: CoroutineScope) {
    val platforms: StateFlow<List<PlatformInfo>>   // DataStore key "platforms" (JSON list); refetched on every distinct non-null config
    fun info(slug: String): PlatformInfo           // unknown → PlatformInfo(slug, slug, "")
}
object PlatformIcons { @DrawableRes fun of(slug: String): Int }   // built-in slugs → bundled drawable, else ic_platform_generic
sealed interface Thumb { data object None; data class Plain(val url: String); data class Blurred(val url: String); data object Hidden // placeholder + "Sensitive"
    companion object { fun of(card: ItemCard, revealed: Boolean, sdkInt: Int): Thumb } }   // pure Kotlin, no android.*
@Serializable data class ItemRoute(val id: String)
sealed interface LibraryMessage { data class Transcribed(val queued: Int, val skipped: Int); data class Deleted(val count: Int); data object Failed }
data class LibraryState(val items: List<ItemCard> = emptyList(), val nextCursor: String? = null, val loading: Boolean = false,
                        val filters: Filters = Filters(), val selected: Set<String> = emptySet(), val revealed: Set<String> = emptySet(),
                        val message: LibraryMessage? = null) {
    val canTranscribe get() = selected.size in 1..100
    val canDelete get() = selected.size in 1..200
}
class LibraryViewModel(items: ItemsApi) : ViewModel() {   // browse only; search lives on Find (`FindViewModel`, L4A-06b)
    val state: StateFlow<LibraryState>
    fun setFilters(f: Filters); fun loadMore(); fun refresh()
    fun toggleSelected(id: String); fun toggleRevealed(id: String); fun clearSelection()
    fun transcribeSelected(); fun deleteSelected()   // deleteSelected runs after the dialog's "Delete"
}
@Composable fun FilterSheet(filters: Filters, showStatuses: Boolean, onApply: (Filters) -> Unit, onDismiss: () -> Unit) // Library true, Find false
```
Filter chips: App (one per `PlatformInfo` in `listPlatforms` order), Date (a date-range picker → `withDates(…, ZoneId.systemDefault())`), Creator (text field → `author`), and on Library only "Waiting" (`over_quota`) and "Couldn't fetch" (`blocked`). Card: platform icon + `PlatformInfo.name`, then `author.name` or `author.handle`; "Original deleted" (Caption style, `textSecondary`) on the meta line when `sourceGoneAt != null`. Thumbnail: `AsyncImage(model = card.thumbnail_url, placeholder = ic_platform_generic, error = ic_platform_generic)`; null URL → the same (signed CDN URLs expire). Sensitive: `Thumb.of` gives `Blurred` (`Modifier.blur(24.dp)`) on API 31+, and `Hidden` below 31, where `Modifier.blur` does nothing; tapping toggles `revealed`. `card.kind` is not shown. Long-press starts selection; the bar offers Transcribe (disabled unless `canTranscribe`), Move to folder (L4A-09 wires it), Delete (disabled unless `canDelete`). Delete dialog: title "Delete {n} saves?", body "They'll be removed from your Library and search.", buttons "Delete" (`danger` colour plus the word) and "Cancel". Snackbars: `Transcribed` → "{queued} queued to transcribe · {skipped} skipped"; `Deleted` → "{count} saves deleted"; `Failed` → "Couldn't do that. Try again in a minute."

- [ ] Step 1: Tests:
  - `ThumbTest`: `sensitive` false → `Plain(url)`; `sensitive` true, not revealed → `Blurred(url)` at SDK 31 and `Hidden` at SDK 30; revealed → `Plain(url)`; null `thumbnail_url` → `None` either way.
  - `FiltersTest`: `query` (platforms {"instagram", "tiktok"}, author `chef` → `[("platform","instagram"),("platform","tiktok"),("author","chef")]`); `statusQuery` (statuses {OVER_QUOTA} → `[("status","over_quota")]`); `fromInstant` (`from = 2026-12-01T00:00:00Z` → `("from","2026-12-01T00:00:00Z")`); `withDatesLocalDay` (`withDates(2026-12-01, 2026-12-01, ZoneId.of("Asia/Kolkata"))` → `from == Instant.parse("2026-11-30T18:30:00Z")`, `to == Instant.parse("2026-12-01T18:29:59.999Z")`, and `toQuery()` has `("to","2026-12-01T18:29:59.999Z")`).
  - `PlatformsRepositoryTest`: `fetchesAndCaches` (config emits → `platforms.value.size` equals the fixture count, DataStore holds it); `refetchesOnServerChange` (config emits a second, different config → 2 `GET /v1/platforms`); `cachedWhenOffline` (server down → cached list still served); `unknownSlugName` (`info("my-forum").name == "my-forum"`). `PlatformIconsTest` (`of("instagram") == R.drawable.ic_platform_instagram`, `of("web") == R.drawable.ic_platform_web`, `of("bluesky") == R.drawable.ic_platform_generic`).
  - `LibraryViewModelTest`: `browsesOnStart` (path `/v1/items?limit=30`); `loadMoreUsesCursor` (`next_cursor: "c2"` → second path `/v1/items?cursor=c2&limit=30`; a page without `next_cursor` → `loadMore()` sends nothing); `filteredPath` (`setFilters(Filters(platforms = setOf("instagram"), statuses = setOf(BLOCKED)))` → `/v1/items?platform=instagram&status=blocked&limit=30`); `transcribeSelected` (2 ids → body `{"item_ids":["a","b"]}`, response `{"queued":1,"skipped":1}` → `state.message == Transcribed(1, 1)`, selection empty); `transcribeOver100Disabled` (101 selected → `state.canTranscribe == false`, `transcribeSelected()` sends nothing); `deleteSelectedArchives` (ids a, b → body `{"item_ids":["a","b"],"action":"archive"}`, response `{"done":2,"reminder_ids":[]}` → a and b gone from `state.items`, `state.message == Deleted(2)`); `deleteOver200Disabled` (201 selected → `canDelete == false`, no request).
  - `ContractJsonTest.roundTrips_platforms` (`platforms.json` decodes to `List<PlatformInfo>` and re-encodes equal).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*LibraryViewModel*' --tests '*FiltersTest*' --tests '*ThumbTest*' --tests '*PlatformsRepository*' --tests '*PlatformIcons*' --tests '*ContractJsonTest*'` → FAIL.
- [ ] Step 3: Implement; `@Preview`s of `LibraryScreen` with fixture cards in every status, one with `source_gone_at` set, one `sensitive`.
- [ ] Step 4: Same command → PASS.

**Done when:** the Step 2 command passes and the previews render all eight statuses.
