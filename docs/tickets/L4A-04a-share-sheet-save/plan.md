# L4A-04a: Share sheet: save and first run (F03) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Share sheet: save and first run (F03)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-04a: Share sheet: save and first run (F03)

Split from L4A-04 (part 1 of 3). Depends on: L4A-02, L4A-05 (fixtures only; start without them) · Blocks: L4A-04b, L4A-04c, L4A-16 · Parallel with: L4A-03, L4A-06a · Size: 2.5 h · Features: F03

**Files**
- Create `$P/share/SharedText.kt`, `$P/share/ShareActivity.kt` (translucent, `excludeFromRecents`, `taskAffinity=""`, `ACTION_SEND` + `text/plain` filter; reads `EXTRA_TEXT` as Runable `chat/SharedContent.kt` does, text only), `$P/share/ShareViewModel.kt`, `$P/share/PendingShare.kt` (← Runable `link/PendingLinks.kt`: one pending share in DataStore), `$P/share/ui/ShareSheet.kt`; modify `item/ItemsApi.kt` (`create`), `AndroidManifest.xml`.
- Test: `$T/share/SharedTextTest.kt`, `$T/share/ShareViewModelTest.kt`.

**Interfaces**
```kotlin
data class SharedText(val url: String, val text: String?) { companion object { fun parse(text: String?): SharedText? } }
class ItemsApi(api: ApiClient) { suspend fun create(request: CreateItemRequest): CreateItemResponse /* … */ }
sealed interface ShareState { Saving; NoLink; TooLong; SignedOut; RateLimited; data class Saved(val duplicate: Boolean, val requeued: Boolean, val restored: Boolean, val status: ItemStatus, val itemId: String, val savedAt: Instant); data class Failed(val retrying: Boolean) }
```
Parse: the first match of `(?i)https?://[^\s<>"]+`; strip trailing `.,;:!?'"]}` and a trailing `)` unless the URL holds a `(`; `text` = the shared text with that match removed, runs of spaces/tabs collapsed to one, each line trimmed, 3+ newlines collapsed to 2, trimmed, empty → null, cut at 200,000 characters (`SavedPost.text` limit). `url.length > 2048` → `TooLong` without a request. Signed out → the share is kept in `PendingShare`, the sheet offers "Sign in to save", and the app saves it right after sign-in. The sheet closes itself 2.5 s after `Saved` unless touched. No required note or folder step on the sheet (D24, architecture decision 51).

Toast copy (in `strings.xml`), exact from `docs/brand/voice.md` "Share-sheet toast" and `docs/brand/journeys.md` J3 (architecture decision 51): new, `restored` or `requeued` → "Saved to Snipple" (the optional `Add a note` action is added by L4A-04c; D24 still holds: no required step); `duplicate` → "You saved this on 3 March" (`saved_at` as `d MMMM`, `Locale.ENGLISH`, device zone) with `Open` (→ `snipple://item/<id>`); status `over_quota` → "Saved. Full transcript when your plan resets, or upgrade" with `Upgrade` (opens the plan sheet) when `billing_enabled`, else "Saved. Full transcript when your plan resets."; no link in the share → "Snipple saves links; this share had none"; 429 or any other failure → "Couldn't save that one. Try again in a minute." with `Retry`; 400/422 → "That link can't be saved"; signed out → "Sign in to save". The offline line is L4A-04b's. `restored` (a deleted save brought back, decision 37) and `requeued` get the plain saved toast: the brand copy has no separate line for them.

- [ ] Step 1: Tests:
  - `SharedTextTest`: `urlOnly` (`https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz` → same URL, text null); `textThenUrl` (`"Check this out! #recipe https://vm.tiktok.com/ZMabc/"` → URL `https://vm.tiktok.com/ZMabc/`, text `"Check this out! #recipe"`); `trailingPunctuation` (`"see https://example.com/a."` → `https://example.com/a`); `parenthesesKept` (`https://en.wikipedia.org/wiki/Foo_(bar)`); `firstOfTwo` (`"a https://x.com/u/status/1 b https://y.com"` → URL `https://x.com/u/status/1`, text `"a b https://y.com"`); `upperCaseScheme` (`"HTTPS://Example.com/x"` matched); `noUrl` (`"just text"` → null); `nullText` → null; `textCut` (250,000-char text + URL → text length 200,000); `s2Fixtures` (reads every `share/s2_*.json` from test resources (L4A-05): exactly 7 files, and for each `SharedText.parse(extra_text) == SharedText(url, text)`).
  - `ShareViewModelTest` (MockWebServer, `runTest`): `savesWithSourceApp` (request body exactly `{"url":"https://vm.tiktok.com/ZMabc/","text":"Check this out! #recipe","source":"app"}`, 201 → `Saved(duplicate = false)`); `duplicate` (200, `duplicate: true`, card `saved_at` `2026-03-03T10:00:00Z` → `Saved(duplicate = true, savedAt = Instant.parse("2026-03-03T10:00:00Z"))`); `restored` (200, `restored: true` → `Saved(restored = true)`); `overQuota` (card status `over_quota` → `Saved(status = OVER_QUOTA)`); `rateLimited` (429 → `RateLimited`); `tooLongSkipsRequest` (2,049-char URL → `TooLong`, 0 requests); `signedOutKeepsShare` (token null → `SignedOut`, `PendingShare` holds the text, 0 requests).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*SharedText*' --tests '*ShareViewModel*'` → FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Same command → PASS.

**Start and Pin Snipple (D47, `docs/brand/journeys.md`, approved 2026-12-13):** after the first sign-in, Start offers two choices: "Bring in my saves" (opens Import, L4A-12) and "Save one post" (a 10-second demo of Share → Snipple). After the first successful save, Pin Snipple shows a short share-sheet animation with "Long-press Snipple, then Pin"; it is skippable and shown once (DataStore flag). Tests: Start shows once; Pin shows after the first save only.

**Done when:** the Step 2 command passes and, on a phone, sharing from Instagram shows the Snipple target and returns to Instagram after the sheet closes (save itself verified in L4A-16).
