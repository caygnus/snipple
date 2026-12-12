---
id: L4A-06a
title: "Library: browse, filters, \"transcribe these\""
lane: lane-4c-android-features
size_h: 2.0
waits_for: [L4A-02]
blocks: [L4A-06b, L4A-07, L4A-12, L4C-01, L4C-03]
features: [F10, F05]
split_from: L4A-06
---

# L4A-06a: Library: browse, filters, "transcribe these"

## Why

Library is the second door: browse everything you saved, narrow it with filters, and pick many saves to transcribe, move or delete. This part also builds the card and thumbnail every other list reuses.

## What it must do

- Browse with `listItems`, 30 a page, following `next_cursor`; no cursor means no more requests.
- Query order is fixed so tests can match paths: the `Filters` fields in declaration order (`platform` repeated, `author`, `collection_id`, `from`, `to`, `status` repeated; L4C-01 appends `opened`, `sort`), then `cursor`, then `limit`. Instants are written with `Instant.toString()`.
- Filter chips (`docs/brand/journeys.md` J5 names): App (one per platform in `listPlatforms` order), Date, Creator (`author`: name or handle, matched by the server), and Library-only status chips "Waiting" (`over_quota`) and "Couldn't fetch" (`blocked`). There is no topic chip: the contract has no tag list, so `Filters` has no `tag`.
- Date: `from` = the device's local start of the first day; `to` = the local end of the last day (23:59:59.999), through `Filters.withDates`.
- Platforms are free-text slugs. Names come from `listPlatforms`, cached in DataStore, fetched whenever `ServerConnection.config` emits a new non-null config (app start and server change); the cache is still served offline. An unknown slug shows the slug as its name.
- Icons: bundled drawables for instagram, tiktok, youtube, linkedin, x, reddit, web; any other slug gets `ic_platform_generic`; `icon_url` is not loaded (D38).
- Card: platform icon + platform name, then `author.name` or `author.handle`. `card.kind` is not shown. When `source_gone_at` is set, a small "Original deleted" label sits on the card's meta line (D48; the item view's own line is L4A-07's).
- Thumbnail: `AsyncImage` with `ic_platform_generic` as placeholder and error; a null URL shows the same.
- A `sensitive` card is blurred with a "Sensitive" label until tapped: `Blurred` (24 dp blur) on API 31+, `Hidden` (placeholder, nothing loaded) below 31. Revealed state lives in the view model, not saved.
- Long-press starts selection. The bar offers Transcribe (disabled above 100), Move to folder (wired by L4A-09), Delete (disabled above 200). Transcribe sends `{"item_ids":[...]}` and shows the queued and skipped counts.
- Delete asks first: dialog "Delete {n} saves?", body "They'll be removed from your Library and search.", buttons "Delete" and "Cancel". Confirm sends `bulkItems` `{"item_ids":[...],"action":"archive"}`, removes the rows and shows "{n} saves deleted".
- `@Preview`s of `LibraryScreen` with fixture cards in all eight statuses.
- User-facing text says "Folders", not "collections".

## Gives

- `Filters` (`toQuery()`, `withDates`), `ItemsApi.list(filters, cursor, limit = 30)`, `ItemsApi.transcribe(ids)`, `ItemsApi.bulk(request)` with `BulkRequest` and `BulkResult` (L4C-01 uses `bulk`), `TranscribeResult`.
- `PlatformsApi` (`PlatformInfo`, `listPlatforms`), `PlatformsRepository` (`platforms`, `info`), `PlatformIcons.of`, `AppServices.platforms`.
- `Thumb` (`None`, `Plain`, `Blurred`, `Hidden`, `Thumb.of(card, revealed, sdkInt)`), `ItemCardView`, `Thumbnail`, `FilterSheet(filters, showStatuses, onApply)`.
- `LibraryViewModel(items)` with `state: StateFlow<LibraryState>`, `setFilters`, `loadMore`, `refresh`, `toggleSelected`, `toggleRevealed`, `clearSelection`, `transcribeSelected`, `deleteSelected`; `LibraryMessage`; `LibraryScreen`; `ItemRoute(id)`.
- `ContractJsonTest.roundTrips_platforms`.

## Uses

- `ApiClient`, `ItemCard` (`source_gone_at`), `ItemPage`, `ItemStatus`, fixtures (`platforms.json`, `item_page.json`) from L4A-02.
- `ServerConnection.config` and `AppServices` from L4A-03 / L4A-01.

## Out of scope

- Search, search modes and Find as home: L4A-06b (search lives on Find, not on Library; architecture decision 47 and `docs/brand/journeys.md`).
- The item screen: L4A-07. Folders and the Move to folder sheet: L4A-09 (it wires the selection bar's Move and the Library's "Folders" entry). Clean up and its Library menu item: L4C-01.

## Done when

the Step 2 command passes and the previews render all eight statuses.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md); Lane 4a "Global Constraints" (platforms).
- `docs/architecture.md`: "Platform-neutral data layer", "Search"; decisions 34, 40.
- `docs/plans/README.md`: D38, D48.
- `docs/brand/journeys.md` (Library in "Page map" → "Android"), `docs/brand/voice.md` ("Empty states"), `docs/brand/colour.md`, `docs/brand/type.md`.
