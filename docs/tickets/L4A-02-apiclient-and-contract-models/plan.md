# L4A-02: ApiClient and contract models Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** ApiClient and contract models

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-02: ApiClient and contract models

Depends on: L4A-01 · Blocks: L4A-03, L4A-04a, L4A-06a, L4C-01, L4C-02 · Parallel with: L4A-05 · Size: 1.75 h · Features: —

**Files**
- Create `$P/api/ApiClient.kt` (← Runable `api/RpcClient.kt`: same `call` shape, `Dispatchers.IO`, error-body decoding; REST methods instead of RPC), `$P/api/ApiError.kt`, `$P/api/ApiJson.kt` (← Runable `stream` `AppJson`), `$P/api/Timestamps.kt` (← copy), `$P/item/ItemsApi.kt` (types `Author{id?, name?, handle?, url?, avatar_url?}` (`id` a `String`: TikTok and X ids are 19 digits), `ItemStatus`, `Depth`, `ItemCard` (`platform: String`, `kind: String?`, `author: Author?`, `sensitive: Boolean`, `opened_at: Instant?` (D51), `source_gone_at: Instant?`), `LinkCard{url, title?, description?, image_url?}`, `PostRef` (only the fields the app shows: `url`, `platform?`, `kind?`, `title?`, `text?`, `author: Author?`; the rest is ignored), `Item` (adds `external_id`, `published_at`, `extra: JsonObject?`, and the D43 source fields `subtype?`, `source_summary?`, `source_tags: List<String>`, `community?`, `site_name?`, `edited_at?`, `text_partial: Boolean`, `card: LinkCard?`, `quote: PostRef?`, `in_reply_to: PostRef?`), `ItemDetail`, `Structured`, `CreateItemRequest` (only the `SavedPost` fields Android sends, `url` and `text`, then `source`, `thumbnail_url`, `note`, `collection_id`; all but `url` nullable), `CreateItemResponse`, `ItemPage`; `class ItemsApi(api: ApiClient)` with `updateNote` only, other methods in later tickets), `$P/resurface/ResurfaceApi.kt` (`Reminder`, `CreateReminderRequest{item_id, days?, due_at?}`, `ResurfaceApi.createReminder`; L4A-10 adds the rest). `updateNote` and `createReminder` are written here, not in L4A-07, so L4A-04c's chips have them without waiting for the item view.
- Test: `$T/api/ApiClientTest.kt`, `$T/api/ContractJsonTest.kt`, fixtures `apps/android/app/src/test/resources/contract/{platforms,item_card,item_detail,create_item_response,item_page,search_response,ask_response,me,server_config,import,collection,reminder,digest,telegram_link_code,url_response,error_429,error_422}.json` (written by hand from `api/openapi.yaml`, every optional field present in at least one file).

**Interfaces** Produces:
```kotlin
class ApiError(val status: Int, val code: String?, message: String) : Exception(message)
class ItemsApi(api: ApiClient) { suspend fun updateNote(id: String, note: String): ItemCard }          // PATCH /v1/items/{id} {"note": note}
class ResurfaceApi(api: ApiClient) { suspend fun createReminder(itemId: String, days: Int? = null, dueAt: Instant? = null): Reminder } // POST /v1/reminders, exactly one of days / due_at
class ApiClient(http: Lazy<OkHttpClient>, private val baseUrl: suspend () -> HttpUrl, private val token: suspend () -> String?, private val refresh: suspend () -> String?) {
    suspend inline fun <reified O> get(path: String, query: List<Pair<String, String>> = emptyList()): O
    suspend inline fun <reified I, reified O> post(path: String, body: I): O
    suspend inline fun <reified I, reified O> patch(path: String, body: I): O
    suspend fun delete(path: String, query: List<Pair<String, String>> = emptyList())
    suspend fun <T> send(path: String, build: Request.Builder.(HttpUrl) -> Unit, read: (Response) -> T): T // multipart, streams
}
```
`path` must start with `/v1/` (`require`). On 401 it calls `refresh()` once and retries once with the new token; a second 401 throws. 204 and empty bodies decode to `Unit`.

- [ ] Step 1: Tests (MockWebServer):
  - `addsBearer`: `token = { "t1" }` → recorded header `Authorization: Bearer t1`.
  - `refusesAbsoluteUrls`: `get<Unit>("https://cdn.example.com/x")` throws `IllegalArgumentException`, 0 requests recorded.
  - `retriesOnceAfter401`: responses 401, 200 `{}`; `refresh = { "t2" }` → 2 requests, the second with `Bearer t2`. With 401, 401 → `ApiError(status = 401)` and exactly 2 requests.
  - `decodesErrorBody`: 429 with `error_429.json` → `ApiError(429, "too_many_requests", "…")`.
  - `nonJsonError`: 502 `text/html` → `ApiError(502, code = null, message = "Request failed with status 502")`.
  - `thumbnailClientHasNoInterceptors`: `AppServices.network.interceptors.isEmpty()` (built with a plain `OkHttpClient()` as Runable's).
  - `ContractJsonTest.roundTrips_<fixture>` for every fixture: decode to its type, encode, `ApiJson.parseToJsonElement` equal to the input.
  - `unknownPlatformKept`: `item_card.json` with `"platform": "bluesky"` decodes to `platform == "bluesky"`; `item_detail.json` keeps `extra` as a `JsonObject` through the round trip.
  - `unknownFieldIgnored`: `item_card.json` plus `"new_field": 1` decodes.
  - `cardDatesDecode`: `item_card.json` with `"opened_at": null` and `"source_gone_at": "2026-12-10T08:00:00Z"` → `openedAt == null`, `sourceGoneAt == Instant.parse("2026-12-10T08:00:00Z")`; with `"opened_at": "2026-12-12T07:30:00Z"` → that `Instant`; `item_detail.json` keeps both through `Item`. (Round-trip fixtures give `opened_at` a time: `explicitNulls = false` drops a null on encode.)
  - `reminderRequestOneOf`: `CreateReminderRequest(itemId = "i1", days = 7)` encodes exactly `{"item_id":"i1","days":7}`; with `dueAt = Instant.parse("2026-12-19T04:30:00Z")` instead → `{"item_id":"i1","due_at":"2026-12-19T04:30:00Z"}`.
  - `sourceFieldsDecode`: `item_detail.json` with `card`, `quote`, `in_reply_to`, `source_tags`, `sensitive: true` and `author.id "6582536342634676230"` decodes, and `author.id` equals that string exactly.
  - `requestOmitsNulls`: `CreateItemRequest(url = "https://x.com/i/status/1", source = "app")` encodes exactly `{"url":"https://x.com/i/status/1","source":"app"}`.
  - `instantParses`: `"2026-12-13T09:00:00Z"` → `Instant.parse` value.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ApiClientTest*' --tests '*ContractJsonTest*'` → FAIL.
- [ ] Step 3: Implement. Enums `ItemStatus`, `Depth`, `SearchMode` (closed sets in A-03) are Kotlin enums; `platform` is a `String`; they are with `@SerialName` per value.
- [ ] Step 4: Same command → PASS.

**Done when:** `./gradlew testDebugUnitTest --tests '*ApiClientTest*' --tests '*ContractJsonTest*'` → `BUILD SUCCESSFUL`, 15+ tests.
