# Instagram "Download your information": saved posts (researched 2026-12-12)

Method: read third-party parsers via `gh api` (no personal exports seen, no logins). Instagram's Help Center is JS-rendered and returned no text to the fetcher, so official-doc claims are unverified. The format is undocumented by Meta; everything on structure comes from parser code and issue reports.

## 1. Are saved posts and collections included? Paths and JSON structure
Yes. Both files sit under `your_instagram_activity/saved/` in the zip (JSON or HTML variants):
- `saved_posts.json`: saves (parsers treat it as "outside any collection"; one issue says collections can hold posts missing here)
- `saved_collections.json`: collections and their members

Two dialects exist. Parse both.

**Old dialect (2023 to ~mid 2025; still seen in 2025 exports)**
```json
{"saved_saved_media": [
  {"title": "<author handle>",
   "string_map_data": {"Saved on": {"href": "https://www.instagram.com/p/<shortcode>/", "timestamp": 1700000000}}}]}
```
Collections: `{"saved_saved_collections": [...]}`, a FLAT list. A header entry (`string_map_data.Name.value` = collection name, no `href`) precedes its items (`Name.href` = permalink, `Name.value` = author handle, `"Added Time".timestamp`).
Note `string_map_data` keys are localized in some locales (one repo notes this; unverified by me).

**New dialect (reported Oct-Nov 2026): bare top-level array, `label_values`**
```json
[ {"timestamp": 1700000000, "media": [],
   "label_values": [
     {"label": "URL", "value": "https://www.instagram.com/reel/<code>/", "href": "..."},
     {"label": "Caption", "value": "..."},
     {"label": "Title", "value": ""},
     {"title": "Owner", "dict": [{"dict": [{"label": "Username", "value": "<handle>"}]}]},
     {"title": "Hashtags", "dict": [...]}, {"title": "Brand partner", "dict": [...]} ] } ]
```
- `saved_posts.json` item: `timestamp` = save time (epoch s); URL label `URL` (value or `href`); author in `Owner > Username` (`Title` empty).
- `saved_collections.json` item = a WHOLE collection: label `Name`, `timestamp` or `Update time` (`timestamp_value`) = collection update time, members nested under a `Media` group (each `dict` is label_values as above). Members have NO per-post save time. A single collection may be a bare object, not a list.
- Shortcode: regex `/(p|reel|tv)/<code>`. Exported share permalinks can carry a fixed 28-char suffix after the real shortcode; Chronicle strips it when length > 28. Keep the exported URL verbatim for opening; bare shortcode may fail for modern/private posts (per Chronicle comment).
- Reel vs photo: only via URL path (`/reel/` vs `/p/` vs `/tv/`).
Confidence: high that both paths exist and both dialects parse as shown (3+ independent repos agree on old; 3 repos agree on new). Medium on exact new-key nesting (reconstructed from two parsers; no raw sample seen).

## 2. Caption, media, or link only?
- Old dialect: link + author + timestamp only. No caption, no media.
- New dialect: a `Caption` label (plus Hashtags, Owner) appears in `saved_posts.json` items per Chronicle's parser doc. Whether it is always populated: unverified. `media: []` was empty in the issue-described shape; no media files seen.
- Plan: treat the export as a URL list; fetch caption/media/transcript ourselves, use the export `Caption` only as a fallback.
Confidence: medium (caption presence rests on one parser's comment; no raw sample seen).

## 3. Date range, category choice, timing, formats
- Info types can be chosen (select only "Saved"/activity categories) and a date range set; JSON or HTML selectable. Help Center page could not be read, so this is from third-party guides (low-medium).
- Default range is "Last year". A Nov 2026 report: default range gave 1757 posts and 1 collection; "All time" gave 2215 posts and all 15 collections (therobyouknow/infrastructure `media/download.md`). So savebench must tell users to pick **All time**: default silently drops older saves AND older collections.
- Delivery: emailed link; third parties report minutes to 24-72 h; the zip may arrive in several parts (one repo says so). Link expiry: unverified (commonly stated as a few days).
- Both formats carry the same data per one guide; HTML dates are Pacific time labelled "UTC" (same repo, verified against JSON by that author). Prefer JSON.
Confidence: medium.

## 4. Format changes 2023-2026 (and breakage)
- 2023-2025: `saved_saved_media` / `saved_saved_collections` with `string_map_data` (parsers: abrignoni/RLEAPP, onfabric/context-use schemas.py last commit 2026-03-12, kyh/inteligir).
- 2025: collections flat list with header entries (Chronicle describes it as the "2025" dialect).
- ~Oct-Nov 2026: switch to `label_values` bare array, Owner nested dict, collections nest members. Chronicle says "older and 2026 exports" also used label_values for collections, so collections may have changed earlier than posts. Breakage evidence: zalimeni/beryl#337 (2026-11-22, "fails on the new export format", `saved_collections.json` now top-level array); fridavbg/reelbox#39 (posts only in collections have no saved date); therobyouknow notes `--list` showing 0 posts is the symptom.
- Older parsers keyed only on `saved_saved_media` return 0 rows on new exports (e.g. context-use schema pydantic would reject; inteligir zod schema would yield none, as written at the commit read).
- Recommendation: parse defensively like Magpie/reel-watcher (walk JSON, collect `instagram.com/(p|reel|tv)/` URLs), then layer dialect-specific fields for collection/author/timestamp. Add fixtures for both dialects.
Confidence: medium-high that a break happened late 2026; medium on exact date.

## Parser last-commit dates (file read)
- chronicle-app/chronicle `plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts`: 2026-10-23 (best reference, handles both dialects)
- therobyouknow/infrastructure `media/igsaved.py`: 2026-11-13
- vptr-dev/keptwise `backend/app/importers/instagram.py`: 2026-11-17 (not read in detail)
- kyh/inteligir `apps/web/src/library/import/instagram-saved.ts`: 2026-12-02 (old dialect only as read)
- onfabric/context-use `context_use/providers/instagram/saved/schemas.py`: 2026-03-12 (old dialect only)
- mal0ware/Magpie `src/magpie/sources/export.py` (tolerant URL walker)

## Sources
- https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts
- https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveExtractor.ts
- https://github.com/therobyouknow/infrastructure/blob/main/media/download.md
- https://github.com/zalimeni/beryl/issues/337
- https://github.com/fridavbg/reelbox/issues/39
- https://github.com/kyh/inteligir/blob/main/apps/web/src/library/import/instagram-saved.ts
- https://github.com/onfabric/context-use/blob/main/context_use/providers/instagram/saved/schemas.py
- https://github.com/mal0ware/Magpie/blob/main/src/magpie/sources/export.py
- https://help.instagram.com/181231772500920 (Help Center; text not retrievable, unverified)
