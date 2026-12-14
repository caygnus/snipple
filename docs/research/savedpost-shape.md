# SavedPost (`snipple.post.v1`) shape: evaluation and decision (2026-12-13)

This combines three research notes: [post-shapes-instagram-tiktok-x.md](post-shapes-instagram-tiktok-x.md), [post-shapes-youtube-reddit-linkedin-web.md](post-shapes-youtube-reddit-linkedin-web.md) and [post-format-standards.md](post-format-standards.md). They call the format `savebench.post.v1`; its name is now `snipple.post.v1`. The user approved every addition below on 2026-12-13 (README D43). `pkg/sources` and the OpenAPI contract carry the resulting format.

## 1. The v1 draft, tested

```
{url, platform, external_id, title, text, author{name, handle, url}, published_at, saved_at,
 collections[], media[{kind: video|audio|image, url}], extra}
```

What breaks on real data:
- **Identity.** TikTok, X and Instagram numeric ids are 19 digits, above 2^53, so they must be JSON strings. Each platform has more than one id for a post: Instagram's shortcode vs its pk, Reddit `t3_` vs `t1_`, LinkedIn activity vs ugcPost vs share, and X retweet and edit ids.
- **No type.** A post, a comment, a video, an article, a reel or a carousel all look the same.
- **No relations.** Quotes, replies, crossposts and reshares can only go in `extra`, and nothing says whose text a repost carries.
- **Media too thin.** There is no order rule, alt text, thumbnail, size or duration. `audio` covers both an audio post and a TikTok music track.
- **Captions and transcripts have no home.** YouTube auto captions and LinkedIn's on-page transcript could replace paid transcription.
- **Missing fields every source has:** language, hashtags, a sensitive flag, a subreddit or community, a site name, the author's stable id and the edit time.
- **Times.** Exports rarely carry `published_at`. `saved_at` is missing from Reddit, X bookmarks and Instagram collection members, and has no timezone on TikTok.
- **Titles.** Instagram, TikTok, X and LinkedIn have no title. yt-dlp makes them up ("Video by x", a 72-character cut, a decorated `og:title`).

## 2. Which channel can fill each new field

Y = yes, P = partial, - = no. "Best channel" is where adapters should take it from.

| Field | Instagram | TikTok | X | YouTube | Reddit | LinkedIn | Web | Best channel |
|---|---|---|---|---|---|---|---|---|
| `kind` / `subtype` | Y (`media_type`, URL path) | P (URL, slideshow) | Y (`referenced_tweets`) | Y (`media_type`, `live_status`) | Y (`t1`/`t3`, `is_gallery`) | P (page type) | P (OG/LD type) | adapter, from the URL first |
| `language` | - | ? | Y (API, oEmbed) | Y (`defaultAudioLanguage`, `-orig` caption) | - | - | P (`html lang`) | API, then readability |
| `tags` (hashtags) | P (caption regex) | P (caption regex) | Y (entities) | Y (`tags`) | P (flair) | P (keywords, video) | P (`article:tag`) | API, else caption regex |
| `summary` (source excerpt) | - | - | - | - | - | P (`og:description`) | Y (readability `Excerpt()`) | readability |
| `author.id` | Y (pk) | Y (uid) | Y (`author_id`) | Y (`UC…`) | Y (`t2_…`) | - | - | yt-dlp / API |
| `author.avatar_url` | Y (page) | Y | Y (API) | Y (API) | - | - | - | yt-dlp / API |
| `media[].alt` | Y (`accessibility_caption`) | - | Y (API `alt_text`) | - | P (gallery caption) | - | P (`og:image:alt`) | page JSON / API |
| `media[].duration`, `thumbnail_url`, `width`, `height` | Y | Y | Y (API) | Y | P (video) | P | - | yt-dlp |
| `quote` / `in_reply_to` | - | - | Y (API) | - | Y (crosspost, comment parent) | P (reshare, unverified) | - | API / `.json` |
| `card` | - | - | Y (API `entities.urls`) | - | Y (link post) | Y (link share) | - | API / page |
| `sensitive` | - | - | Y (`possibly_sensitive`) | Y (`age_limit`) | Y (`over_18`) | - | - | API / yt-dlp |
| `community` | - | - | - | - | Y (subreddit) | - | - | `.json` / URL |
| `site_name` | - | - | - | - | - | - | Y (`SiteName()`) | readability |
| `edited_at` | - | - | P (edit history) | - | Y (`edited`) | - | P (`article:modified_time`) | API / page |
| `transcript` / `captions` | - | - | - | Y (subs, auto subs) | P (HLS subs) | Y (VTT + transcript) | - | yt-dlp / page JSON-LD |
| `text_partial` | P (oEmbed has none) | P | Y (truncated `text` without `note_tweet`) | - | - | Y (`og:description` cut) | Y (paywall) | adapter sets it |

## 3. The decided shape

```
SavedPost {
  url, platform?, external_id? (string),
  kind?, subtype?,                         # open slugs; known kinds: post comment article video image audio document link text
  title?, text?, text_partial?, summary?, language?, tags?: string[],
  author?: {id?, name?, handle?, url?, avatar_url?},
  community?, site_name?,
  published_at?, edited_at?, saved_at?,
  sensitive?, note?, collections?: string[],
  media?: [{kind: video|audio|image|document, url, id?, alt?, mime_type?, width?, height?, duration?, thumbnail_url?}],
  transcript?, captions?: [{url, language?, auto?}],
  card?: {url, title?, description?, image_url?},
  quote?: PostRef, in_reply_to?: PostRef,  # PostRef = the same fields minus quote, in_reply_to, collections, note, saved_at
  extra?: object
}
```

Names that differ from the standards report: `author.avatar_url` and `card.image_url` (not `avatar` and `image`), to match the API's other `*_url` fields (`thumbnail_url`, `icon_url`). `duration` is a number of seconds.

## 4. Rules written into the schema description

1. `external_id` is a string, in each platform's most durable form:

   | Platform | `external_id` |
   |---|---|
   | instagram | shortcode (carousel children's pks go in `media[].id`) |
   | tiktok | video id (19 digits) |
   | x | the post id of the original post (a retweet is saved as the original) |
   | youtube | 11-character video id |
   | reddit | fullname: `t3_<id>` for a post, `t1_<id>` for a comment |
   | linkedin | `urn:li:activity:<id>`; when the URL only has a `ugcPost` or `share` URN, that URN as-is |
   | web | none (the canonical URL is the key) |

   Dedupe stays on `canonical_url`, and adapters build it from the same id, so the two agree.
   shortcut: LinkedIn `ugcPost`/`share` URLs don't dedupe against the activity URL of the same post. Upgrade by resolving the activity URN in the fetcher if duplicates show up.
2. `text` is plain text: transformers strip HTML, and raw HTML may go in `extra.html`. For X, use `note_tweet.text` when present, accepting `note_post` as an alias. `text_partial: true` when only a truncated text was available.
3. Times are RFC 3339. Transformers convert unix seconds, `YYYYMMDD` and zone-less times (zone-less times are read as UTC). A missing `saved_at` becomes the time the server receives the post.
4. `title` is the source's own title only: never "Video by x", a 72-character cut, or a decorated `og:title`. An empty title is filled later by the pipeline.
5. A repost is saved as the original post, with the reposter in `extra.reposted_by`. A carousel, gallery or multi-video post is one SavedPost, with its items in `media[]` in display order.
6. `media[].url` and `captions[].url` are fetch hints: they may expire, are never shown to users, and are fetched only through the fetcher, behind the egress proxy. A TikTok music track is not media: it goes in `extra.music` `{track, artists, album}`.
7. `tags` are the author's hashtags without `#`. The user's own labels from other save apps (Karakeep, Raindrop and Readeck tags) go in `collections`.
8. `summary` is the source's own excerpt, never Snipple's AI summary.
9. Kept in `extra`, with these names: `counts` `{likes, comments, views, shares, observed_at}`, `mentions`, `location`, `chapters`, `music`, `reposted_by`, `thread`, `content_warning`, `html`, `activity_urn`.
10. Not adopted: JSON-LD `@context`, `contentMap` and `authors[]`.
