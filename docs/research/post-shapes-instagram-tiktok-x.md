# Post shapes: Instagram, TikTok, X, per channel (researched 2026-12-13)

Read-only research. No logins, no accounts. yt-dlp extractors were read on `master` (last commits touching each file: `instagram.py` 2026-07-21, `tiktok.py` 2026-08-19, `twitter.py` 2026-11-22). "Observed" means I made one anonymous request today and looked at the response. That is real data, but it is one sample and not a documented contract. "UNVERIFIED" means only memory or a search snippet supports the claim. Examples are trimmed.

The draft shape being tested (`docs/architecture.md`, "Platform-neutral data layer"):
`SavedPost v1 = { url*, platform, external_id, title, text, author {name, handle, url}, published_at, saved_at, collections [names], media [{kind: video|audio|image, url}], extra }`

yt-dlp core (`YoutubeDL.py`, not re-read here) adds `webpage_url`, `original_url`, `extractor` and `upload_date` (derived from `timestamp`) to every result. The lists below only cover what each extractor sets itself.

## 1. Instagram

### 1.1 Official export (saved)
See `instagram-export.md` §1-2. Summary of the per-item fields:
- Old dialect, `saved_posts.json`: `saved_saved_media[]`, each item `{title: <owner handle>, string_map_data: {"Saved on": {href: <permalink>, timestamp: <epoch s, save time>}}}`.
- New dialect (late 2026), a bare array: `{timestamp: <save time>, media: [], label_values: [{label:"URL", value, href}, {label:"Caption", value}, {label:"Title", value:""}, {title:"Owner", dict:[{dict:[{label:"Username", value}]}]}, {title:"Hashtags", dict:[...]}, {title:"Brand partner", ...}]}` (Chronicle `InstagramArchiveSavesExtractor.ts`, header comment, lines 19-32).
- Collections: in the new dialect, `saved_collections.json` entries are whole collections, with `Name` and a `Media` group of member items. Members carry no per-item save time.
- Missing from every dialect: post time, media list, media kind (only the URL path `/p/` `/reel/` `/tv/` hints at it), numeric ids, counts, location.

Confidence: medium (same as instagram-export.md; no raw new-dialect sample seen).

### 1.2 yt-dlp info dict (`yt_dlp/extractor/instagram.py`)
- `InstagramIE._real_extract`: the URL shortcode becomes the numeric media id via `_id_to_pk` (base-64 decode with alphabet `A-Za-z0-9-_`, dropping a 28-char suffix when `len > 28`). It then calls `/api/v1/media/{pk}/info/` when cookies are present. Without cookies it calls GraphQL `PolarisLoggedOutDesktopWWWPostRootContentQuery`, with a fallback that parses `<script data-sjs>`. Both paths produce `xig_polaris_media.if_not_gated_logged_out`, the "product_info" media object.
- `InstagramBaseIE._extract_product` sets these keys: `id` (= `_pk_to_id(pk)`, the shortcode re-encoded from pk, so a long private suffix is dropped), `title` (`product.title`, else the synthetic `"Video by <username>"`), `description` (`caption.text`), `channel` (`user.username`), `uploader_id` (`user.pk`, numeric string), `uploader` (`user.full_name`), `timestamp` (`taken_at`), `view_count`, `like_count`, `comment_count`, `http_headers`.
- `_extract_product_media` adds `formats` (from `video_versions[]` plus DASH from `video_dash_manifest`; `acodec: none` when `has_audio` is false), `duration` (`video_duration`), and `thumbnails` (`image_versions2.candidates[] {url,width,height}`, reversed).
- Carousel: if `carousel_media[]` exists, the result is `_type: "playlist"` with `title: "Post by <username>"` and `entries` in carousel order. Each entry is `{...post fields, ...per-item media}`, so every entry repeats the post caption, author and counts. The entry `id` is `_pk_to_id(child pk)`, a shortcode-shaped string with no public permalink. Image items have `formats: []` and only `thumbnails`.
- Single photo, not a carousel: `raise_no_formats('There is no video in this post')`. Issue 17077 (instagram-fetching.md) shows image-only carousels also failing.
- Comments are `{author, author_id, id, text, timestamp, like_count}`.
- `InstagramStoryIE`: playlist of story items, each built by `_extract_product`. `uploader` is full name and `uploader_id` is the user pk. Login is required.
- Not set by the extractor: `tags`, `location`, `track`/`artist`, `uploader_url`, `channel_id`, `repost_count`, alt text, post type.

Example (yt-dlp `InstagramIE._TESTS`, reel):
```python
{'id': 'Chunk8-jurw', 'ext': 'mp4', 'title': 'Video by instagram', 'description': 'md5:…',
 'duration': 5.016, 'timestamp': 1661529231, 'upload_date': '20220826',
 'uploader_id': '25025320', 'uploader': 'Instagram', 'channel': 'instagram',
 'like_count': int, 'comment_count': int}
```

The underlying media object holds more than yt-dlp maps. Instaloader `structures.py` (`Post.from_iphone_struct` and the Polaris normaliser, last commit 2026-11-29) reads these fields:
- `code`, `pk`
- `media_type` (1 image, 2 video, 8 carousel)
- `taken_at`, `caption.text`, `title`
- `like_count`, `comment_count`, `view_count`, `play_count`
- `accessibility_caption` (alt text, also per carousel item)
- `carousel_media[].{media_type, code, image_versions2, video_versions, accessibility_caption}`
- `usertags.in[].user.username`
- `location {pk|id, name, lat, lng}` (Instaloader only resolves this when logged in, `Post.location`)

Hashtags and mentions come from regex over the caption (`caption_hashtags`, `caption_mentions`); they are not structured fields. Music for reels (`clips_metadata.music_info`) and `product_type` (`clips`/`feed`/`story`) are UNVERIFIED; neither tool reads them.

Confidence: high for the keys yt-dlp and Instaloader read (source). Medium that the live object still has every field.

### 1.3 Instagram oEmbed (tokenless)
- Meta blog post (2026-06-15): `GET https://graph.facebook.com/v25.0/instagram_oembed?url={content-url}` works with no token and no App Review. Listed returns: `version`, `provider_name`, `provider_url`, `html`, `width`, `type`. Rate limits "may differ" from token access.
- Meta blog post (2025-04-08, updated): from 2025-11-03, `instagram_oembed` stops returning `thumbnail_url`, `thumbnail_width`, `thumbnail_height` and `author_name`. Developers should "generate their own thumbnails" from the post's HTML metadata.
- Observed today for `/reel/Chunk8-jurw/`: `{"version":"1.0","provider_name":"Instagram","provider_url":"https://www.instagram.com/","type":"rich","width":658,"html":"<blockquote class=\"instagram-media\" data-instgrm-captioned data-instgrm-permalink=\"https://www.instagram.com/reel/Chunk8-jurw/?utm_source=ig_embed…\" …>View this post on Instagram…"}`. The html is a grey placeholder. It has no caption text, no author and no date.
- The only usable data is "post exists and is embeddable" plus the canonical permalink. It carries no metadata at all.

Confidence: high (two official posts plus one observation).

### 1.4 Post page (what an extension could read)
- yt-dlp parses `<script … data-sjs>` JSON, follows `require → RelayPrefetchedStreamCache → __bbox.result.data.xig_polaris_media`, and gets the same media object as §1.2 (`InstagramIE._SJS_RE`). Observed: an anonymous fetch of the reel page returned 33 `data-sjs` scripts but no `og:*` meta tags and no `ld+json` (title just "Instagram").
- `og:video:width`/`height` appear only as a fallback in `_get_dimension`. Whether `og:title`/`og:description`/`og:image` show up for a logged-in browser or a crawler UA is UNVERIFIED. Meta's "use the post HTML metadata" advice implies they exist for some clients.

Confidence: medium (yt-dlp path is source; og tags unverified).

### 1.5 Instagram post types and their fields
| Type | URL form | Caption | Author (name/handle/id) | Time | Media | Other |
|---|---|---|---|---|---|---|
| Photo | `/p/<code>/` | yes | full_name / username / pk | `taken_at` | 1 image + alt | location, usertags; yt-dlp fails (no formats) |
| Carousel (mixed) | `/p/<code>/` | yes, once per post | same | yes | 2+ ordered items, image or video, each with its own pk and alt | yt-dlp: playlist; per-item caption repeated |
| Reel / video | `/reel/<code>/`, `/tv/` (old IGTV) | yes | same | yes | video (+separate DASH audio), duration, cover | music (UNVERIFIED key), `view_count`/`play_count` |
| Story / highlight | `/stories/<user>/<pk>`, `/stories/highlights/<id>` | usually none | same | yes | image or video | expires in 24 h unless highlighted; login needed |
| Live | none stable | - | - | - | - | not covered by yt-dlp `InstagramIE` |
No quote, reply or repost-with-text exists for posts. Collab posts with several authors: UNVERIFIED shape.

## 2. TikTok

### 2.1 Official export (favourites and likes)
- File: `user_data.json` (old) or `user_data_tiktok.json` (new). RLEAPP `scripts/artifacts/tikTokArchiveJson.py` has `_PATHS` for both. The root container is `"Your Activity"` (new) or `"Activity"` (old) (`_roots`).
- `Favorite Videos.FavoriteVideoList[] {Date, Link}`, `Like List.ItemFavoriteList[] {date|Date, link|Link}` (key case varies).
- Same `{Date, Link}` shape in `Favorite Sounds.FavoriteSoundList`, `Favorite Hashtags.FavoriteHashtagList` and `Favorite Effects.FavoriteEffectsList` (`EffectLink` or `Link`).
- `Date` is `"YYYY-MM-DD HH:MM:SS"` with no zone. RLEAPP `_tt_ts` keeps zone-less strings as text instead of guessing.
- No favourite collections, caption, author or post time. The author handle exists only if `Link` is a `/@handle/video/<id>` URL; some exports use share links (UNVERIFIED which form is current).

Confidence: high on keys (RLEAPP updated 2026-10; agrees with platform-exports.md parsers).

### 2.2 yt-dlp info dict (`yt_dlp/extractor/tiktok.py`)
There are two parsers, with different key semantics:
- **App API**, `TikTokBaseIE._parse_aweme_video_app` (`multi/aweme/detail`), sets:
  - `id` (`aweme_id`), `title` (`desc` truncated to 72), `description` (`desc`), `timestamp` (`create_time`)
  - `view_count`/`like_count`/`repost_count`/`comment_count`/`save_count` (from `statistics.play_count`/`digg_count`/`share_count`/`comment_count`/`collect_count`)
  - `uploader` (`author.unique_id`, the handle), `uploader_id` (`author.uid`), `channel` (`author.nickname`), `channel_id` (`author.sec_uid`), `channel_url`, `uploader_url`
  - `track`, `album`, `artists[]` (from `music`; "original sound" is resolved via `matched_song`/`matched_pgc_sound`)
  - `formats` (play/download/bitrate variants plus a music-track audio format), `subtitles`
  - `thumbnails[]` (`cover`, `origin_cover`, `dynamic_cover`, …), `duration` (video ms/1000, else music duration)
  - `availability` (from `hybrid_label` text: Private / Friends only / Followers only)
- **Web**, `_parse_aweme_video_web`, reads `itemStruct` from the page (§2.4) and sets:
  - `id` (from the URL), `title`/`description` (`desc`), `timestamp` (`createTime`)
  - `channel` (`author.nickname`), `channel_id` (`secUid`/`authorSecId`), `uploader` (`uniqueId`), `uploader_id` (`id`/`uid`/`authorId`)
  - `track`/`album`/`artists`/`duration` from `music.{title, album, authorName, duration}`
  - stats from `stats.{playCount, diggCount, shareCount, commentCount, collectCount}`
  - thumbnails from `thumbnail`/`cover`/`dynamicCover`/`originCover`
  - formats from `video.{playAddr, downloadAddr, bitrateInfo[]}` plus `music.playUrl` as an `audio` format
- Not set: `tags` (hashtags stay inside `desc`), `location`, alt text, language, post type.
- Photo mode (slideshows): `TikTokIE._VALID_URL` matches only `/video/<id>` and `/embed`. `/photo/<id>` URLs are unsupported and will stay so, per a maintainer in issue 12999, citing 9990, 6168 and 6217. Issue 15469 (2026-01) was closed as "Out of scope… use gallery-dl". When a slideshow is reached through a `/video/` URL, only an audio format comes back; see the `_TESTS` "slideshow audio-only mp3/m4a" cases. Slide images are never in `formats` or `entries`. Issue 15764 (open, 2026-01) asks for that audio through `/photo/` URLs.
- Location: issue 12999 proposed adding location tags. A PR was opened, the issue was closed, and no location key exists on master (grep).
- `TikTokLiveIE`: `{id: room_id, uploader, uploader_url, uploader_id, creator, title, is_live: True, concurrent_view_count, formats}`.
- `TikTokVMIE` resolves `vm.tiktok.com`/`vt.tiktok.com`/`tiktok.com/t/` short links to the numeric id.

Example (yt-dlp `TikTokIE._TESTS`, slideshow, audio only):
```python
{'id': '7253412088251534594', 'ext': 'm4a', 'title': 'я ред флаг простите #переписка #щитпост …',
 'description': 'я ред флаг простите #переписка … #рекомендации ', 'uploader': 'hara_yoimiya',
 'uploader_id': '6582536342634676230', 'uploader_url': 'https://www.tiktok.com/@hara_yoimiya',
 'channel': 'лампочка(!)', 'channel_id': 'MS4wLjABAAAAIAlDx…', 'artists': ['Øneheart'],
 'album': 'watching the stars', 'track': 'watching the stars', 'duration': 60,
 'timestamp': 1688816612, 'view_count': int, 'like_count': int, 'comment_count': int, 'repost_count': int}
```
Note the naming trap. On TikTok `uploader` is the handle and `channel` the display name; on Instagram `uploader` is the display name and `channel` the handle.

Confidence: high (source and tests).

### 2.3 TikTok oEmbed
- `GET https://www.tiktok.com/oembed?url=<video url>` (developers.tiktok.com/doc/embed-videos).
- Doc snapshot of 2026-12-11 (Wayback) shows: `{"version":"1.0","type":"video","width":"325","height":"578","html":"<iframe … src=\"https://www.tiktok.com/player/v1/6718335390845095173?embed_from=oembed&music_info=1&description=1…\">","provider_url":"https://www.tiktok.com","provider_name":"TikTok","embed_product_id":"6718335390845095173","embed_type":"video"}`.
- Doc snapshot of 2024-01-09 showed the older response: `title` (the caption, hashtags included), `author_url`, `author_name` (display name), `thumbnail_url`/`thumbnail_width`/`thumbnail_height`, and `html` as a `blockquote.tiktok-embed` with `data-video-id`, the handle, the caption with `#tag` links and a `♬ <sound>` link.
- My live call to `tiktok.com/oembed` failed (no connection from this network). Whether the live endpoint still returns `title`/`author_name`/`thumbnail_url` next to the new fields is UNVERIFIED. The current doc example drops them, which suggests TikTok followed Meta in stripping metadata.
- `width`/`height` are strings, not ints.

Confidence: high on the doc change; low on live behaviour.

### 2.4 Post page
- yt-dlp `_get_universal_data`: `<script id="__UNIVERSAL_DATA_FOR_REHYDRATION__">` JSON → `__DEFAULT_SCOPE__["webapp.video-detail"].itemInfo.itemStruct`, plus `statusCode` (10216 private post, 10222 private account, 10204 IP blocked; `TikTokIE._real_extract`). An older `<script id="SIGI_STATE|sigi-persisted-data">` is still searched (`_get_sigi_state`). `isContentClassified` marks age-gated posts.
- `itemStruct` keys yt-dlp reads are listed in §2.2. Other likely keys (`imagePost.images[]`, `textExtra[]` hashtag/mention spans, `challenges[]`, `locationCreated`, `poi`, `contents[]`) are UNVERIFIED; no source I read maps them.
- og tags on TikTok pages: UNVERIFIED (page unreachable from here).

Confidence: high on the script id and path; low on other keys.

### 2.5 TikTok post types and their fields
| Type | URL form | Caption | Author | Time | Media | Other |
|---|---|---|---|---|---|---|
| Video | `/@h/video/<id>` | `desc` (hashtags inline) | nickname / uniqueId / uid, secUid | `createTime` | video, cover, music audio | track/artists/album, 5 counts incl. `collectCount` |
| Photo mode | `/@h/photo/<id>` | yes | same | yes | N images + music audio | not extractable by yt-dlp |
| Live | `/@h/live` | title | handle | - | HLS/FLV stream | ephemeral; room id ≠ video id |
| Repost, duet, stitch, story | UNVERIFIED shapes | | | | | |
The id is a 19-digit numeric string, e.g. `7253412088251534594`, which is above 2^53. The handle in the URL is cosmetic: `_create_url` builds `/@_/video/<id>` when the handle is unknown.

## 3. X / Twitter

### 3.1 Official export (archive) and bookmarks API
- Likes: `data/like.js` = `window.YTD.like.part0 = [{like: {tweetId, fullText, expandedUrl}}]` (xf `src/parser.rs` `parse_likes`, last push 2026-12-11). No like time, author, media or post time.
- Bookmarks: a second parser now agrees with MindWeave. xf `parse_bookmarks` reads `bookmarks.js`/`bookmark.js` as `[{bookmark: {tweetId}}]`, and its comment says bookmarks "only contain tweet IDs" (text is joined from the user's own `tweets.js`). Neither repo ships a real sample. Status: probably exists, id only. Still UNVERIFIED against a real 2026 archive.
- API: `GET /2/users/{id}/bookmarks` returns Post objects (§3.3), with no bookmark time and no folder. Pricing is in platform-exports.md §3.

Confidence: medium on likes; low-medium on bookmarks file.

### 3.2 yt-dlp info dict (`yt_dlp/extractor/twitter.py`, `TwitterIE`)
- Data path: GraphQL `TweetResultByRestId` by default (`_selected_api`), `legacy` `statuses/show`, or `syndication` (`cdn.syndication.twimg.com/tweet-result`, also the fallback on HTTP 429). `_graphql_to_legacy` flattens the result to the v1.1 "legacy" status with `user`, `card`, `quoted_status`, `retweeted_status` and `view_count`.
- **Retweets are swapped for the original**: `_extract_status` returns `status['retweeted_status']` when present. The info dict then describes the original post and author, not the retweeter's URL.
- `_real_extract` sets:
  - `id` (tweet id), `title` (`"<name> - <text, t.co links removed, 72 chars>"`)
  - `description` (`full_text`/`text` with every `\n` replaced by a space, which loses newlines)
  - `uploader` (`user.name`), `uploader_id` (`user.screen_name`, the handle), `channel_id` (`user_id_str`, numeric)
  - `uploader_url` (`https://twitter.com/<handle>`), `timestamp` (`created_at`)
  - `view_count`, `like_count` (`favorite_count`), `repost_count` (`retweet_count`), `comment_count` (`reply_count`)
  - `age_limit` (`possibly_sensitive` → 18), `tags` (`entities.hashtags[].text`)
- Media: only non-photo items of `extended_entities.media` from the tweet and its quoted tweet (`(None, 'quoted_status')`). Photos are dropped. Each video yields `{id: media id_str, formats (variants/m3u8), thumbnails (media_url_https?name=<size>), duration (duration_millis/1000), subtitles}`. Several videos become `playlist_result` with entry titles suffixed `#n` and `display_id` = tweet id. Cards (player, broadcast, audiospace, summary, unified_card, amplify) become `url_result`s or formats.
- Text-only or photo-only post: `raise_no_formats('No video could be found in this tweet')`. If the first URL entity points elsewhere, it returns `url_result(expanded_url)`.
- Not read: `note_tweet` (long-post full text), `lang`, `in_reply_to_status_id`, `conversation_id`, quote relation fields, `quote_count`, `bookmark_count`, mentions, alt text, place. A long post's `legacy.full_text` is believed to be the truncated ~280-char form (UNVERIFIED).

Example (yt-dlp `TwitterIE._TESTS`):
```python
{'id': '665052190608723968', 'display_id': '665052190608723968', 'ext': 'mp4',
 'title': 're:Star Wars.*A new beginning is coming December 18.*',
 'description': 'A new beginning is coming December 18. Watch the official 60 second #TV spot for #StarWars: #TheForceAwakens. https://t.co/OkSqT2fjWJ',
 'channel_id': '20106852', 'uploader_id': 'starwars', 'uploader': 're:Star Wars.*',
 'timestamp': 1447395772, 'uploader_url': 'https://twitter.com/starwars',
 'tags': ['TV', 'StarWars', 'TheForceAwakens'], 'age_limit': 0}
```

Syndication JSON, observed today for tweet 1212092628029698048:
- Top-level keys: `__typename, conversation_count, created_at (ISO), display_text_range, edit_control, entities, favorite_count, id_str, in_reply_to_screen_name, in_reply_to_status_id_str, in_reply_to_user_id_str, isEdited, isStaleEdit, lang, mediaDetails[], news_action_type, parent, photos, possibly_sensitive, text, user, video`.
- `user` keys: `{id_str, name, screen_name, profile_image_url_https, verified, is_blue_verified, …}`.
- `mediaDetails[]` items: `{type: "animated_gif", media_url_https, original_info, sizes, video_info, …}`.
- The `parent` object for replies is present.
- `quoted_tweet` is read by yt-dlp when present.
- The endpoint is undocumented and token-gated by a client-computed hash (`_generate_syndication_token`).

Confidence: high (source, tests, one observation).

### 3.3 X API v2 Post object (docs.x.com data dictionary; OpenAPI `api.x.com/2/openapi.json` v2.175)
- Default fields: `id`, `text`, `edit_history_tweet_ids`.
- Optional fields via `tweet.fields`:
  - `author_id`, `created_at` (ISO 8601), `conversation_id` (root post of the thread), `in_reply_to_user_id`
  - `referenced_tweets[] {type, id}`, where `type ∈ {retweeted, quoted, replied_to}` (OpenAPI `PostReferencedPosts` enum)
  - `attachments {media_keys[], poll_ids[], media_source_tweet_id[]}`
  - `entities {hashtags[{start,end,tag}], cashtags[...], mentions[{start,end,username,id}], urls[{start,end,url,expanded_url,display_url,media_key?,images[],title?,description?}], annotations[]}`
  - `note_tweet {text, entities}`: full text of posts over 280 chars
  - `display_text_range`, `lang`, `possibly_sensitive`, `geo {place_id, coordinates{type:"Point",coordinates:[lng,lat]}}`
  - `public_metrics {retweet_count, reply_count, like_count, quote_count, bookmark_count, impression_count}`
  - `media_metadata[] {media_key, alt_text, title, description}`
  - `edit_controls`, `article`, `card_uri`, `community_id`, `context_annotations`, `reply_settings`, `paid_partnership`, `withheld`
- Name mismatch: the OpenAPI `Post` schema properties are named `note_post`, `referenced_posts` and `edit_history_post_ids`. The `tweet.fields` parameter enum in the same file still says `note_tweet` and `referenced_tweets`, as do the data-dictionary examples. Accept both names until a real response is checked.
- Media (`expansions=attachments.media_keys`, `includes.media[]`): `media_key` (e.g. `"13_…"` video, `"16_…"` GIF, `"3_…"` photo), `type ∈ {photo, video, animated_gif}`, `url` (photos), `preview_image_url`, `duration_ms`, `width`, `height`, `alt_text` (images only, ≤1000 chars), `variants[{bit_rate, content_type, url}]`, `public_metrics.view_count`.
- User (`expansions=author_id`): `id`, `name`, `username`, plus optional fields. Place (`expansions=geo.place_id`): `id, full_name, name, country, country_code, place_type, geo, contained_within`.
- Referenced posts come back in `includes.tweets[]` with `expansions=referenced_tweets.id`.

Example (data dictionary, trimmed):
```json
{"data":[{"id":"1212092628029698048","text":"We believe the best future version of our API … https://t.co/yvxdK6aOo2",
  "edit_history_tweet_ids":["1212092628029698048"],"lang":"en","author_id":"2244994945",
  "in_reply_to_user_id":"2244994945",
  "referenced_tweets":[{"type":"replied_to","id":"1212092627178287104"}],
  "entities":{"urls":[{"start":222,"end":245,"url":"https://t.co/yvxdK6aOo2",
     "expanded_url":"https://x.com/LovesNandos/status/1211797914437259264/photo/1",
     "display_url":"pic.x.com/yvxdK6aOo2","media_key":"16_1211797899316740096"}]},
  "public_metrics":{"retweet_count":7,"reply_count":3,"like_count":38,"quote_count":1,"bookmark_count":2,"impression_count":1250}}]}
```
Confidence: high.

### 3.4 X oEmbed
- `GET https://publish.x.com/oembed?url=<status url>` (docs.x.com `x-for-websites/oembed-api`). `publish.twitter.com` also answered today. Params include `maxwidth` (220-550), `hide_media`, `hide_thread`, `omit_script`. No `maxheight`; `height` is always null.
- Observed response keys: `url, author_name (display name), author_url (https://x.com/<handle>), html, width, height (null), type ("rich"), cache_age, provider_name ("X"), provider_url, version`.
- `html` is a `blockquote.twitter-tweet` holding `<p lang="en" dir="ltr">` with the text (t.co links as `pic.twitter.com/…`), then `&mdash; Name (@handle)`, then a link whose text is the date ("December 31, 2019", no time or zone).
- So oEmbed gives text, display name, handle (parsed from `author_url`), a coarse date and language (from the `lang` attribute), all with no token. It gives no media URLs, counts or ids beyond the URL.

Confidence: high (doc and observation).

### 3.5 Post page
Observed (anonymous fetch of a status page, no JS):
- `og:title` = `"Developers (@XDevelopers) on X"`, `og:description` = post text, `og:image` (+`:width`/`:height`/`:type`) = first media thumbnail, `og:url`, `og:type=article`
- `article:author` = `https://x.com/<handle>`, `article:published_time` = `2019-12-31T19:26:16.000Z`
- `twitter:creator` = `@handle`, `al:ios:url` = `twitter://status?id=<id>`
- No `ld+json`.

None of this is documented by X; treat it as best effort. An extension on the rendered page sees the DOM and the GraphQL responses (UNVERIFIED shape; yt-dlp's `_graphql_to_legacy` shows the nesting `tweetResult.result.{legacy, core.user_results.result.legacy, quoted_status_result, note_tweet?}`).

Confidence: medium.

### 3.6 X post types and their fields
| Type | Signal (API v2) | Text | Author | Time | Media | Relation |
|---|---|---|---|---|---|---|
| Text post | no attachments | `text` | name/username/id | `created_at` | - | - |
| Long post | `note_tweet` present | `note_tweet.text` (full), `text` truncated | same | same | maybe | - |
| Photo(s) / video / GIF / mixed | `attachments.media_keys` | yes | same | same | ordered `media_key` list, alt text on photos | - |
| Reply | `referenced_tweets[type=replied_to]`, `in_reply_to_user_id` | yes | same | same | maybe | parent id |
| Thread item | reply to own post, same `conversation_id` | yes | same | same | maybe | root id; position not given |
| Quote | `referenced_tweets[type=quoted]` | own text | same | same | own + quoted media | quoted id |
| Repost (retweet) | `referenced_tweets[type=retweeted]`; `text` = `RT @h: …` (UNVERIFIED) | original's | reposter vs original | both | original's | original id |
| Poll | `attachments.poll_ids` | yes | | | | |
| Article, Space, broadcast | `article`; card `audiospace`/`broadcast` | title/body | | | stream | live/ephemeral |

## 4. Field → channel matrix
Key: Y = present, P = partial or derived, - = absent, ? = UNVERIFIED. "page" = embedded JSON or meta on the post page.

**Instagram**
| Field | export | yt-dlp | oEmbed | page JSON |
|---|---|---|---|---|
| url / shortcode | Y | Y (id) | Y (permalink) | Y |
| numeric media id (pk) | - | P (derivable) | - | Y |
| caption | P (new dialect `Caption`) | Y | - | Y |
| author handle / name / id | handle | Y / Y / Y | - | Y |
| published_at | - | Y | - | Y |
| saved_at | Y (posts; not collection members) | - | - | - |
| collections | Y (names) | - | - | - |
| media list + kinds | - | P (videos; carousel images as thumbnails) | - | Y |
| carousel order | - | Y (entries order) | - | Y |
| alt text | - | - | - | Y (`accessibility_caption`) |
| duration / thumbnail | - | Y / Y | - / - (removed 2025) | Y |
| music | - | - | - | ? |
| hashtags / mentions | P (`Hashtags` group) | - (inside caption) | - | P (caption regex; usertags) |
| location | - | - | - | Y logged in only |
| counts | - | Y (views, likes, comments) | - | Y |
| language | - | - | - | - |
| post type | P (URL path) | P (playlist vs not) | - | Y (`media_type`) |

**TikTok**
| Field | export | yt-dlp | oEmbed (2026 doc / 2024 doc) | page JSON |
|---|---|---|---|---|
| url / video id | Y | Y | Y (`embed_product_id`) | Y |
| caption | - | Y | - / Y (`title`) | Y |
| author handle / name / id | P (in URL) | Y / Y / Y (+secUid) | - / name + url | Y |
| published_at | - | Y | - | Y |
| saved_at | Y (zone-less) | - | - | - |
| collections | - | - | - | - |
| media list + kinds | - | video + music audio; slideshow images missing | - | Y (images ?) |
| duration / thumbnail | - | Y / Y | - / Y | Y |
| music (track, artists, album) | P (Favorite Sounds is a separate list) | Y | - / P (inside html) | Y |
| hashtags / mentions | - | - (inside desc) | - / P (html links) | ? (`textExtra`) |
| location | - | - | - | ? |
| counts (incl. saves) | - | Y | - | Y |
| language | - | - | - | ? |
| post type | - | P (`/video/` only) | `embed_type` | ? |

**X**
| Field | archive | yt-dlp | oEmbed | API v2 | page meta |
|---|---|---|---|---|---|
| url / tweet id | Y (id) | Y | Y | Y | Y |
| text | P (likes `fullText`; bookmarks none) | P (newlines lost; long posts truncated ?) | Y (html) | Y (+`note_tweet`) | Y (`og:description`) |
| author name / handle / id | - | Y / Y / Y | Y / Y / - | Y (expansion) | Y / Y / - |
| published_at | - | Y | P (date only) | Y | Y |
| saved_at | - | - | - | - | - |
| collections (folders) | - | - | - | separate endpoints (?) | - |
| media list + kinds + order | - | videos/GIFs only | - | Y | first image only |
| alt text | - | - | - | Y | - |
| duration / thumbnail | - | Y / Y | - | Y / Y | - / Y |
| hashtags / mentions | - | hashtags (`tags`) | P (html links) | Y (with indices) | - |
| location | - | - | - | Y (`geo`, place) | - |
| counts | - | Y (no quotes/bookmarks) | - | Y | - |
| language | - | - | Y (`lang` attr) | Y | - |
| quoted / parent / retweet | - | retweet → original; quoted videos merged | P (hide_thread) | Y | - |
| thread | - | - | - | P (`conversation_id`, no position) | - |

## 5. Shape problems in SavedPost v1 (tested, not redesigned)
1. **IDs overflow JSON numbers.** TikTok ids (`7253412088251534594`), tweet ids and Instagram pks exceed 2^53. `external_id` must be specified as a string, or JS clients corrupt it.
2. **`external_id` is ambiguous.** On Instagram the shortcode and the numeric pk both identify a post. They convert both ways (`_id_to_pk`, `_pk_to_id`), but private/share permalinks carry a 28-char suffix that the pk form drops. Carousel children have their own pk. On X, a retweet has its own id, distinct from the original's, and edits create new ids (`edit_history_tweet_ids`). The spec should say which form each platform uses. The TikTok video id and the tweet id are stable; handles in URLs are not.
3. **No post type.** reel/photo/carousel/slideshow/story/live/reply/quote/repost/thread are only inferable (URL path, `media_type`, `referenced_tweets`). With no field, every consumer re-derives the type, or it lands in `extra` unnamed.
4. **No relation fields.** Quoted post, parent, repost-of and thread root/position have nowhere to go except `extra`. For a repost, it is undefined whether `author`/`text` belong to the reposter (the saved URL) or the original (what yt-dlp returns).
5. **`media[]` is too thin.** It lacks order semantics (carousel order needs a spec rule: "array order = display order"), per-item id, alt text, thumbnail/preview, duration, width/height and mime. Instagram per-item `accessibility_caption` and X `alt_text` would be lost.
6. **`kind: audio` is overloaded.** A TikTok music track (`track`/`artists`/`album`) is a separate audio asset, not the video's sound, and music metadata has no home. A TikTok slideshow from yt-dlp yields only audio, so `media` would wrongly say "audio post".
7. **Media URLs are short-lived.** Instagram/TikTok CDN URLs are signed and expire (UNVERIFIED exact TTL). They are fine as fetch hints, wrong as stored media. Nothing marks a URL as expiring or says when it was fetched.
8. **`author` has no stable id.** Handles change on all three platforms. The stable keys are `user.pk` (IG), `uid`/`secUid` (TikTok) and `author_id` (X). `name` vs `handle` mapping differs per yt-dlp extractor (IG `uploader`=name, `channel`=handle; TikTok the reverse; X `uploader`=name, `uploader_id`=handle), which is easy to get wrong in adapters.
9. **`title` has no real source.** None of the three has a post title (IG `title` is rare and IGTV-only). yt-dlp synthesises "Video by x", "Post by x", "Name - text…" or a 72-char truncation, and the 2024 TikTok oEmbed `title` is the caption. Adapters must not copy these, or titles duplicate `text`.
10. **`text` fidelity.** For X long posts the text is in `note_tweet.text` and `text` is truncated. yt-dlp's X `description` flattens newlines and keeps t.co links (expansions live in `entities.urls`). TikTok/IG hashtags are only inline. With no `entities`, mentions/hashtags/links must be re-derived by regex, and X's index-based entities break if text is normalised.
11. **Counts, language, location, duration and sensitivity all have no slot.** Counts are snapshots and need an observed-at time, or they mislead.
12. **Time gaps.** `published_at` is missing from every export, and X oEmbed has only a date with no zone. TikTok export `Date` (`saved_at`) has no zone. Instagram collection members have no `saved_at`. X bookmarks have no `saved_at` from either archive or API. The spec should allow a missing `saved_at` with import time as a separate field, not guess.
13. **`collections` is mostly empty.** TikTok exports have no favourite collections, the X archive has no folders, and only Instagram fills it. That is fine, but a name-only list can't tell a renamed collection from a new one.
14. **Granularity.** yt-dlp returns a playlist for an IG carousel and for multi-video X posts. The spec should state one SavedPost per post, with items in `media[]`, never one per entry.
15. **Ephemeral content.** For stories and lives, the URL dies (24 h, or stream end), so `url`-only records are unrecoverable. Nothing flags this.

## Sources
- yt-dlp extractors (master): https://github.com/yt-dlp/yt-dlp/blob/master/yt_dlp/extractor/instagram.py (`_pk_to_id`, `_id_to_pk`, `InstagramBaseIE._extract_product`, `_extract_product_media`, `InstagramIE._real_extract`, `InstagramStoryIE`); https://github.com/yt-dlp/yt-dlp/blob/master/yt_dlp/extractor/tiktok.py (`_get_universal_data`, `_get_sigi_state`, `_extract_web_data_and_status`, `_parse_aweme_video_app`, `_parse_aweme_video_web`, `_extract_web_formats`, `TikTokIE`, `TikTokVMIE`, `TikTokLiveIE`); https://github.com/yt-dlp/yt-dlp/blob/master/yt_dlp/extractor/twitter.py (`_graphql_to_legacy`, `_call_syndication_api`, `_extract_status`, `TwitterIE._real_extract`)
- yt-dlp issues: https://github.com/yt-dlp/yt-dlp/issues/12999 , /15469 , /15764
- Instaloader: https://github.com/instaloader/instaloader/blob/master/instaloader/structures.py (`Post.from_iphone_struct`, Polaris normaliser, `caption_hashtags`, `location`)
- Instagram export parsers: see instagram-export.md; https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts
- TikTok export: https://github.com/abrignoni/RLEAPP/blob/main/scripts/artifacts/tikTokArchiveJson.py (`_PATHS`, `_roots`, `_tt_ts`, `_x_favorite_*`)
- X archive: https://github.com/Dicklesworthstone/xf/blob/main/src/parser.rs (`parse_likes`, `parse_bookmarks`); https://github.com/abhid1234/MindWeave
- Meta oEmbed: https://developers.facebook.com/blog/post/2026/06/15/tokenless-access-to-meta-oembed-apis/ ; https://developers.facebook.com/blog/post/2025/04/08/oembed-updates/ ; https://developers.facebook.com/docs/instagram-platform/oembed (still shows removed fields; stale)
- TikTok oEmbed: https://developers.tiktok.com/doc/embed-videos (via https://web.archive.org/web/20261211235519/https://developers.tiktok.com/docs/en/embed-videos and https://web.archive.org/web/20240109145438/https://developers.tiktok.com/doc/embed-videos/)
- X API: https://docs.x.com/x-api/fundamentals/data-dictionary ; https://docs.x.com/x-api/fundamentals/conversation-id ; https://docs.x.com/x-api/fundamentals/expansions ; https://api.x.com/2/openapi.json (v2.175)
- X oEmbed: https://docs.x.com/x-for-websites/oembed-api ; observed https://publish.twitter.com/oembed?url=https://twitter.com/XDevelopers/status/1212092628029698048
- Observations (2026-12-13, anonymous, one sample each): Instagram oEmbed for `/reel/Chunk8-jurw/`; Instagram reel page HTML; x.com status page meta tags; `cdn.syndication.twimg.com/tweet-result` for tweet 1212092628029698048
