---
id: L4B-05a
title: "Search result row"
lane: lane-4b-web
size_h: 1.25
waits_for: [L4B-03]
blocks: [L4B-05b, L4B-06, L4B-07, L4B-13, L4B-14]
features: [F09]
split_from: L4B-05
---

# L4B-05a: Search result row

## Why

Each save in search and browse shows as one row: thumbnail, title, platform, author, date, summary and status. Saved content comes from strangers, so the row must show it safely: text only, safe links, and no leaking images.

## What it must do

- `item-row.svelte` takes the item as its only prop.
- Thumbnail from `thumbView`: `src = safeHref(thumbnail_url)`, `referrerpolicy="no-referrer"`, `loading="lazy"`; on load error, the platform icon instead (signed CDN links expire).
- A `sensitive` save's thumbnail is blurred (`filter: blur(16px)`) under a "Sensitive" label until clicked; the revealed state stays local to the row.
- Shows `title ?? url host`, the platform badge, `authorLabel(author)` (linked to `safeHref(author.url)` when present), `formatDate(saved_at)`, the summary clamped to 2 lines, and tags.
- Status line when not `ready`, exactly:
  - `queued`, `fetching`, `processing`: "Processing…"
  - `over_quota`: "Waiting: monthly limit reached"
  - `blocked`: "Couldn't fetch the post; saved with its text"
  - `failed`: "Couldn't process"
  - `needs_retry`: "Will retry"
- The row links to `/items/<id>`; "Open original" opens `safeHref(url)` in a new tab.
- `platform-badge.svelte` shows the icon (`alt=""`, `referrerpolicy="no-referrer"`) or the generic `Link` icon, then the name.
- All text through `{}` interpolation; `author.avatar_url` is never loaded.

## Gives

- `modules/search/components/item-row.svelte`.
- `lib/components/platform-badge.svelte` (slug as prop).
- `modules/search/lib/thumb.ts`: `thumbView`.
- `lib/format.ts`: `formatDate`.
- The status-line copy above (L4B-06 reuses it).

## Uses

- `safeHref`, `platformsQuery`, `platformInfo`, `authorLabel` from L4B-03; `ItemCard` type from A-03.

## Out of scope

- The search page, URL state, mode select and filters: L4B-05b. The item detail page: L4B-06.

## Done when

`bun run --cwd apps/web test -- thumb && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) (Review Focus 2)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Data model (schema `app`)", "Platform-neutral data layer"; decisions 34, 45.
- [docs/plans/README.md](../../plans/README.md): D43.
- [docs/brand/design-language.md](../../brand/design-language.md) "Page rules"; [docs/brand/colour.md](../../brand/colour.md) "Tokens (Marker, the default theme)"; [docs/brand/type.md](../../brand/type.md) "Rules".
