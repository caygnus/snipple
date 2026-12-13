# Snipple v1 build plans

Tickets for the whole v1 build, from the Go port to launch, in the 2-day shape of `docs/roadmap.md`: Phase A foundation, Phase B seven parallel lanes, Phase C integration and ship. Each plan stands alone: it names its tickets, what each depends on, what can run in parallel, the tests to write first, and a "done when" command.

Spec: `docs/architecture.md` (final), `docs/roadmap.md`, `docs/product.md`, `docs/research/`. Where a plan departs from those, it is listed below under "Decisions taken" or "Architecture updates needed".

**The tickets themselves live in [docs/tickets/](../tickets/README.md)**: one folder per ticket with `spec.md` (what and why) and `plan.md` (build steps and proposed tests), 161 in all (D51, D56). The files below are lane overviews: goal, global constraints, review focus, what the lane needs from others, and the ticket table.

| Plan | Phase | Owner | Ticket prefix |
|---|---|---|---|
| [phase-a-foundation.md](phase-a-foundation.md) | A, hours 0-4 | Phase A owner (+ helpers per its tracks) | `A-` |
| [lane-1-server-core.md](lane-1-server-core.md) | B | Lane 1 | `L1-` |
| [lane-2-fetcher-import.md](lane-2-fetcher-import.md) | B | Lane 2 | `L2-` |
| [lane-3-telegram-legacy.md](lane-3-telegram-legacy.md) | B | Lane 3 | `L3-` |
| [lane-4a-android.md](lane-4a-android.md) | B | Lane 4a (Android, Kotlin + Compose) | `L4A-` |
| [lane-4c-android-features.md](lane-4c-android-features.md) | B | Lane 4c (second Android developer) | `L4C-` |
| [lane-4b-web.md](lane-4b-web.md) | B | Lane 4b (web app, SvelteKit) | `L4B-` |
| [lane-5-extension.md](lane-5-extension.md) | B | Lane 5 | `L5-` |
| [lane-6-find-resurface.md](lane-6-find-resurface.md) | B | Lane 6 | `L6-` |
| [lane-7-billing.md](lane-7-billing.md) | B | Lane 7 (billing, account, export, metadata lookups) | `L7-` |
| [phase-c-integrate-ship.md](phase-c-integrate-ship.md) | C, plus the day-1 checkpoint | Integration owner | `C-` |

The task brief named one `lane-4-app.md`; architecture decision 21 split the app into a native Android app and a SvelteKit web app, built by two lanes, so there are two files. Lane 3 keeps its file name from the task brief; the legacy data import it once held was dropped (D3), and it now carries the Telegram bot and operator alerts.

## How to read a ticket

```
### L1-04: Atomic quota reservation
Depends on: A-GATE, L1-01 · Blocks: L1-07a/b · Parallel with: L1-02, L1-03a/b · Size: 1.5 h · Features: F15
**Files** create / modify / test paths
**Interfaces** Consumes (exact signatures from other tickets) / Produces (what later tickets rely on)
- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (names and assertions)
- [ ] Step 2: run, expect FAIL
- [ ] Step 3: implement (signature, file, pinned values)
- [ ] Step 4: run, expect PASS
**Done when:** a command and its expected output
```

- `A-GATE` is A-14: Phase A merged and tagged `phase-a`. Every Phase B ticket depends on it.
- "Parallel with" names tickets in the same lane that touch different files, so a lane owner running two build sessions can split them.
- Cross-lane dependencies are never code imports: lanes talk through `internal/domain/jobs` job args, `internal/domain/ports` interfaces (with fakes in `portstest`), the database schema, and the Huma contract types (`internal/api`, generated `api/openapi.yaml` and TS client), all frozen in Phase A. Each server lane fills its own `fx.Module`; `cmd/snipple` already lists every module. A cross-lane dependency only matters for end-to-end checks, which run at the C-01 checkpoint or in Phase C.
- No commit steps are written; each ticket branches from `main` and merges back through its own PR after it is green (D57).

## Order of work

```mermaid
graph LR
  A[Phase A, 0-4 h] --> L1[Lane 1 server core]
  A --> L2[Lane 2 fetcher + import]
  A --> L3[Lane 3 Telegram + ops]
  A --> L4[Lane 4a Android app]
  A --> L4W[Lane 4b web app]
  A --> L5[Lane 5 extension]
  A --> L6[Lane 6 find + resurface]
  A --> L7[Lane 7 billing]
  L1 & L2 & L3 & L6 & L7 --> CP[C-01 checkpoint merge, end of day 1]
  CP --> L4b[Lanes 4a, 4b and 5 test against real endpoints, day 2 morning]
  CP --> C[Phase C, day 2 afternoon]
  L4 & L4W & L5 & L4b --> C
  C --> Ship[Hosted instance live, store submissions]
```

- Phase A is the only sequential part. Its own tracks (in its plan) let two or three people overlap.
- All seven lanes start together at A-GATE and never wait on each other's code.
- C-01 (day-1 evening checkpoint, D2) merges whatever lane tickets are green, so the Android app, web app and extension meet real endpoints on day 2 morning.
- Phase C merges the rest, runs every gate test, deploys and submits to stores. Deploy is blocked until the isolation, SSRF, quota and payment webhook tests pass.

Cross-lane end-to-end paths (each lane builds its side against fakes; the path is checked at C-01 or in C-03):

| Path | Lanes | Checked in |
|---|---|---|
| Share a reel → fetch audio and frames → transcribe, understand, embed → searchable | 4a → 1 → 2 → 1 | C-03 |
| Import an export → items searchable from metadata → open one → deepened | 4b → 2 → 1 | C-03 |
| Telegram link → save → "ready" reply with related saves → `/find` | 3 → 1 → 3 | C-01 |
| Free user over quota → `over_quota` → Dodo upgrade → items processed | 1 → 7 → 1 | C-03 |
| Export, then delete the account (web and Android) → data, auth user and Dodo subscription handled | 4b, 4a → 1 → 7 | C-03 |
| claude.ai connector → OAuth consent page → `search_saves` | 4b → 6 → 1 | C-03 |
| Weekly digest → FCM push and Telegram → digest opened logged | 6 → 3, 4a | C-03 |

## Feature coverage

Every v1 row of `docs/product.md` §1, one owning lane each. "Port" rows already work in the Python bot and are rewritten in Go. Ticket ids point into each plan's "Feature coverage" table.

| # | Feature (product.md) | Kind | Owning lane | Plan section |
|---|---|---|---|---|
| F01 | Forward to Telegram | port | 3 | [Lane 3](lane-3-telegram-legacy.md): L3-03a/b, L3-04, L3-05a/b, L3-07a/b, L3-08, L3-10 (link-code UI: L4A-13, L4B-08) |
| F02 | Import from official exports (Instagram, TikTok, YouTube, LinkedIn) | new | 2 | [Lane 2](lane-2-fetcher-import.md): L2-07, L2-08, L2-10, L2-11, L2-14, L2-15; metadata lookups [Lane 7](lane-7-billing.md) L7-12; core format A-08 (upload UI: L4A-12, L4B-07) |
| F03 | Android share-sheet app | new | 4a | [Lane 4a](lane-4a-android.md): L4A-04a–c, L4A-05, L4A-17 |
| F04 | Browser extension | new | 5 | [Lane 5](lane-5-extension.md): L5-01 to L5-07, L5-09, L5-10 |
| F05 | Transcripts, captions, page text, summaries, tags | port | 1 | [Lane 1](lane-1-server-core.md): L1-03a/b, L1-05, L1-06, L1-08a–c (media from L2-03, L2-13a–c) |
| F06 | Indian languages (Hindi, Marathi, …) | new | 1 | [Lane 1](lane-1-server-core.md): L1-08a–c, L1-09, L1-15, L1-14 |
| F07 | On-screen text (OCR) | new | 1 | [Lane 1](lane-1-server-core.md): L1-06, L1-08a–c |
| F08 | Structured info (recipe, place, product, tool) | new | 1 | [Lane 1](lane-1-server-core.md): L1-08a–c |
| F09 | Search by vague memory | port | 1 | [Lane 1](lane-1-server-core.md): L1-15, L1-09; L1-10 rerank in Phase C (UI: L4A-06a/b, L4B-05a/b) |
| F10 | Filters (platform, date, creator) | new | 1 | [Lane 1](lane-1-server-core.md): L1-07a/b, L1-09 (UI: L4A-06a/b, L4B-05a/b) |
| F11 | Ask your saves | new | 6 | [Lane 6](lane-6-find-resurface.md): L6-04 (UI: L4A-08) |
| F12 | Search from Claude/ChatGPT (MCP) | new | 6 | [Lane 6](lane-6-find-resurface.md): L6-05, L6-06, L6-10 if S1 no-go (consent page: L4B-11) |
| F13 | Weekly digest and `/remind <days>` | new | 6 | [Lane 6](lane-6-find-resurface.md): L6-01, L6-07, L6-08, L6-09a–c (`/remind`: L3-06; UI: L4A-10, L4A-11, L4B-08) |
| F14 | Related older saves shown on save | new | 1 | [Lane 1](lane-1-server-core.md): L1-07a/b, L1-09 (shown in L4A-07, L3-08) |
| F15 | Text and transcript survive post deletion | port | 1 | [Lane 1](lane-1-server-core.md): L1-05, L1-08a–c |
| F16 | Export all your data | new | 7 | [Lane 7](lane-7-billing.md): L7-11 (UI: L4A-13, L4B-09) |
| F17 | Public folders | new | 6 | [Lane 6](lane-6-find-resurface.md): L6-02a/b, L6-03 (UI: L4A-09) |

The 13 new features are F02-F04, F06-F08, F10-F14, F16, F17; F01, F05, F09, F15 are ports. Screens for every feature live in Lane 4a (Android, the main client); Lane 4b's web app covers import upload, search, settings, the MCP consent page, export, account deletion and billing (architecture "Web app"); capture is also in Lane 5 (extension). The table names the lane that owns the behaviour.

Not features in product.md but required to ship, also owned once: blocks `pkg/authjwt`, `pkg/media`, the `pkg/sources` core and adapter URL rules (A-06, A-07, A-08), `pkg/ai` (L1-03a/b), `pkg/hybridsearch` (L1-15), `pkg/fetch` (L2-01 to L2-04, L2-12), adapters' export parsers, fetch policies and fetch mappers plus `listPlatforms` (L2-04, L2-08, L2-10, L2-16), metadata sources (L7-12), `pkg/notifications/telegram` (L3-03a/b), `pkg/mcpgw` (L6-05), `pkg/notifications/fcm` (L6-07), `pkg/payments` (L7-02a/b); quotas, spend cap, kill switch and circuit breaker (L1-02, L1-03a/b, L1-04); account deletion (L7-10, was L1-11; UI L4A-13, L4B-10); billing (L7-01 to L7-09; UI L4A-13, L4B-09); Telegram linking (L3-01, L3-02, L3-05a/b); operator alerts (L3-09); PostHog (A-02 `internal/analytics`; L4A-14, L4B-14); soft delete (A-04, A-09, every lane's `TestArchived…`); the MCP consent page (L4B-11); `packages/ui` (L5-11); the marketing site (L4B-16) and CDN hosting of the web app (L4B-17, decision 58); deploy with Kamal, backups, self-host check, benchmark and store submissions (Phase C).

## Roadmap coverage

| Roadmap step | Ticket(s) |
|---|---|
| Phase A: kip toolchain (mise, bun, Turborepo, oxlint/oxfmt), Go module with fx, Viper config, zap, Compose skeleton | A-01, A-02, A-07, A-10 |
| Phase A: Huma operation stubs, `snipple openapi` → `api/openapi.yaml`, TS client | A-03 |
| Phase A: migrations, `app_rw`, RLS, `withUser`, auth middleware; isolation tests | A-04, A-05, A-06, A-09 |
| Phase A: S1 compressed | A-12 |
| Phase A: S3 in the background | A-13 |
| Phase B, each lane's "done when" | L1-14, L2-15, L3-10, L4A-17, L4B-13, L5-10, L6-11, L7-09 |
| Phase C: merge, wire, run every test, deploy gate | C-01, C-02 |
| Phase C: day-1 checkpoint (roadmap "Checkpoint C-01") | C-01 |
| Phase C: deploy with Kamal (kamal-proxy TLS, PostHog, uptime, alerts, nightly `pg_dump`, zero-error deploy under load) | C-04; end-to-end paths C-03 |
| Phase C: self-host check | C-05 |
| Phase C: benchmark | C-06b |
| Phase C: store submissions, Dodo live; Telegram cutover; go-live | C-08a–d; C-07; C-09 |

## Changing a shared file

After A-14, shared files (the list in the Phase A plan, section "Shared files") change only through the integration owner: the lane posts the change (operation, config key, job kind, port method, analytics event) in the team channel; the integration owner edits `main`, runs `bun run gen`, and lanes rebase. Lanes never edit `cmd/snipple/*`, `server/internal/{app,auth,analytics,config,db,errors,reqctx,testdb,testutil,types}`, `server/internal/api/*.go`, `server/internal/domain/{ports,jobs}`, `server/internal/rest/middleware`, the Phase A parts of `server/pkg/{authjwt,media,notify,sources}`, `.github/workflows/*`, or another lane's directory.

## Decisions taken

### By the user (2026-12-13, while planning)

| # | Decision |
|---|---|
| D1 | Tickets live as markdown in `docs/plans/`; after review, one GitHub issue per ticket is created on `omkar273/snipple` with the same ids and dependencies. |
| D2 | A checkpoint merge at the end of day 1 (C-01), so the app and extension lanes test against real endpoints on day 2 morning. |
| D3 | No import of the old bot's data (`data/savebench.db`): there are no users to migrate. |
| D4 | Schema migrations run as a deploy step (`docker compose --profile tools run --rm migrate`), not at app startup; only that one-shot container holds the Postgres owner credentials. |
| D5 | The fetcher image gets a pinned `deno` binary so yt-dlp can extract YouTube reliably. |
| D6 | The optional residential proxy is post-v1. |
| D7 | The Android share sheet sends the shared URL and text only; the phone does not fetch post metadata itself. |
| D8 | Quota hard limits on saves, audio seconds and asks; AI tokens are recorded, not limited (the global daily spend cap still bounds cost). |
| D9 | Models (architecture decision 17): Haiku 5.5 for understand and rerank, Sonnet 5.5 for Ask, all env vars. |
| D11 | Ids were to be UUIDv7 (this still approves `github.com/google/uuid`, for user ids). Decision 55 sets the format: entity ids are `<prefix>_<ulid>` `text` ids (no column default, `types.GenerateUIDWithPrefix(types.Prefix<Kind>)` in Go). Supabase user ids stay uuids. |
| D12 | Telegram: a plain-text note or `/remind` attaches to the newest save from any source (legacy behaviour); the bot works in private chats only. |
| D13 | Public folder pages (`/c/<slug>`) may be indexed by search engines. |
| D14 | The monthly quota reset requeues over-quota live saves only; an upgrade requeues everything, imports included. |
| D15 | Requeued over-quota items are processed from text first; transcript and on-screen text come when the item is opened. |
| D16 | Account deletion deletes data at once and sets the Dodo subscription to cancel at period end (no refund, no further renewal). |
| D17 | With `AI_ENABLED=false`, saves wait as `queued` and retry every 30 minutes. |
| D18 | Export: JSON with items, collections and reminders; CSV with items only. |
| D19 | Weekly digests start once a user has 3 processed saves. |
| D20 | An Ask that falls back to plain results still counts against the month's asks. |
| D21 | Web app: no custom server URL field, no Ask/collections/reminders/digest view, no bulk "transcribe these" (Android has them). |
| D22 | Android: keep OkHttp 4.12.0; supabase-kt uses Ktor's Android engine (its OkHttp engine would pull OkHttp 5). |
| D23 | Android applicationId is `com.caygnus.snipple` (final, reverse of `snipple.caygnus.com`; it can never change once on Play); needed before hour 0 for the Firebase Android app. |
| D24 | Android share sheet saves at once and shows "Saved" for ~2.5 s; notes and collections are added later in the app. |
| D25 | Self-hosters enable Google sign-in on Android by adding the published app's Google client id to their Supabase Google provider (documented in C-05; no code). |
| D26 | Extension sign-in is Google only in v1 (no email). |
| D27 | The API sends CORS headers for extension origins, so the extension needs no host permissions; no extra media-CDN permissions in v1 (the server's fetcher gets audio). |
| D28 | Extension popup previews what it captured, then the user taps Save. |
| D29 | `happy-dom` is allowed as a test-only dependency in `apps/extension`. |
| D30 | Related saves always show the 3 nearest earlier items; no similarity threshold in v1. |
| D31 | Text-only processing of import items does not count against the monthly `saves` quota; opening or "transcribe these" on an import item counts (saves and audio seconds). |
| D32 | YouTube Takeout imports bring in every playlist except "Liked videos", each as a collection. |
| D33 | Nightly backups dump schema `app` plus `auth.users`, so a restore into a fresh project works. |
| D34 | Until Dodo approves the account, hosted runs free-only: limits on, checkout closed, the upgrade button says "Paid plan coming soon" (`BILLING_UPGRADE_ENABLED=false`, served as `upgrade_enabled` in `getConfig`). |
| D37 | Imports restore archived items: an export that contains a post you deleted brings it back, like a manual re-save. |
| D38 | Android bundles the built-in platforms' icons as vector drawables; unknown slugs from `GET /v1/platforms` use a generic icon (no `coil-svg`). The web app and extension use the server's SVGs. |
| D39 | Re-importing restores archived items only; collections and collection links the user deleted stay deleted. |
| D40 | The product is named **Snipple** (user decision, docs/product.md section 7). User-facing names (app, Play listing, extension, web title, Telegram copy, emails, MCP server name) say "Snipple"; internal names use `snipple`: the binary and CLI (`snipple migrate`), `cmd/snipple`, Docker images `ghcr.io/omkar273/snipple-server` and `-fetcher`, the Kamal service, `SNIPPLE_*` env names, `@snipple/*` packages, the `snipple://` deep-link scheme, the `snipple.post.v1` format, the PostHog project. The marketing site is `snipple.caygnus.com`; the web host and API host are config values (`<web-host>`, `<api-host>`), not written in the repo; plans still read it from config as `<domain>` in Kamal and Compose, and no test depends on it. The repo is `github.com/omkar273/snipple` and the Go module path is `github.com/omkar273/snipple/server`. The benchmark keeps its name "savebench" as the `bench/` sub-project. |
| D35 | Code is layered as generic blocks in `server/pkg/` (authjwt, mcpgw, fetch, sources, ai, hybridsearch, notifications, payments, media) plus the domain in `server/internal/`, laid out in layers as Flexprice does (architecture decisions 33 and 54); ownership per package is in the Phase A plan. |
| D36 | Platform-neutral data layer (architecture decision 34): one `SavedPost` format (`snipple.post.v1`), free-text platform slugs, built-in adapters in `pkg/sources/<platform>`, external transformers via `POST /v1/imports` or `/v1/items`, and `GET /v1/platforms` for names and icons. |
| D10 | Stack (architecture decisions 18-22): native Android (Kotlin + Compose, as Runable v3), web app and extension in Svelte (as kip); Huma v2 code-first contract, fx wiring, Viper + validator config, zap logging, mise + bun + Turborepo + oxlint/oxfmt, Infisical; Dodo Payments instead of Stripe; push straight to FCM HTTP v1 with `digest` and `reminders` channels. |

### By the planner (no scope change; say if you disagree)

| # | Decision | Why |
|---|---|---|
| P2 | Cross-user work (import round-robin, digest scheduling, Dodo customer lookup, device token claiming, Telegram chat lookup and code redemption) goes through narrow `SECURITY DEFINER` functions that return ids, never through a privileged connection. | Keeps the one-role, RLS-everywhere rule; each function is tested as unreachable from `anon`. |
| D41 | Android App Links (architecture decision 43) cover only `https://<domain>/app/items/<id>` (the web host, decision 63) → the item screen, so a shared web item link opens the app; everything else on the domain stays in the browser, and push, OAuth and magic links keep `snipple://`. The api serves `/.well-known/assetlinks.json` from `SNIPPLE_ANDROID_PACKAGE_NAME` and `SNIPPLE_ANDROID_CERT_SHA256` (the Play App Signing key, plus the upload key for sideloaded release builds); self-host leaves it empty → 404 and uses `snipple://` only. | L1-11, L4A-03, L4A-15, C-04 |
| D42 | Every table Snipple owns in schema `app` has `metadata jsonb not null default '{}'` (architecture decision 44); River's tables and `app.goose_db_version` are left alone. Core logic never filters, joins or sorts on a metadata key (static gate `TestQueriesNoMetadataPredicates`); a key that becomes queried or required is promoted to a column by a migration. Keys are snake_case, never secrets, listed in `docs/metadata-keys.md` when first used. `items.extra` keeps source/SavedPost platform fields; `metadata` is Snipple's own notes about a row. | A-04, A-09, C-02, L2 `fetch_pacing`, L6 `api_tokens` |
| D43 | `snipple.post.v1` gains `kind`, `subtype`, `text_partial`, `summary`, `language`, `tags` (author hashtags), `author.id`/`avatar_url`, `community`, `site_name`, `edited_at`, `sensitive`, `note`, richer `media[]` (`document` kind; `id`, `alt`, `mime_type`, `width`, `height`, `duration`, `thumbnail_url`; ≤20, display order), `transcript`, `captions[]`, `card`, `quote`, `in_reply_to` (user decision after the platform research). `external_id` is a string in a fixed form per platform; reposts are saved as the original; titles are never synthesised; the user's labels from other apps go to `collections`. Spec and rules: `docs/research/savedpost-shape.md`. | A-03, A-04, A-08; L1-01, L1-05, L1-07a/b, L1-08a–c; L2-01, L2-02, L2-03, L2-06, L2-08, L2-09, L2-11, L2-13a–c and the new L2-16 (adapters' `FetchMapper`); L4A-02, L4A-06a/b, L4A-07; L4B-05a/b, L4B-06; L5-04a–c, L5-05; L6-03, L6-06. L3 sends only the URL, so it is unchanged |
| D44 | Postgres is the only database in v1 (user decision): `jsonb` for flexible fields, pgvector for embeddings, `tsvector` for keyword search, River for jobs, tables for counters and pacing. No Redis, MongoDB, search engine or vector database, because tenant isolation (RLS, same-owner foreign keys, the A-09 gate) exists only inside Postgres and every extra store is another self-host container, backup and credential. Post-v1 triggers: S3-compatible object storage behind `pkg/media` when there is more than one server or the media volume gets too big to back up; an HNSW index in pgvector before any separate vector store if per-user vector search gets slow. | A-04, A-07 `pkg/media`, A-10 |
| D45 | Lane rebalance (user approved): Lane 1 ≈ 23.25 → 19.5 h and Lane 2 ≈ 26 → 20 h (sum of ticket sizes ≈ 20.25 h). Moved, only where the ticket needs nothing but Phase A: account L1-11 → L7-10 and export L1-12 → L7-11 (Lane 7 owns `internal/service/account` and `internal/service/export`; limits come from the new Phase A `cfg.PlanLimits`); YouTube/TikTok/Reddit `MetadataSource` L2-09 → L7-12; fetcher and egress-proxy images L2-05 and the SSRF gate L2-06 → integration owner (second author for a deploy gate); rerank L1-10 → Phase C next to the benchmark (C-06b Step 0). Lane 7 ≈ 15 → 19.25 h. The erased-user job test moved into L1-08a–c. | rebalance |
| D46 | Folders and auto-filing (architecture decision 47): collections are "Folders" in the apps; the understand call files each new save into a folder or creates one (`origin='auto'`, cap 50); schema `collections.origin`, `collection_items.added_by`, `users.auto_file` (A-04, A-03); L1-08a–c +0.5 h, L4A-09 +0.25 h; small notes in L2-11, L6-02a/b, L7-10, L4B-08. | folders |
| D47 | Journeys and page map (`docs/brand/journeys.md`, user approved 2026-12-13): Android home is Find (search-first), tabs Find · Library · You; Welcome, Start and Pin Snipple in first run (L4A-03, L4A-04a–c); Ask is a mode of Find (L4A-08); notification permission after the first save (L4A-11); import waiting state with a 24-hour local reminder (L4A-12); signed-out landing page at the web root (new L4B-15). Lane 4a +1.75 h, Lane 4b +1 h. | journeys |
| D48 | v1 additions from the demand research (user picked all four, architecture decision 48): Clean-up mode (bulk endpoint in L1-07a/b, screen L4C-01), folder outcomes, shopping list and Google Maps route, paid (L6-02a/b, L4C-02), offline share queue and "why I saved this" chips (L4A-04a–c), "Original deleted" badge (L2-13a–c, L4A-07; `items.source_gone_at`). New Lane 4c (second Android developer) takes L4A-06a/b, -08, -09, -10, -13 and the two new screens: Lane 4a ≈ 17.5 h, Lane 4c ≈ 12 h. Server: Lane 1 +0.75 h, Lane 2 +0.25 h, Lane 6 +1 h. | v1 additions |
| D49 | L4B-01 (`packages/ui` components) moves to Lane 5 as L5-11, first on its Track A, to balance the lanes: Lane 4b 21.75 h → 20.25 h (21.25 h with L4B-12), Lane 5 17.75 h → 19 h. Lane 5 owns `packages/ui` until L5-11 merges; then either lane may add a component. The popup imports the real components, so L5-06 drops its local stand-ins. |
| D50 | Brand colour "Marker" (`docs/brand/colour.md`): every client uses its semantic token names, never raw colours (Android `SnippleColors` in L4A-01, web and extension `tokens.css` in L5-11). Seven in-app themes on Android only (L4C-04, +1.75 h to Lane 4c), all free, stored on the device; web and extension ship Marker light and dark. |
| D52 | Type from `docs/brand/type.md` (approved 2026-12-13): Hanken Grotesk for the interface, Noto Sans Devanagari for Devanagari text, Fraunces Italic 500 or Tiro Devanagari Hindi only on the quote card. Android `SnippleTypography` in L4A-01; web and extension `--font-sans` and `--text-*` in L5-11 (no quote fonts there). No size change. |
| D51 | Every ticket moved to its own folder, `docs/tickets/<ID>-<name>/` with `spec.md` and `plan.md` (design: `docs/superpowers/specs/2026-12-13-ticket-folders-design.md`). Tickets over 2.5 h or doing two jobs were split into lettered parts (`L1-08a`–`c`); IDs otherwise unchanged; lane hours unchanged. C-06a was dropped because it repeated L1-10 (Phase C now 15.75 h). Lane files are overviews; `docs/tickets/README.md` is the board, built from the specs' front-matter. |
| D53 | Default theme is now Coral (`docs/brand/colour.md` "Tokens (Coral, the default theme)"), not Marker: L4A-01's `CoralLight`/`CoralDark` and L5-11's `tokens.css` use it; L4C-04 offers eight themes (Coral, Marker, Lamp, Night, Periwinkle, Ink and sage, Clay, Rose). Destructive actions always carry a word and a confirm sheet (architecture decision 50). No size change. |
| D54 | Architecture decision 51 applied to the tickets: web root switches by sign-in (L4B-15, L4B-05b); share copy from `docs/brand/voice.md` with an optional note action (L4A-04a); `listItems` `opened`/`sort`, `ItemCard.opened_at` and reminder ids from `bulkItems` (A-03 +0.25 h, L1-07a +0.25 h); `billing.IsPaid` (L7-03 +0.25 h, used by L6-02b). Plus the fixes the ticket-split agents found (`.scratch/tickets/findings.md`). |
| D55 | Default theme is Marker again (architecture decision 53; supersedes D53's Coral default): L4A-01's `MarkerLight`/`MarkerDark` and L5-11's `tokens.css` use "Tokens (Marker, the default theme)"; L4C-04's eight themes are Marker (default), Coral, Lamp, Night, Periwinkle, Ink and sage, Clay, Rose. No size change. |
| D56 | Architecture decision 58: hosted splits by host. New tickets L4B-16 (marketing site `apps/site`, static Astro on Cloudflare Pages, 3 h, waits for A-01) and L4B-17 (CDN hosting for `apps/web`: `PUBLIC_API_URL`, CORS for the one web origin, `_headers`, forwarding of `/c/*`, `assetlinks.json`, DNS plan, deploy workflow; 2.5 h, waits for A-07b, A-10, L4B-03). Lane 4b 22.75 h → 28.25 h; neither ticket gates L4B-13, and decision 60 removes the embedded bundle, so hosted web depends on L4B-17. Hosts: root and `www` = site, `app.` = web, `api.` = API (`SNIPPLE_PUBLIC_URL`, `SNIPPLE_WEB_APP_URL`; `SITE_DOMAIN` stays self-host Caddy). Retargeted by D59: no Pages projects, one edge Worker (L4B-17). | decision 58 |
| D57 | No lane branches (user decision, 2026-12-14). `phase-a` is tagged on a green `main` (07797cf). Every ticket, in every lane, branches from `main` and merges back through its own reviewed PR; lanes stay a way to split ownership, not branches. Wherever a plan or ticket says "lane branch", read `main`: C-01's checkpoint deploys `main` as staging, C-02 merges nothing and runs the gates on `main`, and A-14's "every lane branch exists" no longer applies. |
| D58 | Images are multi-arch (user decision, 2026-12-14): `snipple-server`, `snipple-fetcher` and `snipple-egress-proxy` publish `linux/amd64` and `linux/arm64` under one tag, so the hosted VPS and self-hosters on ARM (Raspberry Pi, Oracle Ampere, Hetzner CAX) pull the right one without setting an arch. Go stages cross-compile from `$BUILDPLATFORM`; the fetcher's tools are pinned per `TARGETARCH`. Built in L2-05 (Dockerfiles), C-04d (the build and publish job) and C-04a (`builder.arch`). Costs build time only: Actions and public GHCR are free for public repos. |
| D59 | Architecture decision 63 (user decision, 2026-12-14): hosted web is one Cloudflare Worker on `<web-host>`: site at `/`, web app under `/app`, `/c/*` forwarded to the API; the API is `<api-host>`; staging has its own pair of hosts, kept out of the repo. L4B-16 loses its Pages deploy and workflow; L4B-17 becomes the edge Worker (`apps/edge`, `web.yml`, `PUBLIC_BASE_PATH`) and waits for L4B-16; sizes unchanged. Every plan or ticket that says `app.<web-host>`, `snipple-web`, `snipple-site`, or `https://<web-host>` for the API reads the new hosts. |
| P10 | A `SavedPost` `title` from the source is kept; the understand step fills `title` only when it is empty. | Platform titles (YouTube, Reddit) are human titles worth keeping for search; adapters must not emit placeholder titles. |
| P11 | `items.media_hints jsonb` stores the post's `media` hints for the fetcher; `extra` stays adapter-only. | Decision 34 says core never reads inside `extra`, but the fetcher needs the hints. |
| P3 | REST rejects OAuth tokens that carry a `client_id`; `/mcp` accepts only those. | Otherwise a third-party MCP client could call `POST /v1/me/delete`. |
| P8 | Operations are frozen as Huma types plus a `api.Handlers` struct of function fields; each lane supplies its fields through an fx group and `api.Merge` refuses two lanes setting one operation. Unset operations answer 501. | Lanes never edit a shared file to add a handler, and the full spec exists from hour 4. |
| P9 | Error bodies are `{status, code, message, errors}` (Huma's error hook, extending kip's `hideServerErrors`). | Clients branch on `code` (`billing_disabled`, `no_customer`, `not_implemented`). |
| P4 | Data model: added `usage_daily` (paid daily cap) and `telegram_link_codes`; dropped `users.deleted_at` (deletion is a hard delete through the `auth.users` cascade) and `imports.done/failed` (counted from items on read). | Each backs an endpoint or rule the architecture already has. |
| P5 | Job kinds added: `telegram_item_ready`, `digest_tick`, `weekly_digest` per user, `requeue_over_quota`, `ops_alerts`. | Telegram "ready" replies, per-user digest failures isolated, upgrade re-enqueue, and the architecture's alerts job. |
| P6 | `GET /v1/config` (no auth) serves the Supabase URL and anon key, so a self-hosted client needs only the server URL. | Both values are public; one field to type instead of three. |
| P7 | Free/paid limit numbers in config are placeholders (product.md: set later). | Needed to test; changed by env, no code. |

## Architecture updates needed

None. Every decision above is now in `docs/architecture.md` and `docs/roadmap.md` (D2-D8 as decisions 23-29, P2-P9 as decision 30); nothing below needs an architecture change yet.

## Open questions

No decision is waiting on the user. Still open, by design:

1. **Spike results** decide a few names and one branch: S1 (A-12) confirms the Gateway model ids, the embeddings and transcription JSON, the supabase-js OAuth consent method names (L4B-11 keeps them in one file) and **OAuth go / no-go** (no-go runs L6-10 and L4B-12, and claude.ai/ChatGPT move to post-v1); S2 (L4A-05, L5-02) records what each client can capture; S3 (A-13) informs fetch pacing.
2. **Import parser fixtures are hand-made** from the research shapes (no real export was available); C-03 path 2 runs a real Instagram "All time" export.
3. **Library facts to verify on day 1** (each plan marks them): go-telegram/bot option names at v1.31.1, go-sdk stateless MCP mode at v1.9.1, River uniqueness and worker middleware APIs at v0.51.2, WXT 0.21.5 zip/source options, yt-dlp extractor names, smokescreen flags.
4. ~~`docs/product.md` is stale~~ resolved 2026-12-13: its stack and feature list match architecture.md, which it names as the source of truth.
5. ~~Repo rename~~ resolved: repo `omkar273/snipple`, module `github.com/omkar273/snipple/server`, domain `snipple.caygnus.com`, applicationId `com.caygnus.snipple` (D23, D40).
6. ~~Public folder pages host~~ resolved by decision 63: `/c/<slug>` is on `<web-host>`, forwarded by the edge Worker to the API (L4B-17).
7. **Marketing site location** (decision 58): `apps/site` in this repo (default, shares brand tokens and docs) or its own repository.
8. **Status page or outage banner** for when the API is down but the site and app shell are up: not planned in v1; decide before C-09. Related: whether the signed-out web root (L4B-15) shrinks to a sign-in prompt on hosted now that the site owns the landing page.

## Conventions that supersede older ticket wording

Where a ticket or lane plan still reads differently, these win (architecture decisions 54 to 57 and AGENTS.md):

- **Layout:** services in `internal/service/<feature>`, models and repository interfaces in `internal/domain/<feature>/model.go`, repositories in `internal/repository/postgres/<feature>/` with `queries.sql` and `dbgen` beside them, handlers in `internal/api/v1/<feature>`, request and response types in `internal/api/dto`; `Handlers`, `Merge`, `Register` and the `<Op>Op()` functions live in `internal/api`.
- **Ids:** `<prefix>_<ULID>` text from `types.GenerateUIDWithPrefix` only; id columns are `text` with no default; only `users.id` and `devices.id` stay `uuid`.
- **Errors:** `internal/errors` (`ierr`) holds every code; services and repositories return `*ierr.Error`; handlers return it; one middleware renders it. A lane adds a code to the registry, never its own.
- **Wiring:** no `Module()` per lane and no fx groups. A lane adds its constructor to `app.ServiceModule` and its handlers, routes, workers, periodic jobs and background services to `provideHandlers`, `provideRoutes`, `provideWorkers`, `providePeriodic` and `provideBackground` in `internal/app/services.go`. Blocks under `pkg/` keep a `Module()` function.
- **Tests:** a ticket's test list is a proposal, written only when the human asks and justified in the PR. A service test runs the real service over `testutil.Stores`; SQL and RLS behaviour runs on `testdb`; no tests for DTOs, static schema, defaults, tags or constants.
- **Go style:** no comments (a why goes in the commit, PR or docs; a known limit goes in the PR); no `any` as a type; money and exact values are `decimal.Decimal`; prefer `samber/lo` to hand-written loops.
- **Names:** `pkg/notifications` (`notifications.Sender`, `notifications/fcm`, `notifications/telegram`); `domain/ports` returns `items.Card`; `auth.NewVerifier` takes a `domain/auth` Repository and `Forget` is a method on the Verifier.
