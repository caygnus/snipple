---
id: L2-16
title: "Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`)"
lane: lane-2-fetcher-import
size_h: 2.0
waits_for: [A-GATE]
blocks: [L2-13a]
features: [F02]
---

# L2-16: Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`)

## Why

yt-dlp's fields mean different things on each platform: on Instagram `uploader` is the display name, on TikTok it is the handle, and yt-dlp makes up titles. If this mapping is wrong, every item from that platform is silently wrong. This ticket puts the mapping in each adapter, so the user sees the right author, caption, title and tags after a fetch.

## What it must do

- Each adapter (instagram, tiktok, youtube, x, reddit, linkedin) implements `MapFetch(base, entries)`, returning one `SavedPost` for the whole post; a carousel or gallery is never split. `text`, `author` and the other post-level fields come from the first entry (entries repeat the caption).
- With no entries (the page path), every adapter returns `base` unchanged, except linkedin, which clears `title` and `language` and sets `kind` `post`.
- Decode with `UseNumber()`; every id is written as a string.
- `published_at` from `timestamp` (unix seconds, UTC).
- `title` only where the platform has one (YouTube `title`, Reddit `alt_title`); never yt-dlp's made-up titles (`Video by x`, `Post by x`, `Name - text`, a 72-character caption cut).
- `media[]`, ≤20, in entry order, with `kind` video or image, `url`, `id`, `duration`, `width`, `height`, `thumbnail_url`.
- Tags from the caption on Instagram and TikTok only, regex `#([\p{L}\p{M}\p{N}_]+)`, deduped, ≤50.
- Per-adapter author, text, kind/subtype and extra fields exactly as the plan's table: the TikTok name/handle flip, TikTok music in `extra.music`, YouTube `short`/`live` subtypes, `sensitive` from `age_limit` ≥ 18, X `extra.reposted_by`, Reddit `community` and comment parents in `in_reply_to` (every post-level field the Reddit row fills, moved there), LinkedIn clearing `title` and `language`.
- YouTube `captions[]`, ≤10: the `-orig` automatic track first, then the uploader's tracks; `language` = the `-orig` language.
- Known gaps (TikTok slideshow images, X photos, X long text and quotes) are left as is.
- Fixtures are hand-made from the yt-dlp `_TESTS` examples in the research files.

## Gives

- `MapFetch(base sources.SavedPost, entries []json.RawMessage) (sources.SavedPost, error)`: the `sources.FetchMapper` capability on instagram, tiktok, youtube, x, reddit and linkedin.

## Uses

- `SavedPost` and the `FetchMapper` interface from A-08 (lane contract change 5).
- The shape of `FetchResponse.Entries` agreed in L2-01 (tests use fixtures only, so no code wait).

## Out of scope

- Producing the entries (yt-dlp runner): L2-03.
- Calling `MapFetch` and writing the result: L2-13a. Fetching caption text: L2-13c.
- Reddit comment fields and other `MetadataSource` lookups: L7-12.

## Done when

`cd server && go test ./pkg/sources/... -run 'Map' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Platform-neutral data layer", "Blocks and layers"; decisions 34 and 45.
- `docs/research/post-shapes-instagram-tiktok-x.md` §5, `post-shapes-youtube-reddit-linkedin-web.md`, `savedpost-shape.md` rules 2, 4, 5, 6.
