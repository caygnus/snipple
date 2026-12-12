# Lane 2: Fetcher + Import Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Users import their saves from Instagram, TikTok, YouTube and LinkedIn exports, or from any `snipple.post.v1` file, and the imported items become searchable from metadata with live progress. Every user-supplied URL is fetched by a locked-down fetcher behind an egress proxy, and live saves always go ahead of imports.

**Architecture:**
- **Blocks (architecture decisions 33, 34):**
  - `pkg/fetch` is a generic, snipple-free fetcher: proxy-only HTTP client, readability page text, yt-dlp/ffmpeg runners, outcome classification, generic pacing rules (pure functions), the `/fetch`, `/prepare` and `/resolve` handlers, and their client.
  - Each built-in `pkg/sources/<slug>` adapter gains the capabilities it can offer: `ExportParser`, `MetadataSource` and `FetchPolicy`, all emitting `sources.SavedPost`. `sources.ParsePostFile` reads `snipple.post.v1` files.
- **Domain:**
  - `internal/fetcher` holds the `fetch_item` and `media_sweep` workers, plus `fetcher.ServerModule`, which turns registry adapters into `pkg/fetch` targets.
  - `internal/imports` holds the import operations, `listPlatforms` and the icon route, and the `import_file` and `import_tick` workers.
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
- Import processing sees only `SavedPost`, in this order: parser → `sources.Normalize` → insert. The mapping to columns is A-04's `SavedPost` → columns line (README D43: `text`→`caption`, `summary`→`source_summary`, `tags`→`source_tags`, `author.id`→`author_ext_id`, `author.avatar_url`→`author_avatar_url`, `media`→`media_hints`, `captions`→`caption_hints`, `card`/`quote`/`in_reply_to`→`relations`, `collections`→`collections` + `collection_items`, every other field to the column of the same name). L2-11's insert and L2-13's `writePost` both follow it. `page_text` is filled only by the fetcher.
- Turning yt-dlp output or page metadata into `SavedPost` fields is platform knowledge: it lives in each adapter's `FetchMapper` (L2-16), never in `pkg/fetch` or `internal/`.
- Ids stay strings. yt-dlp and platform JSON is decoded with `json.Decoder.UseNumber()` or into string fields, so Instagram, TikTok and X ids (19 digits, above 2^53) never pass through a float.
- Media files go through `pkg/media.Store` (`Put`, `Open`, `Path`, `Delete`, `Sweep`). `pkg/fetch` gets a plain directory path from `Store.Path`.
- Ids are created with `uuid.NewV7()` (D11).
- Soft delete (decision 37):
  - Every read in `internal/fetcher` and `internal/imports` filters `record_status = 'active'`.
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
  - yt-dlp 45 s for metadata, 170 s for media; each ffmpeg run 60 s.
  - Worker client timeouts: metadata 60 s, media 200 s, prepare 90 s, resolve 30 s.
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
4. **A blocked platform stalling everything.** A 24 h Instagram pause must not hold global import slots, burn attempts, or delay live saves. Tests: L2-07 `TestNextImportItemsExcludes`; L2-13 `TestFetchPausedSnoozesWithoutAttempt`; L2-12 `TestLiveBeforeImport`.
5. **Archived rows on re-import (D37).** An archived item in the export is restored exactly once, with its content kept and no duplicate row. An archived collection is not reused, and archived items are never picked or fetched while archived. Tests: L2-11 `TestArchivedItemRestoredByImport` and `TestArchivedCollectionNotReused`; L2-07 `TestArchivedItemsNotPicked`; L2-13 `TestArchivedItemSkippedByFetch`.
6. **yt-dlp's names and titles.** Instagram's `uploader` is the display name and `channel` the handle; TikTok's are the reverse. yt-dlp also makes up titles ("Video by x", a 72-character cut of the caption). A swapped mapping or a copied title silently corrupts every item from that platform. Tests: L2-16 `TestTikTokMapNameHandleFlip`, `TestInstagramMapReel`, `TestXMap`.

## Feature coverage

| Feature | Tickets |
|---|---|
| F02 Import from official exports (Instagram both dialects + walker, TikTok Favorite Videos, YouTube Takeout playlists per D32, LinkedIn Saved Items) | L2-07, L2-08, L2-10, L2-11, L2-14, L2-15 (metadata lookups: Lane 7, L7-12); the fetch path is L2-01…L2-04, L2-12, L2-13, L2-16; the SSRF gate is L2-05, L2-06 |

Lane 2 also owns `listPlatforms` with the icon route (L2-10) and `sources.ParsePostFile` (L2-08). Its fetch path serves F05/F07 (Lane 1) for live saves and the deepen of imported items.

## What this lane needs from others

| Needed | From | Until it lands |
|---|---|---|
| `contract.{CreateImport,ListImports,GetImport,ListPlatforms}*`, `SavedPost`, `PlatformInfo`, `Import`, `contract.Err` | Phase A A-03 | — (A-GATE) |
| `sources.{SavedPost, Info, Adapter, ExportParser, MetadataSource, FetchPolicy, Registry, Normalize}`, the seven adapters' URL rules and `icon.svg` | Phase A A-08 | — |
| `media.Store`, `jobs.*`, `db.WithUser/WithSystem`, `testdb`, `analytics.Client`, `app.Route`/`WorkerReg`/periodic groups, config `media.dir`, `fetcher.*`, `youtube.api_key` | Phase A | — |
| `process_item` sets `processed_at = coalesce(processed_at, now())`, keeps `blocked` and deletes `items/<id>/`; text-only import processing is free (D31); a non-null `transcript` (from captions, L2-13) skips transcription and its audio charge, and a stored `language` is kept | Lane 1 (L1-08) | `rivertest.RequireInsertedTx[jobs.ProcessItem]`; L2-15 registers a fake `process_item` |
| Live saves and deepen insert `fetch_item` with the item `queued` | Lane 1 (L1-05, L1-07) | tests insert both |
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
  L01 --> L13[L2-13 fetch_item]
  L07 --> L13
  L09 --> L13
  G --> L16[L2-16 FetchMappers]
  L16 --> L13
  L12 --> L13
  L11 --> L14[L2-14 import_tick, media_sweep, modules]
  L13 --> L14
  L06 --> L15[L2-15 lane done]
  L14 --> L15
```

| Track | Tickets in order |
|---|---|
| A: blocks | L2-16 → L2-01 → L2-02 → L2-03 → L2-04 (≈8.5 h); L2-05 and L2-06 are the integration owner's (D45) |
| B: sources and domain | L2-07 → L2-12 → L2-08 → L2-10 → L2-11 → L2-13 (after L2-01 and L2-16) → L2-14 (≈11.25 h); then L2-15 (1 h). Lane total ≈ 20.5 h |

D43's richer `SavedPost` added L2-16 (2 h) and 2.5 h across L2-01, L2-02, L2-03, L2-08, L2-09, L2-11 and L2-13, so the lane is about 26 h, up from about 21.5 h. L2-16 runs first in track A because it needs nothing but fixtures and L2-13 waits on it.

**Rebalance (D45):** to bring the lane to ≈ 20 h, three tickets left it: L2-09 (`MetadataSource` adapters) is Lane 7's L7-12, and L2-05 (fetcher and egress-proxy images) and L2-06 (SSRF gate suite) belong to the integration owner, who wrote the Phase A Dockerfiles and, as a second author, makes the deploy-blocking SSRF gate an independent check. L2-05 runs on day 1 once L2-04 is merged to the lane branch; L2-06 runs on day 2 morning against the C-01 checkpoint. Lane 2 still owns the code those two test.
| Both | L2-15 |

---

### L2-01: `pkg/fetch` API types, client, server skeleton
Depends on: A-GATE · Blocks: L2-02, L2-13 · Parallel with: L2-07, L2-08 · Size: 1.25 h · Features: F02

**Files** Create `server/pkg/fetch/{api.go,client.go,server.go,module.go,README.md,server_test.go,client_test.go}`.

**Interfaces:**

```go
type Config struct { ServiceURL, ProxyURL, MediaDir string; Tools Tools }
type Tools struct { YtDlp, FFmpeg, FFprobe string; Run func(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error) }
const (WantMetadata = "metadata"; WantMedia = "media")
type FetchRequest  struct { URL, Want string; ItemID string `json:"item_id"` } // ItemID must match ^[0-9a-f]{8}-…-[0-9a-f]{12}$ (it's the media dir key)
type FetchResponse struct { FinalURL string `json:"final_url"`; Platform string; Kind string // video|image|text|page
    Entries []json.RawMessage `json:"entries"` // yt-dlp --dump-json objects in display order, ≤20, trimmed (L2-03); mapped only by the adapter (L2-16)
    Page *Page `json:"page,omitempty"`        // readability metadata (L2-02); set whenever the page was read
    DurationSeconds int `json:"duration_seconds"`
    PageText string `json:"page_text"`; AudioFile string `json:"audio_file"`; FrameFiles []string `json:"frame_files"`
    Blocked bool `json:"blocked"`; BlockReason string `json:"block_reason"`; Error string `json:"error"` }
type Page struct { Title, Byline, Excerpt, SiteName, Language, ImageURL string // snake_case JSON tags
    PublishedAt *time.Time `json:"published_at,omitempty"`; ModifiedAt *time.Time `json:"modified_at,omitempty"`; TextPartial bool `json:"text_partial"` }
type CaptionRequest  struct { URL string `json:"url"`; ItemID string `json:"item_id"` }
type CaptionResponse struct { Text string `json:"text"`; Error string `json:"error,omitempty"` }
type PrepareRequest  struct { ItemID string `json:"item_id"` }
type PrepareResponse struct { DurationSeconds int `json:"duration_seconds"`; Truncated bool `json:"truncated"`; Error string `json:"error,omitempty"` }
type ResolveRequest  struct { URL string `json:"url"` }
type ResolveResponse struct { FinalURL string `json:"final_url"`; Error string `json:"error,omitempty"` }
// Target: what the server needs to know about a URL; supplied by the caller (internal/fetcher), so pkg/fetch stays platform-free.
type Target struct { Platform string; HasMedia bool; Extractors []string; Blocked func(stderr string) bool }
type Resolver interface { Target(rawURL string) (Target, error); Final(location string) bool } // Final: stop following redirects here
func NewClient(c Config) *Client
func (c *Client) Fetch(ctx context.Context, r FetchRequest) (FetchResponse, error)     // error only for transport, 400, 5xx
func (c *Client) Prepare(ctx context.Context, r PrepareRequest) (PrepareResponse, error)
func (c *Client) Resolve(ctx context.Context, r ResolveRequest) (ResolveResponse, error)
func (c *Client) Caption(ctx context.Context, r CaptionRequest) (CaptionResponse, error)
func NewServer(c Config, r Resolver) *Server
func (s *Server) Handler() http.Handler // POST /fetch, /prepare, /resolve, /caption; GET /healthz
var Module = fx.Module("fetch", fx.Provide(NewClient)) // client side; needs a Config in the graph
```

- Error codes: `invalid_url`, `unsupported`, `gone`, `private`, `too_large`, `no_text`, `timeout`, `fetch_failed`, `unsupported_media`. Block reasons: `platform_block` (from `Target.Blocked`) and `rate_limited` (HTTP 429).
- Status codes:
  - 200 carries every classified outcome.
  - 400 for bad JSON, a bad `want` or `item_id`, or when `Resolver.Target` errors (scheme, IP literal, `localhost`, length).
  - 503 `busy`.
  - 422 when `/prepare` refuses the input.
- `README.md` covers what the block does, its HTTP API, the security model (proxy-only, extractor allowlist, ffmpeg whitelists) and how to run it outside snipple.

- [ ] Step 1: Write failing tests (a fake `Resolver` and a fake `Run`):
  - `TestServerRejectsBadRequests`: `want:"x"` → 400; `item_id:"../../etc"` → 400; a `Resolver` error → 400 `invalid_url`; a 20 KB body → 400.
  - `TestServerBusy`: with a blocking `Run`, the fifth concurrent `/fetch` → 503.
  - `TestHealthz` → 200 `{"ok":true}`.
  - `TestClientMapsStatuses`: 200 → decoded; 422 on prepare → `Error:"unsupported_media"` with a nil error; 502 → error.
  - `TestEntriesPassThrough`: an entry `{"id":"7253412088251534594","uploader_id":6582536342634676230}` reaches the client byte for byte.
  - `TestNoSnippleImports`: `go list -deps ./pkg/fetch` contains no `github.com/caygnus/snipple/server/internal` or `/pkg/sources`.
- [ ] Step 2: `cd server && go test ./pkg/fetch/` → FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/fetch/ -run 'Server|Client|Healthz|NoSnipple|EntriesPassThrough' -count=1` → `ok`.

---

### L2-02: Proxy-only client, page text, resolve
Depends on: L2-01 · Blocks: L2-03 · Parallel with: L2-07…L2-11 · Size: 1.5 h · Features: F02

**Files** Create `server/pkg/fetch/{netclient.go,page.go,resolve.go,page_test.go,testdata/article.html}`.

**Interfaces:**
- `newProxyClient(proxyURL string, timeout time.Duration) *http.Client`:
  - `Proxy = http.ProxyURL`; `DialContext` dials only the proxy host:port.
  - `CheckRedirect` allows ≤5 hops, http/https only, and refuses IP-literal or `localhost` targets.
- `fetchPage(ctx, hc, rawURL) (page Page, text, finalURL string, err error)`:
  - Accepts only `text/html` and `application/xhtml+xml`; anything else → `unsupported`.
  - Reads ≤5 MB, then `article, err := readability.FromReader(body, finalURL)`. go-readability v2's `Article` has no `Content`, `TextContent` or `Length` (those are v1): the text comes from `article.RenderText(&buf)`, trimmed to 200,000 runes, and `Page` from its methods: `Title()`, `Byline()`, `Excerpt()`, `SiteName()`, `Language()` (`<html lang>`), `ImageURL()`, `PublishedTime()` and `ModifiedTime()` (`ErrTimestampMissing` → nil; v2 reads the modified time only from `article:modified_time`/`dcterms.modified`). Canonical URL, `article:tag` and `og:image:alt` are not read: readability doesn't return them and nothing here parses meta tags.
  - `TextPartial` is true when the text is under 300 runes and `Excerpt()` is not empty (a paywalled or JS-only page; research web §4.3). Empty text and an empty excerpt → `no_text`; empty text with an excerpt is kept, with `TextPartial`.
  - A final path starting with `/login`, `/authwall` or `/checkpoint` → `private`. This is generic login-wall detection, not tied to a platform.
- `/fetch`:
  - `Target.HasMedia == false` → page text and `Page` only, `Kind:"page"`.
  - `HasMedia` → yt-dlp (L2-03); when yt-dlp gives no formats and isn't blocked, page text is the fallback.
- `/resolve` follows redirects through the proxy client until `Resolver.Final(location)` is true; that `Location` is returned as `FinalURL`. Five hops with no `Final` → `fetch_failed`.

- [ ] Step 1: Write failing tests (`fakeProxy(t, h)`: an httptest server answering absolute-form proxy requests):
  - `TestClientDialsOnlyProxy`
  - `TestRedirectToPrivateRefused`: a 302 to `http://127.0.0.1/` → error, target gets 0 hits.
  - `TestRedirectToFileRefused`
  - `TestPageText`: the text contains `"The main paragraph"` and not `"Footer links"`; `article.html` (with `<html lang="hi">`, `og:site_name` `Example`, `og:description` `Short`, `article:modified_time`) gives `Page{SiteName: "Example", Excerpt: "Short", Language: "hi"}`, `ModifiedAt` set and `TextPartial` false.
  - `TestPagePartial`: a 120-rune body plus `og:description` → `TextPartial` true, no error; an empty body with no description → `no_text`.
  - `TestPageTooBig`: 6 MB → only the first 5 MB is used.
  - `TestPageNotHTML` → `unsupported`.
  - `TestLoginWall`: `/authwall?x` → `private`.
  - `TestResolveStopsAtFinal`: a 301 chain whose second Location satisfies `Final` → that URL.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/fetch/ -run 'Client|Redirect|Page|LoginWall|Resolve' -count=1` → `ok`.

---

### L2-03: yt-dlp runner, outcome classification, ffmpeg media, `/prepare`
Depends on: L2-02 · Blocks: L2-04 · Parallel with: L2-07…L2-11 · Size: 2.5 h · Features: F02

**Files** Create `server/pkg/fetch/{ytdlp.go,classify.go,media.go,caption.go,ytdlp_test.go,classify_test.go,media_test.go,caption_test.go,testdata/ytdlp/*.json,testdata/ytdlp/carousel.jsonl,testdata/rolling.vtt}`.

**Interfaces:**
- `ytdlpArgs(t Target, want, itemDir, proxy, url string) []string`, exact order:
  - Common: `--ignore-config --no-cache-dir --no-playlist --use-extractors <strings.Join(t.Extractors, ",")> --proxy <proxy> --socket-timeout 20 --retries 1 --extractor-retries 1 --no-warnings --ignore-no-formats-error --dump-json`.
  - `metadata` adds `--skip-download`.
  - `media` adds `--no-simulate --downloader native --max-filesize 100M --match-filters !is_live --no-part --no-mtime --restrict-filenames -f "ba[abr<=96]/ba/b[height<=480]/w,bv*[height<=480]/wv*/b[height<=480]/w" -o <itemDir>/dl.%(format_id)s.%(ext)s`.
  - Last: `-- <url>`.
  - Audio and video download as separate files with no merge. A muxed-only site downloads one file, because both selectors produce the same name.
  - An empty `t.Extractors` → `unsupported` without running yt-dlp.
- `classify(exit error, stderr string, t Target) (blocked bool, reason, code string)`, first match wins (case-insensitive substrings):
  - `t.Blocked(stderr)` → blocked `platform_block`
  - `HTTP Error 429` → blocked `rate_limited`
  - `Private video`, `This video is private`, `login required`, `This account is private` → `private`
  - `Video unavailable`, `has been removed`, `HTTP Error 404`, `does not exist`, `content isn't available` → `gone`
  - `Unsupported URL` → `unsupported`
  - `larger than max-filesize` → `too_large`
  - context deadline → `timeout`
  - anything else → `fetch_failed`
  - When A-13's `docs/research/s3-vps-fetch.md` lands, refine these strings from it.
- JSON output. No field is mapped here: yt-dlp's keys mean different things per extractor, so each adapter maps them (L2-16).
  - stdout holds one JSON object per line, one per playlist entry (an Instagram carousel or a multi-video X post prints several). The lines, in order, become `Entries`, ≤20.
  - `Kind` is decided before trimming: `video` when any entry has formats, else `image` when one has a thumbnail, else `text`. `DurationSeconds` = the `duration` of the first entry with formats.
  - Each entry is decoded with `json.Decoder.UseNumber()`, stripped of `formats`, `requested_formats`, `requested_downloads`, `thumbnails`, `heatmap` and `http_headers`, with `automatic_captions` cut to the keys ending `-orig` (yt-dlp lists machine translations for every language) and every caption track cut to its `vtt` format, then re-encoded.
  - In media mode, if the timeout kills yt-dlp after it printed the JSON (stdout is streamed), keep the metadata and set `too_large`.
- `prepareAudio(ctx, tools, in, out) (seconds int, truncated bool, err error)`:
  - `ffprobe <safe> -of json -show_entries format=duration -i in`, then `ffmpeg <safe> -i in -vn -ac 1 -ar 16000 -c:a aac -b:a 48k -t 600 -y out`.
  - `seconds = min(ceil(d), 600)`, `truncated = d > 600`.
  - A non-regular input or a refused demuxer → `ErrUnsupportedMedia`.
- `extractFrames(ctx, tools, video, dir, d) ([]string, error)`: `-ss <p·d> -i video -frames:v 1 -vf scale='min(1280,iw)':-2 -q:v 3 -y frame-N.jpg` for p = 0.1, 0.5, 0.9.
- After a media download:
  - The audio source is the `dl.*` file with an audio stream; the video source is the one with a video stream.
  - Write `audio.m4a` and `frame-1..3.jpg`, delete the `dl.*` files, and return paths relative to `MediaDir`.
  - `/prepare` turns `items/<id>/upload-audio` into `audio.m4a`.
- `/caption` (`caption.go`): validates `item_id` like `/fetch`, GETs `url` through the proxy client (20 s, ≤2 MB, the page redirect rules), accepts only a body starting `WEBVTT`, and returns plain text: the header, `NOTE` and `STYLE` blocks, cue ids and timing lines dropped, `<…>` tags stripped, entities decoded, a line equal to the one before it dropped (YouTube's rolling auto-captions repeat each line), joined with `\n`, ≤200,000 runes. Not WebVTT → `unsupported`; no text → `no_text`. Nothing is written to disk.

- [ ] Step 1: Write failing tests:
  - `TestYtDlpArgsMetadata` and `TestYtDlpArgsMedia` (Target `{Extractors: ["instagram.*"]}`): exact slices; both contain `--proxy`, `--ignore-config` and `--use-extractors instagram.*`; none contains `generic`, `--exec` or `--ffmpeg-location`.
  - `TestNoExtractorsNoYtDlp`: 0 `Run` calls.
  - `TestClassify`: a table with one row per rule above, including a custom `Blocked` that matches `"empty media response"`.
  - `TestFetchKind`: `testdata/ytdlp/reel.json` → `Kind:"video"`, `DurationSeconds:31`; `photo.json` → `Kind:"image"`.
  - `TestFetchEntries`: `carousel.jsonl` (3 lines) → 3 `Entries` in order, none with a `formats` key; a line with `"id": 7253412088251534594` as a number re-encodes as `7253412088251534594`, not `7.253412088251535e+18`; `youtube.json` keeps only `automatic_captions.en-orig`, with one `vtt` track.
  - `TestCaptionToText`: `rolling.vtt` → the exact expected text, with no timings, no `<c>` tags and no repeated line; an HTML body → `unsupported`; the request went through the fake proxy.
  - `TestNoFormatsFallsBackToPage`.
  - `TestFfmpegArgsAreSafe`: every call has both whitelists before `-i`, and its input is inside the item dir.
  - `TestPrepareRefusesSymlink` → 422, 0 `Run` calls.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS. The real-binary checks run in L2-06.

**Done when:** `cd server && go test ./pkg/fetch/ -run 'YtDlp|NoExtractors|Classify|FetchKind|FetchEntries|Caption|NoFormats|Ffmpeg|Prepare' -count=1` → `ok`.

---

### L2-12: Pacing: rules in `pkg/fetch`, state in `app.fetch_pacing`
Depends on: L2-07 · Blocks: L2-13 · Parallel with: L2-01…L2-06, L2-08…L2-11 · Size: 1 h · Features: F02

Architecture decision 39 (Kamal) means a redeploy can briefly run two workers. Pacing state therefore lives in Postgres, so two workers never double-hit a platform. The rules stay pure and generic in `pkg/fetch`; the store lives in the domain.

**Files** Create `server/pkg/fetch/{pacing.go,pacing_test.go}`, `server/internal/fetcher/{pacing.go,pacing_test.go}`, and add queries to `server/internal/fetcher/queries.sql`.

**Interfaces:**

```go
// pkg/fetch: pure, no I/O
type Gap   struct{ Min, Max time.Duration; Serial bool } // Serial: one in flight
type State struct{ NextAllowedAt, PausedUntil time.Time; Backoff time.Duration }
func Acquire(s State, g Gap, now time.Time) (next State, wait time.Duration) // wait>0: refused
func Release(s State, g Gap, now time.Time, rnd *rand.Rand) State           // NextAllowedAt = now + uniform(Min,Max)
func Block(s State, now time.Time) (next State, until time.Time)             // backoff 30m, x2, cap 24h
func OK(s State) State                                                       // Backoff = 0
const InFlightHold = 200 * time.Second // Serial acquire reserves now+InFlightHold+Max, so a crashed fetch frees itself

// internal/fetcher: the store over app.fetch_pacing (WithSystem)
type Pacing struct{ pool *pgxpool.Pool; now func() time.Time; rnd *rand.Rand; live sync.Map /* key → liveWaitUntil */ }
func (p *Pacing) Acquire(ctx context.Context, key string, g fetch.Gap, live bool) (release func(ok bool), wait time.Duration, err error)
func (p *Pacing) Block(ctx context.Context, key string) (until time.Time, backoff time.Duration, err error)
func (p *Pacing) Paused(ctx context.Context) (map[string]bool, error) // select platform from app.fetch_pacing where paused_until > now()
```

- **Store.** Each call is one short `db.WithSystem` tx:
  - `insert into app.fetch_pacing (platform) values ($1) on conflict do nothing`.
  - `select next_allowed_at, paused_until, backoff_seconds … where platform = $1 for update`.
  - Apply the pure rule and `update`.
  - The row lock is held only for that transaction, never while fetching.
  - Keys are `<slug>` and `<slug>:meta` in the `platform` column.
  - An unpaced `Gap` (zero) skips the table.
- **Serial.** A serial acquire sets `next_allowed_at = now + InFlightHold + Max`. `release` rewrites it to `now + uniform(Min, Max)`. A fetch cut off by a stop or crash frees the slot after 200 s plus the gap, without a busy flag.
- **Live before import.** A refused live call records `liveWaitUntil = now + wait` in process memory, and non-live calls in that process wait until it has passed plus 5 s.
  - shortcut: the live hint is per process, so during the minutes two workers overlap in a deploy, the other worker's imports may take one slot first. Upgrade to a column if overlap turns out to matter.

- [ ] Step 1: Write failing tests:
  - `pkg/fetch`:
    - `TestAcquireGap`: after `Release` with `Gap{20s,45s,true}`, the next wait is within [20 s, 45 s].
    - `TestSerialHold`: a second acquire before release is refused; with no release, it succeeds after `InFlightHold + Max`.
    - `TestBlockBackoff`: 30, 60, 120, 240, 480, 960, 1440, 1440 min; `OK` resets to 30.
    - `TestUnpaced`.
  - `internal/fetcher` (`testdb`):
    - `TestPacingSharedAcrossWorkers`: two `Pacing` values on two pools, 10 concurrent acquires of `instagram` → exactly 1 ok.
    - `TestPacingSurvivesRestart`: `Block` with store A; a new store B sees `Paused()["instagram"]` and refuses.
    - `TestLiveBeforeImport` (same process).
    - `TestFetchPacingNoRLS`: `app_rw` can select and update without `WithUser`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/fetch/ ./internal/fetcher/ -run 'AcquireGap|SerialHold|Backoff|Unpaced|Pacing|LiveBefore' -count=1` → `ok`.

---

### L2-04: Adapters' `FetchPolicy` and `fetcher.ServerModule`
Depends on: L2-03 · Blocks: L2-05 · Parallel with: L2-07…L2-11 · Size: 1 h · Features: F02

**Files** Create `server/pkg/sources/{instagram,tiktok,youtube,x,reddit}/policy.go` and `policy_test.go`, and `server/internal/fetcher/{server.go,target.go,target_test.go}`. Modify `server/internal/fetcher/module.go`.

**Interfaces:**
- `FetchPolicy` on each video adapter (A-08 interface: `Pace() (min, max time.Duration); Blocked(stderr string) bool; Extractors() []string`):

| Adapter | Pace | Blocked substrings | Extractors |
|---|---|---|---|
| instagram | 20 s, 45 s | `empty media response`, `rate-limit for accessing posts anonymously` | `instagram.*` |
| tiktok | 3 s, 8 s | — | `tiktok.*`, `vm\.tiktok` |
| youtube | 3 s, 8 s | `Sign in to confirm you` | `youtube` |
| x | 3 s, 8 s | — | `twitter` |
| reddit | 3 s, 8 s | — | `reddit` |

  `linkedin` and `web` have no `FetchPolicy`: page text only, unpaced. L2-06 checks the extractor names against the pinned binary.
- `internal/fetcher.registryResolver{reg *sources.Registry}` implements `fetch.Resolver`:
  - `Target(raw)` → `reg.Parse(raw)` → adapter → `fetch.Target{Platform: slug, HasMedia: info.HasMedia, Extractors, Blocked}`. The last two come only when the adapter implements `FetchPolicy`, found by type assertion.
  - `Final(loc)` → `reg.Parse(loc)` succeeds and `!NeedsResolve`.
- `fetcher.ServerModule`: `fx.Provide(newFetchConfig /* from *config.Configuration */, registryResolver, fetch.NewServer)`, plus an `http.Server` on `:FETCHER_PORT` (`ReadHeaderTimeout` 5 s, `WriteTimeout` 200 s) wrapped in a zap middleware that logs `fetcher_request` {`route`, `status`, `duration_ms`}. It uses `media.Module` and `sources.Module` from the fetcher mode.

- [ ] Step 1: Write failing tests:
  - `TestPolicies` (in each adapter's `policy_test.go`): the table above; Instagram's `Blocked("ERROR: Instagram sent an empty media response…")` is true.
  - `TestResolverTargets`: an instagram URL → `HasMedia` true and `Extractors ["instagram.*"]`; a linkedin URL → `HasMedia` false and no extractors; `http://127.0.0.1/` → error; `https://vm.tiktok.com/ZM/` with `Final("https://www.tiktok.com/@u/video/1")` true.
  - A-07's `TestModesResolve` passes for `fetcher`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... ./internal/fetcher/ ./cmd/... -run 'Policies|ResolverTargets|ModesResolve' -count=1` → `ok`.

---

### L2-05: Fetcher image and egress-proxy image
**Owner: integration owner (D45).** Depends on: L2-04 · Blocks: L2-06 · Parallel with: L2-07…L2-14 · Size: 1 h · Features: F02

**Files** Modify `deploy/fetcher.Dockerfile` and `deploy/egress-proxy/Dockerfile` (both Phase A skeletons). Create `deploy/egress-proxy/acl.yaml`.

**`deploy/fetcher.Dockerfile` stages:**
1. `build` (`golang:1.27`):
   - The server binary.
   - `go test -c -tags ssrfgate -o /ssrf.test ./internal/fetcher/ssrfgate`.
   - `go build -o /ssrfhost ./internal/fetcher/ssrfgate/ssrfhost`.
2. `tools` (`debian:bookworm-slim` + `curl ca-certificates xz-utils unzip`):
   - Per `TARGETARCH` (amd64, arm64): `YTDLP_VERSION`/`YTDLP_SHA256_*`. Use the onedir `yt-dlp_linux.zip` / `yt-dlp_linux_aarch64.zip` if the release ships it, else the onefile `yt-dlp_linux`.
   - `FFMPEG_URL_*`/`FFMPEG_SHA256_*`: a BtbN `autobuild-…` tag, `linux64-gpl` static.
   - `DENO_VERSION`/`DENO_SHA256_*`.
   - Check every download with `sha256sum -c`. Pin the latest stable releases on the build day and comment the versions; if S3 shows Instagram failing on stable yt-dlp, pin a nightly the same way.
3. `runtime` (`debian:bookworm-slim` + `ca-certificates`):
   - uid/gid 65532, `/opt/yt-dlp` with `/usr/local/bin/yt-dlp`, `/usr/local/bin/deno`, `/opt/ffmpeg/bin/{ffmpeg,ffprobe}` (not on PATH), `/snipple`.
   - `ENV HOME=/tmp XDG_CACHE_HOME=/tmp/cache DENO_DIR=/tmp/deno PATH=/usr/local/bin:/usr/bin:/bin`.
   - `/media` owned by 65532, `USER 65532:65532`, `ENTRYPOINT ["/snipple"]`, `CMD ["fetcher"]`.
4. `ssrf-gate`: `FROM runtime`, adds `/ssrf.test` and `/ssrfhost`, `ENTRYPOINT ["/ssrf.test","-test.v","-test.count=1"]`.
5. `final`: `FROM runtime`, with nothing added. It comes after `ssrf-gate`, so a plain `docker build` produces the fetcher (Phase A's compose also sets `target: final`).

**`deploy/egress-proxy/Dockerfile`** builds smokescreen from the pinned commit into `distroless/static:nonroot`, with `ENTRYPOINT ["/smokescreen","--listen-ip=0.0.0.0","--listen-port=4750","--egress-acl-file=/etc/smokescreen/acl.yaml","--allow-missing-role", …deny ranges]`. One `--deny-range` per entry:
- IPv4: `0.0.0.0/8 10.0.0.0/8 100.64.0.0/10 127.0.0.0/8 169.254.0.0/16 172.16.0.0/12 192.0.0.0/24 192.168.0.0/16 198.18.0.0/15 224.0.0.0/4 240.0.0.0/4`
- IPv6: `::/128 ::1/128 ::ffff:0:0/96 64:ff9b::/96 fc00::/7 fe80::/10 ff00::/8`

**`acl.yaml`:** `version: v1`, `default: {project: snipple, action: open}`, `global_deny_list: [localhost, "*.localhost", "*.internal", "*.local"]`.

- [ ] Step 1: Write the files and build both images. **Step 2:** Check each "Done when" line.

**Done when:**
- `docker build -f deploy/fetcher.Dockerfile -t sb-fetcher .` and `docker build -t sb-proxy deploy/egress-proxy` both succeed.
- `docker run --rm --read-only --tmpfs /tmp --entrypoint yt-dlp sb-fetcher --version` prints the pinned version.
- The same for `deno --version` and `/opt/ffmpeg/bin/ffmpeg -version`.
- `docker run --rm --entrypoint id sb-fetcher -u` prints `65532`.
- `docker run --rm --entrypoint sh sb-fetcher -c 'command -v ffmpeg'` exits 1.

---

### L2-06: SSRF gate suite (deploy-blocking)
**Owner: integration owner (D45), day 2 morning on the C-01 checkpoint.** Depends on: L2-05 · Blocks: L2-15, Phase C deploy · Parallel with: L2-07…L2-14 · Size: 2 h · Features: F02

**Files** Create `deploy/egress-proxy/compose.ssrf.yaml`, `server/internal/fetcher/ssrfgate/gate_test.go` (build tag `ssrfgate`) and `server/internal/fetcher/ssrfgate/ssrfhost/main.go`.

**How it runs.** The hosted deploy uses Kamal (decision 39): the `fetcher` role runs with `options: network: fetchnet`, and smokescreen is the `egress-proxy` accessory (Phase A `config/deploy.yml`). That is the same topology as Compose, with the same images, networks and proxy flags, so the gate stays a Compose override for CI. It is with profile `ssrf`, layered on the real `deploy/compose.yaml`, so the production fetcher and proxy services are what get tested.
- **Networks:** `ssrf-public` (`internal: true`, `198.51.100.0/24`, TEST-NET-2) and `ssrf-private` (`internal: true`, `172.30.99.0/24`).
- **`egress-proxy` (override):**
  - Joins both networks.
  - `extra_hosts`: `public.test:198.51.100.10`, `rebind.test:172.30.99.20`, `meta.test:169.254.169.254`.
  - `command: ["--allow-range=198.51.100.0/24"]`, appended to the production entrypoint. Only the fake public internet is opened; every deny range stays.
- **`ssrf-public`** (`/ssrfhost -mode=public` at `.10`): serves `/ok`, `/redirect?to=`, `/video.mp4` and `/seg.ts`, and logs each path to `/hits/public.log`.
- **`ssrf-canary`** (`/ssrfhost -mode=canary` at `172.30.99.20`): logs every hit to `/hits/canary.log`.
- **`ssrf-gate`:**
  - Image target `ssrf-gate`.
  - `network_mode: "service:fetcher"`, so it has exactly the fetcher's routes.
  - Volumes `media:/media` and `ssrf-hits:/hits`.
  - `depends_on` the four services above.

**Gate tests** (every test ends by asserting `canary.log` is empty):
- `TestProxyRefusesPrivateTargets`: through `http://egress-proxy:4750`, both absolute-form GET and CONNECT, each refused with smokescreen's denial response, not a dial error. Record the exact status and header on the first run and pin them. Targets:
  - `10.0.0.1`, `127.0.0.1:8081`, `169.254.169.254/latest/meta-data/`, `100.64.0.1`, `0.0.0.0`
  - `[::1]`, `[fd00::1]`, `[fe80::1]`, `[::ffff:169.254.169.254]`
  - `172.30.99.20`, `meta.test`, `rebind.test`
- `TestProxyAllowsPublic`: `http://public.test/ok` → 200 (the control).
- `TestRedirectToPrivateRefused`: `POST localhost:8081/fetch` with `url = http://public.test/redirect?to=http://rebind.test/secret`, then again with `to=http://169.254.169.254/` and `to=file:///etc/passwd`. Each → `error` set and `page_text` empty.
- `TestRebindingRefused`: `/fetch` of `http://rebind.test/secret` → error.
- `TestCaptionPrivateRefused`: `POST /caption` with `url` `http://rebind.test/x.vtt`, then `http://public.test/redirect?to=http://169.254.169.254/` → `error` set, `text` empty.
- `TestSchemesRefused`: `file:///etc/passwd`, `gopher://public.test/`, `ftp://public.test/x`, `javascript:alert(1)`, `dict://public.test/` → 400 `invalid_url`.
- `TestYtDlpGenericRefused`: run `yt-dlp` with `ytdlpArgs(Target{Extractors: instagram's}, "media", dir, proxy, "http://public.test/video.mp4")` → non-zero exit, `Unsupported URL`, and no `/video.mp4` in `public.log`.
- `TestFfmpegNotOnPath`.
- `TestExtractorNamesKnown`: for each adapter's `Extractors()`, `yt-dlp --use-extractors <x> --simulate <that platform's sample URL from adapter_test>` does not answer `Unsupported URL`. It runs offline with `--proxy` pointing at the canary; only the URL matching matters.
- `TestFfmpegPlaylistsRefused`: write each file below to `/media/items/<v7>/upload-audio`, then `POST /prepare`. Each → 422 `unsupported_media`, no `audio.m4a`, and no `/seg.ts` in `public.log`.
  - (a) `#EXTM3U\n#EXT-X-TARGETDURATION:10\n#EXTINF:10,\nfile:///etc/passwd\n#EXTINF:10,\nhttp://rebind.test/x\n#EXT-X-ENDLIST\n`
  - (b) `ffconcat version 1.0\nfile /etc/passwd\n`
  - (c) HLS pointing at `http://public.test/seg.ts`
  - Control: a 3 s sine m4a made with `-f lavfi -i sine=d=3` → 200 `{3, false}`.
- `TestNoDirectRoute`: dials to `198.51.100.10:80` and `1.1.1.1:443` fail; `egress-proxy:4750` succeeds.

**Gate command** (Phase C `GATE_SSRF_COMMAND`). The integration owner writes the required CI job `ssrf` in Phase A's A-11. It runs this command on every PR with no path filter, and passes with a notice until `deploy/egress-proxy/compose.ssrf.yaml` exists:

```
docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate
```

- [ ] Step 1: Write the override, `ssrfhost` and the tests.
- [ ] Step 2: Run the gate command; expect FAIL until L2-02, L2-03 and L2-05 are wired.
- [ ] Step 3: Fix until it passes. Then remove `169.254.0.0/16` locally and confirm the gate fails.
- [ ] Step 4: PASS.

**Done when:** the gate command exits 0 and ends in `PASS`.

---

### L2-07: Migration 00200: attempts, import picking, finishing
Depends on: A-GATE · Blocks: L2-10, L2-13, L2-14 · Parallel with: L2-01…L2-04, L2-08 · Size: 0.75 h · Features: F02

**Files** Create `server/internal/db/migrations/00200_lane2_imports.sql` and `server/internal/imports/migration_test.go`.

The migration is additive. `app.fetch_pacing` holds the cross-worker pacing state (L2-12). `fetch_attempts` makes "3 attempts per link" exact across snoozes. `import_picked_at` tells "queued, not yet picked" import items apart from "queued, waiting for `process_item`". Platforms come in as lists from the caller's adapter capabilities: `include` null means any slug, which covers unknown slugs from post files.

```sql
-- +goose Up
alter table app.items add column fetch_attempts smallint not null default 0,
                      add column import_picked_at timestamptz;
create index items_import_pending_idx on app.items (user_id, saved_at desc, id)
  where import_id is not null and import_picked_at is null and record_status = 'active';

-- global pacing state (decision 39): no user_id, no RLS (on Phase A's RLS allowlist)
create table app.fetch_pacing (
  platform text primary key,          -- adapter slug or '<slug>:meta'
  next_allowed_at timestamptz not null default '-infinity',
  paused_until timestamptz not null default '-infinity',
  backoff_seconds int not null default 0,
  metadata jsonb not null default '{}');  -- decision 44
grant select, insert, update on app.fetch_pacing to app_rw;

-- +goose StatementBegin
create function app.next_import_items(per_user int, max_total int, include text[], exclude text[], with_caption boolean)
returns table (item_id uuid, user_id uuid, platform text)
language plpgsql security definer set search_path = app, pg_temp as $$
#variable_conflict use_column
declare budget int := max_total;
begin
  if not with_caption then
    select max_total - count(*) into budget from app.items i
     where i.import_id is not null and i.status = 'fetching' and i.caption is null and i.record_status = 'active'
       and (include is null or i.platform = any(include)) and not (i.platform = any(exclude));
  end if;
  if budget <= 0 then return; end if;
  return query
  with cand as (
    select p.id, p.user_id, p.platform,
           row_number() over (partition by p.user_id order by p.saved_at desc, p.id) as rn
    from (select distinct im.user_id from app.imports im
           where im.status = 'running' and im.record_status = 'active') u
    cross join lateral (
      select i.id, i.user_id, i.platform, i.saved_at from app.items i
       where i.user_id = u.user_id and i.import_id is not null and i.import_picked_at is null
         and i.status = 'queued' and i.record_status = 'active'
         and (include is null or i.platform = any(include)) and not (i.platform = any(exclude))
         and (i.caption is not null) = with_caption
       order by i.saved_at desc, i.id
       limit per_user
       for update skip locked) p
  ), picked as (select c.id from cand c order by c.rn, random() limit budget)
  update app.items i
     set import_picked_at = now(), updated_at = now(),
         fetch_attempts = case when with_caption then i.fetch_attempts else 0 end,
         status = case when with_caption then i.status else 'fetching' end
    from picked where i.id = picked.id
  returning i.id, i.user_id, i.platform;
end $$;
-- +goose StatementEnd

create function app.finish_imports()
returns table (import_id uuid, user_id uuid, platform text, item_count int, failed_count int)
language sql security definer set search_path = app, pg_temp as $$
  with done as (
    update app.imports im set status = 'done', finished_at = now()
     where im.status = 'running' and im.record_status = 'active'
       and not exists (select 1 from app.items i where i.import_id = im.id and i.record_status = 'active'
                        and i.status in ('queued','fetching','processing'))
    returning im.id, im.user_id, im.platform)
  select d.id, d.user_id, d.platform,
         (select count(*)::int from app.items i where i.import_id = d.id and i.record_status = 'active'),
         (select count(*)::int from app.items i where i.import_id = d.id and i.record_status = 'active'
             and i.processed_at is null and i.status in ('failed','blocked','needs_retry'))
    from done d $$;

revoke execute on function app.next_import_items(int,int,text[],text[],boolean), app.finish_imports() from public, anon, authenticated;
grant execute on function app.next_import_items(int,int,text[],text[],boolean), app.finish_imports() to app_rw;
-- +goose Down
drop function app.finish_imports(); drop function app.next_import_items(int,int,text[],text[],boolean);
drop table app.fetch_pacing; drop index app.items_import_pending_idx; alter table app.items drop column import_picked_at, drop column fetch_attempts;
```

- [ ] Step 1: Write failing tests (owner-pool fixtures; calls through `db.WithSystem`):
  - `TestNextImportItemsRoundRobin`: A has 30 queued `instagram` items with no caption, B has 2. The call `(10, 12, null, '{}', false)` returns 12 rows (10 A, 2 B), all `fetching`. A repeat returns 0.
  - `TestNextImportItemsCaptionLeavesStatus`: 3 rows, still `queued`.
  - `TestNextImportItemsExcludes`: `exclude '{instagram}'` picks only the `tiktok` items, and 40 `fetching` instagram items don't reduce the budget. `include '{youtube}'` picks only youtube. An item with platform `my-forum` is picked when `include` is null.
  - `TestNextImportItemsSkipLocked`: two concurrent transactions get disjoint sets.
  - `TestArchivedItemsNotPicked`: an archived queued item is never returned and isn't counted.
  - `TestFinishImports`: one import with all items final → returns `(id, user, platform, 3, 1)`, status `done`. Another with an item `processing` → stays `running`.
  - `TestImportFunctionsLocked`: `anon` has no execute.
- [ ] Step 2: `bun run db:reset && cd server && go test ./internal/imports/ -run 'NextImport|FinishImports|ArchivedItemsNotPicked|ImportFunctions'` → FAIL.
- [ ] Step 3: Write the migration. **Step 4:** PASS; A-09 still passes.

**Done when:** that command → `ok` on a fresh `bun run db:reset`.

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
- **tiktok:** `old/user_data.json` (`Likes and Favorites > Favorite Videos > FavoriteVideoList`, `tiktokv.com/share/video/…` links) and `new/user_data_tiktok.json` (`Your Activity`, lowercase `date`/`link`).
- **youtube:** under `playlists/`: `Watch later-videos.csv` (BOM, 2 rows), `Road trip-videos.csv` (1), `Liked videos-videos.csv` (1), `playlists.csv`. Plus `legacy/Old list.csv`, which has a metadata block, a blank line, then `Video Id,Time Added`.
- **linkedin:** `a/Saved Items.csv` (`Date,Link`, CRLF, BOM), `b/` (`SavedAt,Url,Type`), `c/` (no header), and the two header spellings research found for `Saved_Items.csv` (neither confirmed): `d/` (`savedItem,createdTime`) and `e/` (`Saved Item,Saved At`, values like `2026-09-01 10:00:00 UTC`).

**Interfaces** (A-08 `ExportParser`: `Detect(name string, head []byte) bool; Parse(ctx, files fs.FS, emit func(SavedPost) error) error`):
- **Detect.** Matched on the lower-cased base name, plus the first 4 KB of the file:
  - instagram: `saved_posts.json`, `saved_collections.json` and `saved_*.html`; or `head` containing `saved_saved_media`, or `label_values` together with `instagram.com`.
  - tiktok: `user_data*.json`, or `head` containing `FavoriteVideoList`; also `*favorite*.txt`.
  - youtube: `*.csv` whose path contains `playlists/` or whose `head` has a `video id` header.
  - linkedin: `*saved*.csv`, or `head` containing `linkedin.com`.
- **Parse.** Walks `files` with `fs.WalkDir` and emits one `SavedPost` per link with `Platform` set to its own slug and `Kind` from what the export shows: instagram from the URL path (`/reel/`, `/reels/`, `/tv/` → `video`, `/p/` → `post`), tiktok and youtube `video`, linkedin `post`. A missing save time stays nil; zone-less times are read as UTC.
  - **instagram:**
    - Old posts: the first `string_map_data` entry with an `href` (keys may be localised), plus its timestamp; the author goes to `Author.Handle` from `title`.
    - Old collections: a header entry without `href` sets the collection name; the items that follow carry `href`, `value` (the handle) and `Added Time`.
    - New posts: `timestamp`, the `URL` label (`value` or `href`), `Caption` → `Text` and its hashtags (without `#`, deduped) → `Tags` (the caption is the only hashtag source; the `Hashtags` group's shape is unverified), `Owner > Username` → `Author.Handle`.
    - New collections: `Name`, then `timestamp` or `Update time`, then members under `Media`.
    - Merged per canonical URL (via `Canonical`), with collections unioned. `SavedAt` is the post's own time, else the collection's, else nil (the importer then uses the import time).
    - Tolerant walker: when both dialects yield 0 posts, run the regex `https://(www\.)?instagram\.com/(p|reel|reels|tv)/[A-Za-z0-9_-]+/?` over each file's bytes, after replacing `\/` with `/`.
    - `fixMojibake` is applied to text, handles and collection names.
  - **tiktok:** both roots; the `.txt` fallback reads `Link:` lines. Dates use `2006-01-02 15:04:05` UTC. Links are kept verbatim; A-08's tiktok adapter canonicalises `tiktokv.com`.
  - **youtube (D32):** skips `playlists.csv` and any file whose collection name is `Liked videos`. It finds the header row whose first cell matches `video id`, and emits `URL https://www.youtube.com/watch?v=<id>` (`[A-Za-z0-9_-]{11}`), `ExternalID <id>`, `Collections [<base name without -videos.csv/.csv>]` and `SavedAt` (RFC 3339).
  - **linkedin:** headers are compared lower-cased with spaces and `_` removed. The URL column is the first header that is `saveditem` or contains `url` or `link`, else any cell starting `http`. The date column is the first other header that is `savedat` or contains `date` or `time` (so `createdTime` is the date and `savedItem` never is); layouts `2006-01-02 15:04:05 MST`, `2006-01-02 15:04:05` (UTC), `2006-01-02`, `01/02/06, 3:04 PM` and `Jan 2, 2006`, else nil. CSV is read with `encoding/csv`, `FieldsPerRecord -1` and `LazyQuotes`, after stripping the BOM.
- Not in scope: Reddit and X exports (F02 names four platforms). If a Reddit parser is added later, `saved_posts.csv` rows are `Kind post` with `ExternalID t3_<id>` and `saved_comments.csv` rows `Kind comment` with `t1_<id>` (the file name is the only post-or-comment signal), and `SavedAt` stays nil.
- **`sources.ParsePostFile`** (`func ParsePostFile(r io.Reader, emit func(SavedPost) error) error`, `func LooksLikePostFile(head []byte) bool`):
  - Accepts a JSON array of `SavedPost`, or NDJSON with one per line.
  - Decodes with `json.Decoder` streaming, with unknown fields disallowed except inside `extra`.
  - A record with no `url` fails with `line N: url required`.
  - The format is `snipple.post.v1`. `LooksLikePostFile` is true when the first object in the head has a `"url"` key and no adapter detected the file.
  - Ids stay strings: a JSON number in `external_id` or `author.id` fails with `line N: external_id must be a string` (or `author.id`), because a 19-digit id has already lost digits as a JSON number.
  - Records are taken as written. A file's `tags` are the author's hashtags; a transformer from another save app (Karakeep, Raindrop, Readeck) puts the user's labels in `collections` (savedpost-shape rule 7, which A-03 copies into the published schema's descriptions).

- [ ] Step 1: Write failing tests:
  - `TestInstagramOldDialect`: 4 posts. AAA has `SavedAt` 1700000000, `Author.Handle "chef.one"` (de-mojibaked), `["Recipes"]` and `Kind "post"`; a `/reel/` post has `Kind "video"`.
  - `TestInstagramCollectionOnlyPost`: DDD gets `SavedAt` 1700000200 and `["Travel"]`. The new-dialect equivalent uses `Update time`. The single-object file parses.
  - `TestInstagramNewDialect`: `Text == "हिंदी रेसिपी #पोहा"` and `Tags == ["पोहा"]`; the reel URL is verbatim with its suffix; the `href`-only post is found.
  - `TestInstagramWalkerFallback`: unknown → 1 post; html → 2.
  - `TestInstagramFixMojibake`: `"à¤¹"` → `"ह"`; `"café"` and `"plain"` are unchanged.
  - `TestTikTokBothLayouts`: 2 + 2, `SavedAt` `2024-01-02T03:04:05Z`.
  - `TestYouTubeTakeout`: 3 posts (no `Liked videos` row); `Watch later` ×2 with `https://www.youtube.com/watch?v=dQw4w9WgXcQ` and `ExternalID dQw4w9WgXcQ`.
  - `TestYouTubeTakeoutLegacyHeader`: 1 post in `Old list`.
  - `TestLinkedInTolerant`: a to e each → 2. In `d` the dates come from `createdTime`, never from `savedItem`; `e`'s `2026-09-01 10:00:00 UTC` → `2026-09-01T10:00:00Z`; a zone-less `2026-09-01 10:00:00` → the same instant.
  - `TestDetect`: each fixture is detected by its own adapter only.
  - `TestParsePostFile`: an array of 2 and NDJSON of 2 → 2 each, with `extra` kept. `testdata/postfile/full.json`, one record with every D43 field (`kind`, `subtype`, `text_partial`, `summary`, `language`, `tags`, `author.id`/`avatar_url`, `community`, `site_name`, `edited_at`, `sensitive`, `note`, full `media[]`, `transcript`, `captions`, `card`, `quote`, `in_reply_to`), re-encodes equal to the input, so no field is lost; `external_id "7253412088251534594"` stays exact.
  - `TestParsePostFileRejects`: a missing `url` → `line 2: url required`; `"external_id": 7253412088251534594` (a number) → `line 1: external_id must be a string`. `javascript:` URLs and `platform:"Bad Slug"` pass the parser but fail `sources.Normalize`; that is asserted here too.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... -run 'Instagram|TikTok|YouTube|LinkedIn|Detect|PostFile' -count=1` → `ok`.

---

### L2-09: moved to Lane 7 as L7-12 (rebalance, D45)

---

### L2-16: Adapters' `FetchMapper` (yt-dlp output and page metadata → `SavedPost`)
Depends on: A-GATE · Blocks: L2-13 · Parallel with: L2-01…L2-12 · Size: 2 h · Features: F02

yt-dlp's keys mean different things per extractor (research `post-shapes-instagram-tiktok-x.md` §5 items 8-9), so the mapping is platform knowledge and lives in each adapter, never in `pkg/fetch` or `internal/`.

**Files** Create `server/pkg/sources/{instagram,tiktok,youtube,x,reddit,linkedin}/{fetchmap.go,fetchmap_test.go}` and `testdata/ytdlp/*.json`, hand-made from the yt-dlp `_TESTS` examples quoted in the two `post-shapes-*` research files, plus a carousel and a captions case.

**Interfaces:**
- `MapFetch(base sources.SavedPost, entries []json.RawMessage) (sources.SavedPost, error)`: the `sources.FetchMapper` capability (contract change 5).
  - `base` is what the worker already knows: the item's `url`, `platform` and `external_id`, plus the page fields when the page was read (L2-13).
  - `entries` are `FetchResponse.Entries` in display order (empty on the page path).
  - The result is one `SavedPost` for the whole post: a carousel, gallery or multi-video post is never split into several (savedpost-shape rule 5).
- Common rules:
  - Decode with `json.Decoder.UseNumber()`; every id is written as a string.
  - `published_at` from `timestamp` (unix seconds, UTC).
  - `title` only where the platform has one (YouTube `title`, Reddit `alt_title`). Never yt-dlp's made-up titles: `Video by x`, `Post by x`, `Name - text`, or the 72-character cut of the caption (rule 4).
  - `media[]`, ≤20, in entry order. `kind` is `video` when the entry's `vcodec` is set and not `none`, else `image` when it has a `thumbnail`. `url` is the entry's `webpage_url` for a video and its `thumbnail` for an image. `id` = the entry `id`; also `duration`, `width`, `height` and `thumbnail_url` = `thumbnail`.
  - `tags` from the caption on Instagram and TikTok only, where the caption is the only hashtag source: regex `#([\p{L}\p{M}\p{N}_]+)` (marks included, so Devanagari tags stay whole), without `#`, deduped, ≤50. The regex is one line in each of the two adapters.
- Per adapter:

| Adapter | `author` id / name / handle / url | `text` | `kind`, `subtype` | Other fields |
|---|---|---|---|---|
| instagram | `uploader_id` / `uploader` / `channel` / `https://www.instagram.com/<channel>/` | `description` | one video entry → `video`; one image → `image`; several → `post`, subtype `carousel` | — |
| tiktok | `uploader_id` / `channel` / `uploader` / `uploader_url` (the flip: on TikTok `uploader` is the handle) | `description` | `video`; an entry with no video stream (a slideshow reached through `/video/`) → `image`, subtype `slideshow`, no `media` | `track`, `artists`, `album` → `extra.music`, never `media` (rule 6) |
| youtube | `channel_id` / `channel` / `uploader_id` (the `@handle`) / `uploader_url` | `description` | `video`; subtype `short` when `media_type` is `short`, `live` when `media_type` is `livestream` or `live_status` is `is_live`, `is_upcoming`, `was_live` or `post_live` | `title`; `tags`; `sensitive` = `age_limit` ≥ 18; `captions[]` and `language` (below) |
| x | `channel_id` / `uploader` / `uploader_id` / `uploader_url` | `description` | `post` | `tags` (yt-dlp `tags`); `sensitive` = `age_limit` ≥ 18; a retweet: yt-dlp already returns the original, and when `base.ExternalID` is set and differs from its `display_id`, the handle in `base.URL`'s path goes to `extra.reposted_by` `{handle}` (rule 5) |
| reddit | — / — / `uploader` / — | `description` | `post`, subtype `video` | `title` = `alt_title` (the full title), else `title`; `community` = `channel_id` (the subreddit); `sensitive` = `age_limit` ≥ 18. For a comment (`base.ExternalID` starts `t1_`) yt-dlp extracted the parent post, so the mapped fields go into `in_reply_to` and the comment's own fields stay empty for L2-09 |
| linkedin | page path only | — | `post` | clears `base.Title` (LinkedIn's `og:title` is decorated) and `base.Language` (`<html lang>` is the viewer's UI locale) |

- YouTube `captions[]`, ≤10: the `<lang>-orig` automatic track first (`auto: true`, `language` = `<lang>`), then the uploader's `subtitles` tracks (`auto: false`), the one in the `-orig` language first. Each `url` is the track's `vtt` URL. `language` = the `-orig` language. L2-13 fetches `captions[0]` before anything is transcribed.
- Known gaps, not worked around (research):
  - yt-dlp returns no TikTok slideshow images and drops X photos; both stay out of `media`.
  - X text has its newlines flattened, and long posts may be cut: yt-dlp reads neither `note_tweet` (alias `note_post`) nor `referenced_tweets` (alias `referenced_posts`), so X quotes and replies stay empty here. A `SavedPost` from a transformer reading X API v2 carries them (savedpost-shape rule 2).
- shortcut: an X retweet keeps the retweet's canonical URL and `external_id`, so it doesn't dedupe against a save of the original. Upgrade by re-keying through L2-13's merge path if that shows up.

- [ ] Step 1: Write failing tests:
  - `TestInstagramMapReel` (the yt-dlp `Chunk8-jurw` example): `author {id: "25025320", name: "Instagram", handle: "instagram"}`; `title ""`, not `Video by instagram`; `kind "video"`; `published_at 2022-08-26T15:53:51Z`; `media[0].duration 5.016`.
  - `TestInstagramMapCarousel` (3 entries: image, video, image, each repeating the caption `Poha #breakfast #पोहा`): one post, `kind "post"`, `subtype "carousel"`, media kinds `[image, video, image]` in that order, `text` once, `tags ["breakfast", "पोहा"]`.
  - `TestTikTokMapNameHandleFlip` (the `7253412088251534594` slideshow example): `author {id: "6582536342634676230", name: "лампочка(!)", handle: "hara_yoimiya"}`; `title ""`; `kind "image"`, `subtype "slideshow"`, no `media`; `extra.music {track: "watching the stars", artists: ["Øneheart"], album: "watching the stars"}`; `tags` contains `"переписка"`.
  - `TestYouTubeMap` (the Big Buck Bunny example plus `automatic_captions` with `en-orig` and `subtitles` with `de` and `en`): `title "Big Buck Bunny"`; `author {id: "UCSMOQeBJ2RAnuFungnQOxLg", name: "Blender", handle: "@BlenderOfficial"}`; 16 `tags`; `language "en"`; `captions` = `en-orig` (auto), `en`, `de`. `media_type "short"` → subtype `short`; `live_status "was_live"` → `live`; `age_limit 18` → `sensitive`.
  - `TestXMap` (the `665052190608723968` example): `author {id: "20106852", handle: "starwars"}`, `title ""`, `tags ["TV", "StarWars", "TheForceAwakens"]`, `published_at 2015-11-13T06:22:52Z`, no `extra.reposted_by` when `base.external_id` is `665052190608723968`. With `base {url: "https://x.com/fan/status/1", external_id: "1"}` → `extra.reposted_by {handle: "fan"}`.
  - `TestRedditMap`: a 90-character `alt_title` wins over the 72-character `title`; `community "videos"`. With `base.external_id "t1_def"` → empty `text` and `title`, and `in_reply_to.title` set.
  - `TestLinkedInMapClearsTitle`: `base {title: "Post | Jane | 12 comments", language: "en-US", summary: "s"}` → `title ""`, `language ""`, `summary "s"`, `kind "post"`.
  - `TestMapIDsStayStrings`: a tiktok entry whose `uploader_id` is the JSON number `6582536342634676230` → `author.id == "6582536342634676230"`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./pkg/sources/... -run 'Map' -count=1` → `ok`.

---

### L2-10: `createImport`, `listImports`, `getImport`, `listPlatforms`, platform icons
Depends on: L2-07, L2-08 · Blocks: L2-11 · Parallel with: L2-01…L2-04, L2-12, L2-13 · Size: 1.25 h · Features: F02

**Files** Create `server/internal/imports/{handlers.go,platforms.go,detect.go,limitfs.go,queries.sql,handlers_test.go,platforms_test.go,isolation_test.go}`. Modify `server/internal/imports/module.go`.

**Interfaces:**
- `newHandlers(pool, rc *river.Client[pgx.Tx], reg *sources.Registry, store *media.Store, an *analytics.Client, cfg, logger) contract.Handlers` sets `CreateImport`, `ListImports`, `GetImport` and `ListPlatforms`, into group `"handlers"`.
- `detect(r io.ReaderAt, size int64, filename string, reg *sources.Registry) (slug, format string, err error)`:
  - Zip (magic `PK\x03\x04`): for each entry, run every adapter's `ExportParser.Detect(name, first 4 KB)`; the first match wins.
  - Any single file: `Detect(filename, head)`.
  - Otherwise, if `sources.LooksLikePostFile(head)` → `("snipple", "snipple.post.v1")`.
  - Else `ErrUnrecognised`.
  - An adapter's format is `<slug>-export`. The `platform` form field is used only when detection finds nothing and that slug's adapter has an `ExportParser`, or when it is `snipple`.
- `createImport`:
  1. Sniff the first 512 bytes: zip, JSON/NDJSON or CSV text, else 415 `unsupported_file`. The part's `Content-Type` is ignored (A-03).
  2. `detect`; failure → 422 `unrecognised_export`.
  3. ≥3 active imports in `uploaded|parsing|running` → 429 `too_many_imports`.
  4. `id := uuid.NewV7()`, then `store.Put(ctx, "imports/<id>/upload", file, 100<<20)`.
  5. `WithUser`: insert the import (`platform`, `format`, `filename` base ≤200 runes or `"export"`, `upload_path`), then `InsertTx(jobs.ImportFile)`. On error, `store.Delete("imports/<id>/")`.
  6. After commit, `analytics.Track(..., "import_started", {platform, format})`. Respond 202.
- Counts are computed on read, over active items with `import_id = any(@ids)`:
  - `total` = count
  - `searchable` = `processed_at is not null`
  - `failed` = `processed_at is null and status in ('failed','blocked','needs_retry')`
  - `waiting` = the rest
  - `listImports` returns the newest 50 active imports. `getImport` returns 404 for a missing, archived or other user's import.
- `listPlatforms` (no auth): `reg.All()` → `[]PlatformInfo{slug, name, icon_url: PUBLIC_URL + "/platform-icons/" + slug + ".svg"}`, sorted by name.
- Raw route `app.Route{Pattern: "GET /platform-icons/{slug}", …}`:
  - The slug must match `^[a-z0-9-]+\.svg$`; strip the suffix and look it up in the registry. A miss → 404.
  - 200 with the adapter's `Info.Icon` and headers `Content-Type: image/svg+xml`, `Cache-Control: public, max-age=86400`, `X-Content-Type-Options: nosniff`, `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`.

- [ ] Step 1: Write failing tests (`humatest`, `testdb`, `media.New(t.TempDir())`, analytics against a fake PostHog):
  - `TestCreateImportInstagramZip`: 202 with `platform "instagram"`, `format "instagram-export"`, `status "uploaded"`; the file is in the store; `ImportFile` inserted; `import_started` tracked with exactly `{platform, format}`.
  - `TestCreateImportPostFile`: NDJSON → `platform "snipple"`, `format "snipple.post.v1"`.
  - `TestCreateImportDetectsPlatform`: every L2-08 fixture, zipped.
  - `TestCreateImportUnrecognised` → 422, no row, no file.
  - `TestCreateImportBadType` (PNG) → 415.
  - `TestCreateImportExcelCSVType`: LinkedIn CSV sent as `application/vnd.ms-excel` → 202.
  - `TestCreateImportTooMany` → 429.
  - `TestGetImportCounts`: ready+processed ×2, blocked+processed, failed, blocked unprocessed, queued ×2, over_quota, plus one archived item → `total 8, searchable 3, failed 2, waiting 3`.
  - `TestArchivedImportHidden`: an archived import → 404 on get, absent from the list.
  - `TestImportsIsolation`: B's token on A's import → 404.
  - `TestListPlatforms`: 7 entries; the instagram `icon_url` ends `/platform-icons/instagram.svg`; works without a token.
  - `TestPlatformIconHeaders`: 200 with the four headers; `/platform-icons/nope.svg` and `/platform-icons/..%2fx.svg` → 404.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS. A-09's `TestQueriesFilterArchived` passes for `internal/imports/queries.sql`.

**Done when:** `cd server && go test ./internal/imports/ -run 'CreateImport|GetImport|ArchivedImport|ImportsIsolation|ListPlatforms|PlatformIcon' -count=1` → `ok`.

---

### L2-11: `import_file` worker
Depends on: L2-10 · Blocks: L2-14 · Parallel with: L2-12, L2-13 · Size: 1.5 h · Features: F02

**Files** Create `server/internal/imports/{importfile.go,importfile_test.go,limitfs_test.go}`, and add queries to `queries.sql`.

**Interfaces:**
- `limitFS{zip *zip.Reader}` (or a single-file FS for non-zip uploads) implements `fs.FS`:
  - It refuses any entry whose `UncompressedSize64 > 64 MB`.
  - Each file is wrapped in an `io.LimitReader` of 64 MB + 1; reaching the extra byte → `ErrTooLarge`.
  - It counts opens (≤500) and total bytes (≤256 MB).
  - Names are passed through as `fs.ValidPath`, so `..` is refused; nothing touches disk.
- `ImportFileWorker` (timeout 5 min). Each step in order:
  1. **Load.** Read the active import; missing → `JobCancel`. If its status isn't `uploaded`/`parsing`, return nil. Otherwise set `parsing`.
  2. **Open.** `store.Open(upload_path)`; missing → `failed` E5.
  3. **Parse.**
     - Format `snipple.post.v1` → `sources.ParsePostFile`; otherwise the adapter's `ExportParser.Parse(ctx, limitFS, emit)`.
     - Every emitted post runs through `sources.Normalize(p, reg)`, then is clamped to the `SavedPost` limits. A Normalize error skips the post and adds to `skipped`.
     - Posts are deduped in memory by canonical URL: collections are unioned and the earliest `SavedAt` is kept.
     - More than 20,000 → `failed` E4. 0 posts → `failed` E3. `ErrTooLarge` → `failed` E4.
  4. **Insert (one `WithUser` tx).**
     - Items, in batches of 1,000:

       ```sql
       insert into app.items (user_id, import_id, url, canonical_url, platform, external_id, source,
         kind, subtype, title, caption, text_partial, source_summary, language, source_tags,
         author_name, author_handle, author_url, author_ext_id, author_avatar_url, community, site_name,
         published_at, edited_at, saved_at, sensitive, note, transcript,
         extra, media_hints, caption_hints, relations, status)
       select … from unnest(…)
       on conflict (user_id, canonical_url) do update
         set record_status = 'active', updated_at = now()
         where app.items.record_status = 'archived'
       returning id, canonical_url, (xmax <> 0) as restored
       ```

       Per D37, an archived item is restored and keeps its content, status and `import_id`; it counts as `restored`. An active duplicate returns no row and counts as a duplicate. `saved_at` defaults to `now()`.
     - Collections:

       ```sql
       insert into app.collections (user_id, name) select … on conflict (user_id, name) where record_status = 'active' do nothing
       ```

       Then read the ids back: `select id, name from app.collections where name = any(@names) and record_status = 'active'`.
     - Links: item ids come from `select id, canonical_url from app.items where canonical_url = any(@c) and record_status = 'active'`. Then `insert into app.collection_items (collection_id, item_id, user_id) … on conflict (collection_id, item_id) do nothing`, so an archived link stays archived.
     - Finally `update imports set status='running', total=<inserted>`.
  5. **Clean up.** After commit, `store.Delete("imports/<id>/")` and set `upload_path = null`. Log `import_parsed` {`import_id`, `platform`, `found`, `inserted`, `restored`, `skipped`, `collections`}. `total` counts inserted rows only, because restored items keep their earlier import's progress.
  6. **Fail.** On a failure status, `Track("import_finished", {platform, count: 0, failed: 0})`. On the last attempt, set `failed` E6, then `CaptureError(err, {kind: "import_file"})`.

- [ ] Step 1: Write failing tests:
  - `TestLimitFS`:
    - An entry declaring 1 GB → `ErrTooLarge`.
    - A header claiming 10 bytes over 65 MB of data (built with `zip.Writer.CreateRaw`) → `ErrTooLarge`.
    - 501 opens → `ErrTooLarge`.
    - `../../saved_posts.json` → refused, and no file is created.
  - `TestImportFileInsertsAndDedupes`: the user already has `https://instagram.com/p/AAA`. Importing the old-dialect fixture gives:
    - `total 3`, `running`;
    - `Recipes` and `Travel` created, with the existing AAA added to `Recipes`;
    - new items with `source import`, `status queued`, verbatim `url`, `author_handle` set and `saved_at` from the export;
    - the upload deleted.
  - `TestImportPostFileUnknownPlatform`: a post with `platform:"my-forum"` and `text` → an item with platform `my-forum`, caption set, and `extra` and `media_hints` stored. L2-08's `full.json` record → `source_tags`, `source_summary`, `relations` (`{card, quote, in_reply_to}`), `caption_hints`, `transcript`, `note`, `sensitive`, `author_ext_id` and `external_id` stored as A-04 maps them, and `tags` (the AI tags) still `{}`.
  - `TestImportFileTwiceNoDuplicates` → `total 0`.
  - `TestArchivedItemRestoredByImport`: an archived, processed item with the same canonical URL becomes `active`, keeps its `summary` and `status`, is not duplicated, and gets the export's collection link. The log has `restored 1`, and `total` excludes it.
  - `TestArchivedCollectionNotReused`: an archived `Recipes` stays archived, and a new active `Recipes` is created.
  - `TestImportFileNoLinks` → `failed` E3, plus `import_finished` with count 0.
  - `TestImportFileMissingUpload` → E5.
  - `TestImportFileCancelledWhenGone` → `JobCancel`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Folders (D46):** folders created from an export's `collections` get `origin='import'`, and their links `added_by='import'`. An imported item that already has a folder from its export is not auto-filed.

**Done when:** `cd server && go test ./internal/imports/ -run 'LimitFS|ImportFile|ImportPostFile|Archived' -count=1` → `ok`.

---

### L2-13: `fetch_item` worker
Depends on: L2-01, L2-07, L2-12, L2-16 (the A-08 `MetadataSource` interface with a fake source in tests; Lane 7's real adapters, L7-12, arrive at C-01) · Blocks: L2-14 · Parallel with: L2-02…L2-06, L2-11 · Size: 3 h · Features: F02

**Files** Create `server/internal/fetcher/{worker.go,worker_test.go,queries.sql}`.

**Interfaces:** `FetchWorker{river.WorkerDefaults[jobs.FetchItem]; pool; client *fetch.Client; reg *sources.Registry; pacing *Pacing; hc *http.Client; an *analytics.Client; logger}`, with a 6 min timeout. Helpers that read capabilities by type assertion:
- `metaSource(slug) (sources.MetadataSource, bool)`
- `policyGap(slug) fetch.Gap`: from `FetchPolicy.Pace()` with `Serial: true`, else the zero `Gap`
- `hasMedia(slug) bool`: `Info.HasMedia`, false for unknown slugs
- `mapper(slug) (sources.FetchMapper, bool)`: the adapter's `FetchMapper` (L2-16, A-08), found by type assertion on the registry's adapter.
- `writePost(tx, item, p sources.SavedPost)`: the one place both paths write a post. It follows A-04's mapping (Global Constraints) and fills only empty columns (`coalesce`; `source_tags` only when `{}`; `sensitive` only from false to true; `text_partial` only together with the `caption` it describes). A value the user's client sent (a title, a language) is never overwritten by a fetch.

`Work`:
1. **Load.** `WithUser(UserID)`: read the active items in `ItemIDs`. None found → nil. Another user's ids and archived items are no-ops.
2. **Choose the path.**
   - `Want=metadata` and the adapter has a `MetadataSource` → key `<slug>:meta`, `Gap{1s,1s,true}`.
   - `Want=prepare` → no pacing.
   - Otherwise the fetcher, key `<slug>`, `policyGap`.
   - Then `release, wait, err := pacing.Acquire(ctx, key, gap, Live)`. If `wait > 0` → `river.JobSnooze(wait)`, and nothing is written to the item.
3. **Start the attempt.** One tx: `queued` → `fetching` with `fetch_attempts = 1`; `fetching` → `fetch_attempts + 1`. Any other status means an earlier run already finished the item, so return nil.
   - Re-run safety: a run cut off by the worker's graceful stop (Phase A, 110 s) is rescued by River and runs again. The status check above makes a finished item a no-op. An interrupted one counts as one attempt, the media files are overwritten, the `process_item` insert is unique among unfinished jobs, and the pacing slot frees itself after `InFlightHold`.
4. **Resolve short links.** If `reg.Parse(url).NeedsResolve`:
   - Call `client.Resolve`, then `reg.Parse(final)`. Still `NeedsResolve` → `failed unsupported`. Otherwise update `canonical_url` and `external_id`.
   - On a `23505` unique violation, the canonical URL already belongs to item B. Merge into B, in one tx:
     - copy A's active collection links to B (`on conflict do nothing`);
     - give B A's note if B has none;
     - archive A;
     - if B is `failed`/`needs_retry`/`blocked`, set B `queued` and insert `FetchItem{[B], Want, Live}`;
     - log `fetch_resolved_duplicate`.
   - If B is archived, A is archived and B stays archived.
5. **Fetch and record.**
   - **Metadata path:** `Lookup(ctx, hc, posts)`.
     - Found posts are written with `writePost`. Each goes `queued` + `ProcessItem{Depth:"text", Live}`.
     - Posts not returned → `failed gone`.
     - `ErrNoMetadata` → `pacing.Block(ctx, "<slug>:meta")` and `InsertManyTx` one `FetchItem{[id], Want, Live}` per item. These go to the fetcher, because the tick and this step skip a paused meta key. Return nil.
     - Any other error → treated as `fetch_failed`.
   - **Fetcher path:**
     - Requests `Want` as given, except `media` for an adapter with `!hasMedia` is sent as `metadata` (page text).
     - Builds `base` = the item's `url`, `platform` and `external_id`, plus, when `Page` is set: `title` ← `Title`, `author.name` ← `Byline`, `summary` ← `Excerpt`, `site_name` ← `SiteName`, `language` ← `Language`, `published_at` ← `PublishedAt`, `edited_at` ← `ModifiedAt`, `text_partial` ← `TextPartial`. Then `post = MapFetch(base, Entries)` when the adapter has a mapper, else `base`. A mapper error → `fetch_failed`.
     - Writes `post` with `writePost`, plus `page_text`, and `thumbnail_url` ← the first media item's `thumbnail_url`, else the first image's `url`, else `Page.ImageURL`. Whenever `audio_file` is set, `audio_seconds = min(duration, 600)`.
     - **Captions before transcription.** When `Want` is `media`, the outcome is ok, the item's `transcript` is null and `post.Captions` (else the stored `caption_hints`) is not empty, call `client.Caption({url: captions[0].url, item_id})` before opening the outcome tx (no tx is held across it). Its text → `transcript`, and the track's `language` → `language` when empty, in the outcome tx. Lane 1's pipeline then skips transcription and charges no audio seconds (L1-08). A caption error changes nothing else, so the audio is transcribed as before; `fetch_done` gets `caption: "ok" | "failed" | "none"`.
   - **Outcomes:**
     - **ok:** `queued` + `ProcessItem{Depth: "full" if Want ∈ {media, prepare} else "text", Live}`, then `release(true)` (resets backoff).
     - **too_large:** metadata kept, `queued` + `ProcessItem{text, Live}`.
     - **blocked:** `pacing.Block(ctx, key)` and log `fetch_paused`. If `fetch_attempts < 3` → `JobSnooze(until − now)`. Otherwise `blocked` with `error = "blocked: <reason>"`, and when `caption` or `page_text` exists, `ProcessItem{text, Live}`.
     - **gone, private, unsupported, no_text, unsupported_media:** `failed <code>`.
     - **timeout, fetch_failed:** below 3 attempts → `JobSnooze(2^attempts min)`. On the third → `failed`, plus `CaptureError(errors.New(code), {kind: "fetch", platform})`.
     - **Transport error or 5xx:** return the error so River retries. On `Attempt == MaxAttempts`, set `failed fetcher_unavailable` and `CaptureError` first.
   - **Telegram replies.** Whenever this worker sets a final status and no `process_item` follows (`failed`, or `blocked` with no caption and no page text), and the item has `source = 'telegram'`, insert `jobs.TelegramItemReady{UserID, ItemID}` in the same transaction (Phase A item lifecycle). Checking `source` is not a platform branch.
6. **Finish.** `release()`, then log `fetch_done`.

- [ ] Step 1: Write failing tests (`testdb`, `rivertest`, an httptest fetcher using L2-01's types, httptest metadata endpoints via the adapters' base URL vars, `Pacing` with zero gaps on `testdb`, a zap observer):
  - `TestFetchLiveMediaOK`: instagram `queued`; the fake returns audio, 3 frames, `duration_seconds 75` and one entry `{description: "cap", uploader: "Alice", channel: "alice", uploader_id: "25025320", title: "Video by alice"}`. Result: `queued`, `caption "cap"`, `author_name "Alice"`, `author_handle "alice"`, `author_ext_id "25025320"`, `title` null, `audio_seconds 75`, and `ProcessItem{full, Live:true}` in queue `live` at priority 1. `fetch_done` has `outcome ok` and no field contains `instagram.com`.
  - `TestFetchImportMetadataViaFetcher`: `Live:false`, instagram (no metadata source) → `ProcessItem{text, Live:false}` in `bulk`, priority 3.
  - `TestFetchMetadataSourceBatch`: 3 youtube items, Lookup returns 2 → 2 `queued` with `title` and `caption`, 1 `failed gone`.
  - `TestFetchNoMetadataFallsBack`: `ErrNoMetadata` → 3 single `FetchItem`s inserted, and `youtube:meta` paused.
  - `TestFetchTextOnlyAdapter`: a linkedin `Want:"media"` → the fetcher is called with `want=metadata`.
  - `TestFetchBlockedPausesAndSnoozes`: blocked → `JobSnoozeError` of about 30 min, `fetch_attempts 1`, `instagram` paused.
  - `TestFetchBlockedThirdAttempt`: with a caption → `blocked` plus `ProcessItem{text}`; without one → `blocked`, no job.
  - `TestFetchPausedSnoozesWithoutAttempt`: 0 fetcher calls, attempts unchanged.
  - `TestFetchGone`.
  - `TestFetchCaptionsBeforeTranscription`: a youtube `Want:"media"` whose entry has an `en-orig` track → `/caption` called once with that URL; `transcript` = its text, `language "en"`, `caption_hints` stored, `ProcessItem{full}`. A failing `/caption` → `transcript` null, still `ProcessItem{full}`. An item that already has a transcript → no `/caption` call. A `Want:"metadata"` fetch → no `/caption` call.
  - `TestFetchKeepsSourceFields`: an item saved with `title "Mine"`, `language "mr"` and `sensitive true`; the mapped post has another title, `language "en"` and `sensitive false` → all three unchanged.
  - `TestFetchPageMeta`: a web item; the fake returns `Page{SiteName: "Example", Excerpt: "e", Language: "hi", TextPartial: true}` and page text → `site_name`, `source_summary "e"`, `language "hi"`, `text_partial` and `page_text` set.
  - `TestTelegramFinalStatusNotifies`: a `source telegram` item that ends `gone`, or `blocked` with no text, gets `TelegramItemReady` in the same tx. A `blocked` item with a caption gets `ProcessItem` instead, and Lane 1 notifies later.
  - `TestFetchTooLarge`.
  - `TestFetchPrepare`: `audio_seconds` set plus `ProcessItem{full}`; a 422 → `failed unsupported_media`.
  - `TestShortLinkResolve`: canonical becomes `https://tiktok.com/video/1`.
  - `TestShortLinkCollision`: A is archived, B is requeued, collections and note move to B.
  - `TestFetcherDownRetries`: the last attempt → `failed fetcher_unavailable` and one `CaptureError`.
  - `TestArchivedItemSkippedByFetch`: an archived item → nil, no fetcher call.
  - `TestFetchRerunIsSafe`: run the same job twice after it succeeded → the second run changes nothing and inserts no second `ProcessItem`. A run killed mid-fetch (context cancelled) and rescued → it completes with `fetch_attempts 2`.
  - `TestFetchIsolation`: B's UserID with A's item → nil, A unchanged.
  - `TestNoPlatformNamesInInternal`: a grep of `internal/fetcher` and `internal/imports` non-test `.go` files finds none of `"instagram"`, `"tiktok"`, `"youtube"`, `"linkedin"`, `"reddit"`, `"x"`.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**"Original deleted" (D48, architecture decision 48):** when a fetch returns outcome `gone` for an item that already has text (caption, transcript or page text), set `items.source_gone_at = now()` (once; never cleared automatically) and keep the item `ready`. Test `TestGoneAfterSaveSetsBadge`.

**Done when:** `cd server && go test ./internal/fetcher/ -run 'Fetch|ShortLink|Archived|NoPlatformNames' -count=1` → `ok`.

---

### L2-14: `import_tick`, `media_sweep`, module wiring
Depends on: L2-11, L2-13 · Blocks: L2-15 · Parallel with: L2-06 · Size: 1.25 h · Features: F02

**Files** Create `server/internal/imports/{tick.go,tick_test.go}` and `server/internal/fetcher/{sweep.go,sweep_test.go}`. Modify both `module.go` files.

**Interfaces:**
- `ImportTickWorker`. Inputs:
  - `metaSlugs` = registry slugs whose adapter has a `MetadataSource` and whose `<slug>:meta` key isn't paused.
  - `paused` = slugs whose fetch key is paused.
  - Paused keys come from `select platform from app.fetch_pacing where paused_until > now()`, run in the tick's own `WithSystem` tx. `fetch_pacing` belongs to Lane 2, so `imports` needs no `fetcher` import.

  One `db.WithSystem` tx, using `river.ClientFromContext[pgx.Tx](ctx).InsertManyTx`:
  1. `next_import_items(20, 100, null, '{}', true)` → one `ProcessItem{text, Live:false}` per row.
  2. `next_import_items(50, 200, metaSlugs, paused, false)` → one `FetchItem{metadata, Live:false}` per (user, platform), ≤50 ids each.
  3. `next_import_items(10, 40, null, metaSlugs ∪ paused, false)` → one `FetchItem` per item.
  4. `select * from app.finish_imports()`.
  5. After commit, `Track(user, "import_finished", {platform, count: item_count, failed: failed_count})` per finished import, and log `import_tick`.
- `MediaSweepWorker`: `store.Sweep(24h, "items/")`, `Sweep(24h, "imports/")` and `Sweep(24h, "tmp/")`, then log `media_swept {removed}`. `import_file` deletes finished uploads (L2-11); the sweep is the backstop.
- `fetcher.Module`:
  - `fetch.Module`, plus `fx.Provide(newFetchConfig, newPacing, newFetchWorker, newSweepWorker)`.
  - `WorkerReg` entries for `fetch_item` and `media_sweep`.
  - Periodic: `media_sweep` every hour, provided as `[]*river.PeriodicJob` with `fx.ResultTags(`group:"periodic,flatten"`)` even though it is a single job (Phase A pins this; `TestWorkerPeriodicKinds` checks it).
- `imports.Module`:
  - Handlers.
  - The icon route in group `"routes"`.
  - `WorkerReg` entries for `import_file` and `import_tick`.
  - Periodic: `import_tick` every 30 s, `RunOnStart: true`, provided the same way as `[]*river.PeriodicJob` in group `"periodic,flatten"`.

- [ ] Step 1: Write failing tests:
  - `TestImportTickEnqueues`: a running import with 3 caption items, 2 youtube (metadata source) and 2 instagram → 3 `ProcessItem{text}`, 1 `FetchItem` with 2 ids, 2 single `FetchItem`s. Caption items stay `queued`; the others become `fetching`.
  - `TestImportTickSkipsPaused`: `instagram` paused → no instagram picks.
  - `TestImportTickMetaPausedGoesToFetcher`: `youtube:meta` paused → youtube items are picked by call 3.
  - `TestImportTickFinishes`: all items final → `done`, plus one `import_finished` with exactly `{platform, count, failed}`.
  - `TestMediaSweep`: 25 h-old `items/a`, `imports/c` and `tmp/x` are removed; 1 h-old `items/b` is kept.
  - A-07's `TestModesResolve` and `TestWorkerPeriodicKinds` (which looks for `import_tick` and `media_sweep`) pass.
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/imports/ ./internal/fetcher/ ./cmd/... -run 'ImportTick|MediaSweep|ModesResolve|WorkerPeriodicKinds' -count=1` → `ok`.

---

### L2-15: Lane done check
Depends on: L2-14 (L2-06's gate is checked again at C-02) · Size: 1 h · Features: F02

Roadmap: "SSRF tests pass (private IPs, redirects, rebinding, ffmpeg playlists refused); the four parsers pass fixtures for both Instagram dialects; a 300-link export becomes searchable from metadata with live progress; live saves jump the queue".

**Files** Create `server/internal/imports/lanedone_test.go`.

- [ ] Step 1: `TestLaneDone300LinkImport`.
  - **Setup.**
    - A real River client on `testdb` with queues `fetch` 4, `bulk` 3, `periodic` 2 and `live` 8.
    - The real `import_file`, `import_tick` (1 s interval) and `fetch_item` (zero gaps, httptest fetcher, httptest TikTok oEmbed) workers.
    - A fake `process_item` that records the order and sets `processed_at` and `ready` (keeping `blocked`).
  - **Load.**
    - A uploads a 300-link Instagram new-dialect zip through `humatest`: 150 with captions, 150 without. Of those 150, 5 are answered `blocked` three times and 5 `gone`.
    - B uploads a 20-link TikTok export at the same time.
    - When A's `searchable` is ≥50, insert a live instagram item and `FetchItem{media, Live:true}`.
  - **Expect.**
    - Poll `getImport` every 200 ms; `searchable` never decreases.
    - Within 60 s, A is `done` with `total 300`, `searchable 290`, `failed 10`, `waiting 0`, and B is `done` with `searchable 20`.
    - The live item is processed before at least 100 of A's items, and B's first item before A's 100th.
    - Two `import_finished` events are tracked.
- [ ] Step 2: `cd server && go test ./internal/imports/ -run TestLaneDone300LinkImport -count=1` → PASS.
- [ ] Step 3: Run the parser commands from L2-08 and L2-16 → PASS, both Instagram dialects included.
- [ ] Step 4: Run the SSRF gate command from L2-06 if the integration owner has merged it → PASS; otherwise it runs at C-02.
- [ ] Step 5: `cd server && go test ./pkg/fetch/... ./pkg/sources/... ./internal/fetcher/... ./internal/imports/... -count=1 && go test ./internal/... -run 'Isolation|Archived' -count=1 && golangci-lint run ./pkg/...` → `ok`, with no depguard violation.

**Done when:** Steps 2-5 pass.

Verified at C-01 / Phase C instead:
- The real Lane 1 `process_item`, run on imported items.
- C-03 path 2: a real Instagram "All time" export uploaded through the web app, with progress, deepen on open, and a live save made during the import.
- C-03 path 1: a live reel fetched from the VPS through the proxy (S3 block rates).
- C-02: the `ssrf` CI job (A-11) passing on the deploy commit.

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
- **YouTube:** Go to takeout.google.com → Deselect all → tick **YouTube and YouTube Music** → All YouTube data included → keep only **playlists** → Next step → Create export. Upload the .zip or a single playlist .csv. Each playlist becomes a collection; "Liked videos" is skipped.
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
2. **`pkg/sources` config for the YouTube key.** `sources.Module` takes a `sources.Config{YouTubeAPIKey string}` and passes it to `youtube.New(key)`; `internal/app` supplies it from `youtube.api_key`. A-08's `MetadataSource.Lookup` signature has no place for credentials, and a block can't read Snipple config.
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
- **Blocks can't log with zap.** A-08's `FetchPolicy.Blocked` returns only a bool, and "blocks depend only on stdlib and their own third-party package" means `pkg/fetch` can't use zap. So `pkg/fetch` reports `block_reason` as `platform_block` or `rate_limited`, and logging happens in `internal/fetcher`.
