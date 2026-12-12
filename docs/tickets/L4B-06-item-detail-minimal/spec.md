---
id: L4B-06
title: "Item detail (minimal)"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-05a]
blocks: [L4B-13, L4B-14]
features: [F09]
---

# L4B-06: Item detail (minimal)

## Why

Clicking a search result opens one save: what it is, where it came from, and the person's own note. Opening it also asks the server to dig deeper into text-only imports, so the save gets better the first time someone looks at it.

## What it must do

- On mount, one `openItem` call (sets `opened_at`; deepens imported text-only items). It answers `{ item, deepening }` (A-03); `deepening` lives in that mutation's result (`open.data?.deepening`), not in `ItemDetail`.
- When `deepening` is true: info alert "Getting the transcript and on-screen text. This can take a minute." and `getItem` refetches every 5000 ms while status is `queued`, `fetching` or `processing`; otherwise it stops.
- Order follows docs/brand/design-language.md page rule 5 (the web item page has no quote card or transcript, so it starts at the header): header, then "Open original", then summary, then the link card and quoted posts, then the note.
- Header: title (or URL host), platform badge then `sourceMeta` (`subtype · community · site_name`), a "Sensitive" label when `sensitive` (no image is loaded, so nothing to blur), `authorLabel(author)` linked to `safeHref(author.url)`, saved date, the status line from L4B-05a. Then "Open original", then the summary.
- Link card as a text row (`linkCardView`): title, description and URL as text, linked to `safeHref(card.url)` in a new tab; `card.image_url` never loaded.
- Quoted post and the post it replies to as small indented blocks (`quoteViews`): label "Quoting" or "Replying to", `@handle`, plain text (the post's text, else its title), linked like "Open original".
- "Open original" opens `safeHref(url)` in a new tab (placed right after the header).
- Note editor: `<textarea maxlength="5000">`, Save calls `updateItem({ note })`, which returns an `ItemCard`; the `getItem` cache entry (an `ItemDetail`) becomes `{ ...old, ...card }`; errors as an error alert.
- 404: "This save doesn't exist or was deleted."
- No transcript, key points or related items on web v1.

## Gives

- `modules/item/lib/item.ts`: `itemRefetchInterval`, `sourceMeta`, `linkCardView`, `quoteViews`.
- `modules/item/item-page.svelte` and the route `routes/(app)/(shell)/items/[id]/+page.svelte`.

## Uses

- `platform-badge.svelte`, `formatDate` and the status-line copy from L4B-05a.
- `safeHref`, `authorLabel`, `unwrap`, `errorMessage` from L4B-03.
- `getItem`, `openItem`, `updateItem` from Lane 1 (L1-07a); `Item`, `ItemDetail` types from A-03.
- `Alert`, `Button` from L5-11.

## Out of scope

- Search and the row that links here: L4B-05a, L4B-05b.
- Bulk "transcribe these" (Android only, D21).
- The `open_original` and `note_save` taps: L4B-14.

## Done when

`bun run --cwd apps/web test -- item && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) (Review Focus 2)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Platform-neutral data layer", "Data model (schema `app`)", "Processing pipeline (`process_item`)"; decisions 13, 45.
- [docs/plans/README.md](../../plans/README.md): D21, D43.
- [docs/brand/design-language.md](../../brand/design-language.md) "Page rules"; [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
