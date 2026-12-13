# Lane 2: Fetcher + Import Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Users import their saves from Instagram, TikTok, YouTube and LinkedIn exports, or from any `snipple.post.v1` file, and the imported items become searchable from metadata with live progress. Every user-supplied URL is fetched by a locked-down fetcher behind an egress proxy, and live saves always go ahead of imports.

**Architecture:**
- **Blocks (architecture decisions 33, 34):**
  - `pkg/fetch` is a generic, snipple-free fetcher: proxy-only HTTP client, readability page text, yt-dlp/ffmpeg runners, outcome classification, generic pacing rules (pure functions), the `/fetch`, `/prepare` and `/resolve` handlers, and their client.
  - Each built-in `pkg/sources/<slug>` adapter gains the capabilities it can offer: `ExportParser`, `MetadataSource` and `FetchPolicy`, all emitting `sources.SavedPost`. `sources.ParsePostFile` reads `snipple.post.v1` files.
- **Domain:**
  - `internal/service/fetcher` holds the `fetch_item` and `media_sweep` workers, plus `fetcher.ServerModule`, which turns registry adapters into `pkg/fetch` targets.
  - `internal/service/imports` holds the import operations, `listPlatforms` and the icon route, and the `import_file` and `import_tick` workers.
  - Domain code sees only `SavedPost` and adapter capabilities, never a platform name.
  - Cross-user picking goes through two `SECURITY DEFINER` functions in block 00200. Item status follows Phase A's lifecycle contract.

**Tech Stack:** Go 1.27.1 stdlib (`archive/zip`, `io/fs`, `encoding/csv`, `encoding/json`, `os/exec`, `net/http`), fx v1.24.0, Huma v2.41.0 (`humatest`), zap v1.28.0 (domain only), pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, River v0.51.2 (`rivertest`), `codeberg.org/readeck/go-readability/v2` v2.1.3 (in `pkg/fetch`), `github.com/google/uuid` (D11), `internal/analytics` (PostHog). Fetcher image: `debian:bookworm-slim`, yt-dlp standalone, static ffmpeg/ffprobe and deno (D5), each pinned with a sha256. Egress: smokescreen built from a pinned commit.

**Spec:**
- `docs/architecture.md`: "Blocks and layers", "Platform-neutral data layer", Fetcher, Import, Data model (soft delete), Logging, Tools and packages "Fetcher image"; decisions 1, 7, 22, 26, 33, 34, 35, 37.
- `docs/plans/phase-a-foundation.md`:
  - Block and package ownership, the Item lifecycle contract, Media volume, the Fetcher internal API, Migration blocks.
  - A-02 `internal/analytics` (`Events`).
  - A-03 `SavedPost`, `PlatformInfo`, `Import`, `listPlatforms`, `createImport`, `listImports`, `getImport`, raw route `/platform-icons/{slug}.svg`.
  - A-04 `items`/`imports`/`collections` columns and `record_status`.
  - A-07 jobs, `pkg/media`, modes.
  - A-08 `pkg/sources`.
  - A-09 `TestQueriesFilterArchived`.
- README D31, D32 and D43.
- `docs/research/savedpost-shape.md` sections 3-4 (the `SavedPost` fields and rules), `post-shapes-instagram-tiktok-x.md` and `post-shapes-youtube-reddit-linkedin-web.md` (yt-dlp keys per extractor, go-readability v2, oEmbed, exports).
- `docs/research/instagram-export.md`, `instagram-fetching.md`, `platform-exports.md`.
- Legacy `savebench/extract.py` (caption/author fallbacks, page fallback).

## Global Constraints

- Lane files:
  - `server/pkg/fetch/**`
  - `server/pkg/sources/{instagram,tiktok,youtube,linkedin,x,reddit}/{export.go,metadata.go,policy.go,fetchmap.go,*_test.go,testdata/}`
  - `server/pkg/sources/postfile.go` + `postfile_test.go` (a core file, assigned to Lane 2 for this ticket)
  - `server/internal/{fetcher,imports}/**`
  - `deploy/fetcher.Dockerfile`, `deploy/egress-proxy/**`
  - `server/internal/db/migrations/002xx_*.sql`
- `pkg/fetch` imports no `internal/*`, no other block (no `pkg/sources`, no `pkg/media`), no zap and no River. It depends on the standard library plus go-readability. It ships its own `fx.Module`, `README.md` and DB-free tests.
- No platform branches in `internal/`. Pacing, block signatures and yt-dlp extractors come from `sources.FetchPolicy`; metadata comes from `sources.MetadataSource`; "fetch media?" comes from `sources.Info.HasMedia`; exports come from `sources.ExportParser`. Platform knowledge lives only in `pkg/sources/<slug>`.
- Import processing sees only `SavedPost`, in this order: parser → `sources.Normalize` → insert. The mapping to columns is A-04's `SavedPost` → columns line (README D43: `text`→`caption`, `summary`→`source_summary`, `tags`→`source_tags`, `author.id`→`author_ext_id`, `author.avatar_url`→`author_avatar_url`, `media`→`media_hints`, `captions`→`caption_hints`, `card`/`quote`/`in_reply_to`→`relations`, `collections`→`collections` + `collection_items`, every other field to the column of the same name). L2-11's insert and L2-13a–c's `writePost` both follow it. `page_text` is filled only by the fetcher.
- Turning yt-dlp output or page metadata into `SavedPost` fields is platform knowledge: it lives in each adapter's `FetchMapper` (L2-16), never in `pkg/fetch` or `internal/`.
- Ids stay strings. yt-dlp and platform JSON is decoded with `json.Decoder.UseNumber()` or into string fields, so Instagram, TikTok and X ids (19 digits, above 2^53) never pass through a float.
- Media files go through `pkg/media.Store` (`Put`, `Open`, `Path`, `Delete`, `Sweep`). `pkg/fetch` gets a plain directory path from `Store.Path`.
- Ids are created with `types.GenerateUIDWithPrefix(types.Prefix<Kind>)` (D11, decision 55).
- Soft delete (decision 37):
  - Every read in `internal/service/fetcher` and `internal/service/imports` filters `record_status = 'active'`.
  - README D37: an import restores an archived item whose canonical URL it contains (`record_status = 'active'`), the same as a manual re-save. The item's content and status are kept, and it counts as `restored`, not skipped.
  - Archived collections and archived collection links stay archived. Export collections reuse an active collection with the same name, else create a new one.
- `fetcher` mode reads only `MEDIA_DIR`, `FETCHER_PORT` and `EGRESS_PROXY_URL`. It has no DB and no secrets.
- Every outbound fetcher request goes to `EGRESS_PROXY_URL`. The Go dialer refuses every other address, and `NO_PROXY` is ignored.
- The worker itself calls only the fixed hosts inside `MetadataSource` implementations, and refuses redirects to another host.
- yt-dlp always gets `--ignore-config --no-cache-dir --no-playlist --use-extractors <FetchPolicy.Extractors()> --proxy <EGRESS_PROXY_URL> --socket-timeout 20`. Media fetches add `--downloader native --max-filesize 100M`. Generic is never allowlisted. An adapter with no `FetchPolicy` never reaches yt-dlp.
- ffmpeg and ffprobe live at `/opt/ffmpeg/bin/`, which is not on `PATH`, and every run starts `-nostdin -protocol_whitelist file -format_whitelist mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,ogg,mp3,aac,wav,flac`. Inputs must be regular files (`Lstat`) inside the item directory.
- Audio output: `audio.m4a`, mono 16 kHz AAC 48 kbit/s, `-t 600`. Frames: 3 JPEGs at 10/50/90 %, width ≤1280.
- Fetcher limits:
  - 4 concurrent requests, otherwise 503 `busy`.
  - Request body ≤16 KB.
  - Page fetch 20 s, ≤5 MB, ≤5 redirects.
  - yt-dlp 45 s for metadata, 170 s for media; each ffmpeg or ffprobe run 60 s; `/caption` GET 20 s (L2-03).
  - Worker client timeouts, set inside `fetch.Client` (L2-01): metadata 60 s, media 200 s, prepare 90 s, resolve 30 s, caption 30 s.
- Pacing (rules in `pkg/fetch`, state in the global table `app.fetch_pacing`, shared by every worker and kept across restarts):
  - Key `<slug>` uses `FetchPolicy.Pace()`, one request in flight. Adapters with no `FetchPolicy` are unpaced.
  - Key `<slug>:meta` (one `Lookup` at a time) is spaced 1 s apart.
  - A block pauses the key for 30 min, doubling up to 24 h (30, 60, 120, 240, 480, 960, 1440 min); a success resets it.
  - Policy values: instagram 20-45 s; tiktok, youtube, x and reddit 3-8 s.
- A link gets at most 3 fetch attempts, counted in `items.fetch_attempts`. Pacing snoozes don't count. River's `MaxAttempts` 6 applies to fetcher-down errors only.
- Live jobs run at priority 1, imports at priority 3. `ProcessItem.Live` is copied from `FetchItem.Live`; imports always send `false`.
- Imports:
  - Uploads ≤100 MB. Zip reads go through `limitFS`: ≤500 opened entries, each ≤64 MB uncompressed (header check plus `io.LimitReader`), ≤256 MB in total. Nothing is extracted to disk.
  - ≤20,000 posts per import.
  - Clamped to the `SavedPost` limits (A-03): `title` 500, `text` and `transcript` 200,000 runes, `summary` 2,000, `tags` 50 × 100, `collections` 20 × 100, `media` 20, `captions` 10.
  - `items.url` keeps the exported URL verbatim.
  - ≤3 imports per user in `uploaded|parsing|running`, otherwise 429 `too_many_imports`.
  - `imports.platform` is the detected adapter slug, or `snipple` for post files. `imports.format` is `<slug>-export` or `snipple.post.v1`.
- `import_tick` makes three calls:
  - posts with text: `(per_user 20, max 100)`
  - platforms with an available `MetadataSource`: `(50, 200)`, ≤50 per job per user and platform
  - all other fetches: `(10, 40)`
- Logs (zap, domain only):
  - `fetch_done` {`item_id`, `platform`, `source` (`fetcher` | `metadata` | `export`), `want`, `outcome` (`ok` | `blocked` | `gone` | `too_large` | `error`), `duration_ms`}
  - `fetch_paused` (warn) {`key`, `reason`, `until`, `backoff_minutes`}
  - `import_parsed`, `import_failed`, `import_tick`, `media_swept`
  - Never URLs, captions, file names or handles.
- Analytics (decision 35):
  - `analytics.Track(ctx, userID, "import_started", {platform, format})` after `createImport` commits.
  - `"import_finished", {platform, count, failed}` when the tick finishes an import, or when `import_file` fails it with count 0.
  - Errors that need a person go to `analytics.CaptureError(ctx, err, {kind, platform})`, never Sentry. These are a fetcher unavailable on its last attempt, an unclassified `fetch_failed` on the third try, and an unexpected `import_file` error.

## Review Focus

1. **Mojibake in Instagram JSON.** Meta writes UTF-8 bytes as `\u00xx` escapes, which garbles Hindi captions and handles. Test: L2-08 `TestInstagramFixMojibake` and the Hindi caption in `TestInstagramNewDialect`.
2. **Collection-only posts and the new collections shape.** Posts can appear only in `saved_collections.json`, with no save time of their own, and the collections file can be a single bare object instead of an array. Test: L2-08 `TestInstagramCollectionOnlyPost`.
3. **Hostile uploads.** Watch for an entry declaring 1 GB, a lying zip header, `../` entry names, thousands of matching entries, a `snipple.post.v1` file with a `javascript:` URL or `platform: "Bad Slug"`, and an SVG icon served without a CSP. Tests: L2-11 `TestLimitFS`; L2-08 `TestParsePostFileRejects`; L2-10 `TestPlatformIconHeaders`.
4. **A blocked platform stalling everything.** A 24 h Instagram pause must not hold global import slots, burn attempts, or delay live saves. Tests: L2-07 `TestNextImportItemsExcludes`; L2-13a–c `TestFetchPausedSnoozesWithoutAttempt`; L2-12 `TestLiveBeforeImport`.
5. **Archived rows on re-import (D37).** An archived item in the export is restored exactly once, with its content kept and no duplicate row. An archived collection is not reused, and archived items are never picked or fetched while archived. Tests: L2-11 `TestArchivedItemRestoredByImport` and `TestArchivedCollectionNotReused`; L2-07 `TestArchivedItemsNotPicked`; L2-13a–c `TestArchivedItemSkippedByFetch`.
6. **yt-dlp's names and titles.** Instagram's `uploader` is the display name and `channel` the handle; TikTok's are the reverse. yt-dlp also makes up titles ("Video by x", a 72-character cut of the caption). A swapped mapping or a copied title silently corrupts every item from that platform. Tests: L2-16 `TestTikTokMapNameHandleFlip`, `TestInstagramMapReel`, `TestXMap`.

## Feature coverage

| Feature | Tickets |
|---|---|
| F02 Import from official exports (Instagram both dialects + walker, TikTok Favorite Videos, YouTube Takeout playlists per D32, LinkedIn Saved Items) | L2-07, L2-08, L2-10, L2-11, L2-14, L2-15 (metadata lookups: Lane 7, L7-12); the fetch path is L2-01…L2-04, L2-12, L2-13a–c, L2-16; the SSRF gate is L2-05, L2-06 |

Lane 2 also owns `listPlatforms` with the icon route (L2-10) and `sources.ParsePostFile` (L2-08). Its fetch path serves F05/F07 (Lane 1) for live saves and the deepen of imported items.

## What this lane needs from others

| Needed | From | Until it lands |
|---|---|---|
| `dto.{CreateImport,ListImports,GetImport,ListPlatforms}*`, `SavedPost`, `PlatformInfo`, `Import`, `ierr.New` | Phase A A-03 | — (A-GATE) |
| `sources.{SavedPost, Info, Adapter, ExportParser, MetadataSource, FetchPolicy, Registry, Normalize}`, the seven adapters' URL rules and `icon.svg` | Phase A A-08 | — |
| `media.Store`, `jobs.*`, `db.WithUser/WithSystem`, `testdb`, `analytics.Client`, `app.Route`/`WorkerReg`/periodic groups, config `media.dir`, `fetcher.*`, `youtube.api_key` | Phase A | — |
| `process_item` sets `processed_at = coalesce(processed_at, now())`, keeps `blocked` and deletes `items/<id>/`; text-only import processing is free (D31); a non-null `transcript` (from captions, L2-13a–c) skips transcription and its audio charge, and a stored `language` is kept | Lane 1 (L1-08a–c) | `rivertest.RequireInsertedTx[jobs.ProcessItem]`; L2-15 registers a fake `process_item` |
| Live saves and deepen insert `fetch_item` with the item `queued` | Lane 1 (L1-05, L1-07a/b) | tests insert both |
| Import screen and platform icons in clients | Lanes 4a, 4b | — |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L2-01 pkg/fetch API, client, server]
  L01 --> L02[L2-02 proxy client, page, resolve]
  L02 --> L03[L2-03 yt-dlp + ffmpeg + classify]
  L07 --> L12[L2-12 pacing rules + app.fetch_pacing]
  L03 --> L04[L2-04 FetchPolicies + ServerModule]
  L04 --> L05[L2-05 images]
  L05 --> L06[L2-06 SSRF gate]
  G --> L07[L2-07 migration 00200]
  G --> L08[L2-08 ExportParsers + ParsePostFile]
  L07 --> L10[L2-10 import endpoints, platforms, icons]
  L08 --> L10
  L10 --> L11[L2-11 import_file]
  L01 --> L13[L2-13a–c fetch_item]
  L07 --> L13
  G --> L16[L2-16 FetchMappers]
  L16 --> L13
  L12 --> L13
  L11 --> L14[L2-14 import_tick, media_sweep, modules]
  L13 --> L14
  L06 --> C02[C-02 final merge and gates]
  L14 --> L15
```

| Track | Tickets in order |
|---|---|
| A: blocks | L2-16 → L2-01 → L2-02 → L2-03 → L2-04 (≈8.75 h); L2-05 and L2-06 are the integration owner's (D45) |
| B: sources and domain | L2-07 → L2-12 → L2-08 → L2-10 → L2-11 → L2-13a–c (after L2-01 and L2-16) → L2-14 (≈11.75 h); then L2-15 (1 h). Lane total ≈ 21.25 h (the review fixes of 2026-12-13 added 0.25 h each to L2-01, L2-11 and L2-13a) |

D43's richer `SavedPost` added L2-16 (2 h) and 2.5 h across L2-01, L2-02, L2-03, L2-08, L2-09, L2-11 and L2-13a–c, so the lane is about 26 h, up from about 21.5 h. L2-16 runs first in track A because it needs nothing but fixtures and L2-13a–c waits on it.

**Rebalance (D45):** to bring the lane to ≈ 20 h, three tickets left it: L2-09 (`MetadataSource` adapters) is Lane 7's L7-12, and L2-05 (fetcher and egress-proxy images) and L2-06 (SSRF gate suite) belong to the integration owner, who wrote the Phase A Dockerfiles and, as a second author, makes the deploy-blocking SSRF gate an independent check. L2-05 runs on day 1 once L2-04 is merged to the lane branch; L2-06 runs on day 2 morning against the C-01 checkpoint. Lane 2 still owns the code those two test.
| Both | L2-15 |

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L2-01](../tickets/L2-01-pkg-fetch-api-types-client/spec.md) | `pkg/fetch` API types, client, server skeleton | 1.5 h | A-GATE |
| [L2-02](../tickets/L2-02-proxy-only-client-page-text/spec.md) | Proxy-only client, page text, resolve | 1.5 h | L2-01 |
| [L2-03](../tickets/L2-03-yt-dlp-runner-outcome-classification/spec.md) | yt-dlp runner, outcome classification, ffmpeg media, `/prepare` | 2.5 h | L2-02 |
| [L2-04](../tickets/L2-04-adapters-fetchpolicy-and-fetcher-servermodule/spec.md) | Adapters' `FetchPolicy` and `fetcher.ServerModule` | 1.0 h | L2-03 |
| [L2-05](../tickets/L2-05-fetcher-image-and-egress-proxy/spec.md) | Fetcher image and egress-proxy image | 1.0 h | L2-04 |
| [L2-06](../tickets/L2-06-ssrf-gate-suite-deploy-blocking/spec.md) | SSRF gate suite (deploy-blocking) | 2.0 h | L2-05 |
| [L2-07](../tickets/L2-07-migration-00200-attempts-import-picking/spec.md) | Migration 00200: attempts, import picking, finishing | 0.75 h | A-GATE |
| [L2-08](../tickets/L2-08-export-parsers-in-the-adapters/spec.md) | Export parsers in the adapters, and `sources.ParsePostFile` | 2.5 h | A-GATE |
| [L2-10](../tickets/L2-10-createimport-listimports-getimport-listplatforms-platform/spec.md) | `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons | 1.25 h | L2-07, L2-08 |
| [L2-11](../tickets/L2-11-import-file-worker/spec.md) | `import_file` worker | 1.75 h | L2-10 |
| [L2-12](../tickets/L2-12-pacing-rules-in-pkg-fetch/spec.md) | Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing` | 1.0 h | L2-07 |
| [L2-13a](../tickets/L2-13a-fetch-item-fetcher-path/spec.md) | `fetch_item` worker: fetcher path and outcomes | 2.25 h | L2-01, L2-07, L2-12, L2-16 |
| [L2-13b](../tickets/L2-13b-fetch-item-metadata-path/spec.md) | `fetch_item` worker: `MetadataSource` path | 0.5 h | L2-13a |
| [L2-13c](../tickets/L2-13c-fetch-item-captions/spec.md) | `fetch_item` worker: captions before transcription | 0.5 h | L2-13a |
| [L2-14](../tickets/L2-14-import-tick-media-sweep-module/spec.md) | `import_tick`, `media_sweep`, module wiring | 1.25 h | L2-11, L2-13a, L2-13b, L2-13c |
| [L2-15](../tickets/L2-15-lane-done-check/spec.md) | Lane done check | 1.0 h | L2-14, L7-12 |
| [L2-16](../tickets/L2-16-adapters-fetchmapper-yt-dlp-output/spec.md) | Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`) | 2.0 h | A-GATE |

## Import screen copy (Lanes 4a and 4b use these strings verbatim)

The menu paths in each app's steps come from third-party guides; the research files mark them UNVERIFIED. Check them against the live apps before store submission. Platform names and icons come from `listPlatforms`.

- **Title:** Bring in your saves
- **Intro:** Upload the file Instagram, TikTok, YouTube or LinkedIn gives you when you download your data. We never ask for your password.
- **How it works (Android):** Your saves become searchable within minutes from their captions and titles. We don't transcribe videos or read on-screen text during an import, so big imports stay quick. Open a save, or select several and tap **Transcribe**, to get what was said and shown. Transcribing counts toward your monthly audio minutes.
- **How it works (web; D21: no bulk transcribe on web):** Your saves become searchable within minutes from their captions and titles. We don't transcribe videos or read on-screen text during an import, so big imports stay quick. Open a save to get what was said and shown. Transcribing counts toward your monthly audio minutes.
- **Instagram:** In Instagram, go to Profile → ☰ → Accounts Center → Your information and permissions → Download your information → Download or transfer information. Pick your account → Some of your information → **Saved**. Choose Download to device, Date range **All time**, Format **JSON**, then Create files. Instagram emails you a link, usually within a day. Upload the .zip here.
- **Instagram warning (always shown):** Pick **All time**. The default, "Last year", leaves out older saves and most of your collections.
- **Instagram pace note:** Posts without a caption in the export are looked up slowly, about 100 an hour, so Instagram doesn't block us. They show as "waiting" until then and are still saved.
- **TikTok:** In TikTok, go to Profile → ☰ → Settings and privacy → Account → Download your data. Choose **JSON**, then Request data. When it's ready (often a few days), download it and upload the file here.
- **YouTube:** Go to takeout.google.com → Deselect all → tick **YouTube and YouTube Music** → All YouTube data included → keep only **playlists** → Next step → Create export. Upload the .zip or a single playlist .csv. Each playlist becomes a folder; "Liked videos" is skipped.
- **LinkedIn:** In LinkedIn, go to Me → Settings & Privacy → Data privacy → Get a copy of your data → pick the data files you want → tick **Saved Items** → Request archive. Upload the .zip or Saved Items.csv.
- **Other apps:** Have saves from somewhere else? Upload a `snipple.post.v1` file (a JSON array or one post per line). The format is at `/api/schemas/saved-post.v1.json` in the Snipple repo.
- **Progress line:** {searchable} of {total} searchable · {waiting} waiting · {failed} couldn't be fetched
- **Done:** Done. {searchable} saves are searchable.
- **Done, nothing new (total 0):** Nothing new: everything in this file was already saved.
- **Errors by response:**
  - 413: That file is over 100 MB. Export only Saved (Instagram) or playlists (YouTube) and try again.
  - 415 `unsupported_file`: Upload the .zip, .json, .ndjson or .csv file from your export.
  - 422 `unrecognised_export`: We couldn't find saved posts in that file. Check it's an export from Instagram, TikTok, YouTube or LinkedIn, or a snipple.post.v1 file.
  - 429 `too_many_imports`: You have 3 imports running. Wait for one to finish.
- **Import `error` values the server sets (shown as is):**
  - E3: We couldn't find any saved posts in this file.
  - E4: This export is too big to read. Export only your saved items and try again.
  - E5: The upload expired. Please upload the file again.
  - E6: Something went wrong reading this file. Please try again.

## Contract changes requested

Earlier requests were accepted and are now in Phase A: TikTok `tiktokv.com` with id-only canonical URLs (now in `pkg/sources/tiktok`), no content-type restriction on `createImport` plus a documented 429, api `TMPDIR=/media/tmp`, smokescreen built from source, fetcher `tmpfs /tmp:size=256m`, uid 65532, the `ssrf` CI job (written in A-11), and `too_large` in the item lifecycle. New requests:

1. **`pkg/sources` core: `var ErrNoMetadata = errors.New("sources: metadata source unavailable")`.** A `MetadataSource` returns it when it can't answer right now (YouTube with no API key, or quota exhausted). Without it, the worker could only tell "unavailable" from "failed" by naming a platform.
2. **`pkg/sources` config for the YouTube key.** `builtin.Module()` (`pkg/sources/builtin`; `builtin.NewRegistry(cfg sources.Config) *sources.Registry`) takes a `sources.Config{YouTubeAPIKey string}` and passes it to `youtube.New(key)`; `internal/app` supplies it from `youtube.api_key`. A-08's `MetadataSource.Lookup` signature has no place for credentials, and a block can't read Snipple config.
3. **Caddyfile: add `/platform-icons/*`** to the `reverse_proxy … api:8080` list. Without it, `PlatformInfo.icon_url` hits the SPA fallback and returns `index.html`.
4. **Lane 2 writes `pkg/sources/postfile.go`**, a new core file, as the coordinator asked. The integration owner reviews it as a core change.
5. **`pkg/sources` core: the optional capability `FetchMapper{ MapFetch(base SavedPost, entries []json.RawMessage) (SavedPost, error) }`** (L2-16). yt-dlp's info dict means different things per extractor (Instagram's `uploader` is the display name, TikTok's the handle), so the mapping is adapter knowledge, and `pkg/fetch` can't import `pkg/sources`. Applied to Phase A A-08 and the Fetcher internal API on 2026-12-13.

## Decisions (README D31, D32, D37)

- **D31.** Text-only processing of import items does not count against `saves`; deepen and transcribe do. This is Lane 1's quota rule and needs no Lane 2 change; the copy says only transcribing counts toward audio minutes.
- **D32.** YouTube Takeout imports every playlist CSV except `Liked videos`, each as a collection, `Watch later` included. Implemented and tested in L2-08.
- **D37.** An import restores archived items it contains, the same as a manual re-save. Implemented in L2-11 and tested by `TestArchivedItemRestoredByImport`.

## Open questions for the user

None.

## Inconsistencies noticed in phase-a-foundation.md

- **(Handled: Lane 2's migration 00200, L2-07, adds them.) No `fetch_attempts` or `import_picked_at` in A-04.** architecture.md's data model lists both columns on `items`, but A-04 doesn't create them. Lane 2 adds them in 00200. If Phase A adds them first, 00200 drops its `alter table` and keeps the index and functions.
- **(Resolved: A-03 now says `<slug>-export`.) `imports.format` values.** A-03's example is `instagram-saved-v2`, a per-dialect value, but A-08's `ExportParser` has no method that reports a dialect. Lane 2 writes `<slug>-export` until the interface grows one.
- **(Resolved 2026-12-13: Phase A now lists `entries`, `page` and `/caption`.) Fetcher internal API response.** Phase A's lifecycle contract lists `POST /fetch` → `{…, title, description, uploader, upload_date, duration_seconds, thumbnail_url, …}`. Lane 2 replaces `title`, `description`, `uploader`, `upload_date` and `thumbnail_url` with `entries` (raw yt-dlp JSON, mapped by the adapter, L2-16) and `page` (readability metadata), and adds `POST /caption {url, item_id}` → `{text, error}` (L2-01). Lane 2 is the only caller, so nothing else changes, but Phase A's list should be updated.
- **Blocks can't log with zap.** A-08's `FetchPolicy.Blocked` returns only a bool, and "blocks depend only on stdlib and their own third-party package" means `pkg/fetch` can't use zap. So `pkg/fetch` reports `block_reason` as `platform_block` or `rate_limited`, and logging happens in `internal/service/fetcher`.
