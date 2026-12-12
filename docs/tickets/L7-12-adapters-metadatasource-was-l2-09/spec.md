---
id: L7-12
title: "Adapters' `MetadataSource` (was L2-09)"
lane: lane-7-billing
size_h: 2.0
waits_for: [A-GATE]
blocks: [L2-15, L7-09]
features: [F02]
---

# L7-12: Adapters' `MetadataSource` (was L2-09)

## Why

A saved YouTube, TikTok or Reddit link becomes searchable fastest when we read its title, text and author from the platform's own cheap, official source instead of fetching the page. This ticket adds those lookups (moved from Lane 2 by D45).

## What it must do

- Implement `MetadataSource.Lookup` for youtube, tiktok and reddit. The result holds only the posts found, enriched, matched to the input by `URL`; a missing post is gone or private. `sources.ErrNoMetadata` means "use the fetcher".
- **youtube:** the key is `youtube.Adapter`'s `apiKey` field, set by A-08's `youtube.New(apiKey)` (which `builtin.NewRegistry` calls with `cfg.YouTubeAPIKey`); ≤50 posts per call, one `videos?part=snippet&id=...&key=...` request. Fill `Title`, `Text`, `Author{ID, Name, URL}`, `PublishedAt`, `Tags`, `Language` (`defaultAudioLanguage`, else `defaultLanguage`), `Kind` `video`. No API key or 403 `quotaExceeded` → `ErrNoMetadata`.
- **tiktok:** one oEmbed request per post, `pace` apart (`var pace = time.Second`; tests set 0). `title` is the caption: it fills `Text` (never `Title`) and its hashtags fill `Tags`. Fill `Author` (handle from `author_url`), `Kind` `video`, `Media [{kind: video, url, thumbnail_url}]`. A 200 without `title` → `ErrNoMetadata`; a 4xx omits the post; 429 → error.
- **reddit:** `GET` the canonical `www.reddit.com` URL plus `.json`, UA `snipple/1`, `pace` apart; the path is built from the fullname, never pasted.
  - Post (`t3`): title, selftext, author, `Community`, dates, `Sensitive`, `Kind` `post`; link post → `Card`; video → `Media`; gallery → image `Media` in `gallery_data.items` order; crosspost → `Quote`.
  - Comment (`t1`): `Kind` `comment`, body, author, `InReplyTo` from the post.
  - 403 → `ErrNoMetadata`.
- **instagram:** no `MetadataSource` (tokenless oEmbed returns nothing useful since 2025-11).
- Base URLs are package variables for tests.
- Redirects to another host are refused on a copy of the caller's client (`c := *hc` with its own `CheckRedirect`; the caller's client is never changed); a refused redirect → `ErrNoMetadata`.
- Tests: `TestYouTubeLookup`, `TestYouTubeNoKey`, `TestYouTubeQuota`, `TestTikTokOEmbed`, `TestRedditLookup`, `TestRedditLookupRedirectRefused`.

## Gives

- `MetadataSource` implementations in `server/pkg/sources/{youtube,tiktok,reddit}/metadata.go`, used by Lane 2's `fetch_item` worker (L2-13b) from C-01.

## Uses

- `MetadataSource{ Lookup(ctx, hc *http.Client, posts []SavedPost) ([]SavedPost, error) }`, `SavedPost`, `sources.ErrNoMetadata` (a core addition), `youtube.Adapter` and `youtube.New(apiKey string)` (called by `builtin.NewRegistry`) from A-08.

## Out of scope

- Every other file in those adapter directories (matching, canonical URLs, export parsers): Lane 2.
- Calling `Lookup` and falling back to the fetcher: L2-13b.

## Done when

`cd server && go test ./pkg/sources/... -run 'Lookup|NoKey|Quota|OEmbed' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Platform-neutral data layer", "Import", "Blocks and layers" (Platform sources row); decisions 33, 34, 45.
- docs/plans/README.md: D43, D45.
- docs/research/post-shapes-instagram-tiktok-x.md §2.3 (TikTok oEmbed); docs/research/post-shapes-youtube-reddit-linkedin-web.md §2.2 (Reddit `.json`).
