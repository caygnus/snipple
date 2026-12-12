---
id: L4C-01
title: "Clean-up mode"
lane: lane-4c-android-features
size_h: 2.25
waits_for: [L4A-02, L4A-06a, L4A-06b, L4A-09, L4A-10]
blocks: [L4C-03]
features: []
---

# L4C-01: Clean-up mode

## Why

People sit on backlogs of hundreds or thousands of saves they never open. Clean-up mode lets them swipe through old, never-opened saves one at a time and archive, keep, remind or file each one, with every action undoable (architecture decision 48).

## What it must do

- Entry 1: Library's top-bar menu gains "Clean up" (opens `CleanupRoute`).
- Entry 2: a card on Find's home when the user has more than 50 saves older than 90 days that were never opened: once per app start, `listItems(to = now − 90 days, opened = false, limit = 51)` returns 51 items. Card: "50+ old saves you never opened" / "Go through them one at a time: archive, keep or file each." with "Clean up" and "Not now". "Not now" hides it for 30 days (DataStore `cleanup_offer_dismissed_at`).
- One card at a time, quote-card style: thumbnail placeholder, title, summary, saved date (`d MMMM yyyy`), platform name.
- Order: oldest never-opened first, found by the server (architecture decision 51): `listItems(opened=false, sort=oldest, limit=30)`, following `next_cursor`. A card whose `ItemCard.opened_at` is set (opened since the page loaded) is skipped.
- Swipe left: Archive. Swipe right: Keep (sends nothing). Buttons under the card: Remind (1 week), Move to folder (L4A-09's `AddToCollectionSheet` as a picker).
- Archive, Remind and Move each call L4A-06a's `ItemsApi.bulk` with one id (`archive`; `remind` with `days: 7`; `move` with `collection_id`). Keep sends nothing.
- Undo: a snackbar for 5 s after each action, and an Undo button under the card; both call the same `undo()`, which reverts the last of up to 20 stored actions: `bulk(restore)` after archive; `CollectionsApi.removeItem` after move; `deleteReminder` for each id in the `reminder_ids` that `bulk(remind)` returned (decision 51). Undoing a Keep only moves back one card. Undo also takes one off the progress counts.
- Progress line: "12 reviewed · 9 archived" (no total: `listItems` returns pages, not a count).
- Leaving keeps the position: DataStore `cleanup_page_cursor` (the cursor that loaded the current page, absent for the first) and `cleanup_last_id` (the last card acted on). Re-entering loads that page and starts after `cleanup_last_id` (from the page start if it is gone). A 4xx on the stored cursor clears both keys and starts from the first page. Reaching the end of the queue clears both and shows "You're all caught up".
- The app says "Folders", not "collections".

## Gives

- `cleanup/CleanupViewModel.kt`, `cleanup/ui/CleanupScreen.kt`, `CleanupRoute`, `CleanupOffer`; `Filters` gains `opened` and `oldestFirst` (query `opened=false`, `sort=oldest`). Nothing else other tickets use.

## Uses

- `ItemCard.opened_at` from L4A-02; `ItemsApi.list`, `ItemsApi.bulk`, `Filters`, `LibraryScreen` from L4A-06a; `FindScreen`, `HomeScreen` from L4A-06b.
- `AddToCollectionSheet`, `CollectionsViewModel` and `CollectionsApi.removeItem` from L4A-09; `ResurfaceApi.deleteReminder` from L4A-10.
- `bulkItems` (`POST /v1/items/bulk` → `{done, reminder_ids}`) and `listItems` `opened`/`sort` from the A-03 contract. Like the other Android tickets, this one codes against MockWebServer fixtures until C-01 brings the real server, so it has no edge to the server ticket (L1-07b).

## Out of scope

- The bulk endpoint: Lane 1. Folder screens: L4A-09. Item view: L4A-07.

## Done when

`./gradlew :app:testDebugUnitTest --tests '*Cleanup*'` passes, and on a phone against staging, archiving 3 items and undoing 3 leaves Library unchanged.

## Read first

- Lane overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" and **Tech Stack** ([lane-4a-android.md](../../plans/lane-4a-android.md)).
- `docs/architecture.md`: "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)"; decisions 37, 48, 51.
- `docs/plans/phase-a-foundation.md` A-03 v1 additions (`bulkItems`, `listItems` `opened`/`sort`); `docs/plans/README.md` D48.
- `docs/brand/journeys.md`, `docs/brand/voice.md`, `docs/brand/colour.md`, `docs/brand/type.md`.
