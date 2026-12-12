---
id: L4A-06b
title: "Find: search-first home and search modes"
lane: lane-4c-android-features
size_h: 1.5
waits_for: [L4A-06a]
blocks: [L4A-08, L4A-12, L4A-13a, L4C-01, L4C-03]
features: [F09, F10]
split_from: L4A-06
---

# L4A-06b: Find: search-first home and search modes

## Why

Finding is the product: the app opens on a question, "What do you remember?", and turns a half memory into the right save. This part adds search with its modes and makes Find the home screen (D47).

## What it must do

- Search lives on Find, not on Library. Typing is debounced 300 ms; a non-empty query calls `search`, one page of 50 (no cursor in the contract). An empty query sends nothing and shows Find's home.
- Query order: `q`, `mode` (only when set), the `Filters.toQuery()` params, `limit`. `mode = null` sends no `mode` (server default); the mode menu picks keyword, embedding, hybrid or rerank.
- Filters sit as chips under the search field (App, Date, Creator; J5) through L4A-06a's `FilterSheet(showStatuses = false)`. Find has no status chips, and `search` never sends `status`.
- `fell_back_to_keyword` shows "Showing word matches only".
- The app opens on Find (`HomeRoute()`, default tab FIND): title "What do you remember?", three example chips ("that pasta place reel", "the café with the swing in Goa", "a recipe with paneer"; tapping one sets the query), and recent finds.
- Recent finds: the last 5 distinct queries that returned at least one result, newest first, in DataStore key `recent_finds` (JSON list); tapping one sets the query.
- States and copy (`docs/brand/voice.md` "Empty states"): no saves (an empty first page from `listItems` with `limit=1` at start) → "Nothing here yet" / "Share a reel to Snipple, or bring in the saves you already have."; no results → "Nothing matches that yet" / "Try another detail: a place, a dish, something someone said."; typing, results, normal. The waiting-for-import card is added by L4A-12 and the Ask answer by L4A-08.
- Tabs are Find · Library · You (`HomeTab`); no Ask, Folders or More tab. You is an empty placeholder until L4A-13a fills it. Every in-app "Upgrade" navigates to `HomeRoute(tab = HomeTab.YOU)`.
- This ticket replaces L4A-01's empty `HomeRoute` with the tab host; when signed in, L4A-03's `StartDestination` returns `HomeRoute()`.
- User-facing text says "Folders", not "collections".

## Gives

- `SearchApi.search(q, mode, filters, limit = 50): SearchResponse` (`SearchMode`, `SearchResult`, `SearchResponse`); `SearchMode` lives here (not in L4A-02).
- `FindViewModel(search, items, recent)` with `state`, `setQuery`, `setMode`, `setFilters`; `RecentFinds`.
- `HomeRoute(tab)`, `HomeTab`, `HomeScreen` (the tab host) and `FindScreen` (search field, mode menu, filter chips, home, results).
- `ContractJsonTest.roundTrips_search_response`.

## Uses

- `LibraryScreen`, `Filters`, `ItemCardView`, `FilterSheet`, `ItemsApi.list` from L4A-06a.
- The `search_response.json` fixture from L4A-02; `AppServices.preferences` (DataStore) from L4A-01.

## Out of scope

- Browse, filters, cards and selection: L4A-06a.
- Ask as a mode of Find ("Ask your saves") and its answer: L4A-08. The waiting-for-import card: L4A-12 (it modifies `FindScreen`). The Clean-up card: L4C-01. You's content: L4A-13a/b.
- Example chips built from the user's own saves (journeys J5): needs a server source the contract does not have; v1 shows fixed examples.

## Done when

`./gradlew testDebugUnitTest --tests '*FindViewModel*' --tests '*ContractJsonTest*'` passes with `queryUsesSearch`, `fellBackShown`, `searchNeverSendsStatus`, `emptyQuerySendsNothing`, `recentFindsKept` and `noSavesState`.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md).
- `docs/architecture.md`: "Search"; decision 21.
- `docs/plans/README.md`: D47.
- `docs/brand/journeys.md` (J5; Find in "Page map" → "Android"), `docs/brand/voice.md` ("Empty states"), `docs/brand/colour.md`, `docs/brand/type.md`.
