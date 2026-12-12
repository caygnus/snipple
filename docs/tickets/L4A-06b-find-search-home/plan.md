# L4A-06b: Find: search-first home and search modes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Find: search-first home and search modes

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-06b: Find: search-first home and search modes

**Owner: Lane 4c (second Android developer, D48).**

Split from L4A-06 (part 2 of 2). Depends on: L4A-06a · Blocks: L4A-07, L4A-08, L4A-12, L4A-13a, L4C-01, L4C-03 · Parallel with: none · Size: 1.5 h · Features: F09, F10

**Files**
- Create `$P/search/SearchApi.kt` (`SearchMode`, `SearchResult`, `SearchResponse`), `$P/home/HomeRoute.kt` (`HomeRoute`, `HomeTab`; tabs as Runable `home/HomeTab.kt`), `$P/home/ui/HomeScreen.kt` (bottom tabs Find · Library · You; You shows an empty `Box` until L4A-13a), `$P/find/FindViewModel.kt` (`FindState`), `$P/find/RecentFinds.kt`, `$P/find/ui/FindScreen.kt` (search field on top, mode menu, filter chips under the field, home, results as `ItemCardView`s).
- Modify `MainActivity.kt` (the `NavHost` destination `composable<HomeRoute>` renders `HomeScreen(tab)`, replacing L4A-01's empty `HomeRoute`), `res/values/strings.xml`. `LibraryScreen` and `LibraryViewModel` stay browse only.
- Test: `$T/find/FindViewModelTest.kt`; add `roundTrips_search_response` to `$T/api/ContractJsonTest.kt`.

**Interfaces**
```kotlin
@Serializable enum class SearchMode { @SerialName("keyword") KEYWORD, @SerialName("embedding") EMBEDDING, @SerialName("hybrid") HYBRID, @SerialName("rerank") RERANK }
@Serializable data class SearchResult(val item: ItemCard, val score: Double)
@Serializable data class SearchResponse(val results: List<SearchResult>, @SerialName("mode_used") val modeUsed: SearchMode, @SerialName("fell_back_to_keyword") val fellBackToKeyword: Boolean)
class SearchApi(api: ApiClient) { suspend fun search(q: String, mode: SearchMode?, filters: Filters, limit: Int = 50): SearchResponse } // query q, mode?, filters.toQuery() minus status, limit
@Serializable data class HomeRoute(val tab: HomeTab = HomeTab.FIND)
enum class HomeTab { FIND, LIBRARY, YOU }
class RecentFinds(preferences: DataStore<Preferences>) { val queries: Flow<List<String>>; suspend fun add(q: String) } // key "recent_finds", distinct, newest first, cap 5
data class FindState(val query: String = "", val mode: SearchMode? = null, val filters: Filters = Filters(), val results: List<SearchResult> = emptyList(),
                     val fellBack: Boolean = false, val loading: Boolean = false, val noResults: Boolean = false,
                     val noSaves: Boolean = false, val recent: List<String> = emptyList(), val failed: Boolean = false)
class FindViewModel(search: SearchApi, items: ItemsApi, recent: RecentFinds) : ViewModel() {   // L4A-14 appends `track: (AnalyticsEvent) -> Unit = Analytics::track`
    val state: StateFlow<FindState>   // at start: one listItems(Filters(), null, limit = 1); empty → noSaves
    fun setQuery(q: String); fun setMode(mode: SearchMode?); fun setFilters(f: Filters)
}
```
Query typing is debounced 300 ms; an empty (blank) query sends nothing, clears `results` and shows Find's home; otherwise `search` (one page of 50). A response with at least one result calls `recent.add(query.trim())`; zero results → `noResults`. Status chips are Library's only: `search` drops `status` from `filters.toQuery()` (A-03: search covers every status), and `FindScreen` opens `FilterSheet(showStatuses = false)`. `fell_back_to_keyword` shows "Showing word matches only". Home copy (`strings.xml`): title "What do you remember?"; example chips "that pasta place reel", "the café with the swing in Goa", "a recipe with paneer"; recent finds under the heading "Recent"; `noSaves` → "Nothing here yet" / "Share a reel to Snipple, or bring in the saves you already have."; `noResults` → "Nothing matches that yet" / "Try another detail: a place, a dish, something someone said."; `failed` → "Couldn't search right now. Try again in a minute."

- [ ] Step 1: Tests in `FindViewModelTest` (MockWebServer, `runTest`, in-memory DataStore):
  - `queryUsesSearch`: `setQuery("pasta")`, `setMode(RERANK)`, advance 300 ms → path `/v1/search?q=pasta&mode=rerank&limit=50`.
  - `fellBackShown`: `fell_back_to_keyword: true` → `state.fellBack`.
  - `searchNeverSendsStatus`: `setFilters` with statuses {OVER_QUOTA} and platforms {"instagram"}, query `pasta` → path `/v1/search?q=pasta&platform=instagram&limit=50`.
  - `emptyQuerySendsNothing`: `setQuery("")` after `"pasta"`, advance 300 ms → no further request, `state.results` empty.
  - `recentFindsKept`: queries `pasta` (2 results), `goa` (0 results), `pasta` again → `state.recent == ["pasta"]`; six distinct successful queries → `state.recent.size == 5`, newest first.
  - `noSavesState`: start-up `GET /v1/items?limit=1` answers `{"items":[]}` → `state.noSaves`.
  - `ContractJsonTest.roundTrips_search_response`.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*FindViewModel*' --tests '*ContractJsonTest*'` → FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Same command → PASS.

**Find is home (D47, `docs/brand/journeys.md`, approved 2026-12-13):** the app opens on **Find** (search-first). Tabs are **Find · Library · You** (no Ask, Folders or More tab); Library (L4A-06a) is the second tab; You is filled by L4A-13a/b. Find states: no saves, waiting for an import (card from L4A-12), normal, typing, results, no results, Ask answer (L4A-08).

**Done when:** `./gradlew testDebugUnitTest --tests '*FindViewModel*' --tests '*ContractJsonTest*'` passes with `queryUsesSearch`, `fellBackShown`, `searchNeverSendsStatus`, `emptyQuerySendsNothing`, `recentFindsKept` and `noSavesState`.
