# Post format standards: what `savebench.post.v1` can reuse (2026-12-13)

Read-only research. Field names come from the primary spec or source file listed under each section; versions and dates are given where the source shows them. "UNVERIFIED" means a search snippet or memory is the only support. Examples are trimmed; where an example is built from a field list rather than copied, it says so. No accounts were used.

Our draft, for reference (`docs/architecture.md` calls the same shape `snipple.post.v1`):
`SavedPost v1 = { url*, platform, external_id, title, text, author {name, handle, url}, published_at, saved_at, collections [names], media [{kind: video|audio|image, url}], extra }`

## 1. ActivityStreams 2.0 / ActivityPub, as Mastodon uses it

**W3C AS2 Vocabulary** (Recommendation, 2017): object types `Note` (short, usually under a paragraph), `Article` (multi-paragraph), `Page` (web page), `Image`, `Video`, `Audio`, `Document`. `Mention` is a subtype of `Link`. Properties used for a post:
- `attributedTo` (author, need not be an Actor), `content` (body, HTML unless `mediaType` says otherwise), `summary` (HTML), `name` (plain text, no markup), `published`, `updated`, `url`, `attachment`, `tag` (linked by reference), `inReplyTo`, `replies`, `context`, `location`, `icon`, `image`, `preview`, `duration` (xsd:duration, e.g. `PT2M`).
- `Link` properties: `href`, `mediaType`, `name`, `hreflang`, `width`, `height`, `rel`.
- Language (AS2 Core section 4.7): `content`, `name`, `summary` are either a string or `contentMap` / `nameMap` / `summaryMap`, objects keyed by BCP 47 tag; `"und"` means unknown. A default can go in `@context` as `@language`.
- Not in the W3C vocabulary: `Hashtag`, `sensitive`. Both are extensions in the `as:` namespace that Mastodon documents (`as:sensitive` hides media by default; `as:Hashtag` is a `Link` subtype whose `name` holds `#tag`, lower-cased by Mastodon).

**Quotes.** FEP-044f (status DRAFT, received 2025-04-03) defines `quote` (`https://w3id.org/fep/044f#quote`), a URI of the quoted object, plus a consent mechanism (`interactionPolicy.canQuote`). It lists competing names still seen in the wild: `quoteUrl` (`as:quoteUrl`), `quoteUri` (fedibird), `_misskey_quote`. Mastodon reads `quoteUri`, `quoteUrl` and `_misskey_quote` for compatibility and accepts only the first quote.

**Mastodon ActivityPub intake:** first-class types are `Note` and `Question` (poll). `Article`, `Page`, `Image`, `Audio`, `Video`, `Event` are converted best-effort: text from `content`, else `name`; `url` appended; `summary` becomes the content warning; `icon` becomes the thumbnail. Image extensions: `toot:focalPoint`, `toot:blurhash`.

**Mastodon REST `Status` entity** (the shape most clients and exporters see):
`id`, `uri` (federation id), `url` (public web page, nullable), `created_at`, `edited_at`, `account`, `content` (HTML), `text` (plain source, only returned for deleted statuses), `spoiler_text` (content warning), `sensitive`, `visibility` (`public|unlisted|private|direct`), `language` (ISO 639-1), `media_attachments`, `mentions`, `tags`, `emojis`, `card`, `poll`, `in_reply_to_id`, `in_reply_to_account_id`, `reblog` (the boosted Status), `quote` (Quote or ShallowQuote), `quote_approval`, `replies_count`, `reblogs_count`, `favourites_count`, `quotes_count`, `application {name, website}`, and viewer flags `bookmarked`, `favourited`, `pinned`.
- `MediaAttachment`: `id`, `type` (`unknown|image|gifv|video|audio`), `url`, `preview_url`, `remote_url`, `description` (alt text), `blurhash`, `meta.original {width, height, size, aspect}` for images, `{width, height, frame_rate, duration, bitrate}` for video, `meta.focus {x, y}`.
- `Account`: `id`, `username`, `acct` (`user@domain`), `display_name`, `url`, `uri`, `avatar`, `avatar_static`, `note`, `bot`.
- `PreviewCard`: `url`, `title`, `description`, `type` (`link|photo|video|rich`, labelled as the oEmbed types), `authors`, `author_name`/`author_url` (deprecated 4.3.0), `provider_name`, `provider_url`, `html`, `width`, `height`, `image`, `embed_url`, `blurhash`, `published_at`.

Example (built from the property lists above, not copied):
```json
{"type": "Note", "id": "https://mastodon.social/users/alice/statuses/1",
 "url": "https://mastodon.social/@alice/1", "attributedTo": "https://mastodon.social/users/alice",
 "published": "2026-11-02T09:00:00Z", "sensitive": false, "summary": null,
 "contentMap": {"en": "<p>Fermenting chillies <a href=\"...\" rel=\"tag\">#ferment</a></p>"},
 "attachment": [{"type": "Document", "mediaType": "image/jpeg", "url": "https://.../a.jpg",
                 "name": "Jar of red chillies", "width": 1200, "height": 900}],
 "tag": [{"type": "Hashtag", "name": "#ferment", "href": "https://mastodon.social/tags/ferment"},
         {"type": "Mention", "name": "@bob@example.com", "href": "https://example.com/users/bob"}],
 "inReplyTo": null, "quote": "https://example.com/users/carol/statuses/9"}
```

Maps to ours: `url` → `url`; `id`/`uri` → `external_id`; `attributedTo`/`account` → `author` (`acct` → `handle`, `display_name` → `name`, `url` → `url`, `uri` → missing `author.id`, `avatar` → missing); `content` (HTML) → `text` after stripping tags; `name` → `title`; `published`/`created_at` → `published_at`; `updated`/`edited_at` → missing; `attachment`/`media_attachments` → `media` (`description`/`name` alt text, `width`, `height`, `duration`, `mediaType` all missing); `tag` → missing `tags`/`mentions`; `inReplyTo`, `quote`, `reblog`, `card`, `sensitive`, `language`, `spoiler_text` → missing.

Confidence: high for field names (W3C TR, Mastodon docs, FEP text read directly). Medium on which quote property wins long term: FEP-044f is still a draft.

## 2. Bluesky / AT Protocol

Read from `bluesky-social/atproto`, `packages/api/lexicons/app/bsky/**` on `main` (the newest lexicon here, `embed/gallery.json`, last changed 2026-10-15).

**Record `app.bsky.feed.post`** (required: `text`, `createdAt`):
- `text` (plain text, max 300 graphemes / 3000 bytes, may be empty if there are embeds)
- `facets[]`: `{index: {byteStart, byteEnd}, features: [...]}`, with features `#mention {did}`, `#link {uri}`, `#tag {tag}`. Offsets are UTF-8 **byte** offsets.
- `reply`: `{root: strongRef, parent: strongRef}`
- `embed`: union of `app.bsky.embed.images`, `.video`, `.gallery`, `.external`, `.record`, `.recordWithMedia`
- `langs[]` (max 3), `labels` (self-labels, "effectively content warnings"), `tags[]` (max 8, hashtags not in the text), `createdAt` ("client-declared"), deprecated `entities`.

**Embeds** (record form → view form):
- `images.image {image: blob, alt (required), aspectRatio {width, height}}`, max 4; view `{thumb, fullsize, alt, aspectRatio}`.
- `video {video: blob mp4, alt, aspectRatio, captions[{lang, file}], presentation}`; view `{cid, playlist (HLS URL), thumbnail, alt, aspectRatio}`.
- `gallery` (new) items `{image, alt (required), aspectRatio (required)}`, max 20.
- `external.external {uri, title, description, thumb}` (link card); view adds `createdAt`, `updatedAt`, `readingTime`, `source {uri, title, icon}`.
- `record {record: strongRef}` (quote post); view `viewRecord {uri, cid, author, value, replyCount, repostCount, likeCount, quoteCount, embeds, indexedAt, editedAt}` or `viewNotFound` / `viewBlocked` / `viewDetached`.
- `recordWithMedia {record, media}`: quote plus images/video/gallery/external.

**View `app.bsky.feed.defs#postView`**: `uri`, `cid`, `author` (`profileViewBasic`: `did`, `handle`, `displayName`, `avatar`, `createdAt`, ...), `record`, `embed`, `bookmarkCount`, `replyCount`, `repostCount`, `likeCount`, `quoteCount`, `indexedAt`, `editedAt`, `labels`, `threadgate`.

**Identity.** A post is `at://<authority>/app.bsky.feed.post/<rkey>`, e.g. `at://did:plc:vwzwgnygau7ed7b7wt5ux7y2/app.bsky.feed.post/3k5nobkf2w72g`. The spec allows a handle or DID as authority but says handle-based AT URIs "are not durable" and DIDs are best practice. A strong reference is `{uri, cid}`; the CID pins one content version.

Example (record form, trimmed):
```json
{"$type": "app.bsky.feed.post", "text": "Great thread on #ferment by @bob.bsky.social",
 "createdAt": "2026-11-02T09:00:00.000Z", "langs": ["en"],
 "facets": [{"index": {"byteStart": 16, "byteEnd": 24}, "features": [{"$type": "app.bsky.richtext.facet#tag", "tag": "ferment"}]}],
 "reply": {"root": {"uri": "at://did:plc:.../app.bsky.feed.post/3k...", "cid": "bafy..."}, "parent": {"uri": "...", "cid": "..."}},
 "embed": {"$type": "app.bsky.embed.images", "images": [{"image": {"$type": "blob", "...": "..."}, "alt": "Jar of chillies", "aspectRatio": {"width": 4, "height": 3}}]}}
```

Maps to ours: `uri` (AT URI with DID) → `external_id`; bsky.app web URL → `url`; `author.did` → missing `author.id`, `handle` → `handle`, `displayName` → `name`; `text` → `text` (already plain); `createdAt` → `published_at`; `editedAt` → missing; `langs` → missing; `facets`/`tags` → missing; `embed.images`/`video` → `media` (`alt`, `aspectRatio`, `thumbnail` missing); `external` → missing card; `record` → missing quote; `reply` → missing parent; `labels` → missing sensitive.

Confidence: high (lexicon JSON read from source). `gallery` is recent and may still change.

## 3. schema.org

`SocialMediaPosting`: Thing > CreativeWork > Article > SocialMediaPosting; subtypes `BlogPosting`, `DiscussionForumPosting`. Its own property is `sharedContent` (a CreativeWork such as an image, video or clip shared in the post). Inherited and relevant: `headline`, `articleBody`, `text`, `abstract`, `description` (Thing), `author`, `datePublished`, `dateModified`, `dateCreated`, `inLanguage`, `keywords`, `about`, `mentions`, `image` (Thing), `video`, `associatedMedia`, `url`, `identifier` (Thing), `comment`, `commentCount`, `interactionStatistic`, `isBasedOn`, `contentLocation`.

`VideoObject`: `duration` (ISO 8601, from MediaObject), `contentUrl` ("actual bytes", MediaObject), `embedUrl`, `encodingFormat`, `width`, `height`, `uploadDate`, `thumbnailUrl`, `thumbnail`, `transcript` and `caption` (VideoObject's own), `embeddedTextCaption`. ImageObject's own properties (`caption`, `embeddedTextCaption`) were not on the page I read: UNVERIFIED.

`interactionStatistic` takes `InteractionCounter {interactionType, userInteractionCount}`: UNVERIFIED (memory, not fetched).

Example (trimmed from the SocialMediaPosting page):
```json
{"@context": "https://schema.org", "@type": "SocialMediaPosting",
 "@id": "https://www.pinterest.com/pin/201887995769400347/", "datePublished": "2014-03-04",
 "author": {"@type": "Person", "name": "Ryan Sammy", "url": "https://www.pinterest.com/ryansammy/"},
 "headline": "Leaked new BMW 2 series (m235i)",
 "sharedContent": {"@type": "WebPage", "headline": "...", "url": "http://www.reddit.com/r/BMW/comments/1oyh6j/..."}}
```

Maps to ours: `url`; `identifier` → `external_id`; `headline` → `title`; `articleBody`/`text` → `text`; `description`/`abstract` → missing summary; `author {name, url}` → `author`; `datePublished` → `published_at`; `dateModified` → missing; `inLanguage` → missing; `keywords` → missing tags; `video`/`image`/`associatedMedia` → `media`; `sharedContent` → missing quote/card. Worth knowing because many pages embed this JSON-LD, so the generic `web` adapter can read it.

Confidence: high for SocialMediaPosting and VideoObject (schema.org pages read). Low for ImageObject and InteractionCounter details.

## 4. JSON Feed 1.1

Item fields: `id` (required, string), `url`, `external_url`, `title`, `content_html`, `content_text` (at least one of the two), `summary`, `image`, `banner_image`, `date_published`, `date_modified` (RFC 3339), `authors[]`, `tags[]` (strings), `language`. Author: `{name, url, avatar}`, at least one present. Attachment: `{url*, mime_type*, title, size_in_bytes, duration_in_seconds}`.

Example (built from the field list):
```json
{"id": "at://did:plc:.../app.bsky.feed.post/3k...", "url": "https://bsky.app/profile/alice/post/3k...",
 "content_text": "Fermenting chillies #ferment", "date_published": "2026-11-02T09:00:00Z",
 "authors": [{"name": "Alice", "url": "https://bsky.app/profile/alice", "avatar": "https://.../a.jpg"}],
 "tags": ["ferment"], "language": "en",
 "attachments": [{"url": "https://.../v.mp4", "mime_type": "video/mp4", "duration_in_seconds": 42}]}
```

Maps to ours: nearly one to one. `id` → `external_id`; `url` → `url`; `external_url` → missing card URL; `content_text` → `text`; `content_html` → none; `summary` → missing; `image` → our first image media; `authors[]` (array) vs our single `author`; `avatar` → missing; `tags` → missing; `language` → missing; `attachments` → `media` but with `mime_type`, `size_in_bytes`, `duration_in_seconds` that we lack and no `kind`. No alt text, no width/height. No notion of the person who saved it (no `saved_at`, `note`, collections).

Confidence: high (spec page read).

## 5. Save and read-later apps

**Karakeep** (`packages/shared/import-export/exporters.ts`, last commit 2026-07-26). Export file is `{bookmarks: [...], lists: [...]}`. Bookmark: `createdAt` (unix **seconds**, deliberately the last-saved date), `title`, `tags[]` (names), `lists[]` (list ids), `content` = `{type: "link", url}` or `{type: "text", text}` or null (asset bookmarks are excluded from export), `note`, `archived`. List: `{id, name, description, icon, type: manual|smart, query, parentId}`. The in-app model (`packages/shared/types/bookmarks.ts`) is richer: link content has `url, title, description, imageUrl, favicon, author, publisher, datePublished, dateModified, crawledAt, crawlStatus`, plus asset ids for screenshot, PDF, video, full-page archive; bookmarks have `summary` (AI), `note`, `favourited`, `archived`, `source` (`api|web|cli|mobile|extension|singlefile|rss|import`).
```json
{"bookmarks": [{"createdAt": 1762074000, "title": "Chilli ferment", "tags": ["food"], "lists": ["abc123"],
  "content": {"type": "link", "url": "https://www.instagram.com/p/XYZ/"}, "note": "try in May", "archived": false}],
 "lists": [{"id": "abc123", "name": "Recipes", "description": null, "icon": "<emoji>", "type": "manual", "query": null, "parentId": null}]}
```

**Readeck** (`docs/api/bookmarks/types.yaml` on Codeberg, last commit 2026-07-30). `bookmarkSummary`: `id`, `href`, `created`, `updated`, `state` (0 loaded, 1 error, 2 loading), `loaded`, `url`, `title`, `site_name`, `site` (host), `published` (nullable), `authors[]` (strings), `lang`, `text_direction` (`ltr|rtl`), `document_type`, `type` (`article|photo|video`), `has_article`, `description` (always unformatted text), `note`, `is_deleted`, `is_marked`, `is_archived`, `read_progress`, `labels[]`, `word_count`, `reading_time`, `resources {article, icon, image, thumbnail, log, props}`. `bookmarkInfo` adds `read_anchor`, `omit_description`, and `links[] {url, domain, title, is_page, content_type}`. Highlights are annotations with `start_selector/start_offset/end_selector/end_offset`, `text`, `created`.

**Raindrop.io** (developer.raindrop.io/v1/raindrops). Raindrop: `_id`, `link`, `title` (≤1000), `excerpt` (≤10000), `note` (≤10000), `type` (`link|article|image|video|document|audio`), `cover`, `media[] {link}`, `tags[]`, `collection.$id`, `created`, `lastUpdate`, `domain`, `important`, `broken`, `cache {status, size, created}`, `creatorRef {_id, fullName}`, `file {name, size, type}`, `highlights[] {_id, text, color, note, created}`, `reminder {data}`. Docs warn undocumented fields may change.

**Pocket.** Shut down 2025-07-08; export window closed in late 2025 (Mozilla support pages give October 8 and November 12 in different revisions). The export was a CSV of URLs and titles; whether it carried tags is disputed in user reports, and one report saw a `cursor` column after `time_added`. Exact header: UNVERIFIED. Only relevant for parsing old files.

**Omnivore.** Archived after the 2024 shutdown; not researched beyond that. UNVERIFIED.

Maps to ours: all three treat the **user's** data as first-class where social standards do not: `note` (all three), user labels (`tags`/`labels`), folders (`lists`/collection), favourite flag (`favourited`/`is_marked`/`important`), `archived`, highlights (Readeck, Raindrop), save time (`createdAt`/`created`). Item type: Readeck `type`, Raindrop `type`, Karakeep `content.type`. Excerpt: `description`/`excerpt`. Our draft has `collections` and `saved_at` but no `note`, `summary` or `kind`. Note the naming clash: in these apps `tags` are the user's labels; in AS2, Mastodon, Bluesky and JSON Feed `tags` are the author's hashtags.

Confidence: high for Karakeep, Readeck and Raindrop (source files and official API docs). Low for Pocket and Omnivore.

## 6. oEmbed 1.0

All types: `type` (`photo|video|link|rich`), `version` ("1.0"), optional `title`, `author_name`, `author_url`, `provider_name`, `provider_url`, `cache_age`, `thumbnail_url` + `thumbnail_width` + `thumbnail_height` (all three or none). `photo` requires `url, width, height`; `video` and `rich` require `html, width, height`; `link` must not include `url` or `html`.
```json
{"version": "1.0", "type": "video", "title": "chilli ferment day 3 #ferment",
 "author_name": "alice", "author_url": "https://www.tiktok.com/@alice", "provider_name": "TikTok",
 "thumbnail_url": "https://.../t.jpg", "thumbnail_width": 720, "thumbnail_height": 1280,
 "html": "<blockquote ...>", "width": 340, "height": 700}
```
Maps to ours: `author_name` → `author.name`, `author_url` → `author.url`, `title` → `title` or `text` (TikTok puts the caption here; per architecture doc), `type` → our missing `kind`, `thumbnail_*` → media thumbnail (missing). `provider_name` → `platform` (display name, not slug). No ids, dates or text body. Mastodon's `PreviewCard` reuses these names, so oEmbed is also the de facto shape of a link card.

Confidence: high (oembed.com read).

## 7. Mapping table

"—" means no field. "(add)" marks a proposed SavedPost field from section 8; "(extra)" means keep it in `extra`.

| Concept | AS2 / Mastodon | Bluesky | schema.org | JSON Feed | Karakeep / Readeck / Raindrop | SavedPost v1 |
|---|---|---|---|---|---|---|
| Stable id | `id` / `uri` | AT URI (DID) + `cid` | `identifier`, `@id` | `id` | `id` / `id` / `_id` (their own) | `external_id` |
| Canonical url | `url` | — (derive bsky.app URL) | `url` | `url` | `content.url` / `url` / `link` | `url` |
| Type / kind | `type` (Note, Article, Video...) | embed `$type` | `@type` | — | `content.type` / `type` / `type` | (add) `kind` |
| Title | `name` | — | `headline` | `title` | `title` x3 | `title` |
| Body text | `content` (HTML), `contentMap` | `text` (plain) | `articleBody`, `text` | `content_text` / `content_html` | text bookmark `text` / article / — | `text` (plain) |
| Summary / excerpt | `summary` (CW on Mastodon) | external `description` | `description`, `abstract` | `summary` | `description` / `description` / `excerpt` | (add) `summary` |
| HTML vs plain | `mediaType`; default HTML | plain + facets | — | two fields | Readeck says description is plain | `text` is plain (state it) |
| Author name | `display_name` | `displayName` | `author.name` | `authors[].name` | `author` / `authors[]` / — | `author.name` |
| Author handle | `acct` | `handle` | — | — | — | `author.handle` |
| Author url | `account.url` | — (profile URL) | `author.url` | `authors[].url` | — | `author.url` |
| Author stable id | `account.uri` | `did` | `author.@id` | — | — | (add) `author.id` |
| Author avatar | `avatar` | `avatar` | `author.image` | `authors[].avatar` | — | (add) `author.avatar` |
| Published | `published` / `created_at` | `createdAt` | `datePublished` | `date_published` | `datePublished` / `published` / — | `published_at` |
| Edited | `updated` / `edited_at` | `editedAt` | `dateModified` | `date_modified` | `dateModified` / — / — | (add) `edited_at` |
| Saved | — (`bookmarked` flag only) | — | — | — | `createdAt` (unix s) / `created` / `created` | `saved_at` |
| Language | `contentMap` keys / `language` | `langs[]` | `inLanguage` | `language` | — / `lang` / — | (add) `language` |
| Hashtags | `tag[type=Hashtag]` / `tags` | `#tag` facets + `tags[]` | `keywords` | `tags` | — | (add) `tags` |
| Mentions | `tag[type=Mention]` / `mentions` | `#mention` facets | `mentions` | — | — | (extra) |
| Entities with offsets | — (inline HTML) | `facets` (byte offsets) | — | — | — | (extra) |
| Media list | `attachment` / `media_attachments` | `embed.images/video/gallery` | `associatedMedia`, `image`, `video` | `attachments` | assets / `resources` / `media[]` | `media[]` |
| Media kind | `type` / `type` | embed type | `@type` | — (`mime_type`) | `assetType` / — / — | `media[].kind` |
| Media url | `url` / `href` | `fullsize`, `playlist` | `contentUrl` | `url` | — / — / `media[].link` | `media[].url` |
| Media mime | `mediaType` | blob `mimeType` | `encodingFormat` | `mime_type` | — / — / `file.type` | (add) `media[].mime_type` |
| Alt text | `name` / `description` | `alt` | `caption` (UNVERIFIED for images) | `title` (loosely) | — | (add) `media[].alt` |
| Width / height | `width`,`height` / `meta.original` | `aspectRatio` | `width`,`height` | — | — | (add) `media[].width/height` |
| Duration | `duration` (ISO) / `meta.original.duration` (s) | — | `duration` (ISO) | `duration_in_seconds` | — | (add) `media[].duration` (seconds) |
| Thumbnail | `preview`, `icon` / `preview_url` | `thumb`, `thumbnail` | `thumbnailUrl` | `image` (item level) | `imageUrl` / `resources.thumbnail` / `cover` | (add) `media[].thumbnail_url` |
| Order | array order | array order | — | array order | — | array order (state it) |
| Link card | `card` (Mastodon) | `embed.external` | `sharedContent` (WebPage) | `external_url` | link metadata | (add) `card` |
| Reply / parent | `inReplyTo` / `in_reply_to_id` | `reply.parent`, `reply.root` | `isBasedOn` (loose) | — | — | (add) `in_reply_to` |
| Quote | FEP-044f `quote` / `quote` | `embed.record` | `sharedContent` | — | — | (add) `quote` |
| Repost | `Announce` / `reblog` | repost record | — | — | — | emit the original (rule) |
| Thread | `context`, `replies` | `reply.root`, `opThreadPostIndex` | `comment` | — | — | (extra) |
| Location | `location` | — | `contentLocation` | — | — | (extra) |
| Counts | `*_count` | `likeCount` etc. | `interactionStatistic`, `commentCount` | — | — | (extra) |
| Sensitive | `as:sensitive`, `spoiler_text` | self `labels` | — | — | — | (add) `sensitive`; CW text (extra) |
| User's note | — | — | — | — | `note` x3 | (add) `note` |
| User's folders | — | — | — | — | `lists` / — / `collection` | `collections` |
| User's labels | — | — | — | — | `tags` / `labels` / `tags` | `collections` or (extra); decide |
| Favourite / archived | `bookmarked`, `pinned` | — | — | — | `favourited`,`archived` / `is_marked`,`is_archived` / `important` | (extra) |
| Highlights | — | — | — | — | — / annotations / `highlights[]` | (extra) |
| Source app | `application` | — | — | — | `source` / — / — | (extra) |
| Versioning | `@context` | `$type` NSID | `@context` | `version` (feed level) | none | upload `format` param |

## 8. Recommendations for SavedPost v1

Rule of thumb: a field goes in now if three or more sources above share it and a transformer can fill it from what it already has. Volatile or platform-shaped data stays in `extra`.

**Add now (cheap, avoids a v2):**
1. `kind`: open string, known values `post`, `article`, `video`, `image`, `audio`, `link`, `text`. Same idea as AS2 `type`, Readeck/Raindrop `type`, oEmbed `type`. Lets the core decide "skip media fetch" without a platform name.
2. `language`: one BCP 47 string, JSON Feed's name (`language`). Take Bluesky `langs[0]`, Mastodon `language`, AS2 `contentMap` key. Feeds transcription and full-text config.
3. `tags`: author's hashtags, strings without `#`, JSON Feed/Mastodon/Bluesky meaning. Do not put the user's labels here. Decide separately whether imported Karakeep/Readeck/Raindrop labels become `collections` or go to `extra`.
4. `note`: the user's own note at save time (Karakeep, Readeck, Raindrop all use `note`). savebench already has an item note.
5. `summary`: source-provided excerpt or description (JSON Feed `summary`, Readeck `description`, Raindrop `excerpt`). Not our AI summary. Say it is plain text, not a Mastodon content warning.
6. `author.id` and `author.avatar`: `id` is the platform's stable account id (Bluesky DID, ActivityPub actor URI), because handles change and the AT URI spec says handle URIs are not durable. `avatar` is JSON Feed's name.
7. Media item: keep `{kind, url}`, add optional `alt`, `mime_type`, `width`, `height`, `duration` (seconds, number), `thumbnail_url`. Names follow Bluesky (`alt`) and JSON Feed (`mime_type`); JSON Feed calls duration `duration_in_seconds`, so either take that exact name or document the unit. State that array order is display order.
8. `quote` and `in_reply_to`: each a nested, partial SavedPost (at least `url`, optionally `external_id`, `author`, `text`, `media`). Names from FEP-044f/Mastodon (`quote`) and AS2/Mastodon (`inReplyTo`/`in_reply_to_id`). Nesting covers Bluesky `recordWithMedia` and X quote tweets without a new type.
9. `card`: `{url, title, description, image}` for a link preview. Same fields as Bluesky `external`, Mastodon `PreviewCard`, oEmbed. Many LinkedIn and X saves are mostly a shared link.
10. `sensitive`: boolean, AS2 extension and Mastodon name. Bluesky self-labels map to `true`.
11. `edited_at`: RFC 3339, Mastodon's name (Bluesky `editedAt`, JSON Feed `date_modified`).

**Rules to write into the schema description (no new fields):**
- `text` is plain text. Transformers strip HTML (Mastodon `content`, AS2 `content`); raw HTML can go in `extra.html`.
- Times are RFC 3339 strings. Karakeep exports unix seconds; transformers convert.
- `external_id` is the platform's most durable id: AT URI with a DID for Bluesky, the ActivityPub object `id` for the fediverse. Dedupe key is `(platform, external_id)` when present, else canonical URL.
- A repost or boost is saved as the original post (Mastodon `reblog`), with who reposted it in `extra`.
- `platform` stays a slug; oEmbed `provider_name` is a display name, not a slug.

**Leave in `extra`:** mentions, facets and byte offsets, counts (stale the moment they are read), location, thread structure, content-warning text, poll, custom emoji, visibility, favourite/archived flags, highlights, source app, blurhash and focal point, captions files, Bluesky `cid`.

**Do not adopt:** JSON-LD `@context` (no consumer needs it; JSON Schema is the contract), AS2 language maps (`contentMap`) instead of one `language`, `authors[]` arrays (a saved post has one author; JSON Feed's plural exists for multi-author articles).

## Sources

- W3C Activity Vocabulary: https://www.w3.org/TR/activitystreams-vocabulary/
- W3C Activity Streams 2.0 Core, section 4.7: https://www.w3.org/TR/activitystreams-core/
- Mastodon ActivityPub spec: https://docs.joinmastodon.org/spec/activitypub/
- Mastodon Status: https://docs.joinmastodon.org/entities/Status/
- Mastodon MediaAttachment: https://docs.joinmastodon.org/entities/MediaAttachment/
- Mastodon Account: https://docs.joinmastodon.org/entities/Account/
- Mastodon PreviewCard: https://docs.joinmastodon.org/entities/PreviewCard/
- FEP-044f: https://codeberg.org/fediverse/fep/src/branch/main/fep/044f/fep-044f.md
- Bluesky lexicons: https://github.com/bluesky-social/atproto/tree/main/packages/api/lexicons/app/bsky (`feed/post.json`, `feed/defs.json`, `embed/*.json`, `richtext/facet.json`, `actor/defs.json`)
- AT URI scheme: https://atproto.com/specs/at-uri-scheme
- schema.org SocialMediaPosting: https://schema.org/SocialMediaPosting
- schema.org VideoObject: https://schema.org/VideoObject
- JSON Feed 1.1: https://www.jsonfeed.org/version/1.1/
- Karakeep exporter: https://github.com/karakeep-app/karakeep/blob/main/packages/shared/import-export/exporters.ts
- Karakeep bookmark types: https://github.com/karakeep-app/karakeep/blob/main/packages/shared/types/bookmarks.ts
- Readeck API types: https://codeberg.org/readeck/readeck/src/branch/main/docs/api/bookmarks/types.yaml
- Raindrop.io raindrop object: https://developer.raindrop.io/v1/raindrops
- Pocket export (Mozilla support): https://support.mozilla.org/kb/exporting-your-pocket-list
- Pocket CSV column report: https://codeberg.org/kepi/wallaback_pocket_csv_import/issues/1
- oEmbed: https://oembed.com/
