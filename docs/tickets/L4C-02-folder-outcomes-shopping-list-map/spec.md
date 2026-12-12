---
id: L4C-02
title: "Folder outcomes (shopping list, map)"
lane: lane-4c-android-features
size_h: 2.0
waits_for: [L4A-02, L4A-09]
blocks: [L4C-03]
features: []
---

# L4C-02: Folder outcomes (shopping list, map)

## Why

People pay most for turning saves into something they can use. A folder of recipes becomes one shopping list, and a folder of places becomes a Google Maps route (architecture decision 48). It is a paid feature on hosted.

## What it must do

- Every folder screen shows "Shopping list" and "Open on map". The contract tells the app nothing about which folders hold recipes or places (`Collection` and `ItemCard` carry no structured kind), so both are always offered and an empty answer gets its own state.
- Both call `getFolderOutcome` (`GET /v1/collections/{id}/outcome?kind=shopping_list|map`).
- Shopping list: one row per item, "{name}" plus its quantities joined with ", " (none → the name alone), with a checkbox; checked names are kept on the phone per folder. Tapping a row opens its source save (`ItemRoute`) when `item_ids` has one id, else a sheet listing each source save as an `ItemCardView` (loaded with `ItemsApi.get`). "Copy" and "Share" send plain text.
- Map: the places in order ("{name}", then `address` on a second line); one button per URL in `maps_urls`: "Open in Google Maps" when there is one, "Open in Google Maps (1 of 3)" … when there are several, opened with `Links.open` (Android hands `https://www.google.com/maps/…` to the Maps app when installed, else the browser); "Copy list".
- Empty `items` → "No recipes in this folder yet." (shopping list) or "No places in this folder yet." (map).
- 402 `paid_feature` → "Shopping lists and maps are part of the paid plan." with Upgrade (→ `HomeRoute(tab = HomeTab.YOU)`), or a disabled "Paid plan coming soon" when `upgrade_enabled` is false (D34). No counts: the 402 body carries none.
- Outcome text comes from model output over saved posts: plain `Text` only, no links except `maps_urls`.
- The app says "Folders", not "collections".

## Gives

- `OutcomeKind`, `FolderOutcome`, `OutcomeItem`, `CollectionsApi.outcome(id, kind)`; `OutcomeRoute`, `OutcomeViewModel`, `OutcomeScreen`, `OutcomeText`. Nothing other tickets use.

## Uses

- `ApiClient`, `ApiError` from L4A-02; `ItemsApi.get` and `ItemRoute` (L4A-06a/L4A-07), `ItemCardView` from L4A-06a; `HomeRoute`/`HomeTab` from L4A-06b.
- The folder screen (`CollectionScreen`) and `CollectionsApi` from L4A-09; `Links` from L4A-01; `ServerConfig.upgrade_enabled` from L4A-03.
- `getFolderOutcome` from the A-03 contract, with the item shapes of L6-02b (`{name, quantities, item_ids}` and `{name, address, item_id}`); the server side is L6-02b, but this ticket codes against MockWebServer fixtures until C-01 brings the real server, like the other Android tickets (no cross-lane edge).

## Out of scope

- Building the list and the Maps links: the server (L6-02b). Checkout: L4A-13b.
- Counts on the paywall and hiding the buttons on folders without recipes or places: need a contract change (owner decision; see the lane doc).

## Done when

`./gradlew :app:testDebugUnitTest --tests '*Outcome*'` passes, and on staging a folder with 2 recipes gives one merged list and a folder with 3 places opens Google Maps with 3 stops.

## Read first

- Lane overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" (untrusted content, links) in [lane-4a-android.md](../../plans/lane-4a-android.md).
- `docs/architecture.md`: "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)", "Folders and auto-filing", "Billing and quotas (hosted only)"; decision 48.
- `docs/plans/phase-a-foundation.md` A-03 v1 additions (`getFolderOutcome`); `docs/tickets/L6-02b-folder-outcomes/spec.md` (item shapes); `docs/plans/README.md` D34, D48.
- `docs/brand/journeys.md` (Folder), `docs/brand/voice.md`, `docs/brand/colour.md`.
