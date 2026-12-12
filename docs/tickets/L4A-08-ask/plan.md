# L4A-08: Ask Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ask

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-08: Ask

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-07, L4A-06b · Blocks: L4A-14, L4A-16, L4C-03 · Parallel with: L4A-09, L4A-10 · Size: 0.75 h · Features: F11, F10

**Files** Create `$P/ask/AskApi.kt` (`AskRequest`, `AskFilters`, `AskResponse`, `Citation`), `$P/ask/AskViewModel.kt` (`AskState`), `$P/ask/AskOffer.kt`, `$P/ask/ui/AskAnswer.kt` (a block at the top of Find's results; no screen, no route); modify `$P/find/ui/FindScreen.kt` (the "Ask your saves" row above results when `AskOffer.isQuestion(query)`, then `AskAnswer` when `askState` has an answer, fallback, over-quota or error), `$P/home/ui/HomeScreen.kt` (creates the `AskViewModel` beside `FindViewModel`; Upgrade → `navController.navigate(HomeRoute(tab = HomeTab.YOU))`). Test: `$T/ask/AskViewModelTest.kt`, `$T/ask/AskOfferTest.kt`; add `roundTrips_ask_response` to `$T/api/ContractJsonTest.kt`.

**Interfaces**
```kotlin
@Serializable data class AskFilters(val platforms: List<String>? = null, val author: String? = null, @SerialName("collection_id") val collectionId: String? = null,
                                    val from: Instant? = null, val to: Instant? = null) {   // Instants through Timestamps.kt
    companion object { fun of(f: Filters): AskFilters? }   // drops statuses; empty platforms → null; all null → null (filters omitted)
}
@Serializable data class AskRequest(val question: String, val filters: AskFilters? = null)
@Serializable data class Citation(val n: Int, val item: ItemCard)
@Serializable data class AskResponse(val answer: String, val citations: List<Citation>, @SerialName("fallback_results") val fallbackResults: List<ItemCard>,
                                     @SerialName("fell_back") val fellBack: Boolean, @SerialName("over_quota") val overQuota: Boolean)
class AskApi(api: ApiClient) { suspend fun ask(request: AskRequest): AskResponse }   // POST /v1/ask
data class OverQuota(val upgrade: Boolean)
data class AskState(val loading: Boolean = false, val answer: String? = null, val citations: List<Citation> = emptyList(),
                    val fallback: List<ItemCard> = emptyList(), val overQuota: OverQuota? = null, val unavailable: Boolean = false, val failed: Boolean = false)
class AskViewModel(ask: AskApi, config: StateFlow<ServerConfig?>) : ViewModel() {   // L4A-14 appends `track: (AnalyticsEvent) -> Unit = Analytics::track`
    val state: StateFlow<AskState>
    fun ask(question: String, filters: Filters)   // trims; blank → nothing sent
    fun clear()                                    // FindScreen calls it when the query changes
}
object AskOffer { fun isQuestion(q: String): Boolean }
```
`AskOffer.isQuestion(q)`: trimmed length 1..500, and ends with `?` or its first word, lower-cased, is one of `which`, `what`, `where`, `when`, `who`, `how`, `why`, `can`, `did`, `do`, `does`, `is`, `are`. The answer is plain `Text`; `[n]` markers stay as typed by the model. Below it, the citations as numbered `ItemCardView`s built from `citations[].item` (tap → `ItemRoute(item.id)`). `fell_back` → "Couldn't write an answer; these saves match best" over `fallback_results`. `over_quota` → `OverQuota(upgrade = config.billingEnabled)`: "You've used this month's questions" + Upgrade button when `upgrade`. 501 → `unavailable`: "Ask isn't available on this server". 429 or any other error → `failed`: "Couldn't write an answer. Try again in a minute."

- [ ] Step 1: Tests: `sendsQuestion` (body `{"question":"that pasta reel"}`; with `Filters(platforms = setOf("instagram"))` → `{"question":"that pasta reel","filters":{"platforms":["instagram"]}}`; with `Filters(statuses = setOf(BLOCKED))` only → no `filters` key); `citationsInOrder` (`ask_response.json` → `state.citations.map { it.n } == [1, 2]`, item ids from the fixture); `fellBack` (fixture with `fell_back: true` and 2 `fallback_results` → `state.fallback.size == 2`); `overQuota` (`over_quota: true`, billing on → `state.overQuota == OverQuota(upgrade = true)`; billing off → `OverQuota(false)`); `notImplemented` (501 → `state.unavailable`); `rateLimited` (429 → `state.failed`); `emptyQuestionNotSent` (`"  "` → 0 requests). `AskOfferTest`: `"which goa cafés are open late?"` → true; `"Where did I see that pasta"` → true; `"pasta station"` → false; `"  "` → false; `"why " + "a".repeat(500)` → false. `ContractJsonTest.roundTrips_ask_response`.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*AskViewModel*' --tests '*AskOffer*' --tests '*ContractJsonTest*'` → FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Ask is a mode of Find (D47, `docs/brand/journeys.md`, approved 2026-12-13):** no separate screen, route or tab. When the query is a question, Find offers "Ask your saves" above the results (J6); tapping it sends the query to `ask` and the answer shows above the cited saves in the same results list.

**Done when:** `./gradlew testDebugUnitTest --tests '*AskViewModel*' --tests '*AskOffer*' --tests '*ContractJsonTest*'` passes.
