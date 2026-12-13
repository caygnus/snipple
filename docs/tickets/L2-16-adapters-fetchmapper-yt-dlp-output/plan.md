# L2-16: Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-16: Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`)
Depends on: A-GATE · Blocks: L2-13a · Parallel with: L2-01…L2-12 · Size: 2 h · Features: F02

yt-dlp's keys mean different things per extractor (research `post-shapes-instagram-tiktok-x.md` §5 items 8-9), so the mapping is platform knowledge and lives in each adapter, never in `pkg/fetch` or `internal/`.

**Files** Create `server/pkg/sources/{instagram,tiktok,youtube,x,reddit,linkedin}/{fetchmap.go,fetchmap_test.go}` and `testdata/ytdlp/*.json`, hand-made from the yt-dlp `_TESTS` examples quoted in the two `post-shapes-*` research files, plus a carousel and a captions case.

**Interfaces:**
- `MapFetch(base sources.SavedPost, entries []json.RawMessage) (sources.SavedPost, error)`: the `sources.FetchMapper` capability (contract change 5).
  - `base` is what the worker already knows: the item's `url`, `platform` and `external_id`, plus the page fields when the page was read (L2-13a).
  - `entries` are `FetchResponse.Entries` in display order (empty on the page path).
  - The result is one `SavedPost` for the whole post: a carousel, gallery or multi-video post is never split into several (savedpost-shape rule 5). Post-level fields (`text`, `author`, `published_at`, `title`, `tags` and the rest of the table) come from the first entry, since every entry of a carousel repeats them; only `media[]` reads every entry.
  - With empty `entries` (the page path), every adapter returns `base` unchanged, except linkedin, whose row below applies.
- Common rules:
  - Decode with `json.Decoder.UseNumber()`; every id is written as a string.
  - `published_at` from `timestamp` (unix seconds, UTC).
  - `title` only where the platform has one (YouTube `title`, Reddit `alt_title`). Never yt-dlp's made-up titles: `Video by x`, `Post by x`, `Name - text`, or the 72-character cut of the caption (rule 4).
  - `media[]`, ≤20, in entry order. `kind` is `video` when the entry's `vcodec` is set and not `none`, else `image` when it has a `thumbnail`. `url` is the entry's `webpage_url` for a video and its `thumbnail` for an image. `id` = the entry `id`; also `duration`, `width`, `height` and `thumbnail_url` = `thumbnail`.
  - `tags` from the caption on Instagram and TikTok only, where the caption is the only hashtag source: regex `#([\p{L}\p{M}\p{N}_]+)` (marks included, so Devanagari tags stay whole), without `#`, deduped, ≤50. The regex is one line in each of the two adapters.
- Per adapter:

| Adapter | `author` id / name / handle / url | `text` | `kind`, `subtype` | Other fields |
|---|---|---|---|---|
| instagram | `uploader_id` / `uploader` / `channel` / `https://www.instagram.com/<channel>/` | `description` | one video entry → `video`; one image → `image`; several → `post`, subtype `carousel` | — |
| tiktok | `uploader_id` / `channel` / `uploader` / `uploader_url` (the flip: on TikTok `uploader` is the handle) | `description` | `video`; an entry with no video stream (`vcodec` absent, empty or `none`: a slideshow reached through `/video/`) → `image`, subtype `slideshow`, no `media` | `track`, `artists`, `album` → `extra.music`, never `media` (rule 6) |
| youtube | `channel_id` / `channel` / `uploader_id` (the `@handle`) / `uploader_url` | `description` | `video`; subtype `short` when `media_type` is `short`, `live` when `media_type` is `livestream` or `live_status` is `is_live`, `is_upcoming`, `was_live` or `post_live` | `title`; `tags`; `sensitive` = `age_limit` ≥ 18; `captions[]` and `language` (below) |
| x | `channel_id` / `uploader` / `uploader_id` / `uploader_url` | `description` | `post` | `tags` (yt-dlp `tags`); `sensitive` = `age_limit` ≥ 18; a retweet: yt-dlp already returns the original, and when `base.ExternalID` is set and differs from its `display_id`, the handle in `base.URL`'s path goes to `extra.reposted_by` `{handle}` (rule 5) |
| reddit | — / — / `uploader` / — | `description` | `post`, subtype `video` | `title` = `alt_title` (the full title), else `title`; `community` = `channel_id` (the subreddit); `sensitive` = `age_limit` ≥ 18. For a comment (`base.ExternalID` starts `t1_`) yt-dlp extracted the parent post, so every field this row maps goes into `in_reply_to` (a `PostRef`): `url` = the entry's `webpage_url`, `kind` `post`, `subtype` `video`, `title`, `text`, `author.handle`, `community`, `published_at`, `sensitive` and `media`; the comment's own fields stay empty for L7-12 (`MetadataSource`, was L2-09, D45) |
| linkedin | page path only | — | `post` | clears `base.Title` (LinkedIn's `og:title` is decorated) and `base.Language` (`<html lang>` is the viewer's UI locale) |

- YouTube `captions[]`, ≤10: the `<lang>-orig` automatic track first (`auto: true`, `language` = `<lang>`), then the uploader's `subtitles` tracks (`auto: false`), the one in the `-orig` language first. Each `url` is the track's `vtt` URL. `language` = the `-orig` language. L2-13c fetches `captions[0]` before anything is transcribed.
- Known gaps, not worked around (research):
  - yt-dlp returns no TikTok slideshow images and drops X photos; both stay out of `media`.
  - X text has its newlines flattened, and long posts may be cut: yt-dlp reads neither `note_tweet` (alias `note_post`) nor `referenced_tweets` (alias `referenced_posts`), so X quotes and replies stay empty here. A `SavedPost` from a transformer reading X API v2 carries them (savedpost-shape rule 2).
- Known limit (state it in the PR): an X retweet keeps the retweet's canonical URL and `external_id`, so it doesn't dedupe against a save of the original. Upgrade by re-keying through L2-13a's merge path if that shows up.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestInstagramMapReel` (the yt-dlp `Chunk8-jurw` example): `author {id: "25025320", name: "Instagram", handle: "instagram"}`; `title ""`, not `Video by instagram`; `kind "video"`; `published_at 2022-08-26T15:53:51Z`; `media[0].duration 5.016`.
  - `TestInstagramMapCarousel` (3 entries: image, video, image, each repeating the caption `Poha #breakfast #पोहा`): one post, `kind "post"`, `subtype "carousel"`, media kinds `[image, video, image]` in that order, `text` once (`Poha #breakfast #पोहा`, from the first entry), `author` from the first entry, `tags ["breakfast", "पोहा"]`.
  - `TestMapNoEntries`: each of instagram, tiktok, youtube, x and reddit given `base {url, platform, external_id, title: "t", language: "hi"}` and no entries → `base` unchanged.
  - `TestTikTokMapNameHandleFlip` (the `7253412088251534594` slideshow example): `author {id: "6582536342634676230", name: "лампочка(!)", handle: "hara_yoimiya"}`; `title ""`; `kind "image"`, `subtype "slideshow"`, no `media` (the fixture has `"vcodec": "none"`; the same with `vcodec` removed); `extra.music {track: "watching the stars", artists: ["Øneheart"], album: "watching the stars"}`; `tags` contains `"переписка"`.
  - `TestYouTubeMap` (the Big Buck Bunny example plus `automatic_captions` with `en-orig` and `subtitles` with `de` and `en`): `title "Big Buck Bunny"`; `author {id: "UCSMOQeBJ2RAnuFungnQOxLg", name: "Blender", handle: "@BlenderOfficial"}`; 16 `tags`; `language "en"`; `captions` = `en-orig` (auto), `en`, `de`. `media_type "short"` → subtype `short`; `live_status "was_live"` → `live`; `age_limit 18` → `sensitive`.
  - `TestXMap` (the `665052190608723968` example): `author {id: "20106852", handle: "starwars"}`, `title ""`, `tags ["TV", "StarWars", "TheForceAwakens"]`, `published_at 2015-11-13T06:22:52Z`, no `extra.reposted_by` when `base.external_id` is `665052190608723968`. With `base {url: "https://x.com/fan/status/1", external_id: "1"}` → `extra.reposted_by {handle: "fan"}`.
  - `TestRedditMap`: a 90-character `alt_title` wins over the 72-character `title`; `community "videos"`. With `base.external_id "t1_def"` → empty `text`, `title` and `community`, and `in_reply_to` has the 90-character `title`, `community "videos"`, `author.handle` and `url` = the entry's `webpage_url`.
  - `TestLinkedInMapClearsTitle`: `base {title: "Post | Jane | 12 comments", language: "en-US", summary: "s"}` → `title ""`, `language ""`, `summary "s"`, `kind "post"`.
  - `TestMapIDsStayStrings`: a tiktok entry whose `uploader_id` is the JSON number `6582536342634676230` → `author.id == "6582536342634676230"`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... -run 'Map' -count=1` → `ok`.
