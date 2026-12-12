# Platform exports of saved items (research, 2026-12-12)

Read-only research. No logins, no real exports inspected. Anything not seen in a primary source or parser code is marked UNVERIFIED.
Parser repos were read with `gh`; "last commit" is the repo's latest commit on the default branch as of today.

## 1. TikTok
- (a) Yes. Settings > Account > Download your data, JSON format. Favorites ("Favorite Videos") and likes both included. TikTok's developer docs also list a Favorite Videos data type (Date + link) for the Data Portability API (UNVERIFIED here, doc page timed out; seen only via search snippet).
- (b) One JSON file (usually `user_data.json` / `user_data_tiktok.json`, name UNVERIFIED). Two layouts seen in parsers:
  - Old: `["Likes and Favorites"]["Favorite Videos"]["FavoriteVideoList"][]` and `["Likes and Favorites"]["Like List"]["ItemFavoriteList"][]`
  - Newer: root is `"Your Activity"` or `"Activity"` with the same inner keys.
  - Each item: `Date` ("YYYY-MM-DD HH:MM:SS", the favourite/like time, not post time; UNVERIFIED) and `Link` (share URL, `.../video/<id>/`). Some versions lowercase: `date`, `link`.
  - No collection/folder key. TikTok favourite collections are not in the export (none seen in any parser).
- (c) Links only. No caption.
- (d) File route free. Data Portability API needs an approved TikTok developer app (approval, not price; UNVERIFIED details).
- (e) Request, then "within a few days" per guides (UNVERIFIED; no official figure seen).
- Parsers: samirelanduk/tiktok-save `save.py` (last commit 2026-04-13); skrepkaq/ATP `atp/video_import.py` (2026-10-24); abrignoni/RLEAPP `scripts/artifacts/tikTokArchiveJson.py` (2026-12-11).
- Confidence: High on keys (three independent parsers agree); medium on timing.

## 2. LinkedIn
- (a) Yes. Me > Settings & Privacy > Data privacy > Get a copy of your data. LinkedIn's help page lists a "Saved Items" category in the "available within 48 hours" group: "Contains the saved date and URL of a post, article, or other content."
- (b) CSV in the zip; the file name and columns are not stated by LinkedIn. A vendor guide (ContextBolt, sells a competing tool, so biased) says `Saved Items.csv` with two columns, URL and saved date. UNVERIFIED. No open-source parser found on GitHub code search.
- (c) Links only (URL + saved date). Post text must be fetched separately.
- (d) Free. No collections/folders.
- (e) Page is inconsistent: "within 24 hours" in the body, 48 hours in the table; a few categories (Saved Jobs) in about 10 minutes. Link valid 72 hours.
- Confidence: High that Saved Items exists and is URL+date; low on exact filename/headers.

## 3. X / Twitter
- (a) Archive: DISPUTED. Several sources (tweetxvault docs, a 2022 blog, others) say the official archive has no bookmarks. One parser (abhid1234/MindWeave, last commit 2026-06-21) reads `bookmarks.js` as `window.YTD.bookmarks.part0 = [{bookmark:{tweetId, fullText?}}]`, but that may be written from a guess. Treat the archive as NOT reliable for bookmarks until someone checks a real 2026 archive. Likes (`data/like.js`) are in the archive, with tweetId, fullText, expandedUrl.
- API: `GET /2/users/{id}/bookmarks`, OAuth 2.0 user context, own bookmarks only. X docs (docs.x.com pricing page) now show pay-per-usage only: reading your own bookmarks is an "Owned Read" at $0.001 per resource ($1 per 1,000); bookmark add/remove writes $0.005 per request; no fixed Basic/Pro tiers on that page; pay-per-use cap 3M post reads/month (other X pages say 2M; conflicting). Needs a developer app with prepaid credits. Pagination depth/limit on bookmarks (older docs said ~800 most recent) UNVERIFIED; the docs page I fetched was truncated.
- (b) API response: `data[].id`, `text` (with `tweet.fields`), `created_at`; no bookmark timestamp and no folder in the list endpoint. Folders have separate endpoints (`/bookmarks/folders`; UNVERIFIED).
- (c) API returns full text. Archive entry (if it exists) may carry `fullText`.
- (e) Archive: "up to 24 hours or more" (UNVERIFIED; help.x.com returned 403). API: instant.
- Confidence: High on API price; low on archive.

## 4. YouTube (Google Takeout)
- (a) Yes. takeout.google.com > YouTube and YouTube Music > playlists.
- (b) CSV per playlist, named like `Watch later-videos.csv`, plus a `playlists.csv` index (title, id, visibility, timestamps). Columns of `*-videos.csv`: `Video ID,Playlist Video Creation Timestamp` (ISO 8601). Seen in code: jzbz/patina `src/youtube/takeout.rs` (last commit 2026-12-09), tonhowtf/omniget `.../tube/imports.rs`. Google's Data Portability schema (youtube.private_playlists / unlisted / public) lists the same two fields.
  - Watch Later and saved playlists: Watch Later has its own file. Liked videos: no file name confirmed (UNVERIFIED; may be `Liked videos-videos.csv`). Playlists you saved from others are probably not exported, only ones you created (Google schema says "playlists you've created"; UNVERIFIED for saved).
  - Folder name `Takeout/YouTube and YouTube Music/playlists/` (from memory/guides; UNVERIFIED).
  - Older exports used JSON (`playlists.json`), per one guide; current exports are CSV.
  - Header names may be localised in non-English exports (patina notes this, unconfirmed).
- (c) Video ID only. No title. Need yt-dlp or the YouTube Data API for titles/captions.
- (d) Free. Collection = playlist file name.
- (e) Minutes to hours; large accounts up to days (UNVERIFIED).
- Confidence: High on columns; medium on Liked/saved coverage.

## 5. Reddit
- (a) Yes. reddit.com/settings/data-request (GDPR/CCPA request).
- (b) Zip of CSVs. `saved_posts.csv` and `saved_comments.csv`, columns `id,permalink` only (RLEAPP `scripts/artifacts/reddit.py`, last commit 2026-12-11; OpenSelena/libreget `reddit/gdpr.rs`, 2026-12-09, reads headers permalink/url/link). No date, no title, no subreddit key, no folder. Reddit's saved categories are not exported.
- (c) Links only.
- (e) Reddit says up to 30 days (GDPR); users report minutes to weeks. One request per 30 days (UNVERIFIED).
- API: `GET /user/{name}/saved` via OAuth (`history` scope); returns full title/selftext/created_utc/subreddit. Listings are capped at about 1,000 items (widely reported, e.g. BDFR discussions; not from Reddit docs). Since the Responsible Builder Policy (Nov 2025), new API access needs approval via a form; free tier is non-commercial, about 100 queries/min per client (third-party reports; Reddit pages blocked to my fetcher). Commercial use needs a paid contract. Treat all of this as UNVERIFIED.
- Confidence: High on CSV columns; low on API terms.

## 6. Pinterest and Facebook (brief)
- Pinterest: web-only "Request your data" under Privacy and data; email link via SendSafely, up to 48 hours (help.pinterest.com). Contents per third-party guide (takeoutday.org): JSON for pins and boards, with source URLs, descriptions, board names. UNVERIFIED file names. Pins and boards are essentially its saves, so board = collection.
- Facebook: Settings > Your Facebook information > Download your information, choose JSON. Facebook's data portability docs list a "Saved items and collections" category (SAVED_ITEMS_YOUR_ACTIVITY). Keys/paths not found; Facebook JSON is known for mojibake text (needs latin-1 -> utf-8 re-decode). UNVERIFIED structure. Needs a real export to build a parser.
- Confidence: low for both.

## Summary

| Platform | Saved items exportable? | File / endpoint | Links only or text too | Cost |
|---|---|---|---|---|
| TikTok | Yes (favorites + likes) | JSON: `Favorite Videos.FavoriteVideoList[]` {Date, Link} | Links only | Free; days |
| LinkedIn | Yes | "Saved Items" CSV (URL, saved date; name unverified) | Links only | Free; 10 min to 48 h |
| X | Archive: disputed. API: yes | `GET /2/users/{id}/bookmarks` | API: full text; archive: unclear | $0.001 per bookmark read, prepaid credits |
| YouTube | Yes (Watch later, own playlists; Liked unclear) | Takeout CSV `<playlist>-videos.csv` (Video ID, timestamp) | Video ID only | Free |
| Reddit | Yes | `saved_posts.csv`/`saved_comments.csv` (id, permalink); API `/user/{u}/saved` | CSV links only; API full text | Free; up to 30 days; API needs approval |
| Pinterest | Yes (pins/boards) | Data request JSON (names unverified) | URLs + descriptions | Free; up to 48 h |
| Facebook | Yes (category exists) | Download your information JSON (path unverified) | Unknown | Free |

## Sources
- TikTok parsers: https://github.com/samirelanduk/tiktok-save (save.py), https://github.com/skrepkaq/ATP (atp/video_import.py), https://github.com/abrignoni/RLEAPP (tikTokArchiveJson.py)
- TikTok data types doc (via search only): https://developers.tiktok.com/doc/data-portability-data-types
- LinkedIn help: https://www.linkedin.com/help/linkedin/answer/a1339364 ; vendor guide: https://contextbolt.com/blog/export-linkedin-saved-posts/
- X pricing: https://docs.x.com/x-api/getting-started/pricing ; bookmarks guide: https://docs.x.com/x-api/posts/bookmarks/integrate ; parser: https://github.com/abhid1234/MindWeave ; archive claim: https://pypi.org/project/tweetxvault/0.2.1/
- Google schema: https://developers.google.com/data-portability/schema-reference/youtube ; parsers: https://github.com/jzbz/patina, https://github.com/tonhowtf/omniget ; https://github.com/iv-org/invidious/issues/4069
- Reddit parsers: https://github.com/abrignoni/RLEAPP (reddit.py), https://github.com/OpenSelena/libreget ; vendor guide: https://contextbolt.com/blog/export-reddit-saved-posts/ ; API terms (third-party): https://www.activepieces.com/blog/reddit-api-access-in-2026-how-to-get-started
- Pinterest: https://help.pinterest.com/en/article/download-your-pinterest-data ; https://takeoutday.org/guides/how-to-export-pinterest-data
- Facebook: https://developers.facebook.com/docs/data-portability/deep-link-params
