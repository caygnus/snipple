# Post shapes: YouTube, Reddit, LinkedIn, web articles (research, 2026-12-13)

Read-only research. No logins, no API keys, no real user exports inspected. Goal: the real per-item data shape each channel gives, to test SavedPost v1.
Code was read at these revisions: yt-dlp master (last commit 2026-12-12), go-readability tag v2.1.3 (2026-09-30), reddit-archive/reddit (archived, last commit 2017-10-16), arctic_shift schemas (2026 dumps), PRAW master.
"Observed" means I fetched the public page or endpoint myself today. Anything only from memory or a snippet is marked UNVERIFIED.

## 1. YouTube

### 1.1 Google Takeout playlist CSV (re-checked)
- `<playlist title>-videos.csv`, columns `Video ID,Playlist Video Creation Timestamp` (ISO 8601). Index file `playlists.csv`. jzbz/patina `src/youtube/takeout.rs` constants `VIDEO_ID = "video id"`, `VIDEO_ADDED = "playlist video creation timestamp"` (matched case-insensitively). Unchanged from platform-exports.md.
- Shape per item: `{video_id: string, added_at: ISO string}`; the collection is the file name. No title, channel, duration, or type. Everything else must come from 1.2 to 1.4.

### 1.2 YouTube Data API v3 `videos.list` (`part=snippet,contentDetails,statistics,liveStreamingDetails,status`)
Shape from the reference page (not a real response; needs an API key, which I did not use):
```
{ "kind": "youtube#video", "id": "<11-char id>",
  "snippet": { "publishedAt": datetime, "channelId": str, "title": str, "description": str,
    "thumbnails": { "<key>": {"url": str, "width": uint, "height": uint} },
    "channelTitle": str, "tags": [str], "categoryId": str,
    "liveBroadcastContent": "none"|"upcoming"|"live",
    "defaultLanguage": str, "localized": {"title": str, "description": str},
    "defaultAudioLanguage": str },
  "contentDetails": { "duration": "PT9M57S", "dimension": str, "definition": str,
    "caption": "true"|"false", "licensedContent": bool,
    "contentRating": {"ytRating": "ytAgeRestricted", ...}, "projection": str },
  "status": { "privacyStatus": str, "embeddable": bool, "madeForKids": bool, ... },
  "statistics": { "viewCount": "str", "likeCount": "str", "favoriteCount": "str", "commentCount": "str" },
  "liveStreamingDetails": { "actualStartTime", "actualEndTime", "scheduledStartTime",
    "scheduledEndTime", "concurrentViewers", "activeLiveChatId" } }
```
- `publishedAt`: for never-published (private/unlisted) videos it is the upload time. `tags`: max 500 chars total.
- `defaultLanguage` = language of title/description; `defaultAudioLanguage` = spoken language. Both optional, set by uploader.
- `duration`: ISO 8601 (`PT#M#S`, `PT#H#M#S`, `P#DT#H#M#S`); `P0D` for zero-length live; omitted for upcoming/active premieres.
- `statistics.*` are strings, not numbers. `dislikeCount` only for the video owner since 2021-12-13.
- `liveStreamingDetails` present only for upcoming, live or completed broadcasts.
- `thumbnails` keys: `default` 120x90, `medium` 320x180, `high` 480x360, `standard` 640x480, `maxres` 1280x720 (some videos), `fhd`/`qhd`/`uhd` (some non-Shorts), `shortsAspectRatio` (Shorts with a custom thumbnail only).
- Shorts: there is no `isShort` field. `shortsAspectRatio` appears only when a Short has a custom thumbnail. Common heuristic: fetch `youtube.com/shorts/<id>` and check for a redirect to `/watch` (UNVERIFIED, no official doc).
- Captions: `contentDetails.caption` only says whether captions exist. `captions.download` "requires permission to edit the video's captions" (OAuth `youtube.force-ssl`), so the official API cannot fetch captions of other people's videos.
Confidence: High (official reference pages).

### 1.3 YouTube oEmbed (observed)
`GET https://www.youtube.com/oembed?url=https://www.youtube.com/watch?v=YE7VzlLtp-4&format=json`, no key:
```
{"title":"Big Buck Bunny","author_name":"Blender","author_url":"https://www.youtube.com/@BlenderOfficial",
 "type":"video","height":113,"width":200,"version":"1.0","provider_name":"YouTube",
 "provider_url":"https://www.youtube.com/","thumbnail_height":360,"thumbnail_width":480,
 "thumbnail_url":"https://i.ytimg.com/vi/YE7VzlLtp-4/hqdefault.jpg","html":"<iframe ...>"}
```
- Title, channel name, channel handle URL, one thumbnail. No description, date, duration, channel id, or type.
Confidence: High (observed).

### 1.4 yt-dlp info dict (`yt_dlp/extractor/youtube/_video.py`, `YoutubeIE._real_extract`; key meanings from the `InfoExtractor` docstring in `common.py`)
Real example (trimmed), the first `_TESTS` entry in `_video.py`:
```
{'id': 'YE7VzlLtp-4', 'title': 'Big Buck Bunny', 'description': ..., 'media_type': 'video',
 'uploader': 'Blender', 'uploader_id': '@BlenderOfficial', 'uploader_url': 'https://www.youtube.com/@BlenderOfficial',
 'channel': 'Blender', 'channel_id': 'UCSMOQeBJ2RAnuFungnQOxLg', 'channel_url': 'https://www.youtube.com/channel/UCSM...',
 'channel_is_verified': True, 'channel_follower_count': int, 'comment_count': int, 'view_count': int, 'like_count': int,
 'age_limit': 0, 'duration': 597, 'thumbnail': 'https://i.ytimg.com/vi/YE7VzlLtp-4/maxresdefault.jpg',
 'heatmap': [100 items], 'categories': ['Film & Animation'], 'tags': [16 items], 'timestamp': 1212060266,
 'upload_date': '20080529', 'playable_in_embed': True, 'availability': 'public', 'live_status': 'not_live'}
```
- Types: `duration` int/float seconds; `timestamp` Unix int; `upload_date` `YYYYMMDD` string; counts ints (unlike the Data API).
- `media_type`: `'livestream'` if `videoDetails.isLiveContent`, else `'short'` if `microformat.isShortsEligible`, else `'video'` (`_real_extract`, the `info = {...}` block). This is the only clean Short signal found in any channel.
- `live_status`: `is_live | is_upcoming | was_live | not_live | post_live`. A premiere before start is `is_upcoming`, with `release_timestamp`.
- `chapters`: `[{start_time: float s, end_time: float s, title: str}]`, from JSON, the engagement panel, or parsed from the description (`_extract_chapters_from_description`); `None` if absent.
- `subtitles` (uploader-made) and `automatic_captions` (ASR plus machine translations): `{lang_tag: [{ext, url, name}]}`, with `ext` in `_SUBTITLE_FORMATS = ('json3','srv1','srv2','srv3','ttml','srt','vtt')`. The original-language ASR track gets an extra `<lang>-orig` key. Translated auto tracks are listed for many languages, so the key count alone does not show the spoken language.
- **Captions can replace transcription for most YouTube videos.** `--write-subs --write-auto-subs --sub-langs '<lang>-orig,<lang>' --skip-download` gives a timed transcript with no audio download. Caveats: no ASR track on some videos (music, very new, some languages); caption requests pass PO-token params (`pot_params` in `_real_extract`), so they can break like formats do.
- Language: no top-level `language` key. The spoken language goes into each audio format's `language`, taken from the `-orig` ASR track (`set_audio_lang_from_orig_subs_lang`).
- Music: `categories: ['Music']`; `track`, `artists`, `album`, `license` filled from the description's metadata rows when present (`metadataRowRenderer` loop).
- `age_limit` 18 or 0 from `isFamilySafe` / `og:restrictions:age`.
Confidence: High (source code).

### 1.5 YouTube item types
| Type | How to tell | Notes |
|---|---|---|
| Video | `media_type=='video'`; API `liveBroadcastContent=='none'` | all fields |
| Short | yt-dlp `media_type=='short'` only | API has no flag; vertical; usually no chapters |
| Live (now) | `live_status=='is_live'`; API `liveBroadcastContent=='live'` | no final duration |
| Past live | `media_type=='livestream'`, `live_status=='was_live'`; API has `liveStreamingDetails.actualEndTime` | long; chat replay as a "subtitle" `live_chat` |
| Premiere / scheduled | `live_status=='is_upcoming'`; API `upcoming`, no `duration` | `release_timestamp` = scheduled time |
| Music | `categories==['Music']`, `track`/`artists` | often no ASR captions (UNVERIFIED) |
Confidence: Medium (premiere and music details partly inferred from code paths).

## 2. Reddit

### 2.1 Data-request CSV (re-checked)
- `saved_posts.csv` and `saved_comments.csv`, headers `ID,Permalink` (abrignoni/RLEAPP `scripts/artifacts/reddit.py`, `redditSavedPosts` / `redditSavedComments`). Whether `ID` is the bare base-36 id or a `t3_`/`t1_` fullname: UNVERIFIED. No saved time, title, subreddit or category.
- The file name is the only post-or-comment signal. That signal must not be lost on import.

### 2.2 Public `.json` (`https://www.reddit.com/comments/<id>.json`)
- Blocked for my fetcher (HTTP 403 for both www and old.reddit). yt-dlp first does a session request to `https://www.reddit.com/svc/shreddit/<slug>` when not logged in, then requests `/<slug>/.json` (`RedditIE._real_extract`). Expect 403 without that cookie dance.
- The response is a 2-element array: `[Listing{children:[{kind:'t3', data:{...post}}]}, Listing{children:[{kind:'t1'|'more', data}]}]` (yt-dlp reads `data[0]['data']['children'][0]['data']`).
- Kinds (PRAW `praw/praw.ini`): `t1` comment, `t2` account, `t3` submission, `t4` message, `t5` subreddit, `t6` trophy. Fullname = `<kind>_<base36 id>` (`name` field).
- t3 fields, with types from arctic_shift `schemas/RS/2026.ts` (generated from 2026 Reddit dumps) and meanings from reddit's own `LinkJsonTemplate` (`r2/lib/jsontemplates.py`):
  - `id` str, `name` str (`t3_…`), `title` str, `selftext` str (`""` for link posts), `author` str (`[deleted]` possible), `author_fullname?` str (`t2_…`)
  - `subreddit` str, `subreddit_id` str (`t5_…`), `subreddit_name_prefixed` str (`r/x`)
  - `created_utc` number (seconds), `edited` false|number
  - `url` str (permalink for self posts, `https://www.reddit.com/gallery/<id>` for galleries), `url_overridden_by_dest?` str, `permalink` str (relative), `domain` str (`self.<sub>` for self posts)
  - `is_self`, `is_video`, `is_gallery?`, `over_18`, `spoiler` bools; `link_flair_text` null|str
  - `score`, `num_comments`, `upvote_ratio` numbers
  - `thumbnail` str|null (URL or `self`/`default`/`image` per the reddit wiki; `nsfw`/`spoiler` also seen, UNVERIFIED)
  - `post_hint?` `image|hosted:video|link|rich:video|self|video|gallery`
  - `preview?.images[].source {url,width,height}` (HTML-escaped URLs, yt-dlp `unescapeHTML`s them)
  - `media` / `secure_media`: null | `{reddit_video:{fallback_url, hls_url, dash_url, duration, height, width, has_audio, is_gif, transcoding_status}}` | `{oembed:{provider_name, title, author_name, thumbnail_url, html, type}, type: str}`
  - `gallery_data?`: `{items:[{media_id, id, caption?, outbound_url?}]}`, **ordered**; `media_metadata?`: `{<media_id>: {status, e:"Image"|"AnimatedImage"|"RedditVideo", m:"image/jpg"…, s:{u|gif|mp4, x, y}, p:[previews]}}`, **an unordered map**. Order comes only from `gallery_data.items` (gallery-dl `RedditExtractor._extract_gallery`).
  - `crosspost_parent?` str (`t3_…`), `crosspost_parent_list?` [full t3 objects]. The crosspost's own `media` is usually empty; yt-dlp and gallery-dl read media from `crosspost_parent_list[-1]` / `[...]`.
  - `poll_data?`
- t1 fields (`CommentJsonTemplate`, arctic_shift `RC/2026.ts`): `id`, `name` (`t1_…`), `body` (markdown), `body_html`, `author`, `author_fullname?`, `created_utc`, `edited`, `score`, `controversiality`, `is_submitter`, `link_id` (`t3_…`, the post), `parent_id` (`t1_…` parent comment or `t3_…` if top-level), `permalink`, `subreddit`, `subreddit_name_prefixed`, `media_metadata?` (images in comments), `replies`.
  - On profile listings (`/user/<u>/saved`, `c.profilepage`) a comment also carries `link_title`, `link_author`, `link_url`, `over_18` (from the parent post). In thread view it does not, and has no title of its own.
- Real example (trimmed), yt-dlp `RedditIE._TESTS[0]`, derived from that post's JSON:
```
{'id': 'zv89llsvexdz', 'display_id': '6rrwyj', 'title': 'That small heart attack.',
 'timestamp': 1501941939, 'uploader': 'Antw87', 'duration': 12, 'age_limit': 0, 'channel_id': 'videos'}
```
Confidence: High on field names and types (Reddit's own template plus 2026 dump schemas); medium on today's anonymous `.json` access.

### 2.3 yt-dlp reddit extractor (`yt_dlp/extractor/reddit.py`, `RedditIE`)
- Maps `title` (truncated to 72 chars) → `title`, full → `alt_title`; `selftext` → `description`; `created_utc` → `timestamp`; `author` → `uploader`; **`subreddit` → `channel_id`**; `ups`/`downs`/`num_comments` → counts; `over_18` → `age_limit` 18/0; `preview.images` → `thumbnails`.
- `id` becomes the v.redd.it id (`zv89llsvexdz`); the post id moves to `display_id`.
- Video from `secure_media|media.reddit_video`, also looked up inside `crosspost_parent_list`; `duration` from `reddit_video.duration`; subtitles from the HLS manifest.
- Link posts to other sites: returns `_type: url_transparent` with the outbound `url`, so a Reddit post linking YouTube yields YouTube's info dict with Reddit's title/uploader merged on top.
- Self posts with embedded `RedditVideo` items become a playlist. Image-only galleries: "No media found".
- Comment URLs: `_VALID_URL` captures only up to `comments/<id>`, so a comment permalink extracts the **parent post**, not the comment.
Confidence: High (source).

### 2.4 Reddit item types
| Type | Signal | Body / media |
|---|---|---|
| Self (text) | `is_self` | `selftext`; may embed images/videos in `media_metadata` |
| Link | `!is_self`, `post_hint=='link'` or none | outbound `url`, `domain`; preview image |
| Image | `post_hint=='image'`, `url` on i.redd.it | one image |
| Gallery | `is_gallery`, `gallery_data` | ordered images, per-item caption and outbound_url |
| Video (hosted) | `is_video`, `media.reddit_video` | HLS/DASH, duration, `has_audio` |
| Embedded video | `post_hint=='rich:video'`, `media.oembed` | points at YouTube etc. |
| Crosspost | `crosspost_parent` | content lives in `crosspost_parent_list[0]` |
| Poll | `poll_data` | options |
| Comment | `kind=='t1'` | `body`; parent via `link_id`/`parent_id` |
Confidence: High.

## 3. LinkedIn

### 3.1 Data export, Saved Items (re-checked)
- File `Saved_Items.csv` (underscore) in two independent parsers. Headers conflict:
  - szabgab/linkedin-csv.rs `src/lib.rs` `struct SavedItems`: `savedItem`, `createdTime` (serde `deny_unknown_fields`, so it was likely built from a real export; last commit 2024-12-21).
  - grokify/linkedin-archive `internal/testfixture/testfixture.go`: `Saved Item,Saved At`, value `https://www.linkedin.com/feed/update/urn:li:activity:1`, `2026-09-01 10:00:00 UTC`. This is a synthetic fixture.
- So an item is a URL (likely the `feed/update/urn:li:activity:<id>` form) plus a saved time. Accept both header spellings. Exact current headers: UNVERIFIED.

### 3.2 Public post page (observed, 9 pages fetched logged out, HTTP 200)
- `og:title` is decorated: `"<first line or link title> | <author> | 156 comments"`, or `"... | Microsoft Developer posted on the topic | LinkedIn"`. `og:description` and `description` hold post text (truncated), not always present. `og:type` is always `article`, `og:site_name` `LinkedIn`, `og:locale` is the UI locale (not post language), `og:image` the media thumbnail. `<link rel=canonical>` and `og:url` hold the slugged `/posts/<author>_<slug>-activity-<id>-<4 chars>` URL.
- One `application/ld+json` block; `@type` varies by post kind (observed):
  - `SocialMediaPosting` (Organization authors) or `DiscussionForumPosting` (a Person's post): `@id` (= canonical URL), `datePublished`, `headline`, `articleBody` (full post text), `text` (title of a shared link, when there is one), `image{url}` (absent on text-only posts), `author{@type Person|Organization, name, url, image}`, `interactionStatistic[]` (likes, comments), `commentCount`, `comment[]` (top comments with `text`, `creator.name`), `hasPart{isAccessibleForFree:false, cssSelector:'.details'}`.
  - `VideoObject` for native video posts: `name`, `description`, `creator{name,url,@type}`, `uploadDate`, `datePublished`, `duration` (ISO 8601, `PT2M41S`), `contentUrl` (mp4), `thumbnailUrl`, `embedUrl` (contains `urn:li:activity:<id>`), `keywords` (hashtags, comma-joined), **`caption{contentUrl (text/vtt)}`** and **`transcript`** (plain text). Video posts expose a transcript with no download.
  - `Article` for Pulse/newsletter articles (`/pulse/<slug>`): `headline` (excerpt), `name` (title), `author`, `publisher`, `datePublished`, `dateModified`, `image`, `url`, `isAccessibleForFree`.
- Document/carousel posts: same `SocialMediaPosting` plus an HTML attribute `data-native-document-config` (JSON): `doc.title`, `doc.type` (`presentation`), `doc.totalPageCount`, `doc.coverPages[]{config.src}` (first 3 page images), `doc.manifestUrl`, `doc.url`, `doc.authorTitle`, `doc.inbugUrl` (`feed/update/urn:li:ugcPost:<id>`). Full pages need sign-in ("Sign in to download").
- Trimmed real example (VideoObject, MathWorks post):
```
{"@type":"VideoObject","@id":"https://www.linkedin.com/posts/the-mathworks_2_...-activity-7151241570371948544-4Gu7",
 "datePublished":"2024-01-11T16:00:54.003Z","name":"What Is MathWorks Cloud Center?","duration":"PT2M41S",
 "creator":{"@type":"Organization","name":"MathWorks","url":"https://www.linkedin.com/company/the-mathworks_2"},
 "keywords":"aws, matlab, cloudcomputing","caption":{"contentUrl":"https://dms.licdn.com/.../video-captions-webvtt/...","encodingFormat":"text/vtt"},
 "transcript":"Cloud Center enables you to\ncreate, access, and manage public cloud resources...","commentCount":1}
```
- Reshares: not observed. Company pages linked the original post, not the reshare activity. Whether a reshare page exposes the original's author and text (e.g. via `sharedContent`) is UNVERIFIED.

### 3.3 LinkedIn identifiers (observed)
- One post has several ids. The URL `.../mishalkhawaja_...-ugcPost-6850898786781339649-mM20` served a page whose `og:url` says `activity-6850898794805018625`; the page holds both `urn:li:ugcPost:6850898786781339649` and `urn:li:activity:6850898794805018625`. Others pair `activity` with `urn:li:share:<id>`. Pulse pages carry `urn:li:article:…` and `urn:li:linkedInArticle:…`.
- URL forms seen for the same post: `/posts/activity-<id>-<x>`, `/posts/<author>_<slug>-activity-<id>-<x>`, `/feed/update/urn:li:activity:<id>`. `/posts/activity-…` canonicalises to the slugged form.
- Use the `urn:li:activity:<id>` (from canonical/og:url or `embedUrl`) as the stable key. Ids in incoming URLs may be `ugcPost` or `share` ids.

### 3.4 yt-dlp LinkedIn extractor (`yt_dlp/extractor/linkedin.py`, `LinkedInIE`)
- `_VALID_URL`: `/posts/…-(?P<id>\d+)-\w{4}` or `/feed/update/urn:li:activity:(?P<id>\d+)`. `id` = whatever number is in the URL (`ugcPost` id in its first test), so it is not stable.
- Video only: needs a `<video data-sources>` element, else fails. Returns `title` (`og:title`, decorated), `description` (`og:description`), `uploader` (JSON-LD `SocialMediaPosting.author.name`; video pages are `VideoObject`, so this is often None), `thumbnail`, `like_count` (`data-num-reactions`), `subtitles: {'en': [{url: data-captions-url, ext: vtt}]}` (language hard-coded `en`). No date, no duration.
Confidence: High for observed pages (n=9, logged-out, one day). LinkedIn changes markup often, so re-check before building. Low on reshare shape.

### 3.5 LinkedIn post types
| Type | Signal on public page | Text | Media |
|---|---|---|---|
| Text | `SocialMediaPosting`/`DiscussionForumPosting`, no `image` | `articleBody` | none |
| Image(s) | `image` with `feedshare-shrink` URL | `articleBody` | 1 image in LD; multi-image list UNVERIFIED |
| Link share | `text` = link title, `image` `articleshare-shrink`, `lnkd.in` link in body | `articleBody` | preview image |
| Document / carousel | `data-native-document-config` | `articleBody` + `doc.title` | page images, page count |
| Video | `VideoObject` | `description` | mp4, duration, VTT, `transcript` |
| Article / newsletter | `Article` at `/pulse/` | body in HTML (readability) | cover image |
| Reshare / repost | UNVERIFIED | own comment + original | original's |

## 4. Generic web articles

### 4.1 go-readability v2 (`codeberg.org/readeck/go-readability/v2`, tag v2.1.3, `article.go`)
- **The v2 `Article` is not the v1 struct.** Its fields are private. Public API: `Node *html.Node`, methods `Title()`, `Byline()`, `Excerpt()`, `SiteName()`, `ImageURL()`, `Favicon()`, `Language()`, `PublishedTime() (time.Time, error)`, `ModifiedTime() (time.Time, error)`, `RenderText(w)`, `RenderHTML(w)`. There is **no `Content`, `TextContent` or `Length`** in v2; use `RenderHTML`/`RenderText` and count yourself. The v1 struct with those fields is on `main` (module path without `/v2`, `parser.go` `type Article struct`).
- Time methods return `ErrTimestampMissing` if absent, otherwise `dateparse.ParseAny` of the raw string.
- Where each value comes from (`Parser.getArticleMetadata`, `Parser.getJSONLD` in `parser.go`):
  - JSON-LD is used only if `@type` matches `rxJsonLdArticleTypes` (Article, NewsArticle, BlogPosting, SocialMediaPosting, DiscussionForumPosting, TechArticle, ScholarlyArticle, Report…). VideoObject and Product pages get no JSON-LD metadata. First matching block wins.
  - title: JSON-LD `name`/`headline` → `dc:title` → `og:title` → `twitter:title` → … → `<title>` heuristics.
  - byline: JSON-LD `author.name` (several joined with `", "`) → `dc:creator` → `meta author` → `parsely-author` → `article:author` only if it is not a URL. A name string only: no URL, no handle.
  - excerpt: JSON-LD `description` → `og:description` → `description` → `twitter:description`; else the first `<p>` (in `Excerpt()`).
  - siteName: JSON-LD `publisher.name` → `og:site_name`.
  - image: `og:image` → `image` → `twitter:image` (one URL).
  - publishedTime: JSON-LD `datePublished` → `article:published_time` → `dcterms.*` → `parsely-pub-date`.
  - modifiedTime: `jsonLd["dateModified"]` is read but never set by `getJSONLD`, so in practice it comes only from `article:modified_time` / `dcterms.modified`.
  - language: `<html lang>` only (`ps.articleLang` in `grabArticle`). Not `og:locale`, not JSON-LD `inLanguage`.
- Not returned: canonical URL, tags/keywords, author URL, `@type`, video, image list, word count, section.
- Real example: fixture `test-pages/aclu/expected-metadata.json`: `{"title":"Facebook Is Tracking Me Even Though I'm Not on Facebook","byline":"Daniel Kahn Gillmor","excerpt":"Facebook collects data about people…","language":"en","siteName":"American Civil Liberties Union","publishedTime":"2018-04-05T06:00"}`. Note the published time has no timezone.
Confidence: High (source).

### 4.2 Open Graph and schema.org (what pages commonly carry)
- OG (ogp.me): required `og:title`, `og:type`, `og:image`, `og:url` (canonical id); optional `og:description`, `og:site_name`, `og:locale`, `og:video`, `og:audio`, `og:image:{width,height,alt}`. `article:published_time`, `article:modified_time`, `article:author` (a `profile`, usually a URL), `article:section`, `article:tag` (repeatable). Video types `video.movie|episode|tv_show|other`.
- schema.org: `Article` (Thing > CreativeWork > Article) adds `articleBody`, `articleSection`, `wordCount`; CreativeWork gives `headline`, `author`, `datePublished`, `dateModified`, `publisher`, `image`, `inLanguage`, `keywords`, `thumbnailUrl`. `SocialMediaPosting` adds `sharedContent` (the reshared or quoted work). `VideoObject` adds `caption`, `transcript`; MediaObject gives `duration`, `uploadDate`, `contentUrl`, `embedUrl`.
- Canonical: `<link rel="canonical">` and `og:url`. Neither is extracted by go-readability, so read them separately.
Confidence: High (specs). How often a field is present in the wild is not measured.

### 4.3 Web item types
| Type | Signal | Notes |
|---|---|---|
| Article / blog | OG `article`, LD Article family | go-readability fits |
| Video page (non-YouTube) | `og:video`, LD `VideoObject` | readability gets little; try yt-dlp generic |
| PDF | `Content-Type: application/pdf` | readability does not apply; title/author from the PDF info dict (UNVERIFIED tooling) |
| Product page | LD `Product` (`name`, `offers.price`, `brand`) | not matched by readability's JSON-LD regex; title from OG |
| Paywalled / JS-only | little body text | keep metadata, mark text partial |

## 5. Which fields each type has (summary)
| Field | YT video | YT Short/live | Reddit post | Reddit comment | LI post | LI video | Web article |
|---|---|---|---|---|---|---|---|
| title | yes | yes | yes | no (link_title on profile listings) | no (first line / og decoration) | `name` | yes |
| body text | description | description | selftext (self only) | body | articleBody | description | rendered text |
| author name | channel | channel | author | author | author.name | creator.name | byline (string) |
| author handle / id | `@handle` / `UC…` | same | author / `t2_` | same | url slug only | url | no |
| author url | yes | yes | build from name | build | author.url | creator.url | no |
| published time | timestamp | live: start time | created_utc | created_utc | datePublished | uploadDate | often, tz may be missing |
| media list | video | video | 0..n ordered (gallery) | images in media_metadata | image / doc pages | mp4 | one og:image |
| duration | yes | live: none until over | video only | no | no | ISO | no |
| captions / transcript | subs + auto subs | Shorts: ASR usually (UNVERIFIED) | HLS subs sometimes | no | no | VTT + transcript | n/a |
| tags | tags, categories | same | link_flair_text | no | hashtags in text | keywords | article:tag / keywords (not via readability) |
| language | per audio format / API defaultAudioLanguage | same | no | no | no (og:locale is UI) | no | html lang |
| parent / quoted | no | no | crosspost_parent | link_id, parent_id | reshare (UNVERIFIED) | no | no |
| counts | views, likes, comments | same | score, num_comments, upvote_ratio | score | likes, comments | likes, comments | no |
| thumbnail | yes | yes | preview / thumbnail | no | og:image | thumbnailUrl | og:image |
| NSFW | age_limit / ytRating | same | over_18 | over_18 (profile only) | no | isFamilyFriendly | no |

## 6. Field → channel tables

YouTube
| Field | Takeout CSV | Data API | oEmbed | yt-dlp |
|---|---|---|---|---|
| video id | Video ID | id | in html only | id |
| saved time / collection | yes / file name | no | no | no |
| title, description | no | yes, yes | title only | yes, yes |
| channel name / id / handle | no | channelTitle / channelId / no | author_name / no / author_url | channel / channel_id / uploader_id |
| published | no | publishedAt (ISO) | no | timestamp (Unix) |
| duration | no | ISO 8601 string | no | seconds |
| Short / live flag | no | live only | no | media_type, live_status |
| chapters | no | no (parse description) | no | chapters |
| captions text | no | owner only | no | subtitles, automatic_captions |
| tags / category | no | tags / categoryId | no | tags / categories |
| language | no | defaultLanguage, defaultAudioLanguage | no | per audio format |
| thumbnail | no | thumbnails{} | thumbnail_url | thumbnail, thumbnails[] |

Reddit
| Field | Export CSV | `.json` / API | yt-dlp |
|---|---|---|---|
| id / fullname | ID (prefix UNVERIFIED) | id, name | display_id (id = v.redd.it id) |
| post vs comment | file name | kind t3/t1 | comments not supported |
| title / body | no | title / selftext, body | title (72 chars), alt_title / description |
| author | no | author, author_fullname | uploader |
| subreddit | in permalink | subreddit, subreddit_name_prefixed | channel_id |
| created | no | created_utc | timestamp |
| media | no | url, media, gallery_data+media_metadata, preview | formats (video only), thumbnails |
| parent | no | crosspost_parent(_list), link_id, parent_id | follows crosspost for video |
| NSFW / flair | no | over_18, spoiler / link_flair_text | age_limit / no |
| counts | no | score, num_comments, upvote_ratio | like_count, comment_count |

LinkedIn
| Field | Saved_Items.csv | Public page (og + LD) | yt-dlp |
|---|---|---|---|
| URL / id | URL (activity urn, UNVERIFIED) | canonical, og:url, urns in HTML | URL number (unstable) |
| saved time | yes | no | no |
| text | no | articleBody / description (full); og:description (truncated) | description (og, truncated) |
| title | no | og:title (decorated), LD `text` for link shares | og:title |
| author | no | author/creator {name, url, @type} | uploader (often None) |
| published | no | datePublished | no |
| media | no | image, contentUrl, doc config | video formats |
| duration / captions / transcript | no | duration / caption VTT / transcript | no / en VTT / no |
| hashtags | no | keywords (video only) | no |
| counts | no | interactionStatistic, commentCount | like_count |

Web
| Field | go-readability v2 | OG | schema.org LD |
|---|---|---|---|
| canonical | no | og:url | url / mainEntityOfPage / @id |
| title | Title() | og:title | headline / name |
| body | RenderText/RenderHTML | no | articleBody (sometimes) |
| author | Byline() (name string) | article:author (URL) | author{name,url} |
| site | SiteName() | og:site_name | publisher.name |
| published / modified | PublishedTime() / ModifiedTime() | article:*_time | datePublished / dateModified |
| image | ImageURL() (one) | og:image (repeatable) | image |
| language | Language() (html lang) | og:locale | inLanguage |
| tags | no | article:tag | keywords |
| favicon | Favicon() | no | no |

## 7. Shape problems in SavedPost v1 (tested, not redesigned)
`{ url, platform, external_id, title, text, author{name,handle,url}, published_at, saved_at, collections[], media[{kind,url}], extra }`
1. **Saved comment vs its post.** A Reddit `t1` has no title, and its meaning depends on `link_title` / parent. v1 has no `kind` (post/comment) and no parent reference. A comment looks like a post with an empty title, and the parent's title has to go in `extra`. The same gap hits Reddit crossposts (`crosspost_parent`) and LinkedIn reshares: a "quoted/parent item" slot is missing.
2. **external_id is ambiguous.** Reddit needs the fullname (`t3_abc` vs `t1_def`), or post and comment ids can collide in meaning. LinkedIn has activity, ugcPost and share ids for one post, so v1 must say which (activity) or dedupe will fail. YouTube is fine (11-char id). Rule needed: canonical id per platform, with `url` normalised (LinkedIn `/posts/activity-…` vs slugged vs `feed/update`; Reddit permalink vs `redd.it`).
3. **media is too thin.** No order guarantee is stated; Reddit galleries need it, and per-item caption / outbound_url get lost. No `thumbnail` field, so thumbnails will be mixed into `media`. Missing kinds: `document` (LinkedIn carousel PDF, web PDF), `link` (Reddit link post's outbound URL, LinkedIn link share). No width/height/duration/mime per item.
4. **Duration, chapters, captions have no home.** YouTube `duration`, `chapters[]`, available caption tracks (and the fetched transcript), and LinkedIn's VTT + `transcript` would all sit in `extra`. Transcript-like text is core to search, so `extra` is the wrong place. A `transcript` (or text-source) field, and `duration_s` on the item or video media, are missing.
5. **Missing first-class fields that every source has:** `language` (YouTube defaultAudioLanguage / `-orig` caption lang, web `html lang`; absent on Reddit/LinkedIn), `nsfw` (Reddit over_18, YouTube age_limit), `community` (subreddit; nothing similar elsewhere except YouTube channel), `tags` (YouTube tags, LinkedIn hashtags, web article:tag, Reddit flair), and a `subtype` (Short / live / premiere / gallery / document / article).
6. **author is a poor fit in places.** Web byline is a plain string (sometimes several names joined with ", "), with no handle or URL. site name (publisher) is a separate concept and has no field. YouTube has two ids (`@handle` and `UC…` channel id); `handle` cannot hold both. LinkedIn authors may be an Organization (company page) or a Person. The type is lost.
7. **title semantics differ.** LinkedIn has no title (og:title is decorated, the LD `text` is a shared link's title). yt-dlp truncates Reddit titles to 72 chars (use `alt_title`). v1 should say title may be empty and must never be synthesised from decorated og:title.
8. **Times.** `published_at` source formats: ISO with Z (YouTube API, LinkedIn), Unix seconds (Reddit, yt-dlp), `YYYYMMDD` (yt-dlp `upload_date`), ISO without timezone (go-readability fixtures). For premieres/lives it is ambiguous: scheduled, actual start, or upload. LinkedIn Saved Items and YouTube Takeout give `saved_at`; Reddit export gives none, so `saved_at` must be optional.
9. **Partial / provenance.** Items come from several channels with different completeness (Takeout id-only → oEmbed → yt-dlp). v1 has no way to record which channel filled which field, or that text is truncated (og:description) or paywalled (`hasPart isAccessibleForFree:false`).
10. **counts and edited** (score, views, likes, `edited`) are volatile. Fine in `extra`, but say so, so nobody indexes them as stable.

## Sources
- YouTube Data API: https://developers.google.com/youtube/v3/docs/videos ; https://developers.google.com/youtube/v3/docs/thumbnails ; https://developers.google.com/youtube/v3/docs/captions/download
- YouTube oEmbed (observed): https://www.youtube.com/oembed?url=https://www.youtube.com/watch?v=YE7VzlLtp-4&format=json
- yt-dlp: https://github.com/yt-dlp/yt-dlp/blob/master/yt_dlp/extractor/common.py (InfoExtractor docstring) ; .../extractor/youtube/_video.py (`YoutubeIE._real_extract`, `_SUBTITLE_FORMATS`, `_TESTS`) ; .../extractor/reddit.py (`RedditIE`) ; .../extractor/linkedin.py (`LinkedInIE`)
- Takeout: https://github.com/jzbz/patina (src/youtube/takeout.rs) ; docs/research/platform-exports.md
- Reddit: https://github.com/reddit-archive/reddit/blob/master/r2/r2/lib/jsontemplates.py (`LinkJsonTemplate`, `CommentJsonTemplate`) ; https://github.com/reddit-archive/reddit/wiki/JSON ; https://github.com/praw-dev/praw/blob/master/praw/praw.ini ; https://praw.readthedocs.io/en/stable/code_overview/models/submission.html ; https://praw.readthedocs.io/en/stable/code_overview/models/comment.html ; https://github.com/ArthurHeitmann/arctic_shift/tree/master/schemas (RS/2026.ts, RC/2026.ts) ; https://github.com/mikf/gallery-dl/blob/master/gallery_dl/extractor/reddit.py (`_extract_gallery`) ; https://github.com/abrignoni/RLEAPP (scripts/artifacts/reddit.py)
- Reddit official API docs https://www.reddit.com/dev/api/ : not loadable by my tools (blocked).
- LinkedIn export parsers: https://github.com/szabgab/linkedin-csv.rs (src/lib.rs) ; https://github.com/grokify/linkedin-archive (internal/testfixture/testfixture.go)
- LinkedIn public pages (observed 2026-12-13): https://www.linkedin.com/posts/the-mathworks_2_what-is-mathworks-cloud-center-activity-7151241570371948544-4Gu7 ; https://www.linkedin.com/posts/mishalkhawaja_sendinblueviews-toronto-digitalmarketing-ugcPost-6850898786781339649-mM20 ; https://www.linkedin.com/posts/linkedin_asking-for-a-friend-activity-7536870799262240768-GseN ; https://www.linkedin.com/posts/linkedin_networking-cheat-codes-activity-7535795319234650113-YxFX ; https://www.linkedin.com/posts/activity-7533985695661666304-kVUB ; https://www.linkedin.com/posts/activity-7536073894462656512-hxR8 ; https://www.linkedin.com/posts/anthropicresearch_the-components-of-agent-memory-activity-7524883656906244097-BMJu ; https://www.linkedin.com/posts/anthropicresearch_anthropic-files-s-1-with-the-sec-for-proposed-activity-7520470783689658368-nzNV ; https://www.linkedin.com/pulse/get-head-start-your-career-2027-linkedin-sx0ff
- go-readability v2: https://codeberg.org/readeck/go-readability (tag v2.1.3: article.go, parser.go `getJSONLD`/`getArticleMetadata`/`grabArticle`, parser-parse.go, test-pages/aclu/expected-metadata.json)
- Open Graph: https://ogp.me/ ; schema.org: https://schema.org/SocialMediaPosting , https://schema.org/VideoObject , https://schema.org/Article
