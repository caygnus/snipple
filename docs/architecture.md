# Snipple v1 architecture

Status: revised after senior review, 2026-12-13. Product name: Snipple (see Naming). Product decisions: `docs/product.md`. Research: `docs/research/`. Build order: `docs/roadmap.md`. Review decisions and their reasons: [Decision log](#decision-log-review-2026-12-13).

## Intent

Social memory: save posts from Instagram, TikTok, YouTube, LinkedIn, X, Reddit and the web; keep a searchable copy of what they said and showed; find them by vague memory; get reminded. Hosted and self-hostable, open source (AGPL-3.0).

Goals: the 13 v1 features in `docs/product.md`, plus folders with auto-filing (decision 47) and the additions in decision 48; code for all of them written in a 2-day parallel build (see roadmap); the published retrieval benchmark keeps working against the new server.

Non-goals for v1: WhatsApp, iOS app, team accounts, storing media files (we keep text, transcripts and a thumbnail URL, not videos), a fully local self-host without Supabase.

Clients: native Android app (Kotlin), web app (SvelteKit), browser extension, Telegram bot, MCP for AI assistants.

Anti-goals: asking users for social-media logins or cookies; local ML models in the server image; any user seeing another user's data.

## Naming (decided 2026-12-13)

The product is **Snipple** (`docs/product.md` section 7). The repository is `github.com/omkar273/snipple` (public; the old `omkar273/savebench` and `caygnus/snipple` URLs redirect).

| Thing | Name |
|---|---|
| Product, store listings, UI, emails, the MCP server name | Snipple |
| Android `applicationId` | `com.caygnus.snipple` (permanent once published on Play) |
| Deep links | `snipple://item/<id>`, `snipple://auth`; Android App Links for `https://<web-host>/app/items/*` only (hosted: the edge Worker serves a static `/.well-known/assetlinks.json` written at build from `android.package_name` and `android.cert_sha256`; the api route serves the same JSON from the same values, 404 when unset); public pages `/c/<slug>` stay in the browser |
| Interchange format | `snipple.post.v1` (JSON Schema at `api/schemas/saved-post.v1.json`, `$id` under `github.com/omkar273/snipple`) |
| Binary and CLI | `snipple` (`cmd/snipple`; `SNIPPLE_DEPLOYMENT_MODE` is `local`, `api` or `worker`), and `fetcher`, `migrate` and `openapi` as their own programs in `cmd/` (decision 89) |
| Go module | `github.com/omkar273/snipple/server` |
| Container images, Kamal service | `ghcr.io/omkar273/snipple-server` (api and worker modes) and `ghcr.io/omkar273/snipple-fetcher`; Kamal service `snipple` |
| JS packages, PostHog project | `@snipple/*` (`@snipple/api-client`, `@snipple/ui`); PostHog project `snipple` |
| Environment variables | `SNIPPLE_` prefix for the app's own settings (names elsewhere in this doc are written without it) |
| Domain | Hosted, two hosts (decisions 58, 63): `<web-host>` (`www` redirects to it) is one Cloudflare Worker: the marketing site at `/`, the web app under `/app`, public folder pages at `/c/<slug>` (forwarded to the API) and the App Links host; `<api-host>` is the API, `/mcp`, OAuth metadata and webhooks on the VPS. Staging has its own pair of hosts, kept out of this repo. Self-host keeps one host for the API. Hosts are config values (`SNIPPLE_API_URL` is the API, `SNIPPLE_WEB_APP_URL` the web app's base URL, `https://<web-host>/app`), never hard-coded |

**Still called savebench:** the public benchmark in `bench/` (its name stays). The legacy Python package `savebench/` and `data/savebench.db` keep their names until the Go bot reaches parity and they're deleted.

## Approaches considered

| Decision | Chosen | Rejected and why |
|---|---|---|
| Server language | Go | Python: AI is API-only now, so its ML libraries don't matter and its image is heavier. TypeScript: one language, but a bigger image and more dependency churn; the user prefers a lean server. |
| AI | Vercel AI Gateway (user's account) | Direct provider keys: more keys and bills. Local models: bloat, big CPUs/GPUs. |
| Content fetching | Device first, server fetcher as fallback | Server only: datacenter IPs get blocked. Device only: imports and Telegram links have no device. |
| Database + auth | Supabase (Postgres + pgvector + Auth), for hosted **and** self-host | Plain Postgres + built-in login for self-host: a second auth path and database target to build and test, and no OAuth server for claude.ai/ChatGPT. Self-hosted Supabase: many containers. |
| MCP authorization | Supabase Auth's OAuth 2.1 server | Our own OAuth 2.1 server: 2-3 weeks of the riskiest code in the project. Token-only MCP: drops claude.ai and ChatGPT. |
| Job queue | Postgres-backed queue (`riverqueue/river`) | Redis/BullMQ: another service to run. |
| Client UI | Native Android in Kotlin + Jetpack Compose (as Runable v3's Android app); web app and extension in Svelte (as kip) | Expo / React Native: the team is dropping React. One SvelteKit codebase wrapped in Capacitor: a WebView on Android, the main client. The web app gets few visitors, so a second UI codebase there costs little. |
| HTTP framework | Huma v2 on `net/http` (the team's kip stack) | Gin: own context type, no OpenAPI. chi: fine, but adds nothing over Huma on the standard mux. oapi-codegen spec-first: a second way of working the team doesn't use. |
| Temporary media | Shared Docker volume, a cache: not backed up, deleted once processing is done (decision 61) | Supabase Storage: media lives for minutes and every container sits on one host; a bucket adds a second code path for self-host. |
| Vector search | Exact cosine over the user's own rows | HNSW index: filters by `user_id` after the index scan, so searches silently lose results once other users' items dominate. |

## System overview

```
 Android (Kotlin) · Web (Svelte) · Extension   Telegram   Claude / ChatGPT (MCP)
          \                     |                 |            /
           \     HTTPS + Supabase JWT (MCP: Supabase OAuth token)
            v                   v                 v          v
        ┌──────────────────── Go API server (mode api) ─────────────────┐
        │ REST (Huma) · /mcp · public pages /c/<slug>                   │
        └──────────────┬──────────────────────────────┬─────────────────┘
                       │ River jobs                   │ writes uploads
                       v                              v
        ┌──── Go worker (mode worker) ────┐    shared volume `media`
        │ pipeline · import · resurfacing │◄──┐ (deleted after processing)
        │ Telegram long-poller · quotas   │   │
        └──┬──────────────┬───────────────┘   │
           │ POST /fetch  │ AI calls          │ writes media
           v              v                   │
   Fetcher (mode fetcher,   Vercel AI Gateway │
   own image, no DB creds)  (Claude, Voyage,  │
   ──► egress proxy ──► internet  transcription)
                       │
        Supabase: Postgres (schema `app`, RLS) + Auth (+ OAuth 2.1 server)
```

One Go module, one binary with three modes: `api`, `worker`, `fetcher`. The fetcher runs in its own image (yt-dlp, ffmpeg) on its own Docker network whose only exit is the egress proxy. The API/worker image is a static binary on a distroless base.

## Blocks and layers

Snipple is built as layers of swappable blocks, on top of a platform-neutral data layer. Each block can be replaced by another implementation, and the generic ones can later be published as their own open-source tools.

```
 Clients        Android (Kotlin) · Web (Svelte) · Extension · Telegram · MCP clients
 ─────────────────────────────────────────────────────────────────────────────────
 Edge           REST (Huma contract) · MCP gateway · public pages · webhooks
 ─────────────────────────────────────────────────────────────────────────────────
 Domain         items · imports · search/ask · resurfacing · quotas                   (internal/, Snipple-specific)
 ─────────────────────────────────────────────────────────────────────────────────
 Blocks         auth verifier · MCP gateway · fetcher · platform sources ·
                AI client · hybrid search · notifier · payments · media store          (pkg/, generic)
 ─────────────────────────────────────────────────────────────────────────────────
 Infrastructure Postgres + pgvector · River · Supabase Auth · AI Gateway · FCM · Telegram · disk
```

| Block | Package | Interface it offers | v1 implementation | Swap later for | Open-source candidate |
|---|---|---|---|---|---|
| Auth verifier | `pkg/authjwt` | `Verify(ctx, token) (Claims, error)` for any issuer + JWKS URL | Supabase Auth | Any OIDC provider (Keycloak, Auth0, Zitadel), a fully local self-host login | Part of the MCP gateway |
| MCP gateway | `pkg/mcpgw` | Mounts an MCP server behind OAuth: protected-resource metadata, token-kind check (MCP tokens only), audience check, per-user tool calls from a `Tools` interface | Supabase OAuth 2.1 server + official Go MCP SDK | Any OAuth 2.1 authorization server | **Yes**: "OAuth-protected MCP server for Go" |
| Fetcher | `pkg/fetch` + the `fetcher` service | `Fetch(ctx, url, want) (Metadata, []MediaFile, error)`, outcomes `ok`/`blocked`/`gone`/`too_large` | yt-dlp + ffmpeg + deno behind smokescreen, per-platform pacing | Device-side fetching, a hosted scraping API, a residential proxy | **Yes**: "safe, paced social-post fetcher" |
| Platform sources | `pkg/sources` | One adapter per platform, registered in a registry: URL matching and canonical form, plus optional export parsing, metadata lookup and fetch pacing; every adapter outputs `SavedPost` (see Platform-neutral data layer) | Instagram, TikTok, YouTube, LinkedIn, X, Reddit, and a generic web adapter for everything else | Any platform anyone writes an adapter or transformer for | **Yes**: "saved posts from any platform, one format" (existing export parsers keep breaking) |
| AI client | `pkg/ai` | `Understand`, `Embed`, `Transcribe`, `Complete` | Vercel AI Gateway, with spend cap, circuit breaker and usage reporting | Direct provider keys, local models for self-host | Maybe |
| Hybrid search | `pkg/hybridsearch` | SQL builder for keyword + vector + reciprocal rank fusion, scoped by owner | Postgres full-text + pgvector exact search | ANN index, another ranker | Maybe |
| Notifier | `pkg/notifications` | `Send(ctx, recipient, Message) (Outcome, error)` | FCM, Telegram | Web push, email | Maybe |
| Media store | `pkg/media` | `Put`, `Open`, `Delete`, `Sweep` | Shared Docker volume | S3 / R2 | No |

Not abstracted, on purpose: Postgres (the data model and RLS are the product), River (Postgres-native and stable), Huma and fx (the app's frame, not a block).

Rules that keep blocks swappable and extractable:
- `pkg/*` never imports `internal/*` or Snipple types; a block knows nothing about items, users' plans or the schema. `golangci-lint`'s `depguard` enforces it in CI.
- A block depends only on the standard library, its own third-party package and its own config struct. Blocks don't import each other, except `pkg/mcpgw`, which uses `pkg/authjwt`.
- Each block ships its own `Module()` function (an `fx.Option`), README and tests that run without the Snipple database.
- Domain code (`internal/`) uses blocks through small interfaces declared where they're used (`internal/domain/ports`), so swapping a block means writing one adapter.
- v1 keeps everything in one Go module and one repo. Extracting a block later means moving `pkg/<block>` to its own repo and changing import paths, with no redesign. Separate repos, `go.work` multi-module setups and versioned APIs between blocks are not in v1.
- License: the repo is AGPL-3.0. An extracted block that should be adopted widely may need a permissive license (MIT or Apache-2.0); decide per block when it's extracted.

## Platform-neutral data layer

No platform is special. The database, pipeline, search, clients and API know one shape, `SavedPost`, and a platform is just a string on it. Supporting a new platform means writing a transformer into that shape; it needs no migration, no change to the pipeline or search, and no client release.

**`SavedPost` (format `snipple.post.v1`)**, the only shape that enters the backend. Only `url` is required; field-by-field sources per platform are in `docs/research/savedpost-shape.md`.

```
SavedPost {
  url, platform?, external_id? (string),
  kind?, subtype?,          # open slugs; known kinds: post comment article video image audio document link text
  title?, text?, text_partial?, summary?, language?, tags?: string[],
  author?: {id?, name?, handle?, url?, avatar_url?},
  community?, site_name?,
  published_at?, edited_at?, saved_at?,
  sensitive?, note?, collections?: string[],
  media?: [{kind: video|audio|image|document, url, id?, alt?, mime_type?, width?, height?, duration?, thumbnail_url?}],   # up to 20, display order
  transcript?, captions?: [{url, language?, auto?}],
  card?: {url, title?, description?, image_url?},
  quote?: PostRef, in_reply_to?: PostRef,   # PostRef = the same fields minus quote, in_reply_to, collections, note, saved_at
  extra?: object
}
```

Rules (also in the schema's description):
- `external_id` is a string in each platform's most durable form (Instagram shortcode, TikTok video id, X original post id, YouTube 11-character id, Reddit fullname `t3_`/`t1_`, LinkedIn `urn:li:activity:<id>`); dedupe stays on `canonical_url`, built from the same id.
- `text` is plain text; `text_partial` marks a truncated one. Times are RFC 3339; a missing `saved_at` becomes the server's receive time.
- `title` is the source's own title only (never "Video by x" or a cut caption); the pipeline fills an empty one. `summary` is the source's excerpt, never Snipple's AI summary.
- A repost is saved as the original post (reposter in `extra.reposted_by`); a carousel or gallery is one post with its items in `media[]`.
- `media[].url`, `captions[].url` and `author.avatar_url` are fetch hints: they may expire, are fetched only by the fetcher behind the egress proxy, and are never loaded by the apps (they reveal the user's IP to the platform).
- `tags` are the author's hashtags without `#`; a user's own labels from other save apps go in `collections`.
- A post that arrives with a `transcript` or usable `captions` skips paid transcription.
- Known `extra` keys: `counts`, `mentions`, `location`, `chapters`, `music`, `reposted_by`, `thread`, `content_warning`, `html`, `activity_urn`.
- Apps show `sensitive` posts with a blurred thumbnail until tapped, link cards as text only, and quoted posts as a small plain-text block.

It's defined once as a Go type in `pkg/sources`, appears in the OpenAPI spec, and is published as a JSON Schema at `api/schemas/saved-post.v1.json`. Later versions only add optional fields; a breaking change becomes `v2`, with `v1` still accepted.

**Two ways to add a platform**
1. **External transformer (any language, no Go):** a script turns the platform's export, API dump or scrape into `SavedPost` objects (JSON array or NDJSON) and uploads them through `POST /v1/imports` (format `snipple.post.v1`) or sends one at a time through `POST /v1/items`. This is the path for the community and for platforms we'll never ship.
2. **Built-in adapter (Go, in `pkg/sources/<platform>`):** implements `Adapter` (`Platform()` with slug, display name and icon; `Match(url)`; `Canonical(url) (externalID, canonical)`) and, only if it can, any of `ExportParser` (detect and parse the platform's official export into `SavedPost`), `MetadataSource` (title, text, author from an official or public endpoint) and `FetchPolicy` (pacing, backoff, block signatures for the fetcher). Each adapter's `Info` also declares capabilities such as `HasMedia`, so "skip the media fetch for articles" is decided by capability, not by platform name. Instagram, TikTok, YouTube, LinkedIn, X and Reddit ship as built-in adapters; the generic `web` adapter (page text through readability) handles every other URL.

**Rules**
- Core code never branches on a platform name. Anything platform-specific lives in that platform's adapter or in `extra`.
- The four official export parsers are themselves transformers into `SavedPost`; import processing only ever sees `SavedPost`.
- `GET /v1/platforms` lists the registered adapters (slug, display name, icon URL served at `/platform-icons/{slug}.svg`), so clients draw names and icons from the server and show a generic icon for unknown slugs; adding a platform never needs an app update.
- Each built-in adapter ships with fixtures (real, anonymised export samples and URLs) and table tests for matching and canonical URLs.

## Tenant isolation (applies to every component)

- **No Data API exposure.** All app tables live in schema `app`, which is not in Supabase's exposed-schemas list (or the Data API is turned off). The anon/publishable key ships inside every client for sign-in, so anything reachable through PostgREST is public. Any table that must sit in `public` has RLS on with no policies.
- **RLS that actually applies.** The Go server connects as role `app_rw` (not the owner, `NOBYPASSRLS`). Every request and every job runs its queries through one helper, `db.WithTx(ctx, pool, fn)`, which opens a transaction, takes the user from the context (decision 71) and sets `app.user_id` for that transaction. Without a user the policies raise an error (decision 75). Policies on every user table: `user_id = current_setting('app.user_id')::uuid`. River's tables and the `public_collection_items` view are outside it.
- **Token kinds.** REST rejects OAuth access tokens that carry a `client_id` (issued to MCP clients); `/mcp` accepts only those. A third-party MCP client can therefore never call REST endpoints such as account deletion.
- **Cross-user reads.** The public folder page reads only through `public_collection_items` (title, our summary, owner's note, link). Other cross-user work (import round-robin, digest scheduling, saves waiting on a limit, device-token claiming, Telegram chat lookup and link-code redemption) goes through narrow `SECURITY DEFINER` functions that return ids, never through a privileged connection; each is tested as unreachable from `anon`.
- **Same-owner references.** Foreign-key checks ignore RLS, so every reference from one user's row to another goes through `(id, user_id)`: parents (`imports`, `items`, `collections`) have `unique (id, user_id)` and children reference both columns. Nobody can attach someone else's item to their own collection or reminder.
- **Owner credentials.** Only the one-shot migrate container (`docker compose --profile tools run --rm migrate`) holds the Postgres owner credentials; `api`, `worker` and the rest connect as `app_rw`.
- **Required tests (CI, block deploy):** the anon key reads and writes nothing; every sqlc query run as user A returns none of user B's rows; the public page query returns only those four fields.

## Components

### API server (`server/`, mode `api`)
- The contract is code-first with Huma v2: every operation's request and response types are Go structs, written as stubs in Phase A before any parallel lane starts (roadmap). `cmd/openapi` writes `api/openapi.yaml` from them (committed; CI checks it is current), and `openapi-typescript` generates the TypeScript client for the app and extension.
- Request validation at the HTTP boundary comes from Huma's schema tags (`minLength`, `maxLength`, `enum`, `format`, `maximum`), so rules live once, in the types, and appear in the spec. `go-playground/validator` checks configuration at start (as in kip).
- Auth middleware verifies Supabase JWTs against the project's JWKS. The same check covers app/extension sessions and MCP OAuth access tokens (audience and `client_id` checked for `/mcp`).
- Endpoints (v1): items (create from URL, create from uploaded content, list with filters, get, delete, note, "transcribe these"), search (`mode=keyword|embedding|hybrid|rerank`), ask, imports (upload export file, status), collections (CRUD, publish), reminders, export (JSON/CSV), account deletion, devices (push tokens), Telegram link code.
- Uploads: multipart audio (≤25 MB; only the first 10 minutes are transcribed, the fetcher's prepare step cuts the rest, decision 52) and up to 3 images (≤5 MB each), content sniffed, written to the `media` volume; per-user rate limit on `POST /items`. The API never runs ffmpeg.
- Public folder pages: server-rendered Go templates at `/c/<slug>`, no JS. Title, our summary, the owner's note and the link out; never transcripts, captions, OCR text or thumbnails of other people's posts.
- MCP endpoint (`/mcp`, streamable HTTP, official Go MCP SDK), read-only tools `search_saves` and `get_save`. Protected-resource metadata points to the Supabase project's authorization server (`/.well-known/oauth-authorization-server/auth/v1`). Dynamic client registration is turned on in Supabase; we build only the consent page, in the web app. Works for claude.ai, ChatGPT, Claude Desktop and Claude Code, on hosted and self-host (each self-hoster's own Supabase project). Supabase's OAuth server is a beta: S1 tests it end to end with claude.ai and ChatGPT; if it fails, fall back to per-user API tokens for Claude Desktop/Code and move claude.ai/ChatGPT to post-v1.
- CORS is sent only for `chrome-extension://` and `moz-extension://` origins and, when `SNIPPLE_WEB_APP_URL` has a different origin from `SNIPPLE_API_URL` (hosted, decisions 58 and 63: `https://<web-host>` against `https://<api-host>`), that one web origin, so the extension needs no host permissions.
- `GET /v1/config` (no auth) returns the server's Supabase URL and anon key (both public), so a client pointed at a self-hosted server needs only the server URL.
- Error bodies are `{status, code, message, errors}` (Huma's error hook); clients branch on `code` (`rate_limited`, `collection_not_found`, `not_implemented`).
- Saved content is untrusted (any creator writes captions and transcripts). MCP results label item text as untrusted data and cap text per item; links in Ask and MCP answers are built from item ids in the DB, never from model output. No write tools over MCP in v1.

### Worker (mode `worker`)
River job kinds:
- `process_item`: the pipeline below, on content already present (uploaded, fetched, or from an import).
- `fetch_item`: ask the fetcher for metadata (and media for live saves); two priorities: live saves (app, extension, Telegram) first, imports after.
- `import_file`: parse an export into items (links plus whatever the export carries); mark them `queued` at import priority.
- `import_tick` (periodic): takes the next few import items round-robin across users with active imports, so one big import never starves another user.
- `deepen_item`: audio + frames + transcription + OCR for an import item the user opened or selected.
- `digest_tick` (periodic) enqueues one `weekly_digest` per user due, so one user's failure never blocks others; `send_reminder`; `telegram_item_ready` (the bot's reply once a Telegram-saved item reaches a final status: `ready`, `needs_retry`, `blocked` or `failed`); `ops_alerts` (operator alerts); `reembed`; `media_sweep` (deletes files left by failed or abandoned jobs after the retention window, decision 61).
- The Telegram bot's long-poller also runs here (exactly one worker instance).
- The worker calls only fixed, allowlisted hosts itself (Gateway, YouTube Data API, TikTok oEmbed, Reddit, FCM, Telegram). Every user-supplied URL is fetched by the fetcher.

### Processing pipeline (`process_item`)
1. Inputs: caption/description, page text, audio (uploaded or fetched), up to 3 frames.
2. Transcribe audio via the Gateway (model from S1), unless the post arrived with its own transcript or captions. Transcript kept in the original language.
3. Understand: **one** Claude call with the frames as images plus transcript and caption, structured JSON out: title, 2-line summary, key points, tags, language, content type, on-screen text (OCR), structured info (recipe / place / product / tool). Summary in English plus the original language when not English.
4. Embed with Voyage over title + summary + tags + transcript + caption + OCR + note (truncated to the model limit).
5. Each step's output is saved before the next runs, so a retry never re-pays transcription.
5a. When the item reaches a final status, its files in `media` are deleted (decision 61); a retry or snooze keeps them.
6. Related-on-save: the 3 nearest earlier items, computed on read (no stored ids).

Import items without media run steps 2, 4 (text only) and 5: searchable at once and cheap. Audio and frames come later through `deepen_item`.

### AI failure handling
- Transient (429, 5xx, timeout): River retries with backoff.
- Permanent (unsupported or too-long audio, invalid output): `failed` with the reason; item stays searchable by raw text.
- Refusal (`stop_reason: "refusal"`): `needs_retry` with error `refusal`, not retried automatically (Haiku has no server-side fallback, decision 17); a re-save runs it again.
- Circuit breaker: after N consecutive Gateway failures, AI job kinds pause for a few minutes instead of burning retries across thousands of import jobs.
- Search: if the query embedding fails, fall back to keyword search. Ask failing shows plain results.
- Spend cap: `AI_DAILY_BUDGET_USD` (global). Spend is counted from each call's usage; at the cap, AI jobs wait until the next UTC day and an alert fires. Kill switch: `AI_ENABLED=false`.

### Fetcher (mode `fetcher`, own image)
- Stateless internal HTTP service: `POST /fetch {url, want: metadata|media}` returns metadata JSON and writes audio/frames to the `media` volume, a cache the worker clears once the item is done (decision 61). No database credentials, no secrets.
- yt-dlp standalone binary pinned by version and checksum, `--use-extractors` limited to the supported platforms (no generic extractor); static ffmpeg with `-protocol_whitelist` and local inputs only.
- Network: its own Docker network; all egress through an egress proxy (smokescreen-style) that resolves and refuses private, loopback, link-local and metadata addresses at connect time (covers redirects and DNS rebinding). http/https only, size and time limits. Non-root, read-only root filesystem, CPU and memory limits.
- Per-platform pacing and backoff live in the worker (one fetch at a time per platform; Instagram 20-45 s apart; on a block signature: pause 30 min, doubling to 24 h), from `docs/research/instagram-fetching.md`.
- No residential proxy in v1 (post-v1; decision 25).

### Import
Built-in export parsers (each a `pkg/sources` adapter's `ExportParser`, emitting `SavedPost`): Instagram `saved_posts.json` and `saved_collections.json` (both dialects, plus a tolerant URL walker); TikTok `Favorite Videos`; YouTube Takeout playlist CSVs; LinkedIn "Saved Items" CSV (tolerant columns). Any other platform's saves can be imported as a `snipple.post.v1` file produced by an external transformer. Each link is stored at once with what the export carries (author, date, caption, collection), deduplicated by canonical URL.

Then, per platform, metadata from the cheapest allowed source: Instagram new-dialect export caption; YouTube Data API `videos.list` (title, description; 1 quota unit per 50 ids); TikTok oEmbed (caption, author); Reddit `.json`; otherwise `yt-dlp --dump-json` through the fetcher, paced. Items become searchable from that text. Transcripts and on-screen text come only when the user opens an item or picks "transcribe these" (counts against quota). The import screen says this and tells Instagram users to pick **All time** in their export.

Canonical URL rules live in each platform's adapter, with tests: Instagram shortcode (strip the 28-char export suffix, keep the exported URL for opening), YouTube `watch`/`youtu.be`/`shorts`, TikTok `vm.` short links (resolved through the fetcher).

### Device-side capture
- **Browser extension** (TypeScript, MV3): on a post page it reads what the user's browser already shows (URL, caption, author, a media URL when exposed) and posts it to `POST /items`. If it can't get the audio, it sends caption + URL and the server falls back to the fetcher.
- **Android app** (Kotlin): receives shares through an `ACTION_SEND` `text/plain` intent filter and sends the shared URL and text to `POST /items`. The phone does not fetch post metadata itself; the server's fetcher does.
- What each client can capture per platform is spike S2.

### Android app (`apps/android`, Kotlin + Jetpack Compose)
The main client. Built the way Runable v3's Android app is (`core-runable/v3/apps/android`): Compose + Material 3, Navigation Compose, coroutines, OkHttp with kotlinx.serialization for the API (request/response classes written by hand against `api/openapi.yaml`), DataStore for settings, Coil for images, Timber for logs, no DI framework. Screens: search, browse, item view, Ask, collections, import upload, settings, export, account deletion. Sign-in: supabase-kt Auth; Google through Credential Manager's native sheet (ID token passed to Supabase), magic link through the `snipple://auth` deep link. Share sheet: `ACTION_SEND` `text/plain` intent filter. Push: `firebase-messaging` (see Push notifications). minSdk 26, targetSdk 36 (as Runable).

**Colour and themes (decision 49).** The app uses the brand's "Marker" tokens (decision 53: Marker is the default again; Coral is a theme) from `docs/brand/colour.md` by their job names (`surface-page`, `text-primary`, `highlight-bg` …), never raw colours, light and dark following the system. You → Appearance offers eight themes with the same token names (Marker, Coral, Lamp, Night, Periwinkle, Ink and sage, Clay, Rose), all free, kept on the device only.

### Web app (`apps/web`, SvelteKit)
Few visitors expected; the desktop home for import upload, search, settings, the MCP consent page, export and account deletion. It has no Ask, collections, reminders or digest view (those are on Android and Telegram), and no server-URL field: it talks to the server it was built for (`PUBLIC_API_URL`). SvelteKit SPA (`adapter-static`, `ssr = false`, base path `PUBLIC_BASE_PATH`, `/app` hosted); the static build is served by the edge Worker under `/app` (decision 63) with an `index.html` fallback for SPA routes; the Go `api` neither embeds nor serves it (decision 60). Sign-in with `@supabase/supabase-js` (PKCE). No push; web-only users get digests and reminders on Telegram. The Android app and extension accept a custom server URL for self-hosted servers.

### Limits
- There are no per-user limits (decision 90). The global daily AI spend cap and the per-user request rate limit are what bound cost.
- The API still answers with `usage` (zeros), `limits` (`-1`, no limit) and `over_quota` (false), so the apps need no change until billing software replaces them.
- Sign-up abuse limits: Supabase Auth's built-in rate limits and email verification.

### Folders and auto-filing
Folders are the existing collections, labelled "Folders" in the apps (the API keeps `collections`). Owners create, rename and delete them, and an item can be in several.
- **Auto-filing:** the one Haiku 5.5 understand call that already runs on every save also gets the owner's folder names (up to 200) and returns the best folder, or a new folder name when none fits. No extra API call; about 1,000 extra input tokens, roughly $0.0001 a save.
- New folders it creates are marked `origin = auto` (owner-made ones `user`, ones from an export's collections `import`) and show an "Auto" label. At most 50 auto folders per user; past that, items only go into existing folders.
- It runs once per item, on its first processing, and only for items that have no folder yet. If the owner removes an item from a folder, it is never auto-filed again.
- A "Auto-file new saves into folders" switch in settings (`users.auto_file`, on by default) turns it off. Auto folders stay private unless the owner publishes one.
- The folder name comes from model output over untrusted content, so it is cleaned (plain text, one line, at most 40 characters) and only ever shown to the owner.

### Clean-up, folder outcomes, offline saves, "original deleted" (decision 48)
Chosen from the demand research (`.scratch/ux-research/`): people sit on backlogs of 500 to 5,000 saves, pay most for turning saves into an outcome, and lose saves when posts vanish.
- **Clean-up mode** (free): swipe through old, never-opened saves one at a time: archive, keep, remind in a week, or move to a folder. Every action can be undone (soft delete makes `restore` cheap). Server: `POST /v1/items/bulk` (archive, restore, remind, move; at most 200 ids).
- **Folder outcomes**: a folder of recipes becomes one merged shopping list (quantities kept as written, no unit maths); a folder of places becomes Google Maps directions links (at most 9 stops each) and a copyable list. Built from the structured info the pipeline already extracts; no geocoding API.
- **Offline saves** (free): a share without network is queued on the phone and sent when it's back.
- **"Why I saved this" chips** (free) on the share screen: "Recipe to try", "Place to visit", "Buy later", "Watch later", "Remind me this weekend". They write the note (which the auto-filer and search read) and can set a reminder in one tap.
- **"Original deleted" badge** (free): when a later fetch finds the post gone, `items.source_gone_at` is set and the apps show "The original was deleted. Snipple kept it." An item that already has text stays `ready`; only an item with nothing saved yet becomes `failed`.
- After v1: shared folders for couples and families (households pay for this in recipe apps, but it needs a new permissions model).

### Telegram bot (inside the worker)
Long-polling. Users link Telegram with a one-time code from the app. Every link in a message is saved; `/find`, `/remind`, notes, and the weekly digest.

### Search
- Keyword: Postgres full-text on a generated `tsvector` with the `simple` configuration.
- Embedding: exact cosine distance over the user's rows (btree on `user_id`, no ANN index). A few ms at thousands of items per user. Revisit (pgvector iterative scan or a per-user partial index) if one user passes ~50k items.
- Hybrid: reciprocal rank fusion of the two, in SQL.
- Rerank: hybrid top 10 re-ordered by Claude. A benchmark mode; the default mode is whichever wins the benchmark.
- Filters: platform, saved date range, creator, collection, tag.
- Ask: hybrid top 8 to Claude, answer only from them, cite item ids; the client renders links from ids.
- The benchmark runner (`bench/`) calls the search endpoint with each `mode`.

### Resurfacing
- Weekly digest (user's day/time and timezone): up to 5 items by weighted random (older, never-opened, related to recent saves weigh more), as push + Telegram.
- `/remind <days>` and an app button: one-off reminder per item.
- Digest opens and reminder use are kept in `digest_events` (for the weighting) and sent to PostHog as product events.

### Push notifications
Same approach as Runable v3 (`packages/notifications/src/channels/fcm.ts`, `apps/android/.../push/`), which sends straight to Firebase Cloud Messaging instead of through a push relay.
- Server: the worker posts to FCM HTTP v1 (`https://fcm.googleapis.com/v1/projects/<id>/messages:send`) with an access token minted from a Firebase service-account key. One message per device; 10 s timeout.
- Message: an FCM `notification` (title, body) with `android.notification.channel_id` set and `android.priority` high, plus `data` with the deep link (`snipple://item/<id>` or the digest screen) and the notification id. Android shows it in the right channel even when the app is closed.
- Android channels, created by the app at first start: `digest` (weekly digest) and `reminders` (`/remind` and the app button). People can mute one in system settings and keep the other.
- Outcomes like Runable's: `delivered`; `gone` (FCM says the token is unregistered or invalid: archive the `devices` row, decision 37); `failed` (retried by River, then logged). Delivery is idempotent per notification id.
- Tokens: the app's `FirebaseMessagingService` (`onNewToken`) and a token fetch after sign-in register the FCM token through `POST /devices`; the channels are created at app start, as Runable's `PushTray` after sign-in and when the token changes; sign-out deletes it.
- Self-host: only the operator of the published app's Firebase project can push to it, so self-hosted servers deliver digests and reminders on Telegram instead (`SNIPPLE_PUSH_ENABLED=false`).

### Account deletion
In the app and on the web (Google Play requires both). Deletes the user's rows (cascade), OAuth grants and the Supabase auth user. Export is offered first.

## Data model (schema `app`)

Ids are a kind prefix and a ULID (time-ordered, so inserts stay index-friendly), such as `itm_01J9Z6E0P3Q8V2M4N5R7S8T9WX` (decision 55): every id column is `text` with no database default, because Go makes the id with `types.GenerateUIDWithPrefix(types.PrefixItem)` (`internal/types/uid.go`) before the insert. User ids are Supabase's own `auth.users` ids, unchanged uuids.

**Metadata column.** Every table we own in schema `app` has `metadata jsonb not null default '{}'` for things we didn't foresee, so small additions need no migration. River's and goose's tables are left alone. Rules: core logic never filters, joins or sorts on a `metadata` key; anything that becomes queried or required gets promoted to a real column by a migration. Keys are `snake_case` and listed in `docs/metadata-keys.md` when first used. Never secrets, tokens or content that belongs in a typed column. On `items`, `extra` stays the place for a source's platform-specific fields (from `SavedPost`); `metadata` is for Snipple's own notes about the row.

**Soft delete.** Every user-owned table (`items`, `collections`, `collection_items`, `imports`, `reminders`, `devices`) has `record_status` (`active` | `archived`, default `active`). Deleting anything sets it to `archived`; rows are never hard-deleted and never purged. Every read query filters `record_status = 'active'`: lists, search, Ask, MCP, digests, related items, public folder pages and export. Re-saving an archived item's URL, by hand or through an import, sets it back to `active` (the `unique (user_id, canonical_url)` row is reused). Indexes are partial (`WHERE record_status = 'active'`). A CI test archives one row in each table and checks every read query no longer returns it. The column is `record_status` because `items.status` already holds the pipeline state. Exceptions: account deletion still erases everything (Google Play and GDPR require real deletion), and ledger, log and system tables (`usage`, `usage_daily`, `ai_spend`, `payment_events`, `digest_events`, `telegram_link_codes`, River's and goose's tables) have no `record_status`. goose keeps its version table in `app.goose_db_version`, not in `public`, where the Data API would expose it.

- `users` (id = Supabase auth uid, timezone, digest settings, telegram_chat_id; `plan` and the Dodo and subscription columns are unused since decision 86 and a later migration drops them; deletion is a hard delete through the `auth.users` cascade)
- `usage` (user_id, month, saves, audio_seconds, ai_tokens, asks; unique (user_id, month))
- `usage_daily` and `payment_events`: unused since decision 86; a later migration drops them
- `ai_spend` (day, usd_micros) for the global cap
- `telegram_link_codes` (code, user_id, expires_at)
- `payment_events` (webhook_id primary key, received_at)
- `items` (id, user_id, url, canonical_url, fetch_attempts, import_picked_at, saves_charged_at, audio_charged_at, understood_depth, platform (free text slug, no enum), external_id, author_name, author_handle, author_url, published_at, extra jsonb (adapter-specific fields), source [app|extension|telegram|import], saved_at, title (from the source when given; the AI title fills it only when empty), media_hints jsonb (SavedPost.media, read by the fetcher; core never reads inside `extra`), summary, summary_original, key_points jsonb, tags text[], language, content_type, structured jsonb, caption, page_text, transcript, ocr_text, note, thumbnail_url, depth [text|full], status [queued|fetching|processing|ready|failed|needs_retry|over_quota|blocked], error, opened_at, created_at; unique (user_id, canonical_url); generated tsvector; index on user_id)
- `item_embeddings` (item_id, user_id, model, vector; index on user_id)
- `collections` (id, user_id, name unique per user ignoring case, origin [user|auto], public_slug nullable, published_at), `collection_items` (collection_id, item_id, user_id, added_by [user|auto]); the migrations hold the full column list
- `imports` (id, user_id, platform, filename, total, status; done and failed are counted from items on read)
- `reminders` (id, user_id, item_id, due_at, sent_at)
- `digest_events` (user_id, sent_at, opened_at, item_ids)
- `devices` (id, user_id, fcm_token unique, created_at, last_seen_at)
- River's own job tables (job uniqueness ignores completed jobs, so an item can be re-processed later). OAuth clients, codes and tokens live in Supabase Auth, not here.

Thumbnail URLs from Instagram and TikTok are signed CDN links that expire within days; clients show a platform placeholder when one fails. Migrations with `pressly/goose`, run as a deploy step (`cmd/migrate`) before the new containers start, never on server start; self-hosters run the same command once per upgrade; queries with `sqlc` over `pgx`.

## Auth

- Supabase Auth everywhere (Google sign-in, email magic link). Hosted uses the operator's Supabase project; each self-host uses its owner's own Supabase project (the free tier is enough for one person).
- MCP: Supabase OAuth 2.1 server (dynamic client registration on, user approval required for every client, registered clients monitored).
- Telegram: linked by one-time code.

## Deployment

The operator guide, [`deploy/README.md`](../deploy/README.md), is the how: environments, pipeline, setup, deploy, approve, rollback, logs, secrets. This section keeps the shape and the reasons.

- **Hosted:** the marketing site and the web app are static builds served by one Cloudflare Worker (`apps/edge`), so both stay up when the VPS is down (decisions 58, 63). The API side runs on the user's VPS under **Kamal 2** (`config/deploy.yml`): roles `api` (behind kamal-proxy), `worker` and `fetcher`, and the `egress-proxy` accessory (smokescreen). The fetcher sits on its own Docker network whose only exit is that proxy (decision 7). Supabase is in the same region as the VPS; AI goes through the user's Vercel AI Gateway key.
- **Zero-downtime deploys (decision 39):** kamal-proxy starts the new `api`, waits for `/healthz`, drains the old one, then switches; `kamal rollback` undoes it. kamal-proxy also holds the Let's Encrypt certificate, so there is no Caddy on hosted. The `worker` stops gracefully on SIGTERM and River rescues anything cut off. Old and new workers overlap briefly: River's leader election keeps periodic jobs single, pacing state lives in Postgres so the fetch rate never doubles, and the Telegram poller backs off on Telegram's 409.
- **Environments and pipeline (decision 62):** staging and production share the VPS as two Kamal destinations, each with its own containers, volume, fetcher network, Supabase project and Infisical environment. On every green `main`, three images are built once (multi-arch, plans D58; pushed by digest, signed, with provenance), then migrate → deploy → smoke runs on staging automatically; production gets the same digests only after the owner approves on the GitHub `production` environment. Rollback is a manual workflow that takes a digest. CI logs in to Infisical with GitHub OIDC, one identity per environment. The first deploy starts with production only (decision 67).
- **Migrations (decision 24):** each environment's deploy runs `cmd/migrate` as its own job, in a one-off container that is the only one with that environment's owner credentials, before any new container starts; a failed migration stops that deploy. Kamal's `pre-deploy` hook runs the same command for manual deploys, and goose makes the second run a no-op. The server never migrates on start.
- **Self-host:** a plain Docker Compose file (`deploy/compose.yaml`: `api`, `worker`, `fetcher`, `egress-proxy`, and Caddy for TLS), pointed at the self-hoster's own Supabase project and Gateway key, with no limits (`LIMITS` unset). Upgrades restart with a few seconds of downtime, which is fine for one person. Hosted (Kamal) and self-host (Compose) are two deploy definitions; CI checks both start the same images with the same env variable names.
- Database connection: Supabase direct connection (IPv6, or the IPv4 add-on) or the **session** pooler; never the transaction pooler (River uses LISTEN/NOTIFY and session state).
- Backups: Postgres only (decision 61): a nightly dump of schema `app` plus `auth.users` to off-site object storage on hosted, since Supabase's free tier has no backups. The `media` volume is a cache and is not backed up. Self-host docs say the same and point to export.
- Config: Viper reads defaults from an embedded `config.yaml`, environment variables override each key, and `go-playground/validator` checks every section at start; errors name the variable, never its value (kip's `internal/config` pattern). Secrets on hosted come from Infisical; self-hosters use a `.env` file. Container CPU/memory limits on every service. Docker log rotation (`json-file`, 50 MB × 5 per container).
- Observability: structured JSON logs with zap (see Logging), PostHog for errors and product events (see Product analytics and errors), `/healthz`, an external uptime check, alerts on job queue depth, job failure rate and daily AI spend sent to the operator's Telegram chat; River's job dashboard behind HTTP basic auth in the app (`ADMIN_PASSWORD` config key; there is no Caddy on hosted to do it). Tools: [Tools and packages](#tools-and-packages-final-2026-12-13).

## Cost (list prices, 2026-12)

| Unit | Haiku 5.5 | Sonnet 5.5 |
|---|---|---|
| Live save, full pipeline (1-min reel, 3 frames: transcription ~$0.0045, Claude ~8k in / 1k out, Voyage ~$0.0001) | ~$0.006 | ~$0.031 |
| Import item, text only | ~$0.0003 | ~$0.006 |
| Ask (~12k in / 0.5k out) | ~$0.0015 | ~$0.03 |

- 1 user, ~100 saves a month: AI $0.60-3; Supabase free; existing VPS. About $1-3 a month.
- 1,000 users, 100 saves a month each: AI $600-3,100 a month; Supabase Pro $25 plus ~15 GB disk; maybe a bigger VPS. A 2,000-link import costs ~$0.60-12 text-only (lazy) instead of $12-62 fully processed.
- The model choice (S1) and lazy imports are the levers; infrastructure is noise. Prices: Anthropic list prices; Gateway transcription per its model catalogue (GPT Transcribe, $0.27 per audio hour).

## Repository layout

```
api/openapi.yaml
server/            Go module: cmd/{snipple,fetcher,migrate,openapi}, internal/ (Snipple code in layers: api, rest/middleware, service, domain, repository, plus config, db, auth, analytics; see Server layout), pkg/<block>/ (generic blocks, see Blocks and layers)
apps/android/      native Android app (Kotlin, Compose, Gradle)
apps/web/          web app (SvelteKit)
apps/site/         marketing site (static Astro: landing, pricing, docs, blog; no API)
apps/edge/         Cloudflare Worker: serves the site at / and the web app at /app, forwards /c/* to the API (decision 63)
apps/extension/    browser extension (WXT)
packages/api-client/  generated TypeScript client shared by the web app and extension
packages/ui/       Svelte components shared by the web app and extension (Tailwind, as kip's packages/ui)
bench/             benchmark protocol + runner (calls the API)
config/deploy.yml  Kamal config for hosted; .kamal/hooks/pre-deploy runs migrate; .kamal/secrets names what `bun run kamal` reads from Infisical
deploy/            Dockerfiles, self-host compose file and Caddyfile, egress proxy config
docs/
legacy/python/     the current Python bot, until the Go server reaches parity; then deleted
```

### Server layout (decision 54)

`server/internal/` is laid out in layers. A feature is a folder name repeated inside each layer, so parallel lanes still edit disjoint paths.

```
internal/
├── api/              router.go (every route and the handler that serves it), ops.go (operation options), spec.go (the OpenAPI file), contract_test.go
│   ├── dto/          request/response types, error shape, JSON schema (one file per area); never tested
│   └── v1/           Huma handlers in one package, one file and one handler struct per feature: items.go, search.go, account.go
├── rest/middleware/  RequestLog, Recover, CORS, auth glue (Huma and net/http middleware)
├── service/<feature>/    business logic, job workers, tests; one `XService` each, listed in `cmd/snipple/main.go` (decision 69) (items, search, pipeline, ...)
├── domain/<feature>/     model.go (entities, no database types) and the repository interface; domain/ports and domain/jobs are the shared ones
├── repository/       factory.go builds every repository; postgres/<feature>/ has queries.sql, generated dbgen and repository.go, only through db.WithTx
├── config/ db/ auth/ analytics/ testdb/   infrastructure, unchanged names
├── errors/ types/    the registry of error codes (imported as ierr) and id prefixes with the id maker (types/uid.go), plus the request info kept on a context (types/reqctx.go); no other file defines a code or makes an id
└── app/              StartAPIServer and StartWorker, plus the pool, River client and analytics client they share
```

Where the old per-lane paths went (every doc and ticket uses the new ones):

| Old | New |
|---|---|
| `internal/<feature>/` (telegram, fetcher, resurface, mcp, ai, imports, collections, pipeline, items, ask, public, quota, ops, export, search, account, admin) | `internal/service/<feature>/` |
| `internal/<feature>/queries`, `dbgen` | `internal/repository/postgres/<feature>/queries.sql`, `dbgen` (decision 56) |
| `internal/<feature>/handlers` | `internal/api/v1/<feature>` |
| `internal/contract` (`models`, `errors`, `jsonschema`, `ops_*`, `handlers`) | types, `Err`/`APIError` and the JSON Schema in `internal/api/dto/*`; `Handlers`, `NewRouter` and `Register` in `internal/api/router.go` (symbols: `dto.X` for types, `api.X` for those) |
| `internal/ports`, `internal/jobs` | `internal/domain/ports`, `internal/domain/jobs` |
| `internal/app/{obs,recover,cors}` | `internal/rest/middleware` (package `middleware`) |
| `internal/reqctx` | `internal/types/reqctx.go` (`types.RequestInfo`, decision 68) |
| `internal/app/health` | `internal/api/v1/health.go` (package `v1`) |
| `internal/{config,db,auth,analytics,testdb,testfixture}`, `internal/app/modules`, `pkg/*` | unchanged |

Rules: a layer imports only the layers below it (`api` → `service` → `domain`, `repository`); `repository` and `service` never import `api`; features don't import each other (they talk through `domain/ports` and `domain/jobs`); depguard's `features-are-peers` enforces it (decision 68). What two or more features need moves to a layer below them. `pkg/` blocks stay outside the layers and keep their depguard rules.

## Spikes (compressed into the first hours of the build; see roadmap)

- **S1 AI Gateway + Supabase OAuth:** Claude structured output with image input through the Gateway's Anthropic-compatible API; one `voyage-4` call on `/v1/embeddings`; one transcription call on the Gateway's transcription endpoint, then Hindi/Marathi quality on 5 real reels; Haiku 5.5 checked on 20 real posts. Supabase OAuth server: connect claude.ai and ChatGPT to a stub `/mcp` end to end.
- **S2 Device capture:** what an MV3 extension can read on Instagram, TikTok, YouTube and LinkedIn post pages; what an Android share intent delivers per app. Done inside the extension and app lanes; anything not capturable falls back to URL + caption.
- **S3 VPS fetch test:** yt-dlp from the VPS on 20 public posts per platform through the egress proxy; measure blocks. Runs in the background during day 1.

## Calls made for the builder (open to change)

- **Server fetch blocked:** v1 accepts it. The item keeps the link and any export caption, is marked `blocked` with the reason, and the user can forward it from the phone. A device-side "work through my import queue" mode is post-v1.
- **Benchmark:** fresh published results for the new stack, labelled with models and date; Python-era results archived, not compared. Re-running needs a Snipple server with a Gateway key; the README says so.
- **Legacy data:** not migrated. There are no users on the Python bot to carry over (user's call, 2026-12-13).

### Product analytics and errors (PostHog)
One tool for two jobs, replacing Sentry. Off unless `posthog.enabled` is true (off is the self-host default, or point it at your own PostHog); on without a key, the server refuses to start (decision 88).
- **Errors:** the server sends exceptions with `posthog-go` (HTTP middleware, River's error handler), tagged with `request_id` or `job_id`; the Android app and web app send theirs with their SDKs. Free tier: 100k exceptions a month.
- **Product events:** the core events are sent by the server, so every client is counted the same way: `item_saved` (platform, source), `item_processed` (status, depth, duration), `import_started` / `import_finished` (platform, count), `search` (mode, result count, latency), `ask`, `mcp_tool_called`, `digest_sent` / `digest_opened`, `reminder_set` / `reminder_sent`, `quota_refused`, `plan_changed`. Clients add only screen views and UI taps, and never an event for something the server already counts. The extension sends nothing; its saves are counted server-side as `source=extension`.
- **Never in an event:** captions, transcripts, notes, search or Ask text, item URLs, email addresses. The person is identified by their user UUID only. Session replay is off, because screens show saved content.
- **Consent:** an "Share usage data" switch in Android and web settings, on by default, turns client and server events off for that user (errors from the server stay, without user content). The Play data-safety form and the privacy policy list it.
- **No feature flags (decision 85).** The default search mode and the rest of the server's settings come from config, and the digest weights are constants in the code.

### Logging
- `go.uber.org/zap`, production config (JSON to stdout), one logger built from the config in `main` and passed through fx, as in kip. `logging.enabled` and `logging.level` set it (decision 88). Docker keeps the files; no log shipping in v1.
- Event names are `snake_case` verbs (`item_saved`, `fetch_blocked`, `ai_call_failed`); details go in fields, never in the message.
- Every HTTP request logs once at the end: `request_id` (taken from `X-Request-ID` or generated, echoed back), method, route pattern (not the raw path), status, `duration_ms`, `user_id`.
- Every River job logs start and end: `job_kind`, `job_id`, attempt, `duration_ms`, `user_id`, outcome. AI calls add model, input/output tokens and cost; fetches add platform and outcome (`ok`, `blocked`, `gone`, `too_large`).
- Never logged: tokens, keys, webhook secrets, email addresses, captions, transcripts, notes, Ask questions, full item URLs (log `item_id` and platform instead). User content stays in the database.
- Levels: `info` for lifecycle and outcomes, `warn` for retries, blocks and quota refusals, `error` for failures that need a person. Errors and panics also go to PostHog error tracking (HTTP middleware and River's error handler), tagged with `request_id` or `job_id`.
- Responses to clients never carry internal error text: 5xx bodies are generic and the detail is in the log under the same `request_id` (kip's `hideServerErrors`).

## Tools and packages (final, 2026-12-13)

Rule: the team's kip stack where it covers a job (Huma, Viper, validator, zap, fx, mise, bun, Turborepo, oxlint/oxfmt, Infisical, Svelte, Tailwind), otherwise the standard library, one package per job; nothing added during the build without the lane owner noting it here. Versions below are the latest releases on 2026-12-13; Phase A pins them (`mise.toml`, `go.mod`, `bun.lock`, image digests) and nobody bumps a major version during the build.

### Server (Go 1.27.5)
| Job | Package | Version | Used for |
|---|---|---|---|
| Wiring | `go.uber.org/fx` | v1.24.0 | One list in `cmd/snipple/main.go` with every constructor and the blocks' `Module()` functions, ending in `startServer`, which starts what the configured mode asks for (decision 89) |
| HTTP framework | `github.com/danielgtaylor/huma/v2` (`humago` adapter on `net/http` `ServeMux`) | v2.41.0 | Typed handlers, request validation from schema tags, OpenAPI 3.1 generation, multipart uploads, raw-body webhooks; `/mcp` and `/c/<slug>` mount on the same mux |
| Config | `github.com/spf13/viper` | v1.21.0 | Embedded `config.yaml` defaults, env overrides (kip's `internal/config`) |
| Config checks | `github.com/go-playground/validator/v10` | v10.30.6 | Fails start with the variable's name; HTTP input is validated by Huma |
| Logging | `go.uber.org/zap` | v1.28.0 | JSON logs (see Logging) |
| Postgres driver | `github.com/jackc/pgx/v5` | v5.13.0 | Pool, transactions, `withUser` |
| Queries | `github.com/sqlc-dev/sqlc` (as a `go.mod` `tool`) | v1.31.1 | Typed queries; generated code committed, CI checks it is current |
| Migrations | `github.com/pressly/goose/v3` | v3.30.2 | Embedded SQL migrations, run by `cmd/migrate` as a deploy step |
| Vectors | `github.com/pgvector/pgvector-go` | v0.4.1 | `vector` type for pgx |
| UUIDs | `github.com/google/uuid` | v1.6.0 | The user id (Supabase's uuid); entity ids are ULIDs from `internal/types/uid.go` |
| Job queue | `github.com/riverqueue/river` (+ `riverdriver/riverpgxv5`) | v0.51.2 | Every background job; priorities, retries, periodic jobs |
| Job dashboard | `riverqueue.com/riverui` | v0.23.0 | Behind basic auth in the app (`ADMIN_PASSWORD`) |
| JWT / JWKS | `github.com/lestrrat-go/jwx/v3` | v3.5.1 | Verifies Supabase session and MCP OAuth tokens; caches JWKS |
| MCP | `github.com/modelcontextprotocol/go-sdk` | v1.9.1 | `/mcp` streamable HTTP, `search_saves`, `get_save` |
| Claude | `github.com/anthropics/anthropic-sdk-go/v2` | v2.21.0 | Understand + OCR, Ask, rerank, through the Gateway's Anthropic-compatible API (`https://ai-gateway.vercel.sh`) |
| Embeddings | plain `net/http` | stdlib | `POST https://ai-gateway.vercel.sh/v1/embeddings` (OpenAI-compatible), model `voyage/voyage-4`, 1024 dims; one JSON call, no SDK |
| Transcription | plain `net/http` | stdlib | `POST https://ai-gateway.vercel.sh/v4/ai/transcription-model` with headers `ai-model-id: openai/gpt-transcribe` and `ai-transcription-model-specification-version: 4`, audio base64 in JSON. Not OpenAI-compatible; Gateway audio is in beta |
| Article text | `codeberg.org/readeck/go-readability/v2` | v2.1.3 | Main text of web pages. Replaces `go-trafilatura`, whose last release is from October 2024; this fork is maintained by the Readeck read-later app |
| Push | `golang.org/x/oauth2` (`google` package) + `net/http` | v0.38.0 | Service-account token, then FCM HTTP v1 send |
| Telegram | `github.com/go-telegram/bot` | v1.31.1 | Long-polling bot inside the worker |
| Errors, events | `github.com/posthog/posthog-go` | v1.44.1 | `Exception` capture from HTTP middleware and River's error handler; server-side product events |
| Rate limits | `golang.org/x/time/rate` | v0.16.0 | In-memory, per user |
| Everything else | stdlib | Go 1.27.5 | `html/template` (public pages), `net/url` (canonical URLs), `mime/multipart`, `net/http.DetectContentType`; YouTube Data API, TikTok oEmbed and Reddit are plain HTTP calls |
| Lint / format | `gofmt`, `golangci-lint` (with `depguard`: `pkg/*` may not import `internal/*`) | 2.16.0 (as kip) | |
| Tests | `testing` against a local Supabase (`supabase start`) | | Same roles, schemas and Auth as production |

### Fetcher image
| Job | Choice |
|---|---|
| Downloader | `yt-dlp` standalone Linux binary, version + checksum pinned in the Dockerfile, `--use-extractors` allowlist |
| JS runtime for yt-dlp | `deno` binary, version + checksum pinned; yt-dlp needs it to extract YouTube reliably |
| Media | Static `ffmpeg` build, pinned, `-protocol_whitelist` set |
| Base image | `debian:bookworm-slim` (the yt-dlp binary needs glibc), non-root, read-only root filesystem |
| Egress proxy | `stripe/smokescreen`, own container |

Photo-only Instagram posts stay caption-only (no gallery-dl).

### AI (all through the Vercel AI Gateway, one key)
| Job | Model | Price (list) | Setting |
|---|---|---|---|
| Understand + OCR (one call) | Claude Haiku 5.5 (`claude-haiku-5-5`) | $0.10 / $0.50 per M tokens | `SNIPPLE_AI_MODEL_UNDERSTAND`; switch to Sonnet 5.5 if S1 finds Haiku weak on Hindi/Marathi or on-screen text |
| Ask | Claude Haiku 5.5 | as above | `SNIPPLE_AI_MODEL_ASK`; switch to Sonnet 5.5 (`claude-sonnet-5-5`, $2 / $10 per M tokens) if answers are too weak |
| Rerank | Claude Haiku 5.5 | as above | `SNIPPLE_AI_MODEL_RERANK` |
| Embeddings | Voyage 4 (`voyage/voyage-4`), 1024 dims | $0.06 per M tokens; 32k-token input | `SNIPPLE_AI_MODEL_EMBED`. All Voyage 4 models share one vector space, so `voyage-4-lite` for queries later needs no re-embed. The Voyage API key is added in the Gateway's settings |
| Transcription | GPT Transcribe (`openai/gpt-transcribe`) | $0.27 per audio hour | `SNIPPLE_AI_MODEL_TRANSCRIBE`; S1 compares Hindi/Marathi against MAI-Transcribe and Gemini Transcribe |

### Android app (`apps/android`, versions as Runable v3's `gradle/libs.versions.toml`)
| Job | Library | Version | Used for |
|---|---|---|---|
| Language, build | Kotlin, Android Gradle Plugin, Gradle version catalog | 2.4.10, AGP 9.1.1 | minSdk 26, targetSdk 36, compileSdk 37 |
| UI | Jetpack Compose (`ui`, `foundation`), Material 3, `activity-compose` | 1.11.4, 1.4.0, 1.13.0 | Every screen |
| Navigation | `navigation-compose` | 2.10.2 | Screens and deep links (`snipple://item/<id>`, `snipple://auth`) |
| State | `lifecycle-viewmodel-compose`, `lifecycle-runtime-compose`, coroutines | 2.11.0, 1.11.0 | ViewModels, flows |
| HTTP | OkHttp (+ logging interceptor in debug) | 4.12.0 | API calls with the Supabase access token |
| JSON | `kotlinx-serialization-json` | 1.11.0 (resolved with supabase-kt) | Request/response classes, hand-written against `api/openapi.yaml` |
| Auth | supabase-kt `auth-kt` (BOM) with the Ktor Android engine (the app's own calls stay on OkHttp 4.12.0); `androidx.credentials` + `googleid` | 3.9.0; 1.5.0 + 1.1.1 | Session and refresh; native Google sign-in sheet; magic link via deep link |
| Push | `firebase-messaging` + Google Services plugin | 26.0.0, 4.5.0 | FCM token, `digest` and `reminders` channels (copy Runable's `PushService` / `PushTray`) |
| Images | Coil 3 (`coil-compose`, `coil-network-okhttp`; no `coil-svg`) | 3.5.0 | Thumbnails, platform placeholder on error. Built-in platforms' icons ship as vector drawables in the app; unknown slugs get a generic icon. Web and the extension use the server's SVGs |
| Settings | DataStore Preferences | 1.2.1 | Server URL, digest settings cache |
| Custom Tabs | `androidx.browser` | 1.9.0 | Links out |
| Import upload | `ActivityResultContracts.OpenDocument` | platform | Picking export files |
| Logs | Timber | 5.0.1 | Debug builds only; no user content |
| Splash | `core-splashscreen` | 1.2.0 | |
| Analytics, errors | `posthog-android` | 4.3.4 | Screen views, crashes; session replay off (Runable pins 3.71.7; a new app starts on 4.x) |
| Builds | Gradle in GitHub Actions, only when a GitHub release tagged `android-v*` is published, never on push: `assembleRelease` (APK attached to the release for sideloading) and `bundleRelease` (AAB for Play); `versionName` from the tag, `versionCode` from the run number; signing key in Infisical | | |

Left out on purpose (Runable has them, v1 doesn't need them): Room offline cache, AppsFlyer and Intercom, in-app review/update, RevenueCat.

### Web app (`apps/web`, as kip's `apps/web`)
| Job | Package | Version | Used for |
|---|---|---|---|
| Framework | `svelte`, `@sveltejs/kit` | 5.60.2, 3.5.2 | Svelte 5 runes; SPA |
| Build | `@sveltejs/adapter-static`, `@sveltejs/vite-plugin-svelte`, `vite` | 4.0.1, 7.3.3, 8.4.2 | Static bundle, hosted separately on `app.` |
| Styling | `tailwindcss` (`@tailwindcss/vite`) | 4.3.5 | As kip |
| Components | `bits-ui` + kip's `packages/ui` pattern (`class-variance-authority`) | 2.24.1 | Accessible dialogs, menus, tabs |
| Icons | `@lucide/svelte` | 1.91.0 | As kip |
| API client | `openapi-typescript` + `openapi-fetch` | 7.13.0, 0.17.0 | Generated into `packages/api-client` |
| Server state | `@tanstack/svelte-query` | 6.4.10 | As kip |
| Auth | `@supabase/supabase-js` | 2.120.0 | PKCE sign-in, MCP consent page |
| Analytics, errors | `posthog-js` | 1.458.9 | Page views, errors; session replay off; cookieless (`persistence: 'memory'`) so the web app needs no cookie banner |
| Checks / tests | `svelte-check`, `vitest` | 4.8.0, 5.1.2 | Logic only; no end-to-end suite in v1 |

### Browser extension (`apps/extension`)
| Job | Package | Version |
|---|---|---|
| Framework | `wxt` + `@wxt-dev/module-svelte`, Svelte 5 popup | 0.21.5, 2.0.5 |
| UI, API client, auth | shared `packages/ui`, `packages/api-client`, `@supabase/supabase-js` with a `chrome.storage` adapter; sign-in is Google only, via `identity.launchWebAuthFlow` | as in the app |
| Targets | Chrome and Firefox builds from one source | |
| Tests | `vitest` | 5.1.2 |

### Monorepo and tooling
| Job | Choice | Version |
|---|---|---|
| Toolchain versions | `mise` pins Go, Node, bun, golangci-lint, Infisical CLI, Supabase CLI and the JDK for Gradle (as kip's `mise.toml`) | Go 1.27.5, Node 24, golangci-lint 2.16.0, Infisical 0.43.138 (kip's pins) |
| JS packages | bun workspaces: `apps/web`, `apps/extension`, `packages/api-client`, `packages/ui`; `apps/android` has a `package.json` with Gradle scripts so Turbo runs it | kip's bun version |
| Monorepo tasks | Turborepo (`build`, `check-types`, `test`, `dev`); the Go server has a `package.json` with those scripts, as kip's `backend/` | 2.11.14 |
| TypeScript | kip's catalog version | 6.0.3 (TS 7 is out, but `svelte-check` support comes first) |
| TS lint / format | `oxlint` + `oxfmt` (as kip) | 1.97.0, 0.82.0 |
| Benchmark runner | stays Python (`uv`), rewritten to call the API with `httpx`; `bench/metrics.py` reused | |
| Python bot | `legacy/python/` until the Go bot reaches parity | |

### Infrastructure and operations
| Job | Choice |
|---|---|
| Database + auth | Supabase (hosted project; each self-hoster's own project); Supabase CLI for local dev and CI |
| Push | Firebase project (FCM only, free; quota 600k messages a minute) |
| Deploy, proxy, TLS (hosted) | Kamal 2.12.0 with kamal-proxy (health-checked switch, request draining, Let's Encrypt, `kamal rollback`); run in CI from Kamal's Docker image, so no Ruby is installed |
| Self-host | Docker Compose + Caddy 2 for TLS |
| API/worker image | `gcr.io/distroless/static-debian12`, non-root |
| CI/CD | GitHub Actions: `turbo run check-types test --affected`, Go tests against `supabase start`, generated-code checks (`sqlc`, `openapi.yaml`, TS client), oxlint/oxfmt on every push (no Android build on push; the APK/AAB build runs only on an `android-v*` release); images pushed to GitHub Container Registry; deploy = `kamal deploy` from CI with those images (pre-deploy hook runs migrate) |
| Secrets | Infisical is the single source of truth (decisions 65 and 66, `docs/secrets.md`): CI logs in with GitHub OIDC, Kamal runs under `infisical run` (`bun run kamal`), developers use `infisical run --env=dev`; `.env.example` documents every variable; self-hosters use `deploy/.env` |
| Backups | Nightly `pg_dump` of schema `app` plus `auth.users` (Postgres client image) uploaded with `rclone` to Cloudflare R2 |
| Errors, product events | PostHog Cloud, EU region (free tier: 1M events, 100k exceptions a month) |
| Uptime | UptimeRobot on `/healthz` |
| Alerts | A periodic worker job checks queue depth, failure rate and daily AI spend, and messages the operator's Telegram chat |
| Sign-up abuse | Supabase Auth's built-in rate limits and email verification; add Cloudflare Turnstile only if abuse shows up |

## Left to the builder

Exact prompts, pagination style, the digest weighting formula, circuit-breaker thresholds, and the test layout.

## Decision log (review, 2026-12-13)

Decisions made with the user while reviewing the draft architecture. "User" means the user chose it from the options offered; "Review" means a fix that changes no scope.

| # | Decision | By | Reason |
|---|---|---|---|
| 1 | Imports are lazy: searchable at once from export + official metadata; audio/OCR only on open or "transcribe these"; live saves first, imports round-robin across users | User | One server IP fetches ~100 Instagram links an hour for everyone, so a 2,000-link import would take ~20 h and starve live saves; fully processing it costs $12-62. |
| 2 | Self-hosters bring their own managed Supabase project; no single-user login, no plain-Postgres target; fully local self-host is post-v1 | User | One auth path and one database target to build and test (closes product.md open question 1); self-hosters get the same MCP sign-in. Self-host already depends on a cloud Gateway key. |
| 3 | MCP authorization uses Supabase Auth's OAuth 2.1 server; we build only the consent page | User (follows from 2) | Saves 2-3 weeks of security-critical code. It's a beta: S1 tests it, with per-user API tokens as the fallback. |
| 4 | Build order: first kept as listed, then replaced by a 2-day parallel build of all features; store releases follow review | User | The user wants the entire product end to end in 2 days and has a team to build it, so lanes run in parallel with people plus build sessions. Accepted risk: less hands-on testing than the original plan. Google Play's 14-day closed test for new personal accounts and Chrome Web Store review sit outside the 2 days. Mitigation: the security tests below must pass before deploy. |
| 5 | App tables in schema `app`, not exposed by the Data API | Review | The anon key ships in every client; tables in `public` without RLS would be readable by anyone. |
| 6 | RLS enforced via a non-owner role and `SET LOCAL app.user_id` per transaction | Review | The drafted "RLS as second guard" did nothing: the server's admin role bypasses RLS. |
| 7 | Fetcher is a stateless service with no DB credentials, behind an egress proxy, with yt-dlp extractor allowlist and ffmpeg protocol whitelist | Review | Resolve-then-check is beaten by redirects and DNS rebinding; yt-dlp's generic extractor and ffmpeg playlists reach internal hosts; a compromised fetcher held every user's data. |
| 8 | Exact vector search per user, no HNSW | Review | HNSW filters by user after the scan, silently dropping results; exact search is fast at v1 sizes. |
| 9 | Global daily AI spend cap, kill switch, atomic quota reservation | Review | One Gateway key pays for everyone; check-then-increment quotas overshoot under concurrent workers. |
| 10 | Circuit breaker, per-step persistence, keyword fallback, refusal handling | Review | A Gateway outage would otherwise burn retries on every queued job and re-pay finished steps. |
| 11 | Payment webhook: raw-body signature, stored webhook ids, re-fetch subscription state | Review | Payment providers retry and reorder events. |
| 12 | Account deletion in app and on web | Review | Google Play requires it for apps with accounts. |
| 13 | MCP read-only; saved text labelled untrusted; links from DB ids | Review | Captions and transcripts are written by strangers and reach the user's AI assistant. |
| 14 | Cuts: Supabase Storage → shared volume; OCR merged into the understand call; related items computed on read; Telegram bot inside the worker; rerank not default unless it wins the benchmark; no Groq code path | Review | Each removes a code path without losing a feature. |
| 15 | Session pooler or direct connection; nightly off-site `pg_dump`; resource limits; alerts on queue, failures and spend | Review | River needs session features; Supabase free tier has no backups; one VPS shares CPU with ffmpeg bursts. |
| 16 | Every tool and package fixed before the build (see Tools and packages) | User | Nine lanes building at once must not each pick their own libraries; stdlib first keeps the image lean. |
| 17 | Haiku 5.5 for understand + OCR and rerank, Sonnet 5.5 for Ask; models are env vars | User | Haiku 5.5 costs $0.10/$0.50 per M tokens against Sonnet 5.5's $2/$10: ~$0.0013 vs ~$0.026 of Claude per save, and that call runs on every save and import. Ask is low-volume and user-facing, so it gets the stronger model. Haiku 5.5 has no server-side refusal fallback; refusals go to `needs_retry`. |
| 18 | Server and repo follow the team's kip stack: Huma v2 (code-first OpenAPI), Viper + validator for config, zap logging, fx wiring, mise, bun + Turborepo, oxlint/oxfmt, Infisical | User | The team already builds kip this way, which matters more in a 2-day parallel build than any small difference between libraries. Huma also replaces oapi-codegen and its validator middleware. |
| 19 | Dodo Payments instead of Stripe | User | Stripe is invite-only for new Indian businesses. As merchant of record, Dodo handles sales tax, VAT and GST in every country, which a gateway like Razorpay leaves to us. |
| 20 | Push straight to FCM HTTP v1 with Android notification channels (`digest`, `reminders`), not Expo's push service | User | Matches how Runable v3 does it: no third-party relay, the same token type the native SDK uses, and per-channel mute in Android settings. Cost: self-hosted servers can't push to the published app, so they use Telegram. |
| 21 | Native Android app in Kotlin + Compose (as Runable v3), web app and extension in Svelte (as kip); no React, no shared UI codebase | User | The team is dropping React. Android is the main client, so it gets native UI and the same libraries, push and share code as Runable's Android app. The web app gets few visitors, so a separate Svelte codebase there is cheap. Cost: two UI codebases, built by two lanes. |
| 22 | Embeddings `voyage-4` and transcription over plain HTTP; `openai-go` dropped; `go-readability` (Readeck) instead of `go-trafilatura` | Review | The Gateway's transcription endpoint is not OpenAI-compatible and embeddings are one JSON call, so an SDK adds nothing. `go-trafilatura` has had no release since October 2024. |
| 23 | No legacy data migration from the Python bot | User (decided in the implementation-plans session) | No users to carry over. |
| 24 | Migrations run as a deploy step (`cmd/migrate`), not on server start | User (decided in the implementation-plans session) | One place runs schema changes, before new code starts; several containers starting at once never race on migrations. |
| 25 | No residential proxy in v1 | User (implementation-plans session) | Post-v1; blocked fetches stay `blocked` and can be forwarded from the phone. |
| 26 | Pinned `deno` in the fetcher image | User (implementation-plans session) | yt-dlp needs a JavaScript runtime to extract YouTube reliably. |
| 27 | Android share sends URL and shared text only; no fetching on the phone | User (implementation-plans session) | One fetch path (the server's fetcher) to build and test in 2 days. |
| 28 | Quota hard limits on saves, audio seconds and asks; AI tokens recorded, not limited | User (implementation-plans session) | Token limits are hard to explain to users; the global daily spend cap already bounds cost. |
| 29 | Day-1 checkpoint merge (C-01) | User (implementation-plans session) | The Android app, web app and extension test against real endpoints on day 2 morning instead of only in Phase C. |
| 30 | Planner's design choices adopted: `SECURITY DEFINER` functions for cross-user work, REST/MCP token separation, `GET /v1/config`, `{status, code, message, errors}` error bodies, `usage_daily` and `telegram_link_codes` tables, extra job kinds, hard delete | Implementation-plans session | Each keeps the RLS-everywhere rule or backs an endpoint the architecture already has; no scope change. |
| 31 | Android APK/AAB built only on a published `android-v*` GitHub release, not on every push | User | Gradle release builds are slow and need the signing key; only releases need artifacts. |
| 32 | UUIDv7 ids (`app.uuid_v7()` default, `uuid.NewV7()` in Go) with `github.com/google/uuid`; goose version table in schema `app` | User (implementation-plans session) | Time-ordered ids keep B-tree inserts cheap and sort by creation; one UUID type in Go avoids converting at every layer; a table in `public` would be exposed by the Data API. Decision 55 supersedes the id format: entity ids are `<prefix>_<ulid>` text strings made by `types.GenerateUIDWithPrefix`, with no database default; user ids stay Supabase uuids. |
| 33 | Product built as layers of swappable blocks: generic blocks in `server/pkg/` (auth verifier, MCP gateway, fetcher, export parsers, social URLs, AI client, hybrid search, notifier, payments, media store) behind small interfaces; domain in `internal/` | User | Any block can be replaced (another auth provider, payment provider, AI provider, fetcher), and the generic ones (MCP gateway, fetcher, export parsers) can become standalone open-source tools without a redesign. Cost in v1: package boundaries and one lint rule, no extra repos or modules. |
| 34 | Platform-neutral data layer: one `SavedPost` format (`snipple.post.v1`, JSON Schema published); platforms are free-text slugs; platforms are added by external transformers (any language, via import or `POST /items`) or built-in Go adapters in `pkg/sources`; `GET /v1/platforms` feeds client names and icons | User | Nobody is locked to the platforms we ship: supporting a new one is a simple transformer into our format, with no migration, pipeline change or app release. |
| 35 | PostHog for errors, product events and feature flags, replacing Sentry; server-side core events, no user content in events, opt-out switch, replay off; flags never gate security, billing or the kill switch | User | One tool instead of two, free at our size, and the same tool Runable's Android app already uses. Server-side events count every client the same way. |
| 36 | From the plans session's README (D14, D16, D21, D26, D27, D31, D33, D34, plus Phase A data-model fixes): monthly reset requeues live saves only; deletion cancels Dodo at period end, no refund; web app has no Ask/collections/reminders/digest and no server-URL field; extension sign-in Google only; CORS only for extension origins; text-only import processing is free, the first deepen counts; backups include `auth.users`; free-only hosted until Dodo approves (`BILLING_UPGRADE_ENABLED`); same-owner composite foreign keys; River uniqueness ignores completed jobs; new tracking columns | User (implementation-plans session) | Each was decided while planning the lanes; mirrored here so the architecture matches the plans. |
| 37 | Soft delete: `record_status` (active \| archived) on every user-owned table; every read filters active; delete archives; re-save restores; no purge. Account deletion still erases; ledgers and system tables excluded | User | Nothing a user deletes is lost by accident, and support can restore it. Cost: archived rows stay in the database for good. |
| 38 | Data-model details from planning: items drop the single `author` column for `author_name`/`author_handle`/`author_url`; a source's title is kept and the AI title only fills an empty one (P10); `items.media_hints` holds SavedPost.media for the fetcher (P11); adapter capabilities (`HasMedia`) replace platform checks; platform icons served at `/platform-icons/{slug}.svg` | Implementation-plans session | Keeps core free of platform names and of reads inside `extra`. |
| 39 | (Web-app serving corrected by 60.) Kamal 2 deploys hosted: health-checked switch with request draining, one-command rollback, migrate as a pre-deploy hook, kamal-proxy TLS; Caddy dropped on hosted (the Go `api` serves the web app); graceful worker shutdown; self-host stays on Compose + Caddy | User | Zero-downtime deploys on one VPS without running a platform. Cost: two deploy definitions (Kamal for hosted, Compose for self-host), checked in CI. |
| 40 | Imports restore archived items like a manual re-save (D37); Android bundles built-in platform icons as vector drawables, generic icon for unknown slugs, no `coil-svg` (D38); supabase-kt on Ktor's Android engine, kotlinx-serialization 1.11.0 (D22) | User (implementation-plans session) | Consistent re-save behaviour; no SVG decoding on Android; versions as they resolve. |
| 41 | `pkg/payments` gains `CreateCustomer` and `CancelAtPeriodEnd`; the River dashboard's basic auth moves into the app (`ADMIN_PASSWORD`) | Implementation-plans session | The customer is created once before checkout, so two checkouts at once can't leave an orphan customer; Kamal removed the Caddy layer that would have done the auth. |
| 42 | (Domain, `applicationId` and repo corrected by 43.) Product named Snipple: user-facing name, `app.snipple`, `snipple://`, `snipple.post.v1`, `snipple` binary, images, Kamal service and `SNIPPLE_` env prefix; domains snipple.app and getsnipple.com in config until bought; repo, Go module path and benchmark name stay `savebench` for now | User (in the main session) | Naming was decided in the product session (`docs/product.md` section 7). The `applicationId` can never change after Play, so it is fixed now; the rest of the rename waits for its own decision. |
| 43 | Repo moved to `github.com/omkar273/snipple` (Go module `github.com/omkar273/snipple/server`, images `ghcr.io/omkar273/snipple-*`, schema `$id` under it); hosted domain `snipple.caygnus.com` (no snipple.app or getsnipple.com); `applicationId` `com.caygnus.snipple`; the benchmark keeps the name savebench | User (in the main session) | Corrects decision 42: the product lives under the Caygnus org and its domain. |
| 44 | `metadata jsonb not null default '{}'` on every table in schema `app`; never filtered on, promoted to a column when it matters, keys documented; `items.extra` stays for source fields | User | Room for unforeseen fields without a migration, at almost no cost. The rules stop it becoming a second, untyped schema. |
| 45 | `SavedPost` gains `kind`, `subtype`, `text_partial`, `summary`, `language`, `tags`, `community`, `site_name`, `edited_at`, `sensitive`, `note`, `transcript`, `captions`, `card`, `quote`, `in_reply_to`, author `id`/`avatar_url`, richer media (up to 20); per-platform `external_id` forms; reposts saved as the original; source transcripts skip paid transcription; apps never load third-party avatar or media URLs. Known shortcut: LinkedIn `ugcPost` and activity URLs of one post don't dedupe yet | User (implementation-plans session, after three research reports) | One format that fits every platform's real data; the field-by-platform evidence is in `docs/research/savedpost-shape.md`. |
| 46 | Postgres is the only database in v1: `jsonb` for flexible fields, pgvector for embeddings, `tsvector` for keyword search, River for jobs, tables for counters and pacing. No Redis, MongoDB, search engine or vector database; object storage only for backups and as a later `pkg/media` swap | User (implementation-plans session) | Tenant isolation (RLS, same-owner foreign keys, the isolation gate) exists only inside Postgres, and every extra store is another service to secure, back up and ship to self-hosters. |
| 47 | Folders: collections shown as "Folders"; the existing Haiku understand call also files each new save into the best existing folder or creates one (`origin = auto`, at most 50 per user); once per item, never refiled after the owner removes it, switch in settings, private by default | User | Saves organise themselves with no extra AI call or API; the cap, the switch and the no-refile rule stop folder clutter. |
| 48 | Add Clean-up mode, folder outcomes (shopping list, map; paid), offline share queue, "why I saved this" chips and an "original deleted" badge to v1; a second Android lane (4c) builds the screens | User (from the demand and pricing research) | The strongest unmet asks (backlog triage, saves vanishing) and the strongest payment evidence (recipe and place outcomes), each cheap on the existing design. |
| 49 | Marker brand tokens in every client by job name; seven in-app themes on Android only, all free, stored on the device; web and extension ship Marker light and dark | User (from the brand session's palette) | Themes cost about 1.75 h in Lane 4c, which had room; the web lane had none. Free keeps the picker free of plan checks; device-only needs no contract change. |
| 50 | Coral replaces Marker as the default theme and brand colour (yellow kept only behind matched words); Marker becomes an in-app theme, so Android offers eight; destructive actions always carry a word and a confirm sheet | User (brand session, 2026-12-13) | Coral reads as the brand on the icon and store; danger red is close to coral, so colour is never the only signal. |
| 51 | Plan fixes chosen by the owner: the web root `/` shows the landing page when signed out and Find when signed in (one route, not prerendered); the share sheet says "Saved to Snipple" with an optional "Add a note" action (decision 24 still holds: no required step); `listItems` gains `opened=false` and `sort=oldest`, `ItemCard` gains `opened_at`, and `bulkItems` returns the reminder ids it creates, for Clean-up mode; `billing.IsPaid(ctx, userID)` is the one paid check (true on self-host) | User, 2026-12-13 | One route avoids two pages claiming `/`; the brand voice owns user copy; Clean-up needs the server to find old unopened saves among thousands; one helper keeps the paid rule in one place. |
| 52 | Audio over 10 minutes is truncated to its first 10 minutes, not rejected; at Dodo go-live, `BILLING_UPGRADE_ENABLED` is turned on first and the owner's real upgrade test runs right after (flag back off if it fails) | User, 2026-12-13 | The API never runs ffmpeg, and the fetcher already cuts at 600 s; checkout returns 409 while the flag is off, so the test can't run before it. |
| 53 | Marker (ink, paper, highlighter yellow) is the default theme and brand again, with the chosen logo (split bookmark on ink, `docs/brand/logo.md`); Coral becomes one of the eight free Android themes. Supersedes decision 50's default; its destructive-action rule stays | User (brand session, 2026-12-13) | The logo's found half is the highlighter yellow; ink and paper carry the interface. |
| 54 | Server code under `internal/` is laid out in layers (`api/{dto,v1}`, `rest/middleware`, `service/<feature>`, `domain/<feature>`, `repository/<feature>`) instead of one package per lane; each feature repeats its folder name in each layer so lanes edit disjoint paths; `pkg/<block>` blocks, `internal/{config,db,auth,analytics,reqctx,app}` and `cmd/snipple` are unchanged; a path-mapping table is in "Server layout" | User (owner), 2026-12-13 | The team knows this structure; handlers, business logic and SQL are easy to find by layer. Cost: a feature spans four folders, so lane ownership is by folder name and `api.Merge` stays the guard against two lanes setting one operation. Corrects the "one package per lane" wording of decisions 18 and 33 and the Repository layout. |
| 55 | Entity ids are `<prefix>_<ulid>` strings (`itm`, `fld`, `imp`, `rem`, `dig`, `tok`) made only by `types.GenerateUIDWithPrefix` in `internal/types/uid.go` (ULID; no database default); the contract's id fields are strings with a per-kind pattern, not `format: uuid`; user ids stay Supabase uuids. Every API error is an `*ierr.Error` from `internal/errors`: a closed registry of codes (each with its HTTP status), a hint that is the only client-visible text, and a cause for logs; services and repositories return it, handlers pass it up, and one error middleware (`rest/middleware`) turns it into `{status, code, message, errors}`; an unclassified error is a generic 500. Supersedes decision 32's id format | User (owner), 2026-12-13 | One place for codes and ids, so lanes cannot invent codes or id formats, and a pasted id names its kind. Cost: text id columns and a contract change before lanes start. |
| 56 | SQL for a feature lives in `internal/repository/postgres/<feature>/queries.sql` with its generated `dbgen` beside it, so the repository layer names its database and a second store (for example a cache) gets its own sibling folder | User (owner), 2026-12-13 | The repository layer is split by store; the path says Postgres in one place. Corrects the `repository/<feature>` paths of decision 54. |
| 57 | Services are wired in one place: one `fx.Provide` list in `internal/app/services.go` (`app.ServiceModule`) builds every service from a shared `service.Params`, and one provider function each returns the handlers, routes, workers, periodic jobs and background services that HTTP and worker modes mount; a lane adds its constructor to that list and its entries to those functions. There is no `Module()` per lane and no fx groups. `api.Merge` still fails when two lanes set one operation | User (owner), 2026-12-13 | One explicit list is easier to read than 17 modules, and a service can build the services it needs from `Params`. Cost: every lane edits `services.go`, which the group design avoided; the edits are one line each. Corrects the earlier lane-module design and decision 33's module wording. |
| 58 | (Embed part superseded by 60; host and Pages parts corrected by 63.) Hosting split for hosted: (1) a **marketing site** (`apps/site`, static, landing, pricing, docs, blog, no API) on Cloudflare Pages, deployed on its own so it stays up when the VPS is down; (2) the **web app** (`apps/web`) on Cloudflare (Pages or similar CDN) on `<app-host>`, with the API on the VPS at `<api-host>`; (3) hosts: `snipple.caygnus.com` and `www.` go to the marketing site; `SNIPPLE_PUBLIC_URL=https://<api-host>`, `SNIPPLE_WEB_APP_URL=https://<app-host>`; Kamal's `proxy.host` is the API host; `SITE_DOMAIN` stays the self-host Caddy host. Self-hosters keep the default: the web bundle embedded in the Go binary (`server/internal/webui`), so one container serves everything on one host; CDN hosting is an opt-in for them. The embed is not removed, and hosted does not rely on it. Consequences: CORS on the API for the one web origin, a second deploy pipeline (Cloudflare, not Kamal), the web build needs the API origin (`PUBLIC_API_URL`) instead of `location.origin`, the Android App Links host and `assetlinks.json` move to the app host, and API changes stay backward compatible across the gap between the two deploys (additive first, remove one release later). Open: (a) public folder pages (`/c/<slug>`, rendered by the Go api) default to the app host, with the CDN forwarding `/c/*` to the API, until decided; (b) whether `apps/site` stays in this repo or gets its own (default: this repo, so brand tokens and docs are shared); (c) a status page or outage banner for the API-down case | User (owner), 2026-12-13 | A VPS outage must not take down the landing page, pricing or docs, and a CDN serves the app shell faster and without a deploy-time gap. Cost: two more deploy targets, CORS, and a compatibility rule for the API. Corrects: decision 43's single hosted domain and "No separate marketing domain is planned"; decision 39's "the Go `api` serves the web app" and the Web app section's "embedded in and served by the Go `api`" and "talks to the server that serves it" for hosted (decision 36's "CORS only for extension origins" gains the web origin); the embed wording still holds for self-host and the fallback. Open tickets that read the changed values: C-04a (Supabase URLs, production settings), C-05 and `docs/self-host.md` (self-host `PUBLIC_URL`), L4A-15 and C-08b (`assetlinks.json` host), `docs/plans/contracts.md` and `phase-c-integrate-ship.md` (`<domain>` note) |
| 59 | The Go toolchain pin moves from 1.27.1 to 1.27.5 in `mise.toml`, `server/go.mod` and every doc that quoted it; a govulncheck job runs on every pull request and weekly | User | govulncheck found 16 standard-library vulnerabilities reachable from our code on 1.27.1 (net/http, http2, crypto/tls, crypto/x509, encoding/json, os), all fixed by 1.27.5. A patch bump changes no API, and the scan is clean after it. Kip's pin is not followed here. |
| 60 | (Hosts corrected by 63.) The Go `api` does not embed or serve the web app: `internal/webui` is deleted, unknown routes return JSON 404, and the web app (Cloudflare, `app.`), the API (`api.`) and the marketing site (own host) are hosted separately. Supersedes the "embed stays as a self-host default" part of decision 58 (the marketing site and the edge Worker must not add one) and corrects decision 39 ("the Go `api` serves the web app"); Kamal, kamal-proxy and the Compose-and-Caddy self-host stay. Self-host is best-effort and later, and has no web UI from the `api` until a later decision gives it one. The CORS rule for the web origin and `PUBLIC_API_URL` belong to the edge Worker (decision 58) | User | One deploy path per surface, a static site on a CDN, and an API image with no web toolchain. Cost: a cross-origin web app (CORS, Supabase redirect URLs), and self-hosters run the web app themselves. |
| 61 | The `media` volume is a cache, not a store of record: it is not backed up, and anything in it can be rebuilt (a fetched file by fetching its source URL again). Media is deleted once the work on it is done: when `process_item` reaches a final status (any final status), and when `fetch_item` ends in a final status without queuing `process_item`, `items/<id>/` is removed; a retry or snooze keeps it. A periodic `media_sweep` removes what failed or abandoned jobs left (crashed worker, failed commit, finished-import uploads) once it is older than the retention window. **Applies to user uploads too** (`uploadItem`, owner answer): they are deleted after processing like fetched media; nothing is moved to object storage, which keeps the non-goal of storing media files. **Kept:** everything derived and persisted in Postgres (transcript, captions, OCR text, summary, key points, tags, embeddings, thumbnail URL), the owner's note and our summary, all covered by the nightly `pg_dump`. **Deleted:** audio, frames, uploads, export files. **Retention window: 24 hours** (owner, 2026-12-13; set as one constant, no setting). Consequences: a re-open, search or re-embed needs no file; a `deepen_item` or requeue of a fetched item that needs audio again re-fetches from the source URL (paced like any fetch) and, if the source is gone, ends `failed gone`/`source_gone_at` as today; a re-transcribe of an uploaded item whose file is gone cannot re-fetch and fails clearly with `no_content` (the user uploads again); a volume loss or restore loses no user data, only in-flight work, which River retries by re-fetching | User (owner), 2026-12-13 | Media is needed for minutes, every file is reproducible from its URL except uploads, and uploads' useful content (the transcript) lands in Postgres, so a cache that is cleaned fast is cheaper and safer than a store: no backup, no growth, no copy of other people's videos kept. Cost: re-opening a deepened import item fetches again, and an uploaded file cannot be re-transcribed. Corrects: the phrase "media lives for minutes" stays true; the backup scope (C-04c) is Postgres only, now stated; the 24 h sweep becomes the retention window |
| 62 | Staging and production share the VPS as two Kamal destinations with separate containers, volumes, fetcher networks, Supabase projects and Infisical environments; the deploy pipeline is split into parallel jobs: build and sign the three images once (by digest), then migrate → deploy → smoke on staging automatically, then the same digests to production only after the owner approves on the GitHub `production` environment. Rollback is a manual workflow that takes a digest. Infisical logs in with GitHub OIDC, a separate identity per environment; jobs get only the permissions they need. | User | One VPS keeps cost flat while every change is tried on a production-like copy first; the owner decides when production changes; promoting digests means production runs exactly what staging tested; separate credentials mean a staging job can't touch production data. |
| 63 | Hosted web is one Cloudflare deployment on `<web-host>`: a Worker with static assets (`apps/edge`) serves the marketing site at `/`, the web app under `/app` (`PUBLIC_BASE_PATH`) and `/.well-known/assetlinks.json`, and forwards `/c/*` and `/platform-icons/*` to the API. The API stays on the VPS at `<api-host>` (`SNIPPLE_PUBLIC_URL`; Android, the extensions, `/mcp`, OAuth metadata and webhooks use it); the web app's base URL is `SNIPPLE_WEB_APP_URL=https://<web-host>/app`. There is no `app.` host and no Cloudflare Pages project: one deploy (`web.yml`), staging on its own pair of hosts, production behind the `production` environment's approval (decision 62). Supersedes decision 58's hosts (3) and its Pages deployment, and settles its open point (a): public folder pages are at `<web-host>/c/<slug>`. The CORS rule for the web origin stays, because the origins differ; the compatibility rule across the web and API deploy gap stays. Consequences: Android App Links cover `https://<web-host>/app/items/*` (the manifest host is its own `snipple.appLinkHost`, no longer the host of `DEFAULT_SERVER_URL`, which is the API); `DEFAULT_SERVER_URL`, the extension's `WXT_DEFAULT_SERVER_URL` and the MCP URL are `https://<api-host>`; the privacy, delete-account and consent pages are `/app/privacy`, `/app/delete-account` and `/app/oauth/consent`; Supabase Site URL is `https://<web-host>/app` | User (owner), 2026-12-14 | One host and one deploy instead of two hosts and two Pages projects; the static parts survive a VPS outage; same-host `/c/*` keeps shared folder links on the brand host. Cost: a small router to maintain, a `/app` prefix on web links, and the site and app ship together. Open tickets that read the changed values: C-01 and C-04a (DNS, Supabase URLs, smoke), C-04b and C-04c (API host), C-08a, C-08b, C-08c (store URLs, App Links), L4A-15; D41 and D56 in `docs/plans/README.md`, `docs/plans/contracts.md` and `phase-c-integrate-ship.md` (`<domain>` note), `docs/roadmap.md` |
| 64 | (Amends 62 for the web only.) The web deploy (`web.yml`) may run production-only until real users exist: one GitHub environment `production` with the owner's approval, no staging Worker and no PR previews. The repository variable `WEB_STAGING=on` adds the staging deploy and the previews back, restoring decision 62's chain (staging automatically, then production after approval). `WEB_DEPLOY=on` still gates every Cloudflare call. The website may deploy before the API exists: the marketing site works, and the web app's API calls fail until the API is deployed. The API's own deploy keeps decision 62 unchanged | User (owner), 2026-12-14 | One environment is less to set up and pay for while nobody depends on the site; the approval gate keeps every release the owner's call; one variable brings staging back when it is worth its cost. Cost: a change reaches production untested on a staging copy, so the owner checks the build output and the `check` job's dry run before approving. |
| 65 | Infisical is the single source of truth for hosted secrets and config. Every hosted deploy workflow reads its values from Infisical, and CI authenticates by GitHub OIDC with `Infisical/secrets-action` (`method: oidc`), one machine identity per GitHub environment, each trusting that environment's OIDC subject and allowed to read only its own Infisical environment (and, for the web, only the `/web` folder). GitHub holds only the on/off switches (`WEB_DEPLOY`, `WEB_STAGING`), the environments with their required reviewers, and two non-secret pointers per environment, `INFISICAL_PROJECT_ID` and `INFISICAL_IDENTITY_ID`. No Infisical client secret is stored, and the pointers carry no access by themselves. The web deploy's names in Infisical (`prod`, and `staging` for the optional chain) are `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`, `WEB_HOST`, `API_ORIGIN`, `SUPABASE_URL`, `POSTHOG_HOST`, `SITE_POSTHOG_KEY` and `ANDROID_CERT_SHA256`. The `check` job stays free of Infisical so a pull request validates without secrets. Exception: the SSH deploy key stays a GitHub environment secret as C-04a specifies. Applies decision 62's Infisical rule to the web deploy, which decision 64 left on GitHub environment secrets and variables | User (owner), 2026-12-14 | One place to rotate and audit every secret and host name; a leaked GitHub token or a forked workflow reads nothing, because the OIDC subject binds an identity to this repository and one approved environment; the production approval still gates the login, since GitHub issues the token only after it. Cost: the first deploy depends on Infisical being up, and the identity's subject must be right (a wrong one fails with 403; check the claim after the first run). |
| 66 | (Extends 65.) Infisical is the single source of truth for every secret and deploy config value, not only the hosted deploy's. Environments `dev`, `staging`, `prod`; one folder per provider or consumer in each (`/supabase`, `/ai`, `/billing`, `/telegram`, `/mail`, `/push`, `/analytics`, `/youtube`, `/app`, `/deploy`, `/web`, `/android`, `/stores`, `/ops`, `/prototype`), as kip does; the map is `docs/secrets.md`. CI reads secrets only through GitHub OIDC (one identity per environment, no stored client secret); `secrets.*` in a workflow is allowed only for the exceptions that file lists, enforced by `tooling/secrets/check.ts`. Developers run `infisical run --env=dev --recursive -- <command>` and keep no plaintext `.env` of live values; `.env.example` files stay as placeholder documentation and `deploy/.env` stays for self-hosters without Infisical. Supersedes the exception in 65 that leaves the SSH deploy key in GitHub, and the GitHub-held parts of 62 and 64 (Cloudflare token, Infisical client secret) | User (owner), 2026-12-14 | One place to rotate, audit and revoke; a leaked repo or runner exposes no standing credential; a new contributor needs one login. Cost: Infisical is a dependency of every deploy, so its outage blocks deploys (not the running service), and OIDC identities need one-time setup per environment |
| 67 | (Amends 62 for the first deploy only; 62 stays the target once staging is on.) The first hosted deploy is one production environment on one dedicated VPS: one Kamal destination, one Supabase project and Infisical `prod` as the only hosted environment; no staging yet. Until C-04a builds the pipeline the owner deploys by hand with `kamal deploy`; kamal-proxy still switches containers with no dropped request (decision 39). Dodo stays in `test_mode` and Telegram on the test bot until go-live (C-08d, C-07). Staging returns later behind a repository variable, as decision 64 did for the web: C-04a writes the staging destination and jobs, the variable (`API_STAGING=on`) turns them on, and with it on decision 62's chain applies unchanged (staging automatically, production after approval). The Infisical `staging` environment and the GitHub `staging` environment are created when it is turned on. The VPS is sized from the load test of 2026-12-14: CPU is not the limit for 50 to 200 users, RAM and the fetcher are; with the fetcher off, 2 vCPU / 2 GB holds, with it on, 4 vCPU / 4 GB or 2 vCPU / 8 GB. Hosting is month to month. Not decided: whether the fetcher runs at launch, and the exact plan (open owner choices in `deploy/README.md`). Follow-ups, not built: an explicit database pool size and per-container limits in the destination files | User (owner), 2026-12-14 | Nobody depends on the instance before launch, so a second environment is cost and setup without a user to protect; one environment is the least to run while the owner's approval and Kamal's switch still make each release safe. Cost: a change reaches production without a staging copy, so the owner checks it on the one instance before go-live, and staging must be added before real users depend on it |
| 68 | (Corrects the `Params` part of 57 and the `reqctx` path of 54.) Each service declares its own `Params` (`fx.In`): it embeds the shared `service.Params` (config, logger, pool, analytics) and lists only what that service uses; a constructor that needs the shared `Params` plus one or two things takes them as plain arguments. A service never builds another service: shared ones (`ai`, `search`, the item saver, billing, the Telegram sender) are built once in `app.ServiceModule` and passed in through `domain/ports`. The main constructor of a package is `New`, and fields are full words (`riverClient`, not `rc`). `reqctx` is a file in `internal/types`. A small piece lives in the closest existing file; a file splits when lint says so (500 lines without blanks and comments, 60 lines a function) | User (owner), 2026-12-16 | One shared bag hides what a service uses, makes every process build things it never needs, and puts the queue client in a cycle with the workers. Temporal uses a params struct per component; `billing` already did here. 44% of the server's Go files were under 60 lines, so reading one feature meant opening many. Cost: a short struct per service |
| 69 | (Corrects the wiring part of 57 and the `Params` and `New` parts of 68.) A service package has one service: an exported interface `ItemService` with the methods other code calls, a private struct `itemService` that implements it, and a constructor `NewItemService` that returns the interface. Saving, sending or polling are methods or private helpers of that service, never a second service. A constructor takes `service.Params` (config, logger, pool, analytics) and then each dependency as a plain argument; nothing uses `fx.In`. `cmd/snipple/main.go` lists every constructor by name, and holds `provideHandlers`, `provideRoutes`, `provideWorkers`, `providePeriodic` and `provideBackground`. `domain/ports` holds the narrow interface a peer needs (`ports.ItemService`), and the service's own interface embeds it. Every service inserts jobs through one insert-only River client; only the worker runner holds the client that works them. Job workers stay exported structs, because River calls them. `tooling/go-services/check.go` and the `fx.In` ban in `forbidigo` enforce this | User (owner), 2026-12-16 | One name and one shape per service, so a reader can guess both. The whole wiring is one list in one file. The insert-only client removes the cycle between the worker client and the services its workers use, which is what had forced Telegram and items into several types. Cost: each public method is written twice, in the interface and on the struct |
| 70 | A function that can fail returns a single record as a pointer, so a failure is `return nil, err` (`(*domain.Card, error)`). Lists stay slices of values, and small values (ids, counts, times, two-field results) stay values. A missing record is an error, never `nil, nil` | User (owner), 2026-12-16 | The error path is short, and a caller that ignores the error fails at once instead of using a half-empty record. It is not for memory: a returned pointer usually moves the record to the heap. Cost: a caller must check the error before it uses the record |
| 71 | The user a request or a job acts for travels in the context, not as a parameter. The auth middleware sets it, and a job sets it at the top of `Work` from its arguments (`types.WithUserID(ctx, id)`); code reads it with `types.UserID(ctx)`. To act for another user, pass a context made with `types.WithUserID`. `db.WithUser(ctx, pool, fn)` reads the same value and returns `db.ErrNoUser` before it opens a transaction when there is none, so a forgotten user stops the query instead of running it. `tooling/go-services/check.go` fails a `userID` parameter next to `ctx` | User (owner), 2026-12-16 | Signatures get shorter, and the user the row-level policies see and the user a query names can no longer differ. Cost: the compiler no longer catches a missing user; it shows up as an error when the code runs |
| 72 | (Extends 54 and 69.) Each feature's database access is an interface `Repository` in `internal/domain/<feature>`, with no pgx types. `internal/repository/factory.go` builds them all from one plain `repository.Params`, and `main.go` lists the constructors. Services never import `internal/repository`, `dbgen` or a pool; depguard enforces it. Repositories return finished `ierr` errors for missing rows. sqlc stays. Only list and search conditions are built at runtime: the item filters come from `items.Filter` by one `Conds` function, and paging from decision 77 | User (owner), 2026-12-16 | One place per question, and services can run over in-memory repositories. Cost: one list query is no longer checked by sqlc |
| 73 | (Extends 71.) A repository method opens its own transaction. A service opens one with `WithTx(ctx, fn)` only when several steps must succeed together or a job is inserted with a write. The transaction travels in the context, `db.WithUser` joins it, and returns `db.ErrOtherUser` when the context's user is not the one who opened it. Jobs go in through `ports.JobQueue`, which joins the same way | User (owner), 2026-12-16 | 40 of 68 service transactions wrapped one call. Cost: a step that uses the outer context silently runs in its own transaction |
| 74 | RLS is the only user guard. `api` and `worker` refuse to start when their database role is a superuser, has `bypassrls` or owns the `app` tables. Queries don't repeat `user_id` in a `where`; inserts use `app.current_user_id()`. `pkg/hybridsearch` keeps its owner condition | User (owner), 2026-12-16 | Plans use the same indexes with and without it, and 37 of 117 queries never had it, so it was no second guard. Cost: a missing policy has no partial backup; `TestEveryAppTableHasRLS` fails on one |
| 75 | (Corrects 71, and the helper's name in 73.) `db.WithTx(ctx, pool, fn)` is the only way to open a transaction. It sets `app.user_id` when the context has a user and replaces `db.WithUser` and `db.WithSystem`. There is no `db.ErrNoUser`: the auth middleware and each job's `Work` set the user, and a query that runs without one is refused by the row-level policies, which raise an error | User (owner), 2026-12-16 | One helper instead of three, and the check belongs to the layers that know the user. Cost: a missing user shows up as a Postgres error, not a named Go one |
| 76 | (Extends 69.) Every service method that changes data runs in one order: take the request struct from `internal/api/dto`, call its `Validate()` (defaults first, then checks that need no database), apply the business rules, write, then queue jobs and record analytics. A service never re-declares a request as its own input struct; a private helper exists only when two or more methods share the same steps. A write returns the row it wrote, through `returning`, and nothing reads it back. An id from the path stays a plain `string`. Services may import `internal/api/dto` and nothing else from `internal/api`; domain and repository may not import it (depguard) | User (owner), 2026-12-16 | One flow to learn, one copy of each request, and callers that are not HTTP get the same checks. One query fewer on each write. Cost: a service depends on the API's request types |
| 77 | Every paged list works the same way. Its filter embeds `types.BaseFilter` (limit, cursor or offset, oldest first) and adds only what its table needs. `internal/repository/postgres/listquery` is the only code that writes the active-rows condition, order, limit, cursor and offset for a paged list. It returns a `types.Page` of ids with `NextCursor` and `HasMore`, and a sqlc query reads the rows by id. Cursor is the default; offset is for small lists with page numbers; both together is `bad_request`. `limit` is 30 when unset and at most 500, and the API contract may allow less | User (owner), 2026-12-16 | A new list gets paging and active-rows filtering without writing either, and every client sees one behaviour. Cost: one more query per page, to read the rows by id |
| 78 | (Corrects 76 on path ids.) A service method the API calls takes one input after `ctx`. The handler builds it: a request struct from `internal/api/dto`, with the path id set on its `ID` field (`json:"-"`, so a body can't send one). An operation without a body passes its `dto` input struct as it is. A method that needs one id takes the plain `string`, and a list or search takes its filter struct | User (owner), 2026-12-16 | Two strings side by side are easy to swap, and a new field no longer changes the signature and every caller. Cost: the handler copies the path id into the request |
| 79 | (Corrects the import ban in 72 and the helper in 73.) A service may hold the pool, and uses it only to group steps with `db.WithGroupTx(ctx, pool, fn)`. Its queries still go through repositories. There is no lint ban on database imports in services and no separate transaction interface | User (owner), 2026-12-16 | Services need the pool to open a transaction, and a wrapper around one function only hides it. Cost: review, not lint, keeps queries out of services, and a service test that groups steps needs the local database |
| 80 | (Extends 72 and 77, clarifies 74.) A repository has one `List` and one `Count` for its table, and both take the same filter, so whatever can be listed can be counted. A new case adds a field to the filter, never a second list method. A one-off read is built on top of `List`. `types.BaseFilter` also holds `IDs` (only these, in this order), `All` (no page limit) and `IncludeArchived`; costly columns sit behind a filter field such as `WithItems`. The user is never a parameter: `listquery` reads it from the context and adds `user_id =` to every list and count, and every other query gets it from the context through `db.WithTx` and RLS. Queries that lock rows are not lists and stay their own methods. A generic filter language over any field is not built; it would be its own decision | User (owner), 2026-12-16 | Each new screen or job had added another list query, so the same conditions were written many times. Cost: a filter struct grows with its table, and a simple read takes two queries, ids then rows |
| 81 | (Corrects the field names in 80.) A filter struct has no boolean fields. A choice is a named string type whose empty value is the default: `types.SortOrder`, `types.RecordScope`, `items.OpenState`, `resurface.ReminderState`. Costly columns are asked for in one list, `Expand []types.Expand`, not with a field each, and `Limit: types.NoLimit` reads every row. `tooling/go-services/check.go` fails a `bool` or `*bool` field in a struct whose name ends in `Filter`. The API's own query parameters don't change | User (owner), 2026-12-16 | Booleans pile up as a filter grows, some combinations mean nothing, and a third state needs a second field. With an enum, a new case is a new value. Cost: a mistyped string literal still compiles, so callers use the constants |
| 82 | (Extends 80 and 81.) Every repository has the same six methods for its record: `Create`, `Get`, `List`, `Count`, `Update` and `Delete`. The contract is `types.Repository`, or `types.Reader` when nothing writes the record that way; `listquery.Reader` implements `Get`, `List` and `Count` once, and a table adds its name, its own conditions and the query that loads rows by id. `Update` takes a changes struct whose nil fields stay as they are, and `Delete` is an `Update` that sets `record_status` to `archived`. Another method exists only when the write depends on the row's current value (claim, increment, fill if empty) or touches many rows at once. `types.BaseFilter` holds everything two tables would share: `IDs`, `RecordStatuses` (empty means active), `Statuses`, `From` and `To` (on the sort column), `SortBy` (a column the table allows), `SortOrder`, `Limit`, `Cursor`, `Offset` and `Expand`. It replaces `Records` and `Sort`. Search takes the item list's filter and reads its conditions and `Limit`, not its order or page. A method that returns rows of every user ends in `AllUsers` and reads through a database function, because RLS hides other users' rows from the app's role; each call needs `//lint:all-users <reason>` on the line above, or `tooling/go-services/check.go` fails. A list, count or get without a user in the context is an error, not an empty result | User (owner), 2026-12-16 | Each repository had its own method names and repeated the same id, load and order steps, and nothing marked a read across users. Cost: a changes struct per record, and `Delete` returns no row |
| 83 | (Extends 69.) `cmd/snipple/main.go` builds the server from one flat list, `providers`: every constructor is named there, and no function elsewhere returns a group of them. The only `Module()` functions are the ones the `pkg/` blocks ship. All server modes share the list, because fx builds only what the mode's start function asks for: the fetcher never opens a database. `serverModes` maps each mode to that function (`app.StartAPIServer`, `app.StartWorker`, `fetcher.StartFetcherServer`) and its stop timeout. The usage line and `TestModesResolve` read the same map, so a new mode is covered without editing the test | User (owner), 2026-12-17 | Starting one process went through four layers of helpers in three packages. A long explicit list is easier to read. Cost: `providers` is longer than the 60 lines lint allows a function, so it carries the one exception |
| 84 | (Extends 83, corrects the API part of 54 and 57.) `internal/api/router.go` holds every route the API serves, the JSON operations and the plain ones (`/mcp`, public pages, icons, the job dashboard), each on one line with the method that handles it. `internal/api/v1` is one package with one file and one handler struct per feature: `ItemHandler`, `NewItemHandler(service)`, and a method per operation. `main.go` fills `api.Handlers` in `provideHandlers` and names no route. `api.Merge`, `OperationIDs`, the `<Op>Op()` functions and `provideRoutes` are gone | User (owner), 2026-12-17 | One operation was spelled out in five places, and the plain routes sat in `main.go`. Now adding a route is one line in the router and one method. Cost: an operation with no handler no longer answers 501, it does not compile |
| 85 | (Corrects the feature-flag part of 35.) The server reads no feature flags. `search.default_mode` in config sets the default search mode, the digest weights are constants in the code, and `SNIPPLE_POSTHOG_PERSONAL_API_KEY` is gone. PostHog keeps errors and product events. A client never sends an event for an action the server already counts, so Android drops `import_started`, `share_saved` and `ask_sent` | User (owner), 2026-12-17 | Only two flags were read, and both had a default in config or code. Flags also needed a secret key of their own. Android and the server both sent `import_started`, so each Android import counted twice. Cost: changing the default search mode or the digest weights takes a deploy, and an experiment on part of the users would need flags back |
| 86 | (Supersedes 19 and 41's payments part; corrects 28, 36, 48, 52 and 67 where they name Dodo, paid plans or the paid daily cap.) No payments and no plans for now: `pkg/payments`, the billing service, checkout, portal, webhook, the `plan` field and the upgrade screens are removed. Monthly limits stay, one set for every user, behind their own switch `SNIPPLE_LIMITS` (off by default, on in `config/deploy.yml`) with `SNIPPLE_LIMIT_SAVES`, `SNIPPLE_LIMIT_AUDIO_SECONDS` and `SNIPPLE_LIMIT_ASKS`. The paid daily cap goes. Folder outcomes are free for everyone. The reset on the 1st re-enqueues imports too, because no upgrade is left to release them. The unused columns and tables stay until a later migration, so a rollback still works | User (owner), 2026-12-17 | Nothing is sold before launch, and the code touched the server, three clients and the deploy. Limits used to run only with billing on, so removing billing alone would have let one user spend everyone's daily AI budget. Cost: payments have to be built again from git history, and a hosted user at the limit can only wait for the 1st |
| 87 | (Corrects the Ask part of 17.) Ask uses Haiku 5.5, like understand and rerank, and every Claude call runs at low effort. Ask's output limit goes from 800 to 4,000 tokens, the same as rerank, because thinking counts toward it and an answer cut off at the limit is shown as a failure. `MODEL_ASK` still overrides the model | User (owner), 2026-12-17 | An Ask costs about $0.0015 instead of $0.03, and Ask only reads up to 8 saves that search already found. Cost: the answers have not been compared on real questions, Hindi and Marathi included, so it may write weaker answers than Sonnet 5.5 |
| 88 | (Corrects the mode part of 83.) The config loads first, and everything else is built from it: `main` reads and checks the config, builds the logger, then runs the mode. A plain `switch` picks what each mode starts; there is no map of modes, and one stop timeout covers all of them. An optional part is switched on or off in config, never guessed from whether its key is set: `logging.enabled`, `logging.level` and `posthog.enabled` join `ai.enabled`, `push.mode` and `limits.mode`. A part that is on without its key stops the start and names the variable. A fatal error goes to stderr, so it shows with logging off. `process_started` logs which parts are on | User (owner), 2026-12-17 | The logger was built before the config, so nothing could turn it off or change its level, and an empty key silently meant no analytics. Cost: hosted must set `SNIPPLE_POSTHOG_KEY` before its first deploy. The Telegram bot still turns on with its token |
| 89 | (Corrects the mode parts of 83 and 88.) The server takes no command argument. `main` is `fx.New(options()...).Run()`: one list of constructors that starts with the config and the logger and ends in `fx.Invoke(startServer)`, which switches on `deployment.mode` (`SNIPPLE_DEPLOYMENT_MODE`). `api` and `worker` run one part each; `local`, the default, runs both. Work that is not the server is its own program: `cmd/migrate`, shipped in the server image as `/migrate`; `cmd/openapi`; and `cmd/fetcher`, whose image holds no server binary. `api` and `worker` build the same things and need the same settings, so one check covers both. Only the API waits for the login keys, for 10 seconds, so the worker still starts when Supabase Auth is down | User (owner), 2026-12-17 | One way to start, read top to bottom, and the config decides everything. Cost: the worker also builds the API's handlers, and leaving the mode out runs both parts instead of failing |
| 90 | (Corrects the limits part of 86 and the quota part of 9; replaces D14, D15 and D31 in the plans.) The quota service, the monthly limits and their settings are removed. Limits and usage come back through third-party billing software, not code of our own. The API keeps its `usage`, `limits` and `over_quota` fields, and the `usage` and `usage_daily` tables stay empty, until that work decides their shape. Ticket steps that test or lift the monthly limits (C-02, C-03, C-06b, C-09) are dropped | User (owner), 2026-12-17 | Metering is a solved problem and the product is still in development. Cost: until then one user can use up the daily AI spend cap for everyone |
| 91 | (Corrects the setting names in earlier decisions.) A server setting is `SNIPPLE_<part>_<what>`, and one value has one name. Renamed: `SITE_DOMAIN` to `API_HOST`, `API_ORIGIN` to `API_URL`, `PUBLIC_URL` to `API_URL`, `HTTP_PORT` to `API_PORT`, `MIGRATE_DATABASE_URL` to `DATABASE_MIGRATE_URL`, `APP_RW_PASSWORD` to `DATABASE_APP_RW_PASSWORD`, `AI_GATEWAY_BASE_URL` to `AI_GATEWAY_URL`, `MODEL_*` to `AI_MODEL_*`, `DEFAULT_SEARCH_MODE` to `SEARCH_DEFAULT_MODE`, `OPERATOR_TELEGRAM_CHAT_ID` to `TELEGRAM_OPERATOR_CHAT_ID`, `PUSH=on` to `PUSH_ENABLED=true`, and `FIREBASE_SERVICE_ACCOUNT_JSON` to `FIREBASE_SERVICE_ACCOUNT_BASE64`, the same file in base64. All but the first two carry the `SNIPPLE_` prefix. The old names are not read. The Python prototype's keys and the Infisical folder `/prototype` are dropped | User (owner), 2026-12-17 | The API's address had four names, and `SITE_DOMAIN` was not the site's. Kamal doubles the backslashes in raw JSON, so push could not have worked on hosted. Nothing is deployed, so a rename costs the least now. Cost: values already in Infisical or a local `.env` have to be renamed by hand |
