---
id: L4A-04a
title: "Share sheet: save and first run (F03)"
lane: lane-4a-android
size_h: 2.5
waits_for: [L4A-02, L4A-05]
blocks: [L4A-04b, L4A-04c, L4A-16]
features: [F03]
split_from: L4A-04
---

# L4A-04a: Share sheet: save and first run (F03)

## Why

Saving from any app is the core loop: Share → Snipple, a quick "Saved to Snipple", and back to the app the person came from. This part builds that sheet and the first-run steps that teach it (Start and Pin Snipple).

## What it must do

- A translucent `ShareActivity` (`excludeFromRecents`, `taskAffinity=""`) takes `ACTION_SEND` `text/plain` only and reads `EXTRA_TEXT`.
- Parse: first match of `(?i)https?://[^\s<>"]+`; strip trailing `.,;:!?'"]}` and a trailing `)` unless the URL holds a `(`. `text` is the shared text minus that URL, spaces collapsed, lines trimmed, 3+ newlines cut to 2, empty → null, cut at 200,000 characters.
- `createItem` body is `url`, `text` and `source: "app"` only; no platform, title or author (D7).
- `url` over 2,048 characters → `TooLong`, no request.
- Signed out: keep the share in `PendingShare`, offer "Sign in to save", and save it right after sign-in.
- The sheet closes itself 2.5 s after `Saved` unless touched. No required note or folder step (D24, decision 51).
- Toast copy, exact from `docs/brand/voice.md` "Share-sheet toast" and `docs/brand/journeys.md` J3 (architecture decision 51): new, `restored` or `requeued` → "Saved to Snipple" (the optional `Add a note` action is added by L4A-04c; D24 still holds: no required step); `duplicate` → "You saved this on 3 March" (`saved_at` as `d MMMM`, `Locale.ENGLISH`, device zone) with `Open` (→ `snipple://item/<id>`); status `over_quota` → "Saved. Full transcript when your plan resets, or upgrade" with `Upgrade` (opens the plan sheet) when `billing_enabled`, else "Saved. Full transcript when your plan resets."; no link in the share → "Snipple saves links; this share had none"; 429 or any other failure → "Couldn't save that one. Try again in a minute." with `Retry`; 400/422 → "That link can't be saved"; signed out → "Sign in to save". The offline line is L4A-04b's.
- Start (after the first sign-in, shown once): "Bring in my saves" (opens Import) and "Save one post" (a 10-second demo of Share → Snipple).
- Pin Snipple (after the first successful save, once, skippable): a short share-sheet animation with "Long-press Snipple, then Pin" (DataStore flag).

## Gives

- `SharedText.parse(text: String?): SharedText?`.
- `ItemsApi.create(request: CreateItemRequest): CreateItemResponse`.
- `ShareState` (`Saving`, `NoLink`, `TooLong`, `SignedOut`, `RateLimited`, `Saved(duplicate, requeued, restored, status, itemId, savedAt)`, `Failed(retrying)`).
- `ShareActivity`, `ShareViewModel`, `PendingShare`, `ShareSheet`; Start and Pin Snipple screens.

## Uses

- `ApiClient`, `CreateItemRequest`, `CreateItemResponse`, fixtures from L4A-02.
- The S2 fixture files `src/test/resources/share/s2_*.json` from L4A-05 (start without them; `s2Fixtures` needs all 7).
- Sign-in from L4A-03 for the signed-out path; the Import screen from L4A-12 for "Bring in my saves".

## Out of scope

- The offline queue: L4A-04b. The "why I saved this" chips: L4A-04c.
- Checking the save against staging: L4A-16. Per-app S2 cases: L4A-05.

## Done when

the Step 2 command (`./gradlew testDebugUnitTest --tests '*SharedText*' --tests '*ShareViewModel*'`) passes, including `s2Fixtures` over L4A-05's 7 files, and, on a phone, sharing from Instagram shows the Snipple target and returns to Instagram after the sheet closes (save itself verified in L4A-16).

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" (Share) and "Review Focus" item 1 (shared text).
- `docs/architecture.md`: "Device-side capture", "Android app (`apps/android`, Kotlin + Jetpack Compose)"; decisions 27, 37.
- `docs/plans/README.md`: D7, D24, D47.
- `docs/brand/journeys.md` (J1, J3; Start, Pin Snipple, Share overlay), `docs/brand/voice.md` ("Share-sheet toast", "Onboarding (first screen)"), `docs/brand/colour.md`, `docs/brand/type.md`.
