# L4A-07: Item view Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Item view

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-07: Item view

Depends on: L4A-06a · Blocks: L4A-08, L4A-09, L4A-10 · Parallel with: L4A-12 · Size: 2.25 h · Features: F05, F06, F07, F08, F13, F14, F15

**Files** Create `$P/item/ItemViewModel.kt`, `$P/item/ItemBanner.kt`, `$P/item/SourceBlocks.kt`, `$P/item/ui/ItemScreen.kt`, `$P/item/ui/StructuredView.kt`, `$P/item/ui/SourceBlocksView.kt`, `$P/item/ui/NoteEditor.kt`, `$P/item/ui/RemindSheet.kt`; modify `item/ItemsApi.kt` (`get`, `open`, `delete`). Uses `ItemsApi.updateNote` and `ResurfaceApi.createReminder` from L4A-02. Test: `$T/item/ItemViewModelTest.kt`, `$T/item/ItemBannerTest.kt`, `$T/item/SourceBlocksTest.kt`.

**Interfaces**
```kotlin
sealed interface ItemBanner { Working; data class OverQuota(val upgrade: Boolean); data class Blocked(val platform: String, val reason: String?); Failed; NeedsRetry
    companion object { fun of(item: Item, billingEnabled: Boolean): ItemBanner? } }
class ItemViewModel(id: String, items: ItemsApi, resurface: ResurfaceApi, config: StateFlow<ServerConfig?>) : ViewModel() {
    val state: StateFlow<ItemState>  // item: ItemDetail?, banner, deepening, showRelated, noteTooLong, failed
    fun saveNote(note: String); fun remind(days: Int); fun delete(); fun refresh()
}
// pure Kotlin, no android.*: what the item screen shows from the D43 source fields
data class LinkRow(val title: String?, val description: String?, val url: String?)        // url null unless Links.isWeb; no image field
data class QuoteBlock(val label: String, val handle: String?, val text: String?, val url: String?) // label "Quoting" or "Replying to"; text = PostRef text, else title
object SourceBlocks { fun meta(item: Item): String?; fun card(item: Item): LinkRow?; fun quotes(item: Item): List<QuoteBlock> } // meta: subtype · community · site_name joined with " · "
```
On entry: `openItem` once, then `getItem`. While `deepening` or status in {queued, fetching, processing}, poll `getItem` every 3 s, at most 40 times. `showRelated = status == ready && related.isNotEmpty()`. Sections (plain `Text`, collapsible when long): title, `SourceBlocks.meta` as one line of plain metadata text under the platform name, a "Sensitive" label when `sensitive` (the item screen loads no image, so there is nothing to blur), summary, `summary_original` with its `language`, author (`name`, `handle` as text; `avatar_url` never loaded), `published_at`, key points, structured (recipe ingredients and steps, places, products, tools: names and text only; product and tool `url` values are model output and are shown as text, not links), note, post text (`caption`), the link card (`LinkRow`: title, description and URL as plain text, the row opens `url` through `Links.open`; `image_url` is not loaded), the quoted post and the post it replies to (`QuoteBlock`: a small indented block with the label, `@handle` and plain text, tappable to `url` like `item.url`), the source's own summary (`source_summary`, labelled "From the page"), transcript, on-screen text, page text, collections, related cards. Related cards use the list's `Thumb` rule, so a sensitive one is blurred there too. Actions: Open original (`Links.open(item.url)`), Move to folder (sheet from L4A-09), Remind (1, 3, 7, 30 days), Delete (confirm dialog, then back with a snackbar). Banner copy: Working "Reading this post…"; OverQuota "Waiting: you've reached this month's limit" + Upgrade; Blocked "{PlatformInfo.name} didn't let us fetch this; the text you shared is kept" + `error`; NeedsRetry/Failed "Couldn't read this post. Share it again to retry."

- [ ] Step 1: Tests:
  - `ItemBannerTest`: `over_quota` + billing on → `OverQuota(upgrade = true)`, billing off → `OverQuota(upgrade = false)`; `blocked` with `error = "login required"` → `Blocked("instagram", "login required")`; `failed` → `Failed`; `needs_retry` → `NeedsRetry`; `queued`/`fetching`/`processing` → `Working`; `ready` → null.
  - `ItemViewModelTest`: `opensThenLoads` (requests in order `POST /v1/items/<id>/open`, `GET /v1/items/<id>`); `pollsUntilReady` (getItem answers processing, processing, ready → 3 GETs then none after advancing 30 s); `relatedHiddenUntilReady` (processing with `related: []` → `showRelated == false`); `saveNote` (PATCH body `{"note":"hi"}`); `noteTooLong` (5,001 chars → no request, `noteTooLong == true`); `remindDays` (POST `/v1/reminders` body `{"item_id":"<id>","days":7}`); `deleteSignalsBack` (DELETE → `state.deleted == true`).
  - `SourceBlocksTest`: `card {url: "https://a.test/x", title: "T", description: "D", image_url: "https://cdn.test/i.jpg"}` → `LinkRow("T", "D", "https://a.test/x")` (no image anywhere in the result); a card URL `javascript:alert(1)` → `url == null`; `quote {url, text: "q", author: {handle: "h"}}` → `QuoteBlock("Quoting", "h", "q", url)`; `in_reply_to` with only `title` → its text is the title; `meta` of `subtype "short"`, `community "r/cooking"` → `"short · r/cooking"`, and of none → null.
  - `LinksTest.isWeb`: `https://x.com` true, `javascript:alert(1)` false, `intent://x` false, `file:///sdcard/x` false.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ItemViewModel*' --tests '*ItemBanner*' --tests '*SourceBlocks*' --tests '*LinksTest*'` → FAIL.
- [ ] Step 3: Implement; previews for ready (with recipe), ready with a link card and a quote, sensitive, blocked, over_quota.
- [ ] Step 4: Same command → PASS.

**"Original deleted" badge (D48, architecture decision 48):** when `source_gone_at` is set, the item view shows "The original was deleted. Snipple kept it." under the quote card, and Library cards show a small badge.

**Done when:** the Step 2 command passes.
