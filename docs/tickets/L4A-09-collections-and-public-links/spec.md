---
id: L4A-09
title: "Collections and public links"
lane: lane-4c-android-features
size_h: 1.75
waits_for: [L4A-07]
blocks: [L4A-16, L4C-01, L4C-02, L4C-03]
features: [F17]
---

# L4A-09: Collections and public links

## Why

People group saves and send a list to friends ("my Goa list"). This ticket builds Folders (the API's `collections`), adding and removing saves, and publishing a folder as a public link: the share loop.

## What it must do

- The screen is titled "Folders"; the app says "Folders", never "collections". The API keeps `collections`.
- Entry: a "Folders" button in Library's top bar opens `CollectionsRoute` (journeys: Folder is reached from Library).
- List, create, rename and delete folders; a name already taken (409) shows "You already have a folder with that name".
- Delete asks first: "Delete "{name}"?", body "The saves stay in your Library.", buttons "Delete" and "Cancel".
- A folder's items load through `listItems?collection_id=`, 30 a page.
- Add items: `POST /v1/collections/<id>/items` with `{"item_ids":[...]}`; remove one: `DELETE /v1/collections/<id>/items/<item_id>`.
- Folders with `origin = auto` show a small "Auto" label.
- `AddToCollectionSheet` is a picker: it lists folders plus a "New folder" field and returns the chosen folder id; callers decide what to send. Wired here into Library's selection bar ("Move to folder" → `addItems`) and the item view ("Move to folder" → `addItems`, then the item reloads).
- The item view's folder rows (read-only names from L4A-07) gain "Remove": `removeItem`, then the item reloads; the server never auto-files it back (D46).
- Publish first shows what becomes public: "Anyone with the link sees each save's title, summary, your note and the link. Never captions, transcripts or thumbnails." with "Publish" and "Cancel"; only "Publish" sends the request.
- A published folder shows `public_url` with Copy and Share (`Links.copy`, `Links.share`). Unpublish clears it.
- The "Auto-file new saves into folders" switch is L4A-13a's.

## Gives

- `CollectionsApi` (`list`, `create`, `rename`, `delete`, `addItems`, `removeItem`, `publish`, `unpublish`), `Collection`, `CollectionOrigin`.
- `CollectionsViewModel`, `CollectionsState`, `CollectionsRoute`, `CollectionRoute(id)`, `CollectionsScreen`, `CollectionScreen`.
- `AddToCollectionSheet(state, onPick, onCreate, onDismiss)`, used by L4A-06a's selection bar and L4A-07's item view (both wired here) and by L4C-01.
- `ContractJsonTest.roundTrips_collection`.

## Uses

- `ItemsApi.list` with `Filters.collectionId`, `ItemCardView`, `LibraryScreen` from L4A-06a.
- `ItemScreen`, `ItemViewModel.refresh()` from L4A-07; `collection.json` fixture from L4A-02; `Links` from L4A-01.

## Out of scope

- The public web page `/c/<slug>`: Lane 6 (L6-03) and Lane 4b.
- Folder outcomes (shopping list, map): L4C-02. Auto-filing itself: the server (Lane 1). The `auto_file` switch: L4A-13a. The `collection_published` analytics call: L4A-14.

## Done when

`./gradlew testDebugUnitTest --tests '*CollectionsViewModel*' --tests '*ContractJsonTest*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md).
- `docs/architecture.md`: "Folders and auto-filing"; decision 47. `docs/product.md` §4 (what a public page shows).
- `docs/plans/README.md`: D46.
- `docs/brand/journeys.md` (J8; Folder in "Page map" → "Android"), `docs/brand/voice.md` ("Words"), `docs/brand/colour.md`.
