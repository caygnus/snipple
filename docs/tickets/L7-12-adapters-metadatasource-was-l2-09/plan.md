# L7-12: Adapters' `MetadataSource` (was L2-09) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Adapters' `MetadataSource` (was L2-09)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-12: Adapters' `MetadataSource` (was L2-09)
Depends on: A-GATE · Blocks: L2-15, L7-09 · Parallel with: L7-01…L7-11 · Size: 2.0 h · Features: F02

**Files** Create `server/pkg/sources/{youtube,tiktok,reddit}/{metadata.go,metadata_test.go}`.

**Interfaces** (A-08 `MetadataSource{ Lookup(ctx, hc *http.Client, posts []SavedPost) ([]SavedPost, error) }`):
- The result is the posts that were found, enriched, matched to the input by `URL`. A post missing from the result is gone or private.
- `sources.ErrNoMetadata` means "this source can't look up now; use the fetcher". Requested below as a core addition.
- **youtube:**
  - ≤50 posts per call. `GET https://www.googleapis.com/youtube/v3/videos?part=snippet&id=a,b,c&key=<key>`.
  - Fills `Title` from `snippet.title`, `Text` from `description`, `Author{ID: channelId, Name: channelTitle, URL: https://www.youtube.com/channel/<channelId>}`, `PublishedAt`, `Tags` from `snippet.tags`, `Language` from `defaultAudioLanguage`, else `defaultLanguage`, and `Kind` `video`.
  - The key: `Lookup` is a method on A-08's `youtube.Adapter`, which holds it in the unexported field `apiKey`, set by `youtube.New(apiKey string) *Adapter`; `builtin.NewRegistry(cfg sources.Config)` calls `youtube.New(cfg.YouTubeAPIKey)`. Tests (package `youtube`) build `New("test-key")` and `New("")`.
  - With no API key → `ErrNoMetadata`. 403 `quotaExceeded` → `ErrNoMetadata`.
- **tiktok:** one `GET https://www.tiktok.com/oembed?url=<post url>` per post, `pace` apart inside `Lookup` (`var pace = time.Second`, a package variable tests set to 0). oEmbed's `title` is the caption, never a title: it fills `Text`, and its hashtags (without `#`) fill `Tags`. Also `Author{Name: author_name, URL: author_url, Handle: the @handle in author_url's path}`, `Kind` `video`, and `Media [{kind: video, url: <post url>, thumbnail_url}]` (the thumbnail is the video's cover, not an image post). TikTok's 2026 oEmbed docs no longer show `title`, `author_name` or `thumbnail_url` (research §2.3; live behaviour unverified), so a 200 without `title` → `ErrNoMetadata` and the fetcher takes over. A 4xx omits the post; 429 → error.
- **reddit:** `GET` the canonical URL on `www.reddit.com` plus `.json` (`/comments/<id>.json`, or `/comments/<id>/_/<cid>.json` for a comment; `ExternalID` is now the fullname `t3_<id>` or `t1_<cid>`, A-08, so it is never pasted into the path) with UA `snipple/1`, `pace` apart (`var pace = time.Second`, tests set 0).
  - A post (`data[0]`, kind `t3`): `Title`, `Text` ← `selftext`, `Author{Handle: author, ID: author_fullname}`, `Community` ← `subreddit`, `PublishedAt` ← `created_utc`, `EditedAt` ← `edited` when it is a number, `Sensitive` ← `over_18`, `Kind` `post`. A link post (`!is_self` with `url_overridden_by_dest`) → `Card{url, title}`. `is_video` → `Media [{kind: video, url: post url, duration}]`. A gallery → image `Media` in `gallery_data.items` order (`media_metadata` is an unordered map), `url` = the unescaped `s.u`, `alt` = the item's `caption`. A crosspost → `Quote` from `crosspost_parent_list[0]` (`url` from its `permalink`, `title`, `text`, `author.handle`, `community`).
  - A comment (`t1_`, the first child of `data[1]`): `Kind` `comment`, `Text` ← `body`, `Author`, `PublishedAt`, `Community`, and `InReplyTo{url: the post's permalink, external_id: link_id, title, author.handle}` from `data[0]`.
  - 403 (anonymous `.json` is often refused, research §2.2) → `ErrNoMetadata`.
- **instagram:** no `MetadataSource`. The new-dialect export caption is already `SavedPost.Text`; old-dialect posts go through the fetcher. Tokenless Instagram oEmbed is not used: since 2025-11 it returns no caption, author or thumbnail.
- Base URLs are package variables (tests point them at `httptest`).
- Redirects to another host are refused without touching the caller's client: `c := *hc; c.CheckRedirect = func(req *http.Request, via []*http.Request) error { if req.URL.Host != via[0].URL.Host { return errCrossHost }; return nil }`, and all requests use `&c`. A request that fails with `errCrossHost` → `ErrNoMetadata` for the call (a login wall or a moved page; the fetcher takes over).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (httptest; each tiktok and reddit test sets `pace = 0` and restores it with `t.Cleanup`):
  - `TestYouTubeLookup`: 3 posts and the API returns 2 → one request with `id=` all three, 2 enriched posts with `Author.ID`, `Tags` and `Language` (`defaultAudioLanguage` wins over `defaultLanguage`).
  - `TestYouTubeNoKey` → `ErrNoMetadata` with 0 requests.
  - `TestYouTubeQuota` (403 quotaExceeded) → `ErrNoMetadata`.
  - `TestTikTokOEmbed`: `Text` = the caption, `Title` empty, `Tags` from its hashtags, `Author.Handle` from `author_url`, `Media[0]` `{kind: video, thumbnail_url}`; a 404 post is omitted; a 200 in the 2026 doc shape (no `title`) → `ErrNoMetadata`.
  - `TestRedditLookupRedirectRefused`: the fake answers `302` to `http://other.invalid/login` → `ErrNoMetadata`, no request to the other host, and the caller's `hc.CheckRedirect` is still nil afterwards.
  - `TestRedditLookup`: `t3_abc` requests `/comments/abc.json` → title, selftext, `Community "golang"`, `Author.ID "t2_x"`, `Sensitive`; `is_video` → a media hint; a link post → `Card`; a gallery whose `media_metadata` keys are in reverse order → media in `gallery_data` order; `t1_def` on post `abc` requests `/comments/abc/_/def.json` → `Kind "comment"`, `Text` = the body, `InReplyTo.Title` = the post title; 403 → `ErrNoMetadata`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... -run 'Lookup|NoKey|Quota|OEmbed' -count=1` → `ok`.

Note: Lane 7 creates only `metadata.go` and `metadata_test.go` in `server/pkg/sources/{youtube,tiktok,reddit}/`; Lane 2 owns every other file in those adapter directories. `sources.ErrNoMetadata` is a Phase A core addition (A-08).
