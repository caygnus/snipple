---
id: L4B-05b
title: "Search page, URL state and filters"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-05a]
blocks: [L4B-13, L4B-14, L4B-15]
features: [F09, F10]
split_from: L4B-05
---

# L4B-05b: Search page, URL state and filters

## Why

On desktop, people find a save by describing what they half remember, or browse everything they saved, narrowed by platform, author, tag and date. The search lives in the URL, so a search can be reloaded, bookmarked and shared with yourself.

## What it must do

- `search-page.svelte` is Find: what `/` shows a signed-in visitor. This ticket builds the page, not a route; the one route at `/` (landing signed out, Find signed in, decision 51) is L4B-15's. All search state is in the URL: `q`, `mode`, `platform` (repeated), `author`, `tag`, `from`, `to` (dates as `YYYY-MM-DD`).
- `parseSearch` drops unknown modes, platform values that fail `PLATFORM_SLUG`, empty strings and bad dates; unknown but valid slugs are kept; `q` is cut to 500 characters.
- `searchHref` writes the state back with a stable key order and round-trips with `parseSearch`.
- `emptyKind` picks the empty state: `no_saves` only when `q` and every filter are empty, else `no_results`.
- `toFilterQuery` turns `from` into local midnight and `to` into 23:59:59.999, both as ISO strings.
- Search box (design-language.md page rule 1, voice.md): an `<h1>` "What do you remember?" above a `<form role="search">` holding an `<input type="search" name="q" maxlength="500">` with the placeholder "Type what you remember" and a "Search" button. Enter or the button submits: `goto(searchHref({ ...state, q }))`. No search while typing. Filter and mode changes call `goto(searchHref(...), { keepFocus: true, noScroll: true })` at once.
- `q` not empty: `search` with `limit: 30` and the filters. `search` has no cursor (A-03), so a search shows at most 30 results and no "Show more", on purpose. `q` empty: `listItems` with the same filters, 30 a page, a "Show more" button using `next_cursor`.
- Mode select: "Default" (no param), "Exact words" (`keyword`), "Meaning" (`embedding`), "Words + meaning" (`hybrid`), "Best match (slower)" (`rerank`). voice.md rule 4 says not to name AI, so the `rerank` label says what it does.
- When `fell_back_to_keyword`: info alert "Matched on words only: meaning search is unavailable right now."
- Filters: one checkbox per `listPlatforms` entry (icon and name), plus any slug in the URL the list lacks (shown by slug); author ("Name or @handle"), tag, from and to dates. No collections filter.
- Empty states, copy from docs/brand/voice.md "Empty states":
  - no saves (`q` empty, no filters, and the first `listItems` page is empty): heading "Nothing here yet", text "Share a reel to Snipple, or bring in the saves you already have.", a "Bring in my saves" link to `/import` (voice.md's "How to share" button is left out: web has no share page);
  - no results (any other empty answer: `q` set, or any filter set): heading "Nothing matches that yet", text "Try another detail: a place, a dish, something someone said."

## Gives

- `modules/search/lib/params.ts`: `SearchState`, `parseSearch`, `searchHref`, `toFilterQuery`, `emptyKind`.
- `modules/search/search-page.svelte` (prop `rt: Runtime`) and `components/filters.svelte`. No route: L4B-15's `routes/+page.svelte` renders it.

## Uses

- `item-row.svelte` and `platform-badge.svelte` from L4B-05a.
- `getRuntime`, `unwrap`, `PLATFORM_SLUG`, `platformsQuery` from L4B-03.
- `search`, `listItems` from Lane 1 (L1-07a, L1-09); `listPlatforms` from L2-10; `SearchMode` type from A-03.
- `Alert`, `inputVariants`, `Button` from L5-11.

## Out of scope

- The row itself and its status copy: L4B-05a.
- Item detail: L4B-06.
- The route at `/`, the session check and the signed-out landing: L4B-15.
- Ask, collections and folders on web (D21).
- The `search_submit` and `filter_change` taps: L4B-14.

## Done when

`bun run --cwd apps/web test -- params && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Search", "Web app (`apps/web`, SvelteKit)"; decisions 21, 34.
- [docs/plans/README.md](../../plans/README.md): D21.
- [docs/brand/voice.md](../../brand/voice.md) "Empty states"; [docs/brand/design-language.md](../../brand/design-language.md) "Page rules"; [docs/brand/journeys.md](../../brand/journeys.md) "Web (`snipple.caygnus.com`)".
