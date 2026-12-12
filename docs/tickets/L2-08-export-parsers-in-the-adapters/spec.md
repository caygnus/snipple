---
id: L2-08
title: "Export parsers in the adapters, and `sources.ParsePostFile`"
lane: lane-2-fetcher-import
size_h: 2.5
waits_for: [A-GATE]
blocks: [L2-10]
features: [F02]
---

# L2-08: Export parsers in the adapters, and `sources.ParsePostFile`

## Why

Users bring their old saves from Instagram, TikTok, YouTube and LinkedIn by uploading the platform's official data export; we never ask for a login. This ticket teaches each adapter to read its platform's export, and adds the reader for `snipple.post.v1` files, so any other app's saves can come in through an external transformer.

## What it must do

- Each of instagram, tiktok, youtube, linkedin implements A-08's `ExportParser` (`Detect`, `Parse`). `Detect` gets the full slash-separated path (a zip entry name, or the upload's stored file name) and the first 4 KB; each adapter lower-cases the path and matches its base name with `path.Base` (YouTube also matches `playlists/` in the path), as the plan lists; each fixture is detected by its own adapter only.
- `Parse` walks the files and emits one `SavedPost` per link with its own `Platform` slug and a `Kind` from the export. A missing save time stays nil; zone-less times are UTC.
- **Instagram:** both dialects of `saved_posts.json` and `saved_collections.json` (including collection-only posts and a single-object collections file), merged per canonical URL with collections unioned. New-dialect captions → `Text`, and their hashtags → `Tags`. `fixMojibake` fixes text, handles and collection names (re-encode as Latin-1 when every rune is ≤ U+00FF, keep the result only if it is valid UTF-8). If both dialects find nothing, a URL regex walks every file.
- **TikTok:** both `user_data` layouts (`<root> > Favorite Videos > FavoriteVideoList[]`, root `Likes and Favorites` or `Activity` (old) or `Your Activity` (new), `date`/`link` keys matched case-insensitively) and the `.txt` fallback; links kept verbatim; dates `2006-01-02 15:04:05` UTC.
- **YouTube (D32):** every playlist CSV except `Liked videos` and `playlists.csv`; finds the `video id` header row (legacy files too); each row → watch URL, `ExternalID`, one collection named after the playlist.
- **LinkedIn:** tolerant headers (five layouts a to e; a first row with a cell starting `http` is data, not a header), BOM and CRLF stripped, the date layouts listed in the plan.
- **`ParsePostFile`:** JSON array or NDJSON, streamed, unknown fields refused except inside `extra`. `N` is the 1-based record number in a JSON array and the 1-based physical line in NDJSON (blank lines skipped but counted). No `url` → `line N: url required`; a number in `external_id` or `author.id` → `line N: external_id must be a string`. Records are taken as written. `javascript:` URLs and `platform: "Bad Slug"` pass the parser but fail `sources.Normalize`.
- Fixtures are hand-made from `docs/research/`, and each `testdata/README` says so.

## Gives

- `ExportParser` on `pkg/sources/{instagram,tiktok,youtube,linkedin}`.
- `func ParsePostFile(r io.Reader, emit func(SavedPost) error) error` and `func LooksLikePostFile(head []byte) bool` in `pkg/sources/postfile.go`.
- `testdata/postfile/full.json` (every D43 field), also used by L2-11.

## Uses

- `SavedPost`, `ExportParser`, `Canonical`, `Normalize` and the adapters' URL rules from A-08; the `SavedPost` limits from A-03.

## Out of scope

- Detecting the platform of an upload and storing it: L2-10. Inserting posts and zip limits: L2-11.
- Reddit and X exports (F02 names four platforms).
- Metadata lookups: L7-12.

## Done when

`cd server && go test ./pkg/sources/... -run 'Instagram|TikTok|YouTube|LinkedIn|Detect|PostFile' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Platform-neutral data layer", "Import"; decisions 1, 34 and 45.
- README D32 and D43 in [docs/plans/README.md](../../plans/README.md).
- `docs/research/instagram-export.md`, `platform-exports.md`, `savedpost-shape.md` §3-4.
