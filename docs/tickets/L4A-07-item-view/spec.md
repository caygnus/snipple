---
id: L4A-07
title: "Item view"
lane: lane-4a-android
size_h: 2.25
waits_for: [L4A-06a]
blocks: [L4A-08, L4A-09, L4A-10]
features: [F05, F06, F07, F08, F13, F14, F15]
---

# L4A-07: Item view

## Why

One screen shows everything Snipple knows about a save (summary, transcript, recipe or places, related saves) and what to do with it. It must show untrusted text safely and never load third-party images that leak the user's IP.

## What it must do

- On entry: `openItem` once, then `getItem`. While `deepening` or status is queued, fetching or processing, poll `getItem` every 3 s, at most 40 times.
- Related cards show only when status is `ready` and `related` is not empty; they use the list's `Thumb` rule.
- Sections as plain `Text` (collapsible when long): title, meta line (subtype · community · site_name), "Sensitive" label, summary, `summary_original` with its language, author name and handle, `published_at`, key points, structured info, note, post text, link card, quoted post and reply, "From the page" (`source_summary`), transcript, on-screen text, page text, folders, related cards.
- Never load `avatar_url` or `image_url`. Product and tool `url` values show as text, not links.
- Link card and quote blocks open their `url` through `Links.open`, only for `http`/`https`.
- Actions: Open original, Move to folder, Remind (1, 3, 7, 30 days), Delete (confirm, then back with a snackbar).
- Note: over 5,000 characters → no request, `noteTooLong`.
- Banners: Working "Reading this post…"; OverQuota "Waiting: you've reached this month's limit" + Upgrade; Blocked "{platform name} didn't let us fetch this; the text you shared is kept" + `error`; NeedsRetry/Failed "Couldn't read this post. Share it again to retry."
- When `source_gone_at` is set: "The original was deleted. Snipple kept it." under the quote card, and a small badge on Library cards.
- Previews: ready with a recipe, a link card and a quote, sensitive, blocked, over_quota.

## Gives

- `ItemBanner.of(item, billingEnabled)`, `ItemViewModel` (`state`, `saveNote`, `remind`, `delete`, `refresh`).
- `SourceBlocks` (`meta`, `card`, `quotes`), `LinkRow`, `QuoteBlock`; `Links.isWeb` test.
- `ItemsApi.get`, `open`, `delete`.
- `ItemScreen`, `StructuredView`, `SourceBlocksView`, `NoteEditor`, `RemindSheet`.

## Uses

- `Thumb`, `ItemCardView`, `ItemRoute`, `PlatformsRepository` from L4A-06a; `Item`, `ItemDetail`, `ItemsApi.updateNote` and `ResurfaceApi.createReminder` from L4A-02; `ServerConfig` from L4A-03; `Links` from L4A-01.
- The Move to folder sheet from L4A-09.

## Out of scope

- Reminder list and digest: L4A-10. Folders screens: L4A-09. Ask: L4A-08.

## Done when

the Step 2 command passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" (untrusted content, tappable links).
- `docs/architecture.md`: "Processing pipeline (`process_item`)", "Resurfacing", "Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)"; decisions 45, 48.
- `docs/plans/README.md`: D43, D46, D48.
- `docs/brand/journeys.md` (Item in "Page map" → "Android"), `docs/brand/colour.md`, `docs/brand/type.md`.
