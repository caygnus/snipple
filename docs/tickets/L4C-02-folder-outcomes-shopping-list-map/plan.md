# L4C-02: Folder outcomes (shopping list, map) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Folder outcomes (shopping list, map)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket), plus the Lane 4c line in [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md) "Global Constraints".

---

### L4C-02: Folder outcomes (shopping list, map)

Depends on: L4A-02, L4A-09 · Blocks: L4C-03 · Size: 2 h · Features: folder outcomes (D48, paid)

**Files**
- Create: `$P/collection/OutcomeViewModel.kt` (`OutcomeState`, `Paywall`), `$P/collection/OutcomeText.kt`, `$P/collection/OutcomeRoute.kt`, `$P/collection/ui/OutcomeScreen.kt`.
- Modify: `$P/collection/CollectionsApi.kt` (`OutcomeKind`, `FolderOutcome`, `OutcomeItem`, `outcome`), `$P/collection/ui/CollectionScreen.kt` ("Shopping list" and "Open on map" buttons → `OutcomeRoute`), `MainActivity.kt` (`composable<OutcomeRoute>`).
- Test: `$T/collection/OutcomeViewModelTest.kt`, `$T/collection/OutcomeTextTest.kt`; fixtures `contract/outcome_shopping_list.json` (`{"kind":"shopping_list","items":[{"name":"onion","quantities":["2","1 cup"],"item_ids":["i1","i2"]},{"name":"salt","quantities":[],"item_ids":["i1"]}],"maps_urls":[]}`), `contract/outcome_map.json` (3 places, `maps_urls` with 3 URLs), `contract/error_402.json` (`{"code":"paid_feature","message":"…"}`).

**Interfaces**
```kotlin
@Serializable enum class OutcomeKind { @SerialName("shopping_list") SHOPPING_LIST, @SerialName("map") MAP }
@Serializable data class OutcomeItem(val name: String, val quantities: List<String> = emptyList(), @SerialName("item_ids") val itemIds: List<String> = emptyList(),
                                     val address: String? = null, @SerialName("item_id") val itemId: String? = null)   // shopping: name, quantities, item_ids; map: name, address, item_id
@Serializable data class FolderOutcome(val kind: OutcomeKind, val items: List<OutcomeItem>, @SerialName("maps_urls") val mapsUrls: List<String> = emptyList())
class CollectionsApi { suspend fun outcome(id: String, kind: OutcomeKind): FolderOutcome }   // GET /v1/collections/{id}/outcome?kind=shopping_list|map
@Serializable data class OutcomeRoute(val collectionId: String, val kind: OutcomeKind)
enum class Paywall { UPGRADE, COMING_SOON }
data class OutcomeState(val loading: Boolean = false, val outcome: FolderOutcome? = null, val empty: Boolean = false, val paywall: Paywall? = null,
                        val failed: Boolean = false, val checked: Set<String> = emptySet())
class OutcomeViewModel(collectionId: String, kind: OutcomeKind, api: CollectionsApi, config: StateFlow<ServerConfig?>, preferences: DataStore<Preferences>) : ViewModel() {
    val state: StateFlow<OutcomeState>
    fun toggle(name: String)   // DataStore key "outcome_checked_<collectionId>" (a string set of names)
}
object OutcomeText {
    fun row(item: OutcomeItem): String                // "onion — 2, 1 cup"; no quantities → "salt"
    fun shoppingList(outcome: FolderOutcome): String  // one "- " + row(item) per line, in order
    fun places(outcome: FolderOutcome): String        // "1. Name, address" per line; null address → "1. Name"
    fun mapsLabels(count: Int): List<String>          // 1 → ["Open in Google Maps"]; 3 → ["Open in Google Maps (1 of 3)", "… (2 of 3)", "… (3 of 3)"]
}
```
402 `paid_feature` → `paywall = if (config.upgradeEnabled) UPGRADE else COMING_SOON`: "Shopping lists and maps are part of the paid plan." with "Upgrade" (→ `HomeRoute(tab = HomeTab.YOU)`) or the disabled "Paid plan coming soon". 200 with empty `items` → `empty`: "No recipes in this folder yet." / "No places in this folder yet.". Other errors → `failed`: "Couldn't build that. Try again in a minute.". Shopping rows: checkbox + `OutcomeText.row`; tap → `ItemRoute(itemIds[0])` when one id, else a bottom sheet of `ItemCardView`s from `ItemsApi.get(id)` per id. "Copy" (`Links.copy`) and "Share" (`Links.share`) send `OutcomeText.shoppingList`. Map: rows in order, then one button per `maps_urls` entry labelled by `mapsLabels(size)`, each `Links.open(url)`; "Copy list" sends `OutcomeText.places`. Every outcome string is plain `Text`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `OutcomeViewModelTest`: `requestPath` (`GET /v1/collections/c1/outcome?kind=shopping_list`); `shoppingRows` (`outcome_shopping_list.json` → 2 items, first `name == "onion"`, `quantities == ["2","1 cup"]`); `emptyShowsEmptyState` (`{"kind":"map","items":[],"maps_urls":[]}` → `state.empty`); `paidFeatureUpgrade` (402 `error_402.json`, `upgrade_enabled = true` → `paywall == UPGRADE`, `outcome == null`); `paidFeatureComingSoon` (`upgrade_enabled = false` → `paywall == COMING_SOON`); `threeMapsUrls` (`outcome_map.json` → `state.outcome.mapsUrls.size == 3`); `checkedKept` (`toggle("onion")`, then a new view model for `c1` → `"onion" in state.checked`; for `c2` → empty).
  - `OutcomeTextTest`: `row` (`"onion — 2, 1 cup"`, `"salt"`); `shoppingList` (`"- onion — 2, 1 cup\n- salt"`); `places` (`"1. Café Lila, Anjuna, Goa\n2. Pune Station"` for a second place with no address); `mapsLabels` (1 and 3 as above).
- [ ] Step 2: `./gradlew :app:testDebugUnitTest --tests '*Outcome*'` → FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `./gradlew :app:testDebugUnitTest --tests '*Outcome*'` passes, and on staging a folder with 2 recipes gives one merged list and a folder with 3 places opens Google Maps with 3 stops.
