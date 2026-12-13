# L2-08: Export parsers in the adapters, and `sources.ParsePostFile` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Export parsers in the adapters, and `sources.ParsePostFile`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-08: Export parsers in the adapters, and `sources.ParsePostFile`
Depends on: A-GATE · Blocks: L2-10 · Parallel with: L2-01…L2-07 · Size: 2.5 h · Features: F02

**Files** Create:
- `server/pkg/sources/{instagram,tiktok,youtube,linkedin}/{export.go,export_test.go,testdata/…}`
- `server/pkg/sources/instagram/mojibake.go`
- `server/pkg/sources/{postfile.go,postfile_test.go}`

**Fixtures are hand-made from the shapes in `docs/research/`; no real export was available.** The new Instagram dialect has "no raw sample seen", and LinkedIn headers and TikTok file names are UNVERIFIED. Each `testdata/README` says `hand-made from <research file> §<n>`. Architecture asks for real, anonymised samples; C-03 path 2 runs a real Instagram export, and any real export the team supplies becomes another fixture. Tests build an `fstest.MapFS` from `testdata/<case>/`.

- **instagram:**
  - `old/`: `saved_posts.json` (`saved_saved_media`, posts AAA/BBB/CCC, one mojibake author) and `saved_collections.json` (flat: `Recipes` → AAA; `Travel` → DDD, which is not in posts).
  - `new/`: a bare-array `saved_posts.json` with three items: a Hindi mojibake `Caption`, a reel URL with a 28-character suffix, and an `href`-only URL. `saved_collections.json` is an array of 2 with members under `Media`.
  - `new_single/`: a collections file that is one bare object.
  - `html/saved_posts.html`, and `unknown/x.json` = `{"a":{"b":["https:\/\/www.instagram.com\/reel\/ZZZ\/"]}}`.
- **tiktok:** `old/user_data.json` (`Likes and Favorites > Favorite Videos > FavoriteVideoList`, `Date`/`Link`, `tiktokv.com/share/video/…` links) and `new/user_data_tiktok.json` (`Your Activity > Favorite Videos > FavoriteVideoList`, lowercase `date`/`link`; research `post-shapes-instagram-tiktok-x.md` TikTok section and `platform-exports.md` (a)).
- **youtube:** under `playlists/`: `Watch later-videos.csv` (BOM, 2 rows), `Road trip-videos.csv` (1), `Liked videos-videos.csv` (1), `playlists.csv`. Plus `legacy/Old list.csv`, which has a metadata block, a blank line, then `Video Id,Time Added`.
- **linkedin:** `a/Saved Items.csv` (`Date,Link`, CRLF, BOM), `b/` (`SavedAt,Url,Type`), `c/` (no header), and the two header spellings research found for `Saved_Items.csv` (neither confirmed): `d/` (`savedItem,createdTime`) and `e/` (`Saved Item,Saved At`, values like `2026-09-01 10:00:00 UTC`).

**Interfaces** (A-08 `ExportParser`: `Detect(name string, head []byte) bool; Parse(ctx, files fs.FS, emit func(SavedPost) error) error`):
- **Detect.** `name` is the full slash-separated path: the zip entry name (L2-10 passes `zip.File.Name`) or, for a single file, the upload's stored file name. Each adapter computes `lower := strings.ToLower(name)` and `base := path.Base(lower)` itself; the rules below match `base` unless they say path. Plus the first 4 KB of the file:
  - instagram: `saved_posts.json`, `saved_collections.json` and `saved_*.html`; or `head` containing `saved_saved_media`, or `label_values` together with `instagram.com`.
  - tiktok: `user_data*.json`, or `head` containing `FavoriteVideoList`; also `*favorite*.txt`.
  - youtube: `base` matches `*.csv` and `lower` (the path) contains `playlists/`, or `head` has a `video id` header.
  - linkedin: `*saved*.csv`, or `head` containing `linkedin.com`.
- **Parse.** Walks `files` with `fs.WalkDir` and emits one `SavedPost` per link with `Platform` set to its own slug and `Kind` from what the export shows: instagram from the URL path (`/reel/`, `/reels/`, `/tv/` → `video`, `/p/` → `post`), tiktok and youtube `video`, linkedin `post`. A missing save time stays nil; zone-less times are read as UTC.
  - **instagram:**
    - Old posts: the first `string_map_data` entry with an `href` (keys may be localised), plus its timestamp; the author goes to `Author.Handle` from `title`.
    - Old collections: a header entry without `href` sets the collection name; the items that follow carry `href`, `value` (the handle) and `Added Time`.
    - New posts: `timestamp`, the `URL` label (`value` or `href`), `Caption` → `Text` and its hashtags (without `#`, deduped) → `Tags` (the caption is the only hashtag source; the `Hashtags` group's shape is unverified), `Owner > Username` → `Author.Handle`.
    - New collections: `Name`, then `timestamp` or `Update time`, then members under `Media`.
    - Merged per canonical URL (via `Canonical`), with collections unioned. `SavedAt` is the post's own time, else the collection's, else nil (the importer then uses the import time).
    - Tolerant walker: when both dialects yield 0 posts, run the regex `https://(www\.)?instagram\.com/(p|reel|reels|tv)/[A-Za-z0-9_-]+/?` over each file's bytes, after replacing `\/` with `/`.
    - `fixMojibake` is applied to text, handles and collection names. Algorithm: if every rune of `s` is ≤ U+00FF, build `b` with one byte per rune (Latin-1); return `string(b)` when `utf8.Valid(b)` and `string(b) != s`, else `s` unchanged (`"café"` gives the invalid byte `0xE9`, so it stays).
  - **tiktok:** the JSON root is `Likes and Favorites`, `Activity` or `Your Activity` (first present wins); below it `Favorite Videos` → `FavoriteVideoList[]`, each `{Date|date, Link|link}` (keys compared case-insensitively). The `.txt` fallback reads `Link:` lines. Dates use `2006-01-02 15:04:05` UTC. Links are kept verbatim; A-08's tiktok adapter canonicalises `tiktokv.com`.
  - **youtube (D32):** skips `playlists.csv` and any file whose collection name is `Liked videos`. It finds the header row whose first cell matches `video id`, and emits `URL https://www.youtube.com/watch?v=<id>` (`[A-Za-z0-9_-]{11}`), `ExternalID <id>`, `Collections [<base name without -videos.csv/.csv>]` and `SavedAt` (RFC 3339).
  - **linkedin:** headers are compared lower-cased with spaces and `_` removed. If any cell of the first row starts `http`, the file has no header: every row is data, the URL is the first cell starting `http`, and `SavedAt` is nil. Otherwise the URL column is the first header that is `saveditem` or contains `url` or `link`, else any cell starting `http`. The date column is the first other header that is `savedat` or contains `date` or `time` (so `createdTime` is the date and `savedItem` never is); layouts `2006-01-02 15:04:05 MST`, `2006-01-02 15:04:05` (UTC), `2006-01-02`, `01/02/06, 3:04 PM` and `Jan 2, 2006`, else nil. CSV is read with `encoding/csv`, `FieldsPerRecord -1` and `LazyQuotes`, after stripping the BOM.
- Not in scope: Reddit and X exports (F02 names four platforms). If a Reddit parser is added later, `saved_posts.csv` rows are `Kind post` with `ExternalID t3_<id>` and `saved_comments.csv` rows `Kind comment` with `t1_<id>` (the file name is the only post-or-comment signal), and `SavedAt` stays nil.
- **`sources.ParsePostFile`** (`func ParsePostFile(r io.Reader, emit func(SavedPost) error) error`, `func LooksLikePostFile(head []byte) bool`):
  - Accepts a JSON array of `SavedPost`, or NDJSON with one per line.
  - Decodes with `json.Decoder` streaming, with unknown fields disallowed except inside `extra`.
  - A record with no `url` fails with `line N: url required`. `N` is the 1-based record number in a JSON array and the 1-based physical line in NDJSON (blank lines are skipped but still counted).
  - The format is `snipple.post.v1`. `LooksLikePostFile` is true when the first object in the head has a `"url"` key and no adapter detected the file.
  - Ids stay strings: a JSON number in `external_id` or `author.id` fails with `line N: external_id must be a string` (or `author.id`), because a 19-digit id has already lost digits as a JSON number.
  - Records are taken as written. A file's `tags` are the author's hashtags; a transformer from another save app (Karakeep, Raindrop, Readeck) puts the user's labels in `collections` (savedpost-shape rule 7, which A-03 copies into the published schema's descriptions).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestInstagramOldDialect`: 4 posts. AAA has `SavedAt` 1700000000, `Author.Handle "chef.one"` (de-mojibaked), `["Recipes"]` and `Kind "post"`; a `/reel/` post has `Kind "video"`.
  - `TestInstagramCollectionOnlyPost`: DDD gets `SavedAt` 1700000200 and `["Travel"]`. The new-dialect equivalent uses `Update time`. The single-object file parses.
  - `TestInstagramNewDialect`: `Text == "हिंदी रेसिपी #पोहा"` and `Tags == ["पोहा"]`; the reel URL is verbatim with its suffix; the `href`-only post is found.
  - `TestInstagramWalkerFallback`: unknown → 1 post; html → 2.
  - `TestInstagramFixMojibake`: `"à¤¹"` → `"ह"`; `"café"` and `"plain"` are unchanged.
  - `TestTikTokBothLayouts`: 2 + 2 (old `Date`/`Link`, new `Your Activity` with `date`/`link`), `SavedAt` `2024-01-02T03:04:05Z`.
  - `TestYouTubeTakeout`: 3 posts (no `Liked videos` row); `Watch later` ×2 with `https://www.youtube.com/watch?v=dQw4w9WgXcQ` and `ExternalID dQw4w9WgXcQ`.
  - `TestYouTubeTakeoutLegacyHeader`: 1 post in `Old list`.
  - `TestLinkedInTolerant`: a to e each → 2 (`c`'s first row is a post, not a header, and both rows have `SavedAt` nil). In `d` the dates come from `createdTime`, never from `savedItem`; `e`'s `2026-09-01 10:00:00 UTC` → `2026-09-01T10:00:00Z`; a zone-less `2026-09-01 10:00:00` → the same instant.
  - `TestDetect`: each fixture is detected by its own adapter only, called with its full path inside a zip (`Takeout/YouTube and YouTube Music/playlists/Watch later-videos.csv`, `your_instagram_activity/saved/saved_posts.json`) and with a bare file name.
  - `TestParsePostFile`: an array of 2 and NDJSON of 2 → 2 each, with `extra` kept. `testdata/postfile/full.json`, one record with every D43 field (`kind`, `subtype`, `text_partial`, `summary`, `language`, `tags`, `author.id`/`avatar_url`, `community`, `site_name`, `edited_at`, `sensitive`, `note`, full `media[]`, `transcript`, `captions`, `card`, `quote`, `in_reply_to`), re-encodes equal to the input, so no field is lost; `external_id "7253412088251534594"` stays exact.
  - `TestParsePostFileRejects`: a missing `url` in the second element of an array → `line 2: url required`; in NDJSON with a blank first line, the record on physical line 3 → `line 3: url required`; `"external_id": 7253412088251534594` (a number) → `line 1: external_id must be a string`. `javascript:` URLs and `platform:"Bad Slug"` pass the parser but fail `sources.Normalize`; that is asserted here too.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... -run 'Instagram|TikTok|YouTube|LinkedIn|Detect|PostFile' -count=1` → `ok`.
