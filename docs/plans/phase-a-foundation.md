# Phase A: Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Everything the seven Phase B lanes build against: the kip-style toolchain and repo layout, the frozen API contract as Huma types, every table with real RLS, the `WithUser` helper, auth, job kinds, cross-lane interfaces, an empty `fx.Module` per lane already listed in the binary, Compose, CI, and the S1/S3 spikes.

**Architecture:** One Go module (`server/`), one binary with modes `api | worker | fetcher | migrate | openapi`, wired with `go.uber.org/fx`. Code is layered as in architecture.md "Blocks and layers" (decision 33): generic blocks in `server/pkg/<block>` (`authjwt`, `mcpgw`, `fetch`, `sources`, `ai`, `hybridsearch`, `notify`, `payments`, `media`), the Snipple domain in `server/internal/`, and the platform-neutral `SavedPost` format (decision 34) as the only shape that enters the backend. Phase A writes every shared file: the Huma contract package (`internal/contract`: request/response types and one `huma.Operation` per endpoint, registered with 501 stubs until a lane supplies the handler), `cmd/snipple`, `internal/{app,auth,config,db,jobs,ports,urls,testdb}`, `sqlc.yaml`, migrations `00001-00099`, and an empty `fx.Module` for each lane package, so lanes only fill in their own directories and never edit wiring. Patterns follow the team's kip backend (`/Users/omkar/src-code/kip/backend`: `internal/config`, `cmd/api/main.go`, `internal/api/{router,errors}.go`).

**Tech Stack:** versions as pinned in architecture.md "Tools and packages": Go 1.27.1 (mise), fx v1.24.0, Huma v2.41.0 + humago, Viper v1.21.0 + embedded `config.yaml` + validator v10.30.6, zap v1.28.0, pgx v5.13.0, sqlc v1.31.1, goose v3.30.2, pgvector-go v0.4.1, River v0.51.2, jwx v3.5.1, posthog-go v1.44.1 (errors, product events, flags; architecture decision 35); mise, bun workspaces, Turborepo 2.11.14, oxlint/oxfmt, openapi-typescript + openapi-fetch; Supabase CLI; Docker Compose, Caddy 2, smokescreen; Infisical (hosted secrets).

**Spec:** `docs/architecture.md` (Tenant isolation, Components, Push notifications, Data model, Auth, Deployment, Logging, Tools and packages, decisions 17-20), `docs/roadmap.md` Phase A.

## Global Constraints

- Every table Snipple owns in schema `app`, in Phase A and in every lane migration, has `metadata jsonb not null default '{}'` (architecture decision 44, README D42). River's tables and `app.goose_db_version` are left alone. No query filters, joins or sorts on a `metadata` key (A-09 `TestQueriesNoMetadataPredicates`); a key that must be queried or required becomes a real column through a migration. Keys are snake_case, never secrets, and get a row in `docs/metadata-keys.md` in the same PR that first writes them. `items.extra` stays the home for source/SavedPost platform fields; `metadata` holds Snipple's own notes about the row.
- `<domain>` in this plan is the hosted domain `snipple.caygnus.com` (architecture decision 43: web, API, `/mcp`, public pages, OAuth redirects, App Links). Code and config read it from `SNIPPLE_PUBLIC_URL`; nothing hard-codes it.
- Only the packages in architecture.md "Tools and packages", plus: a pinned `deno` binary in the fetcher image only (user decision, README D5), and `github.com/google/uuid` as the UUID type (user decision D11).
- All app tables in schema `app`; never in `public`. Server connects as `app_rw` (`NOBYPASSRLS`). Never `FORCE ROW LEVEL SECURITY` (the public view relies on the owner bypass).
- Every user-scoped query runs inside `db.WithUser`. Cross-user reads only through `app.public_collection_items` or `SECURITY DEFINER` functions that return ids (README P2).
- Ids are **UUIDv7** (user decision D11): every `id` column defaults to `app.uuid_v7()`; Go code that needs an id before inserting uses `uuid.NewV7()`, never `uuid.New()` (v4). User ids are Supabase's own (`auth.users.id`) and stay as they are. Columns, the API (`format: uuid`) and clients see ordinary UUIDs.
- Database URL is the Supabase **session** pooler or direct connection, never the transaction pooler.
- Embeddings are `vector(1024)`.
- Config: Viper with an embedded `config.yaml` of non-secret defaults; env vars override each key; validator checks at start; errors name the variable, never its value (kip `internal/config`).
- Logging: zap production JSON to stdout, one logger built in `main` and supplied to fx; `snake_case` event names; never log tokens, keys, emails, captions, transcripts, notes, Ask questions or full item URLs (architecture "Logging").
- 5xx response bodies are generic; detail goes to the log under the request's `request_id` (kip `hideServerErrors`).
- Go module path: `github.com/caygnus/snipple/server`.
- Blocks (`pkg/*`) never import `internal/*` or Snipple types, and don't import each other (only `pkg/mcpgw` may import `pkg/authjwt`); `depguard` in `.golangci.yaml` enforces it (A-01). Each block has its own `fx.Module`, README and tests that need no Snipple database. Domain code reaches blocks through `internal/ports` or a thin adapter in its own package.
- Soft delete (architecture decision 37): `items`, `collections`, `collection_items`, `imports`, `reminders` and `devices` have `record_status` (`active` | `archived`). Delete means archive; nothing is purged. Every read query filters `record_status = 'active'` (lists, search, Ask, MCP, digests, related, public pages, export, workers picking work); a query that must see archived rows says so with a `-- reads-archived: <reason>` comment (A-09 checks). Account deletion still erases everything through the auth cascade.
- Core code never branches on a platform name (decision 34): platform-specific behaviour lives in a `pkg/sources/<platform>` adapter or in `items.extra`; core asks the adapter's capabilities (`sources.Info.HasMedia`, `FetchPolicy`).
- After A-14 the files listed under "Shared files" change only through the integration owner.

## Review Focus

1. A query run outside `WithUser` must fail loudly, not return another user's rows: `current_setting('app.user_id')` without `missing_ok` raises; A-05 and A-09 pin it.
2. A table added later by a lane without RLS: A-09's catalog test fails for any `app` table without RLS and a policy (allowlist: `ai_spend`, `payment_events`, `fetch_pacing`, `goose_db_version`).
3. Supabase OAuth tokens (MCP) must not work on the REST API, and app session tokens must not work on `/mcp`: A-06 tests both directions.
4. SECURITY DEFINER functions are callable by PUBLIC by default: A-04 revokes, A-09 tests that `anon` cannot call them through PostgREST.
5. Two lanes supplying a handler for the same operation: `contract.Merge` fails at start naming the operation, and `TestModesResolve` (A-07) catches it in CI.

---

## Dependency graph and parallel tracks

```mermaid
graph LR
  A01[A-01 toolchain + repo skeleton] --> A02[A-02 config, zap, fx modes]
  A01 --> A03[A-03 Huma contract + openapi + TS client]
  A01 --> A08[A-08 pkg/sources core]
  A02 --> A04[A-04 migrations + migrate mode]
  A04 --> A05[A-05 WithUser, sqlc, testdb]
  A05 --> A06[A-06 auth]
  A03 --> A06
  A03 --> A07[A-07 jobs, ports, lane modules, HTTP + worker wiring]
  A05 --> A07
  A06 --> A07
  A06 --> A09[A-09 isolation tests]
  A07 --> A09
  A02 --> A10[A-10 Compose, Dockerfiles, Caddy, Infisical]
  A09 --> A11[A-11 CI]
  A10 --> A11
  S1[A-12 S1 spike] --> A14[A-14 freeze + kickoff]
  A08 --> A14
  A11 --> A14
  S3[A-13 S3 spike, background]
```

| Track | Tickets, in order | Who |
|---|---|---|
| Backend core | A-01 → A-02 → A-04 → A-05 → A-06 → A-07 → A-09 | Phase A owner (critical path, ~3.5 h) |
| Contract | A-03 (after A-01) | second person or a parallel build session |
| Small pieces | A-08 (after A-01; before A-03 freezes `SavedPost`), A-10 (after A-02), A-11 (after A-09 + A-10) | whoever is free |
| Spikes | A-12 S1 from hour 0; A-13 S3 from hour 0, runs into day 1 | one person with the accounts |

The roadmap runs Phase A as one session; the tracks show what can overlap if a second person or build session is free. If one session does it all, use the ticket order A-01 … A-14.

## Block and package ownership

| Package | Kind | Phase A writes | Owner after A-14 |
|---|---|---|---|
| `pkg/authjwt` | block | complete (A-06) | integration owner |
| `pkg/sources` (core: `SavedPost`, `Adapter` and capability interfaces, `Registry`, `Parse`) | block | complete (A-08) | integration owner; Lane 2 adds `postfile.go` (`ParsePostFile` for `snipple.post.v1` JSON/NDJSON), reviewed by the integration owner |
| `pkg/sources/{instagram,tiktok,youtube,linkedin,x,reddit,web}` | block | `Adapter` part: `Info`, `Match`, `Canonical` (A-08) | Lane 2 adds `ExportParser`, `MetadataSource`, `FetchPolicy` |
| `pkg/media` | block | complete: `Store` with `Put`, `Open`, `Delete`, `Sweep` over a directory (A-07) | integration owner |
| `pkg/notify` | block | the `Sender` interface and types only (A-07) | `pkg/notify/fcm`: Lane 6; `pkg/notify/telegram`: Lane 3 |
| `pkg/ai`, `pkg/hybridsearch` | block | empty module skeleton | Lane 1 |
| `pkg/fetch` | block | empty module skeleton | Lane 2 |
| `pkg/mcpgw` | block | empty module skeleton | Lane 6 |
| `pkg/payments` | block | empty module skeleton | Lane 7 |
| `internal/{items,pipeline,search,quota,export,account,ai}` | domain | module skeletons | Lane 1 (`internal/ai` is the domain adapter over `pkg/ai`: spend store on `app.ai_spend`, usage recording, `ports.AI`) |
| `internal/{fetcher,imports}` | domain | module skeletons | Lane 2 |
| `internal/{telegram,ops}` | domain | module skeletons | Lane 3 |
| `internal/{mcp,ask,resurface,collections,public}` | domain | module skeletons | Lane 6 |
| `internal/billing` | domain | module skeleton | Lane 7 |

## Shared files (owned by the integration owner after A-14)

`mise.toml`, root `package.json`, `turbo.json`, `.oxlintrc.json`, `.golangci.yaml`, `api/openapi.yaml` (generated), `server/go.mod`, `server/package.json`, `server/sqlc.yaml`, `server/cmd/snipple/*`, `server/internal/{app,auth,config,contract,db,jobs,ports,testdb}/*`, `server/pkg/{authjwt,media}/*`, `server/pkg/sources/*.go` (core only; adapters' extra files belong to Lane 2), `server/pkg/notify/*.go` (interface only), `api/schemas/saved-post.v1.json` (generated), `server/internal/db/migrations/000*`, `packages/api-client/*` (generated; `packages/ui` belongs to Lane 4b), `deploy/compose.yaml`, `deploy/caddy/Caddyfile`, `deploy/.env.example`, `.github/workflows/*`.

## Item lifecycle contract (Lanes 1, 2, 3, 6, 7 build against this)

**Who sets which status:**

| From → to | Set by | When |
|---|---|---|
| (new) → `queued` | Lane 1 `items` (create/upload/`SaveURL`) or Lane 2 `imports` (`import_file`) | item row inserted |
| `queued` → `fetching` | Lane 2 (`fetch_item` start; `app.next_import_items` for imports) | fetch begins |
| `fetching` → `queued` | Lane 2 | fetch done; `process_item` enqueued in the same transaction |
| `fetching` → `blocked` | Lane 2 | block signature (error kept); if the item has a caption or page text, Lane 2 still enqueues `process_item{Depth:"text"}` and the pipeline leaves the status `blocked` |
| `fetching` → `failed` | Lane 2 | gone, private, unsupported URL, or 3 attempts used |
| any → `queued` (deepen) | Lane 1 `deepen_item` | `ready`, `failed` or `needs_retry` item opened or picked for "transcribe these" |
| `processing` → `queued` | Lane 1 `pipeline` | AI unavailable (spend cap or open circuit): the job snoozes |
| `failed`/`needs_retry`/`blocked` → `queued` (merge) | Lane 2 | a resolved TikTok short link turns out to be an existing item |
| `fetching` → `queued` (text only) | Lane 2 | media too large: metadata kept, `process_item{Depth:"text"}` enqueued |
| `queued` → `processing` → `ready` | Lane 1 `pipeline` | normal path; a `blocked` item is processed (text only) but keeps the status `blocked`, except that a quota refusal sets it to `over_quota` so Lane 7's requeue finds it |
| `processing` → `over_quota` | Lane 1 `pipeline` | `Quota.Reserve` returned false |
| `processing` → `needs_retry` | Lane 1 `pipeline` | refusal (`stop_reason: refusal`, architecture decision 17) |
| `processing` → `failed` | Lane 1 `pipeline` | permanent AI error other than refusal, after River's retries |
| `over_quota` → `queued` | Lane 7 (`requeue_over_quota`) | monthly reset or upgrade; enqueues `process_item` |
| archived → active | Lane 1 `items` | the same URL is saved again: the row is reactivated (`restored: true`), keeping its data; a `ready` item is not reprocessed |
| `failed`/`needs_retry`/`blocked` → `queued` | Lane 1 `items` | the same URL is saved again (legacy bot behaviour); enqueues the first job again |

**Which job comes first** (Lane 1 `items` decides for live saves; every path ends in `process_item`):

| Save | First job | Then |
|---|---|---|
| Upload with audio | `fetch_item{Want:"prepare", Live:true}` | Lane 2 asks the fetcher to normalise `upload-audio` → `audio.m4a` (≤600 s), writes `items.audio_seconds`, enqueues `process_item{Depth:"full"}` |
| Upload with frames only (image posts), or a post with `text` whose adapter reports `Info.HasMedia == false` (articles, text posts) | `process_item{Depth:"full"}` | none. Clients never send frames without audio for a video post: that would skip the fetcher and the transcript (Lane 5 sends `createItem` instead) |
| URL only (app, extension without media, Telegram) | `fetch_item{Want:"media", Live:true}` | Lane 2 fetches metadata, audio and 3 frames, enqueues `process_item{Depth:"full"}` |
| Import item | none at insert; `import_tick` picks it | Lane 2 enqueues `fetch_item{Want:"metadata", Live:false}` (or `process_item{Depth:"text"}` directly when the export already carries a caption), then `process_item{Depth:"text"}` |
| Deepen (open, "transcribe these") | `deepen_item` | Lane 1 enqueues `fetch_item{Want:"media", Live:true}`; Lane 2 enqueues `process_item{Depth:"full"}` |
| Any final status with `source = telegram` | — | whoever sets the final status enqueues `telegram_item_ready` in the same transaction: Lane 2 for `failed` and text-less `blocked`, Lane 1 otherwise; Lane 1 after setting `ready`, `blocked` (processed), `failed`, `over_quota` or `needs_retry` (Lane 3 replies to each, so a Telegram user always hears back) |

**Quota points** (Lane 1): `saves` 1 when an item is processed for the first time (`processed_at` is null), except that text-only processing of an import item is free (user decision D31) and its first deepen (open or "transcribe these") is charged instead; `audio_seconds` before transcription; `asks` per Ask (Lane 6). `ai_tokens` recorded after each call, never limited (README D8).

**Media volume** (`MEDIA_DIR`, shared by api, worker, fetcher; files live for minutes):
- `items/<item_id>/upload-audio` (raw upload, written by the API after sniffing), `items/<item_id>/frame-1.<jpg|png|webp>` … `frame-3` (uploaded or extracted frames), `items/<item_id>/audio.m4a` (prepared audio, written by the fetcher).
- `imports/<import_id>/upload` (export file, written by the API).
- Lane 1's pipeline deletes `items/<item_id>/` when processing ends (any final status). Lane 2's `media_sweep` deletes anything older than 24 h and import uploads of finished imports.

**Fetcher internal API** (Lane 2 owns; only Lane 2's `fetch_item` worker calls it):
- `POST /fetch {url, want: "metadata"|"media", item_id}` → `{final_url, platform, kind: "video"|"image"|"text"|"page", entries: [yt-dlp JSON, display order, ≤20, trimmed], page?: {title, byline, excerpt, site_name, language, image_url, published_at?, modified_at?, text_partial}, duration_seconds, page_text, audio_file, frame_files, blocked, block_reason, error}` (file paths relative to `MEDIA_DIR`). Turning `entries` into `SavedPost` fields is the adapter's `FetchMapper` (A-08, D43), never `pkg/fetch`.
- `POST /caption {url, item_id}` → `{text, error?}`: downloads one caption track (a `captions[]` hint) through the egress proxy and returns WebVTT as plain text; used before paying for transcription (L2-03, L2-13).
- `POST /prepare {item_id}` → `{duration_seconds, truncated}`.
- `POST /resolve {url}` → `{final_url}` (TikTok short links).
- `GET /healthz`.

**Push payload** (Lane 6 sends, Lane 4a receives; architecture "Push notifications"): one FCM HTTP v1 message per device with `notification` `{title, body}`, `android.notification.channel_id` = `digest` or `reminders`, `android.priority` = `high`, and `data` = `{link, notification_id, kind}` where `kind` is `digest` or `reminder`, `link` is `snipple://digest/<digest_id>` or `snipple://item/<item_id>`, and `notification_id` is deterministic for idempotency: `digest:<digest_id>` or `reminder:<reminder_id>`. Digest `day` in `Me.digest` uses 0 = Sunday.

## Migration-number blocks

goose runs with `goose.WithAllowMissing()` so blocks applied out of order still apply.

| Block | Owner |
|---|---|
| 00001-00099 | Phase A |
| 00100-00199 | Lane 1 server core |
| 00200-00299 | Lane 2 fetcher + import |
| 00300-00399 | Lane 3 Telegram + ops alerts |
| 00600-00699 | Lane 6 find + resurface |
| 00700-00799 | Lane 7 billing |
| 00900-00999 | Phase C |

All files live in `server/internal/db/migrations/`. Lanes 4 and 5 have no migrations. A lane migration may add functions, indexes or columns; it must not drop or rename anything another lane reads, and must be additive (C-04 rollback relies on it). A new table must have RLS and a policy, or A-09 fails.

---

### A-01: Toolchain and repo skeleton

Depends on: nothing · Blocks: everything · Parallel with: A-12, A-13 · Size: 45 min

Copy kip's toolchain files and adapt names; don't invent new conventions.

**Files:**
- Create: `mise.toml` (`node = "24"`, `go = "1.27.1"`, `golangci-lint = "2.16.0"`, `infisical = "0.43.138"`, `supabase` pinned, a JDK for Gradle (`java = "temurin-21"` unless Runable v3's Android build says otherwise); bun from `packageManager` via `idiomatic_version_file_enable_tools = ["bun"]`, as kip), root `package.json` (`"packageManager": "bun@<kip's version>"`, workspaces `apps/web`, `apps/extension`, `apps/android` (a `package.json` whose `build`/`check-types`/`test` scripts call `./gradlew`), `packages/*`, `server`; devDependencies `turbo`, `oxlint`, `oxlint-tsgolint`, `oxfmt`, `typescript`; scripts below), `bunfig.toml`, `turbo.json` (tasks `build`, `check-types`, `test`, `dev`, `gen`), `.oxlintrc.json` and `.oxfmtrc` (from kip, Svelte/Drizzle/Hono plugins removed), `server/go.mod` (module `github.com/caygnus/snipple/server`; `tool` directive for `github.com/sqlc-dev/sqlc/cmd/sqlc`), `server/package.json` (scripts `dev`, `check-types` = `go mod tidy -diff && golangci-lint run`, `test` = `go test ./...`, `gen` = `go tool sqlc generate && go run ./cmd/snipple openapi`), `server/turbo.json` (inputs as kip's `backend/turbo.json`), `server/.golangci.yaml` (from kip, plus `depguard` rules: files under `pkg/**` may not import `github.com/caygnus/snipple/server/internal`; `pkg/<x>/...` may not import another block `pkg/<y>/...` (packages inside one block, such as `pkg/notify/fcm` → `pkg/notify` or `pkg/sources/youtube` → `pkg/sources`, are fine), except `pkg/mcpgw` → `pkg/authjwt`; a test file `server/pkg/depguard_test.go` is not needed, CI's lint is the check), `server/cmd/snipple/main.go` (prints usage), `supabase/config.toml` (from `supabase init`), `supabase/signing_keys.json` (from `supabase gen signing-key --algorithm ES256`; local dev key only, committed) with `[auth] signing_keys_path = "./signing_keys.json"`, `packages/ui` (package name `@snipple/ui`; skeleton copied from kip's `packages/ui`: Tailwind 4 styles, `class-variance-authority`, `bits-ui`, an empty `index.ts`; owned by Lane 4b after A-14, consumed by Lane 5), `.gitignore` additions (`node_modules/`, `.turbo/`, `apps/web/build/`, `apps/extension/.output/`, `apps/android/build/`, `apps/android/app/build/`, `apps/android/local.properties`, `deploy/.env`, `.wxt/`, `.svelte-kit/`). `apps/android`, `apps/web` and `apps/extension` themselves are created by their lanes.
- Do not move the Python code yet (C-07 moves it once the benchmark runner no longer imports it).

**Root scripts (exact names; CI and lanes call them):** `gen` (`turbo run gen`: sqlc, `snipple openapi`, then openapi-typescript in `packages/api-client`), `gen:check` (`bun run gen && git diff --exit-code`), `lint` (`oxlint … --max-warnings 0 . && turbo run check-types --filter='!android'`; push CI never runs Gradle, decision 31), `format` / `format:check` (`oxfmt`), `test` (`turbo run test`), `ci` (`bun run format:check && bun run lint && bun run gen:check && TURBO_SCM_BASE=origin/main turbo run check-types test --affected --filter='!android'`), `db:reset` (`supabase db reset && bun run --cwd server migrate:local`), `up` (A-10).

- [ ] **Step 1:** Create the files above; `cd server && go mod tidy`.
- [ ] **Step 2:** `mise install && bun install`.
- [ ] **Step 3:** `supabase start`; `curl -s http://127.0.0.1:54321/auth/v1/.well-known/jwks.json` returns an ES256 key.

**Done when:** `mise install && bun install && turbo run check-types` passes (roadmap) and the JWKS curl shows `"alg":"ES256"`.

---

### A-02: Config, logging, fx modes

Depends on: A-01 · Blocks: A-04, A-10 · Parallel with: A-03, A-08 · Size: 45 min

**Files:**
- Create: `server/internal/config/config.go`, `server/internal/config/config.yaml`, `server/internal/config/config_test.go`, `server/cmd/snipple/main.go` (mode switch, logger, fx run/stop like kip's `cmd/api/main.go`), `server/internal/app/obs.go` (request logging middleware), `server/internal/analytics/{analytics.go,events.go,analytics_test.go}` (PostHog: errors, events, flags), `server/internal/app/health.go`.

**Interfaces:**
- Produces: `config.New() (*config.Configuration, error)` exactly as kip's (embedded `config.yaml` defaults → `bindEnvs` from each leaf's `env` tag → `v.Unmarshal` → `validator` with the env name as field name), plus `(*Configuration).Check(mode string) error` which runs `validate.StructPartial` on the sections each mode needs and the conditional rules below. Errors are `ErrMissingEnv` / `ErrInvalidEnv` joined, naming variables only.
- Sections (`mapstructure` key · env · default in `config.yaml` · rule). Lanes read config only through this struct; a lane needing a new key asks the integration owner (README "Changing a shared file").

| Key | Env | Default | Rule |
|---|---|---|---|
| `server.port` | `HTTP_PORT` | `8080` | 1-65535 |
| `server.public_url` | `PUBLIC_URL` | — | required (api, worker); `url`; no trailing slash; hosted value `https://snipple.caygnus.com` (architecture decision 43), never hard-coded |
| `server.web_app_url` | `WEB_APP_URL` | — | defaults to `public_url` when empty |
| `server.rate_limit_items_per_minute` | `RATE_LIMIT_ITEMS_PER_MINUTE` | `30` | min=1 |
| `database.url` | `DATABASE_URL` | — | required (api, worker); role `app_rw` |
| `database.migrate_url` | `MIGRATE_DATABASE_URL` | — | required (migrate) |
| `database.app_rw_password` | `APP_RW_PASSWORD` | — | required (migrate) |
| `supabase.url` | `SUPABASE_URL` | — | required (api, worker); `url` |
| `supabase.anon_key` | `SUPABASE_ANON_KEY` | — | required (api); public value, served by `getConfig` |
| `supabase.secret_key` | `SUPABASE_SECRET_KEY` | — | required (api); admin API for account deletion |
| `media.dir` | `MEDIA_DIR` | `/media` | |
| `fetcher.url` | `FETCHER_URL` | `http://fetcher:8081` | `url` |
| `fetcher.port` | `FETCHER_PORT` | `8081` | |
| `fetcher.egress_proxy_url` | `EGRESS_PROXY_URL` | `http://egress-proxy:4750` | |
| `ai.enabled` | `AI_ENABLED` | `true` | |
| `ai.gateway_base_url` | `AI_GATEWAY_BASE_URL` | `https://ai-gateway.vercel.sh` | |
| `ai.gateway_api_key` | `AI_GATEWAY_API_KEY` | — | required (api, worker) when `ai.enabled` |
| `ai.daily_budget_usd` | `AI_DAILY_BUDGET_USD` | `5` | gt=0 |
| `ai.models.understand` / `ask` / `rerank` | `MODEL_UNDERSTAND` / `MODEL_ASK` / `MODEL_RERANK` | `claude-haiku-5-5` / `claude-sonnet-5-5` / `claude-haiku-5-5` (decision 17; Gateway id prefix, if any, from S1) | |
| `ai.models.embed` / `transcribe` | `MODEL_EMBED` / `MODEL_TRANSCRIBE` | `voyage/voyage-4` / `openai/gpt-transcribe` (architecture "AI"; S1 confirms) | |
| `search.default_mode` | `DEFAULT_SEARCH_MODE` | `hybrid` | oneof keyword embedding hybrid rerank |
| `billing.mode` | `BILLING` | `off` | oneof on off |
| `billing.dodo.api_key` / `webhook_key` / `product_id` | `DODO_PAYMENTS_API_KEY` / `DODO_PAYMENTS_WEBHOOK_KEY` / `DODO_PRODUCT_ID` | — | required (api, worker) when `BILLING=on` |
| `billing.dodo.environment` | `DODO_PAYMENTS_ENVIRONMENT` | `test_mode` | oneof test_mode live_mode |
| `billing.upgrade_enabled` | `BILLING_UPGRADE_ENABLED` | `true` | with `BILLING=on` and `false`, limits apply but checkout is closed ("Paid plan coming soon", user decision D34) |
| `limits.free.saves` / `audio_seconds` / `asks` | `LIMIT_FREE_SAVES` / `LIMIT_FREE_AUDIO_SECONDS` / `LIMIT_FREE_ASKS` | `100` / `3600` / `30` | min=-1 (`-1` = unlimited); placeholders (README P7) |
| `limits.paid.*` | `LIMIT_PAID_SAVES` / `…_AUDIO_SECONDS` / `…_ASKS` | `2000` / `36000` / `500` | |
| (function) | `cfg.PlanLimits(plan string) (saves, audioSeconds, asks int64)` | | `-1` = unlimited; all `-1` when `BILLING=off`. Used by Lane 1's `quota` and Lane 7's `account` (D45), so limits are computed in one place |
| `limits.paid_daily.*` | `LIMIT_PAID_DAILY_SAVES` / `…_AUDIO_SECONDS` / `…_ASKS` | `300` / `7200` / `100` | |
| `telegram.bot_token` / `bot_username` | `TELEGRAM_BOT_TOKEN` / `TELEGRAM_BOT_USERNAME` | — | empty = bot off |
| `telegram.operator_chat_id` | `OPERATOR_TELEGRAM_CHAT_ID` | `0` | 0 = alerts only logged |
| `youtube.api_key` | `YOUTUBE_API_KEY` | — | empty = YouTube metadata via the fetcher |
| `push.mode` | `PUSH` | `off` | oneof on off (self-host stays off: architecture "Push notifications") |
| `push.firebase_project_id` / `service_account_json` | `FIREBASE_PROJECT_ID` / `FIREBASE_SERVICE_ACCOUNT_JSON` | — | required (worker) when `PUSH=on` |
| `admin.password` | `ADMIN_PASSWORD` | — | secret; empty = `/admin/river/` disabled (Phase C's riverui route uses basic auth `admin` + this password, constant-time compare) |
| `posthog.key` / `host` | `POSTHOG_KEY` / `POSTHOG_HOST` | — / `https://eu.i.posthog.com` | empty key = PostHog off (self-host default); the key is the public project key, also served to clients by `getConfig` |
| `posthog.personal_api_key` | `POSTHOG_PERSONAL_API_KEY` | — | secret; enables local flag evaluation; empty = every flag takes its coded default |
| `posthog.environment` | `POSTHOG_ENVIRONMENT` | `development` | tag on every event and exception |
| `android.package_name` | `ANDROID_PACKAGE_NAME` | `com.caygnus.snipple` | served in `assetlinks.json` |
| `android.cert_sha256` | `ANDROID_CERT_SHA256` | — | comma-separated SHA-256 signing-cert fingerprints (`AA:BB:…`); empty = `/.well-known/assetlinks.json` answers 404 (self-host default) |

Every env name in this table is read with the `SNIPPLE_` prefix (architecture "Naming": `SNIPPLE_PUBLIC_URL`, `SNIPPLE_DATABASE_URL`, …); the `env` tags carry the prefix, the table omits it.

- Helper methods: `BillingEnabled() bool`, `PushEnabled() bool`, `WebAppURL() string`.
- Modes: `snipple api | worker | fetcher | migrate | openapi`. Stop timeout 10 s except worker mode (115 s, see A-07). `main` builds the zap production logger (stdout), calls `run(mode, logger)`, which builds `fx.New(fx.NopLogger, fx.Supply(logger), <mode options>, fx.StopTimeout(10*time.Second))`, starts, waits for a signal, stops; errors via `dig.RootCause` (kip `main.go`). Mode options are assembled in A-07.
- `app.RequestLog(logger *zap.Logger) func(http.Handler) http.Handler`: takes `X-Request-ID` or generates one (16 random bytes, hex), echoes it, logs once at the end `http_request` with `request_id`, `method`, `route` (`r.Pattern`), `status`, `duration_ms`, `user_id` (from context when set). A recover-and-report middleware sends panics and 5xx causes to PostHog exception capture (`analytics.CaptureError`) tagged with `request_id`.
- `internal/analytics` (shared, Phase A): `analytics.New(cfg, pool, logger) *analytics.Client` (no-op when `posthog.key` is empty); `Track(ctx, userID uuid.UUID, event string, props map[string]any)` sends only events listed in `analytics.Events` with only that event's allowed property keys (anything else is dropped and logged `analytics_prop_dropped`), skips users whose `users.share_usage_data` is false (cached 5 min), never sends user content (the allowlist is the guard); `CaptureError(ctx, err error, tags map[string]string)` (no user content; user id only as `distinct_id`); `FlagBool(ctx, key string, userID uuid.UUID, def bool) bool` and `FlagString(…, def string) string` (local evaluation; any PostHog error returns `def`). Flags never gate security, billing, quotas or the AI kill switch.
- `analytics.Events` (frozen; lanes emit these, the owner in brackets): `item_saved` {platform, source} [L1], `item_processed` {status, depth, duration_ms} [L1], `search` {mode, result_count, latency_ms} [L1], `quota_refused` {kind} [L1], `import_started` {platform, format} / `import_finished` {platform, count, failed} [L2], `ask` {result_count, fell_back} [L6], `mcp_tool_called` {tool} [L6], `digest_sent` {item_count, channels} / `digest_opened` {} [L6], `reminder_set` {source} [L6, L3 for `/remind`] / `reminder_sent` {channel} [L6], `plan_changed` {from, to} [L7]. Tests: `TestTrackDropsUnknownProps` (a `caption` prop never reaches the fake PostHog server), `TestTrackRespectsOptOut`, `TestFlagDefaultWhenUnreachable`, `TestOffWhenNoKey`.
- `app.Health`: Huma `GET /healthz` → `200 {"ok":true}` (api); the fetcher serves the same path.

- [ ] **Step 1: Failing tests** in `config_test.go`: `TestDefaultsLoad` (only `DATABASE_URL`, `SUPABASE_*`, `PUBLIC_URL`, `AI_GATEWAY_API_KEY` set → `Check("api")` nil; `Server.Port == 8080`; `BillingEnabled() == false`; `Limits.Free.Saves == 100`); `TestCheckNamesVariable` (no `DATABASE_URL` → error string contains `DATABASE_URL`); `TestBillingOnRequiresDodo` (`BILLING=on` → error contains `DODO_PAYMENTS_API_KEY`); `TestFetcherNeedsNoDatabase` (`Check("fetcher")` nil with no DB env); `TestErrorsNeverContainValues` (set `DODO_PAYMENTS_ENVIRONMENT=nonsense-secret-123` → error mentions the variable, not `nonsense-secret-123`).
- [ ] **Step 2:** `cd server && go test ./internal/config/` → FAIL.
- [ ] **Step 3:** Implement following kip's `config.go`.
- [ ] **Step 4:** PASS. `server/internal/app/obs_test.go` `TestRequestLogFields` (zap `observer` core: one entry `http_request` with `request_id`, `route = "GET /healthz"`, `status = 200`; response header `X-Request-ID` echoed).

**Done when:** `go test ./internal/config/ ./internal/app/` passes.

---

### A-03: Huma contract, `openapi` mode, TS client

Depends on: A-01 · Blocks: A-06, A-07, all lanes · Parallel with: A-02, A-04, A-05, A-08 · Size: 1.5 h

The contract is code-first (architecture decision 18): Go types with Huma schema tags are the source; `api/openapi.yaml` is generated and committed.

**Files:**
- Create: `server/internal/contract/models.go` (shared schemas), `server/internal/contract/ops_<area>.go` (one file per lane area: `ops_items.go`, `ops_imports.go`, `ops_find.go`, `ops_resurface.go`, `ops_telegram.go`, `ops_billing.go`, `ops_account.go`), `server/internal/contract/handlers.go`, `server/internal/contract/errors.go`, `server/internal/contract/contract_test.go`, `server/cmd/snipple/openapi.go`, generated `api/openapi.yaml`, `packages/api-client/package.json` (`@snipple/api-client`, scripts `gen` = `openapi-typescript ../../api/openapi.yaml -o src/schema.d.ts`, `test` = `vitest run`, `check-types` = `tsc --noEmit`), `packages/api-client/src/{schema.d.ts,index.ts,index.test.ts}`.

**Interfaces:**
- Per operation: `contract.<Op>Input`, `contract.<Op>Output` (Huma input/output structs: `path`, `query`, `header` tags, `Body`, `RawBody`), and `contract.<Op>Op huma.Operation` (`OperationID`, `Method`, `Path`, `Summary`, `Tags`, `Security` = `[{"bearer": []}]` except the no-auth operations, `DefaultStatus`, `MaxBodyBytes`: 1 MB default, `uploadItem` 42 MB, `createImport` 100 MB, `dodoWebhook` 64 KB).
- `type contract.Handlers struct` with one function field per operation, field name = operationId in Go case, e.g. `CreateItem func(context.Context, *CreateItemInput) (*CreateItemOutput, error)`.
- `contract.Merge(parts []Handlers) (Handlers, error)`: field-wise; an error naming the operation if two parts set the same field.
- `contract.Register(api huma.API, h Handlers)`: registers every operation; a nil field registers a stub returning `501` with code `not_implemented`.
- `contract.NewAPI(mux *http.ServeMux, logger *zap.Logger) huma.API`: `huma.DefaultConfig("snipple", version)`, docs/spec/schema paths off at runtime, `CreateHooks = nil` (kip `router.go`), the `bearer` security scheme (HTTP bearer, JWT) in `Components.SecuritySchemes`, and the error override below.
- Errors (`errors.go`): override `huma.NewError` / `huma.NewErrorWithContext` (extending kip's `hideServerErrors`) so every error body is `contract.APIError{Status int; Code string; Message string; Errors []*huma.ErrorDetail}` (JSON `status`, `code`, `message`, `errors`); `Code` defaults to the snake-case status text (`not_found`, `unprocessable_entity`, `too_many_requests`); handlers return `contract.Err(status int, code, message string) error` for specific codes; 5xx bodies are `{status, code: "internal_error", message: "internal error"}` and the cause is logged `api_failed` with `request_id` and the error's Go type.
- `snipple openapi` (mode): builds the API with empty `Handlers` (no DB, no config beyond defaults), writes `api.OpenAPI()` as YAML (OpenAPI 3.1) to `../api/openapi.yaml`, plus an `x-raw-routes` extension listing the raw routes below, and writes the `SavedPost` schema alone as JSON Schema (2020-12, `$id` `https://snipple.caygnus.com/schemas/saved-post.v1.json`) to `../api/schemas/saved-post.v1.json`. `contract` reuses `sources.SavedPost` as the request type, so the HTTP contract and the published format can't drift.
- TS (web app and extension): `createApiClient(baseUrl: string, getAccessToken: () => Promise<string | null>)` returning an `openapi-fetch` client with a middleware adding `Authorization: Bearer <token>`; re-exports `components["schemas"]` types.
- Android (Lane 4a) writes its kotlinx.serialization classes by hand against `api/openapi.yaml` (architecture "Android app"); every field name in the spec is `snake_case` JSON so Kotlin `@SerialName` mappings are mechanical.

**Conventions:** base path `/v1`; ids `format: uuid`; times `format: date-time` UTC; keyset pagination `cursor` + `limit` (default 30, max 100) → `next_cursor` (absent at the end); Huma tags carry every limit below (`minLength`, `maxLength`, `maxItems`, `enum`, `minimum`, `maximum`, `format`).

**Schemas** (`?` = optional; enums exact):

```
Platform     = string, pattern ^[a-z0-9][a-z0-9-]{0,39}$ (a free-text slug; unknown slugs accepted; decision 34)
Slug         = string, pattern ^[a-z][a-z0-9_-]{0,29}$ (open; for kind and subtype)
Author       {id? (≤200, the platform's stable account id), name? (≤300), handle? (≤100), url? (≤2048), avatar_url? (≤2048)}
MediaHint    {kind: video|audio|image|document, url (≤2048), id? (≤200), alt? (≤2000), mime_type? (≤100),
              width?, height? (int ≥1), duration? (number ≥0, seconds), thumbnail_url? (≤2048)}
CaptionTrack {url (≤2048), language? (≤35, BCP 47), auto?: bool}
LinkCard     {url (≤2048), title? (≤500), description? (≤2000), image_url? (≤2048)}
PostRef      = SavedPost without quote, in_reply_to, collections, note, saved_at (one level of nesting only)
SavedPost    {url (≤2048), platform?, external_id? (string ≤200), kind?: Slug, subtype?: Slug, title? (≤500),
              text? (≤200000), text_partial?: bool, summary? (≤2000), language? (≤35, BCP 47), tags?: string[] (≤50, each ≤100, no '#'),
              author?: Author, community? (≤200), site_name? (≤200), published_at?, edited_at?, saved_at?,
              sensitive?: bool, note? (≤5000, same as updateItem), collections?: string[] (≤20, each ≤100), media?: MediaHint[] (≤20, display order),
              transcript? (≤200000), captions?: CaptionTrack[] (≤10), card?: LinkCard, quote?: PostRef, in_reply_to?: PostRef,
              extra?: object}          # format snipple.post.v1; Go type sources.SavedPost; also written to api/schemas/saved-post.v1.json
                                       # field meanings and the rules (external_id form per platform, plain text, RFC 3339, no synthesised
                                       # titles, reposts as the original, hints may expire, known kinds, extra key names) are
                                       # docs/research/savedpost-shape.md sections 3-4, copied into the JSON Schema `description`s (README D43)
PlatformInfo {slug, name, icon_url}
ItemStatus   = queued | fetching | processing | ready | failed | needs_retry | over_quota | blocked
ItemSource   = app | extension | telegram | import
Depth        = text | full
SearchMode   = keyword | embedding | hybrid | rerank
ItemCard     {id, url, platform, kind?, author?: Author, saved_at, title?, summary?, tags: string[], thumbnail_url?, sensitive: bool, status, depth, note?}
Structured   {kind: recipe|place|product|tool|other, recipe?: {ingredients: string[], steps: string[]},
              places?: [{name, address?, city?, country?}], products?: [{name, brand?, price?, url?}],
              tools?: [{name, url?}]}
Item         = ItemCard + {canonical_url, source, external_id?, published_at?, extra?: object, summary_original?, key_points: string[],
              language?, content_type?, structured?: Structured, caption?, page_text?, transcript?,
              ocr_text?, error?, opened_at?, created_at, collections: [{id, name}],
              subtype?, source_summary?, source_tags: string[], community?, site_name?, edited_at?, text_partial: bool,
              card?: LinkCard, quote?: PostRef, in_reply_to?: PostRef}   # source fields from the SavedPost (D43); `tags` stays the AI tags
ItemDetail   = Item + {related: ItemCard[]}            # 3 nearest earlier saves; [] until the item has an embedding
CreateItemRequest = SavedPost + {source?: app|extension|telegram (default app), thumbnail_url? (≤2048),
              note? (≤5000), collection_id?: uuid}   # an external transformer can POST a bare SavedPost
CreateItemResponse {item: ItemCard, duplicate: bool, requeued: bool, restored: bool}
Filters      {platforms?: Platform[], author? (matches author name or handle), collection_id?, tag?, from?: date-time, to?: date-time}
SearchResult {item: ItemCard, score: number}
SearchResponse {results: SearchResult[], mode_used: SearchMode, fell_back_to_keyword: bool}
AskRequest   {question (1..500), filters?: Filters}
AskResponse  {answer: string, citations: [{n: int, item: ItemCard}], fallback_results: ItemCard[],
              fell_back: bool, over_quota: bool}
Import       {id, platform: Platform (detected adapter slug, or `snipple` for a SavedPost file), format: string (`<slug>-export` for an official export, or `snipple.post.v1`), filename, status: uploaded|parsing|running|done|failed,
              total: int, searchable: int, waiting: int, failed: int, error?, created_at, finished_at?}
Collection   {id, name (1..100), item_count: int, public_slug?, public_url?, created_at}
Reminder     {id, item: ItemCard, due_at, sent_at?}
Digest       {id, sent_at, items: ItemCard[]}
Usage        {month: string (YYYY-MM), saves, audio_seconds, asks, ai_tokens,
              limits: {saves, audio_seconds, asks}}       # -1 = unlimited
Me           {id, email?, timezone, digest: {enabled: bool, day: 0..6 (0=Sunday), hour: 0..23},
              plan: free|paid, usage: Usage, telegram_linked: bool, share_usage_data: bool}
ServerConfig {supabase_url, supabase_anon_key, web_app_url, billing_enabled: bool, upgrade_enabled: bool, push_enabled: bool,
              telegram_bot_username?, mcp_url, version, posthog_key?, posthog_host?}   # PostHog fields absent when off
TelegramLinkCode {code, deep_link, expires_at}
UrlResponse  {url}
```

**Operations** (operationId · method path · request → response · owning lane):

| operationId | Route | Request → Response | Lane |
|---|---|---|---|
| `getConfig` | GET `/v1/config` (no auth) | → 200 ServerConfig | 1 |
| `listPlatforms` | GET `/v1/platforms` (no auth) | → 200 PlatformInfo[] (every registered adapter, from `sources.Registry`; clients show a generic icon for unknown slugs) | 2 |
| `getMe` | GET `/v1/me` | → 200 Me | 1 |
| `updateMe` | PATCH `/v1/me` | `{timezone? (IANA), digest?: {enabled?, day?, hour?}, share_usage_data?: bool}` → 200 Me; 422 bad timezone | 1 |
| `deleteMe` | POST `/v1/me/delete` | `{confirm: "DELETE"}` → 204; 422 wrong confirm; 502 upstream failed (safe to retry) | 1 |
| `createItem` | POST `/v1/items` | CreateItemRequest → 201 CreateItemResponse (new) / 200 (duplicate); 400 bad URL; 429 | 1 |
| `uploadItem` | POST `/v1/items/upload` | multipart (`huma.MultipartFormFiles`): `meta` (a text form field holding the CreateItemRequest JSON, not a file part), `audio`? (≤25 MB, audio/* or video/mp4), `frames`? (≤3 parts, each ≤5 MB, image/jpeg/png/webp) → 201/200 CreateItemResponse; 413; 415; 429 | 1 |
| `listItems` | GET `/v1/items` | query: `platform` (repeatable), `author`, `collection_id`, `tag`, `from`, `to`, `status` (repeatable), `cursor`, `limit` → 200 `{items: ItemCard[], next_cursor?}` | 1 |
| `getItem` | GET `/v1/items/{id}` | → 200 ItemDetail; 404 | 1 |
| `updateItem` | PATCH `/v1/items/{id}` | `{note: string ≤5000}` → 200 ItemCard | 1 |
| `deleteItem` | DELETE `/v1/items/{id}` | → 204 (archives: `record_status = 'archived'`) | 1 |
| `openItem` | POST `/v1/items/{id}/open` | → 200 `{item: ItemCard, deepening: bool}` (sets `opened_at`; enqueues `deepen_item` when depth=text and the platform has media) | 1 |
| `transcribeItems` | POST `/v1/items/transcribe` | `{item_ids: uuid[] (1..100)}` → 202 `{queued: int, skipped: int}` | 1 |
| `search` | GET `/v1/search` | query: `q` (1..500), `mode`? (default `DEFAULT_SEARCH_MODE`), `limit`? (default 10, max 50), filter params as `listItems` except `status` (search covers every status) → 200 SearchResponse | 1 |
| `exportData` | GET `/v1/export` | query `format=json|csv` → 200 `application/json` or `text/csv` stream (Huma `StreamResponse`) with `Content-Disposition: attachment` | 1 |
| `ask` | POST `/v1/ask` | AskRequest → 200 AskResponse | 6 |
| `createImport` | POST `/v1/imports` | multipart: `file` (≤100 MB; .zip, .json, .ndjson or .csv — any official export a registered `ExportParser` detects, or a `snipple.post.v1` JSON array / NDJSON file; no content-type restriction: the server sniffs bytes, since browsers send CSV as `application/vnd.ms-excel`), `platform`? (a slug; detected when absent) → 202 Import; 413; 415; 422 unrecognised export; 429 `too_many_imports` (3 running per user) | 2 |
| `listImports` | GET `/v1/imports` | → 200 Import[] | 2 |
| `getImport` | GET `/v1/imports/{id}` | → 200 Import (clients poll every 2 s while status is uploaded, parsing or running) | 2 |
| `listCollections` | GET `/v1/collections` | → 200 Collection[] | 6 |
| `createCollection` | POST `/v1/collections` | `{name}` → 201 Collection; 409 name taken | 6 |
| `updateCollection` | PATCH `/v1/collections/{id}` | `{name}` → 200 Collection | 6 |
| `deleteCollection` | DELETE `/v1/collections/{id}` | → 204 (archives: `record_status = 'archived'`) | 6 |
| `addCollectionItems` | POST `/v1/collections/{id}/items` | `{item_ids: uuid[] (1..200)}` → 204 | 6 |
| `removeCollectionItem` | DELETE `/v1/collections/{id}/items/{item_id}` | → 204 (archives: `record_status = 'archived'`) | 6 |
| `publishCollection` | POST `/v1/collections/{id}/publish` | → 200 Collection (slug set) | 6 |
| `unpublishCollection` | DELETE `/v1/collections/{id}/publish` | → 200 Collection | 6 |
| `createReminder` | POST `/v1/reminders` | `{item_id, days?: 1..365, due_at?}` (exactly one) → 201 Reminder | 6 |
| `listReminders` | GET `/v1/reminders` | → 200 Reminder[] (unsent, by due_at) | 6 |
| `deleteReminder` | DELETE `/v1/reminders/{id}` | → 204 (archives: `record_status = 'archived'`) | 6 |
| `getLatestDigest` | GET `/v1/digests/latest` | → 200 Digest; 404 none yet | 6 |
| `markDigestOpened` | POST `/v1/digests/{id}/opened` | → 204 | 6 |
| `registerDevice` | POST `/v1/devices` | `{fcm_token (1..4096)}` → 204 (Android only; the web app has no push in v1) | 6 |
| `unregisterDevice` | DELETE `/v1/devices` | query `fcm_token` → 204 (sign-out; archives the device row, so no push goes to it) | 6 |
| `createTelegramLinkCode` | POST `/v1/telegram/link-code` | → 201 TelegramLinkCode (8 chars `[A-Z2-9]`, 15 min) | 3 |
| `unlinkTelegram` | DELETE `/v1/telegram/link` | → 204 | 3 |
| `createCheckoutSession` | POST `/v1/billing/checkout` | → 200 UrlResponse (Dodo hosted checkout); 404 `billing_disabled`; 409 `upgrade_unavailable` when `BILLING_UPGRADE_ENABLED=false` | 7 |
| `createPortalSession` | POST `/v1/billing/portal` | → 200 UrlResponse (Dodo customer portal); 404 `billing_disabled`; 409 `no_customer` | 7 |
| `dodoWebhook` | POST `/v1/payments/webhook` (no auth) | headers `webhook-id`, `webhook-timestamp`, `webhook-signature`; `RawBody []byte` (≤64 KB) → 200; 400 bad signature or timestamp older than 5 min; 404 when `BILLING=off` | 7 |

**Raw routes** (plain `http.Handler`s on the same mux, contributed by the owning lane's module through the `routes` fx group, A-07; listed in the spec's `x-raw-routes`):

| Route | Lane | Notes |
|---|---|---|
| `GET /healthz` | A | Huma op, no auth, not under `/v1` |
| `GET /platform-icons/{slug}.svg` | 2 | icons embedded in each adapter package; `PlatformInfo.icon_url` points here |
| `GET /c/{slug}` | 6 | server-rendered HTML, no auth, no JS |
| `POST /mcp`, `GET /mcp`, `DELETE /mcp` | 6 | streamable HTTP; MCP-token auth (A-06 `KindMCP`) |
| `GET /.well-known/oauth-protected-resource` (and `…/mcp`) | 6 | no auth |
| `GET /.well-known/assetlinks.json` | 1 | no auth; Android App Links for `/items/*` (D41) |
| `/admin/river/` | Phase C | riverui; Caddy `basic_auth` (a browser dashboard cannot send bearer tokens) |

If S1 rejects the Supabase OAuth server, Lane 6 adds `listTokens` GET `/v1/tokens`, `createToken` POST `/v1/tokens` (`{name}` → 201 `{id, name, token}` shown once), `revokeToken` DELETE `/v1/tokens/{id}` through the contract-change process (Lane 6 fallback ticket).

- [ ] **Step 1: Failing tests** in `contract_test.go`: `TestEveryOperationRegistered` (register with empty `Handlers`; `api.OpenAPI().Paths` contains every route in the table, and the set of operationIds equals `contract.OperationIDs()` (a list kept next to the operations, so Lane 6's conditional token operations extend it in one place) and includes the 39 in the table); `TestSavedPostSchemaWritten` (the file exists and parses as JSON; Huma's own validator (`huma.Validate` with the API's schema registry) accepts `{"url": "https://example.com/a"}` and rejects `{}` and `{"url": "x", "platform": "Not A Slug"}`); `TestStubReturns501` (`humatest`: `GET /v1/items` → 501, body `code = "not_implemented"`); `TestMergeConflictNamesOperation` (two parts both setting `CreateItem` → error contains `createItem`); `TestServerErrorBodyIsGeneric` (a handler returning `errors.New("db password=x")` → 500 body has no `password`, log entry `api_failed` has `request_id`); `TestValidationFromTags` (`POST /v1/items` with a 3000-char `url` → 422).
- [ ] **Step 2:** FAIL. **Step 3:** Write the types, operations, `Handlers`, `Merge`, `Register`, `NewAPI`, error override, `openapi` mode. **Step 4:** PASS.
- [ ] **Step 5:** `bun run gen` writes `api/openapi.yaml` and `packages/api-client/src/schema.d.ts`; write `createApiClient` and its Vitest tests `adds bearer header when a token exists`, `omits header when getter returns null`.

**Folders (D46):** `Collection` gains `origin` (`user` | `auto` | `import`); `ItemDetail.collections` items gain `origin`; `Me` and `updateMe` gain `auto_file: bool`. Apps label collections "Folders"; the API keeps the name `collections`.

**v1 additions (D48, architecture decision 48):**
- `bulkItems` POST `/v1/items/bulk` `{item_ids: uuid[] (1..200), action: archive | restore | remind | move, days?: 1..365 (remind), collection_id?: uuid (move)}` → 200 `{done: int}`. Lane 1. Clean-up mode's undo sends the inverse (`restore` after `archive`; `move` back; deleting the created reminders through `deleteReminder`).
- `getFolderOutcome` GET `/v1/collections/{id}/outcome?kind=shopping_list|map` → 200 `{kind, items: [...], maps_urls: string[]}`; 402 `paid_feature` for a free user when `BILLING=on`. Lane 6.
- `Item` and `ItemCard` gain `source_gone_at?` (the original post was deleted or made private after Snipple saved it).

**Done when:** `bun run gen:check` is clean after a second run; `cd server && go test ./internal/contract/` passes; `bun run --cwd packages/api-client test` passes.

---

### A-04: Migrations and the `migrate` mode

Depends on: A-02 · Blocks: A-05 · Parallel with: A-03, A-08, A-10 · Size: 1 h

**Files:**
- Create: `server/internal/db/migrations/00001_schema_and_role.sql` … `00009_public_view.sql` (below), `server/internal/db/migrate.go`, `server/internal/db/migrate_test.go`, `docs/metadata-keys.md` (a table `key | table | meaning | written by`, empty at first).

**Interfaces:**
- Produces: `db.Migrate(ctx context.Context, ownerURL, appRWPassword string, logger *zap.Logger) error`: `create schema if not exists app`, then goose `Up` over the embedded `migrations/*.sql` (`embed.FS`, `goose.WithAllowMissing()`, version table `app.goose_db_version` via `goose.SetTableName`: in `public` it would be exposed through the Data API with Supabase's default grants), then `rivermigrate` Up with River schema `river`, then `ALTER ROLE app_rw PASSWORD` (built with `format('%L')`, never logged). Idempotent. Logs `migrate_done` with the goose version.
- Mode `migrate`: runs `db.Migrate` and exits 0. A **deploy step, not app startup** (user decision D4): deploy runs `docker compose --profile tools run --rm migrate` before `docker compose up -d`; self-hosters run the same. `api` and `worker` never hold owner credentials. `server/package.json` script `migrate:local` runs it against the local Supabase owner URL `postgresql://postgres:postgres@127.0.0.1:54322/postgres`.

**Migration contents** (every user table has `user_id uuid not null references app.users(id) on delete cascade` unless noted; timestamps are `timestamptz`; **every table below, global ones included, also has `metadata jsonb not null default '{}'`** (decision 44), not repeated in each list).

**Same-owner foreign keys.** Foreign-key checks ignore RLS, so a plain `references app.items(id)` would let user A attach user B's item (whose UUIDv7 id is partly guessable) to A's collection or reminder. Every reference from one user row to another therefore goes through `(id, user_id)`: the parent tables `imports`, `items` and `collections` get `unique (id, user_id)`, and child tables reference `(x_id, user_id)`, so a row can only point at a parent with the same owner. A-09 tests it.

`00001_schema_and_role.sql`
- `create extension if not exists vector with schema extensions;` `create schema app;` `create schema if not exists river;`
- `revoke all on schema app, river from public, anon, authenticated;`
- Role: `DO $$ BEGIN IF NOT EXISTS (select 1 from pg_roles where rolname='app_rw') THEN CREATE ROLE app_rw LOGIN NOBYPASSRLS NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT; END IF; END $$;`
- `grant usage on schema app, river, extensions to app_rw;` `alter default privileges in schema app grant select, insert, update, delete on tables to app_rw;` `alter default privileges in schema river grant all on tables to app_rw;` `alter default privileges in schema river grant all on sequences to app_rw;`
- `create function app.current_user_id() returns uuid language sql stable as $$ select current_setting('app.user_id')::uuid $$;` (no `missing_ok`: outside `WithUser` it raises)
- `create function app.uuid_v7() returns uuid language sql volatile as $$ select encode(set_bit(set_bit(overlay(uuid_send(gen_random_uuid()) placing substring(int8send(floor(extract(epoch from clock_timestamp()) * 1000)::bigint) from 3) from 1 for 6), 52, 1), 53, 1), 'hex')::uuid $$;` (48-bit Unix milliseconds then random bits, version 7; if the Supabase project runs Postgres 18, the body becomes `select uuidv7()` with the same name, so nothing else changes)
- `create function app.tags_text(text[]) returns text language sql immutable as $$ select array_to_string($1, ' ') $$;` (`array_to_string` is not immutable, so a generated column cannot call it directly)

`00002_users.sql`: `app.users`
- `id uuid primary key references auth.users(id) on delete cascade` (deleting the Supabase auth user deletes everything), `email text`, `timezone text not null default 'UTC'`, `digest_enabled boolean not null default true`, `digest_dow smallint not null default 0 check (digest_dow between 0 and 6)`, `digest_hour smallint not null default 9 check (digest_hour between 0 and 23)`, `telegram_chat_id bigint unique`, `plan text not null default 'free' check (plan in ('free','paid'))`, `dodo_customer_id text unique`, `dodo_subscription_id text unique`, `subscription_status text`, `plan_updated_at timestamptz`, `share_usage_data boolean not null default true` (the "Share usage data" switch, decision 35), `created_at timestamptz not null default now()`.
- RLS on; policy `users_self` for all: `using (id = (select app.current_user_id())) with check (id = (select app.current_user_id()))`.
- The architecture's `deleted_at` is dropped: deletion is a hard delete through the auth-user cascade (README P4).

`00003_imports_items.sql`
- `app.imports`: `id uuid pk default app.uuid_v7()`, `user_id`, `platform text not null` (adapter slug, or `snipple` for a SavedPost file; no check: decision 34), `format text not null`, `filename text not null`, `upload_path text`, `status text not null default 'uploaded' check (status in ('uploaded','parsing','running','done','failed'))`, `total int not null default 0`, `record_status text not null default 'active' check (record_status in ('active','archived'))`, `error text`, `created_at`, `finished_at`. Progress counts are computed from items on read, so the architecture's `done`/`failed` counters are not stored (README P4).
- `app.items`: `id uuid pk default app.uuid_v7()`, `user_id`, `import_id uuid`, `foreign key (import_id, user_id) references app.imports(id, user_id) on delete set null (import_id)`, `url text not null`, `canonical_url text not null`, `platform text not null check (platform ~ '^[a-z0-9][a-z0-9-]{0,39}$')` (free-text slug, no enum: decision 34), `external_id text`, `source text not null check (source in ('app','extension','telegram','import'))`, `author_name text`, `author_handle text`, `author_url text`, `author_ext_id text`, `author_avatar_url text`, `kind text`, `subtype text`, `community text`, `site_name text`, `source_summary text`, `source_tags text[] not null default '{}'`, `sensitive boolean not null default false`, `text_partial boolean not null default false`, `caption_hints jsonb`, `relations jsonb` (`{card?, quote?, in_reply_to?}`, display only), `published_at`, `edited_at`, `saved_at timestamptz not null default now()`, `extra jsonb` (adapter-specific fields; core never reads inside it), `media_hints jsonb` (the post's `media` hints for the fetcher; README P11), `title text`, `summary text`, `summary_original text`, `key_points jsonb not null default '[]'`, `tags text[] not null default '{}'`, `language text`, `content_type text`, `structured jsonb`, `caption text`, `page_text text`, `transcript text`, `ocr_text text`, `note text`, `thumbnail_url text`, `audio_seconds int`, `depth text not null default 'text' check (depth in ('text','full'))`, `status text not null default 'queued' check (… ItemStatus enum …)`, `error text`, `opened_at`, `processed_at`, `record_status text not null default 'active' check (record_status in ('active','archived'))`, `created_at timestamptz not null default now()`, `updated_at timestamptz not null default now()`.
- `search_tsv tsvector generated always as (setweight(to_tsvector('simple', coalesce(title,'')), 'A') || setweight(to_tsvector('simple', coalesce(summary,'') || ' ' || coalesce(summary_original,'') || ' ' || app.tags_text(tags) || ' ' || app.tags_text(source_tags) || ' ' || coalesce(author_name,'') || ' ' || coalesce(author_handle,'') || ' ' || coalesce(community,'') || ' ' || coalesce(site_name,'')), 'B') || setweight(to_tsvector('simple', left(coalesce(source_summary,'') || ' ' || coalesce(caption,'') || ' ' || coalesce(note,'') || ' ' || coalesce(ocr_text,'') || ' ' || coalesce(transcript,'') || ' ' || coalesce(page_text,''), 200000)), 'C')) stored`
- Constraints and indexes: `unique (id, user_id)` (on `imports` too); `unique (user_id, canonical_url)` (full, not partial: re-saving an archived URL reactivates that row); partial indexes `where record_status = 'active'`: `(user_id, saved_at desc, id desc)`, `(user_id, status)`, `(user_id, platform)`, `gin (search_tsv)`; `(import_id) where import_id is not null`.
- `SavedPost` → columns: `url`, `platform`, `external_id`, `kind`, `subtype`, `title`, `text` → `caption`, `text_partial`, `summary` → `source_summary`, `language` (the pipeline fills it only when empty), `tags` → `source_tags`, `author.{name,handle,url}` → `author_*`, `author.id` → `author_ext_id`, `author.avatar_url` → `author_avatar_url`, `community`, `site_name`, `published_at`, `edited_at`, `saved_at` (missing → receive time), `sensitive`, `note` (a `SaveRequest.Note` wins), `media` → `media_hints`, `transcript` (present → the pipeline skips transcription and charges no audio quota), `captions` → `caption_hints`, `card`/`quote`/`in_reply_to` → `relations`, `extra`; `collections` → `collections` + `collection_items` rows. `page_text` is filled only by the fetcher (readability). The pipeline keeps a source `title` and fills `title` only when it is empty (README P10).
- `app.item_embeddings`: `item_id uuid primary key`, `user_id`, `foreign key (item_id, user_id) references app.items(id, user_id) on delete cascade`, `model text not null`, `embedding extensions.vector(1024) not null`, `created_at`; index `(user_id)`. No ANN index (architecture decision 8).
- RLS on all three; policy `<table>_owner` for all: `using (user_id = (select app.current_user_id())) with check (same)`.

`00004_collections.sql`
- `app.collections`: `id uuid pk default app.uuid_v7()`, `user_id`, `name text not null check (length(name) between 1 and 100)`, `public_slug text unique`, `published_at`, `record_status text not null default 'active' check (record_status in ('active','archived'))`, `created_at`; `unique (user_id, name) where record_status = 'active'` (a partial unique index, so an archived collection's name can be reused); `unique (id, user_id)`.
- `app.collection_items`: `collection_id uuid`, `item_id uuid`, `user_id`, `foreign key (collection_id, user_id) references app.collections(id, user_id) on delete cascade`, `foreign key (item_id, user_id) references app.items(id, user_id) on delete cascade`, `added_at timestamptz not null default now()`, `record_status text not null default 'active' check (record_status in ('active','archived'))` (re-adding an archived link reactivates it), `primary key (collection_id, item_id)`; index `(item_id)`.
- RLS + owner policies.

`00005_usage_and_spend.sql`
- `app.usage`: `user_id`, `month date not null` (first day of the UTC month), `saves int not null default 0`, `audio_seconds int not null default 0`, `ai_tokens bigint not null default 0`, `asks int not null default 0`, `primary key (user_id, month)`.
- `app.usage_daily`: same counters keyed `(user_id, day date)` for the paid daily cap (README P4).
- `app.ai_spend`: `day date primary key`, `usd_micros bigint not null default 0`. Global, no `user_id`, no RLS; `grant select, insert, update on app.ai_spend to app_rw`.
- RLS + owner policies on `usage`, `usage_daily`.

`00006_resurface.sql`
- `app.reminders`: `id uuid pk default app.uuid_v7()`, `user_id`, `item_id uuid not null`, `foreign key (item_id, user_id) references app.items(id, user_id) on delete cascade`, `due_at timestamptz not null`, `sent_at`, `record_status text not null default 'active' check (record_status in ('active','archived'))`, `created_at`; index `(user_id, due_at) where sent_at is null and record_status = 'active'`.
- `app.digest_events`: `id uuid pk default app.uuid_v7()`, `user_id`, `sent_at timestamptz not null default now()`, `opened_at`, `item_ids uuid[] not null`, `channels text[] not null default '{}'`; index `(user_id, sent_at desc)`.
- `app.devices` (architecture data model): `id uuid pk default app.uuid_v7()`, `user_id`, `fcm_token text not null unique` (full: re-registering an archived token reactivates the row), `record_status text not null default 'active' check (record_status in ('active','archived'))`, `created_at timestamptz not null default now()`, `last_seen_at timestamptz not null default now()`. Because the token is unique across users (a phone that changes accounts keeps its token), registering moves the row through a Lane 6 SECURITY DEFINER function.
- RLS + owner policies.

`00007_telegram.sql`
- `app.telegram_link_codes`: `code text primary key`, `user_id`, `expires_at timestamptz not null`, `created_at`. RLS + owner policy. (Redemption crosses users; Lane 3 adds `app.redeem_telegram_link_code` in its block.)

`00008_payments.sql`
- `app.payment_events` (architecture data model): `webhook_id text primary key`, `type text not null`, `received_at timestamptz not null default now()`. Global, no RLS; `grant select, insert on app.payment_events to app_rw`.

`00009_public_view.sql`
- `create view app.public_collection_items with (security_invoker = false) as select c.public_slug as slug, c.name as collection_name, i.title, i.summary, i.note, i.url, ci.added_at from app.collections c left join app.collection_items ci on ci.collection_id = c.id and ci.record_status = 'active' left join app.items i on i.id = ci.item_id and i.record_status = 'active' where c.public_slug is not null and c.record_status = 'active';` (left joins so a published empty collection still has one row, with null item columns, and renders as empty instead of 404)
- `grant select on app.public_collection_items to app_rw;` The view runs as its owner (the migration role, a table owner without FORCE RLS), which is how it reads across users; it exposes only these seven columns.

**Rule for SECURITY DEFINER functions (all lanes):** `language sql` or `plpgsql`, `security definer`, `set search_path = app, pg_temp`, returns ids or the minimum columns, then `revoke execute on function … from public, anon, authenticated; grant execute on function … to app_rw;`.

- [ ] **Step 1: Failing tests** `TestUUIDv7Default` (insert two items 2 ms apart as owner; both ids have version nibble 7 (`substring(id::text, 15, 1) = '7'`) and the second sorts after the first); `TestMigrateIdempotent`: `db.Migrate` twice on the local Supabase → both nil; `select rolbypassrls from pg_roles where rolname='app_rw'` = false; every name in `db.PhaseATables` (the 14 app tables plus `goose_db_version`) exists in schema `app` (lanes may add tables, so the test checks names, not a count); `select count(*) from pg_tables where schemaname='public' and tablename like 'goose%'` = 0.
- [ ] **Step 2:** FAIL. **Step 3:** Write the nine migrations (`-- +goose Up` / `-- +goose Down`) and `db.Migrate`. **Step 4:** PASS.

**Folders and auto-filing (D46, architecture decision 47):** `app.collections` gains `origin text not null default 'user' check (origin in ('user','auto','import'))`; `app.collection_items` gains `added_by text not null default 'user' check (added_by in ('user','auto','import'))`; `app.users` gains `auto_file boolean not null default true`. The existing partial unique index on active collection names is on `(user_id, lower(name))`, so two saves creating the same new folder at once upsert into one.

**v1 additions (D48, architecture decision 48):** `app.items` gains `source_gone_at timestamptz` (set by Lane 2's fetcher when a later fetch of an item that already has content returns `gone`).

**Done when:** `bun run db:reset` succeeds twice in a row and `psql "postgresql://app_rw:$APP_RW_PASSWORD@127.0.0.1:54322/postgres" -c "select count(*) from app.items"` fails with `unrecognized configuration parameter "app.user_id"` (RLS is live and fails closed).

---

### A-05: `WithUser`, sqlc layout, test harness

Depends on: A-04 · Blocks: A-06, A-07, A-09, all lanes · Parallel with: A-03, A-08, A-10 · Size: 45 min

**Files:**
- Create: `server/internal/db/db.go`, `server/internal/db/db_test.go`, `server/sqlc.yaml`, `server/internal/testdb/testdb.go`, and for each lane package an initial `queries.sql` with one placeholder query (`-- name: Ping :one` / `select 1;`) so sqlc generates every package from day one: `internal/{items,pipeline,search,quota,export,account,ai,fetcher,imports,telegram,ops,mcp,ask,resurface,collections,public,billing}/queries.sql` → `internal/<pkg>/dbgen/` (package `dbgen`).

**Interfaces:**
- `db.Open(ctx context.Context, url string) (*pgxpool.Pool, error)` (registers pgvector types with `pgxvec.RegisterTypes` in `AfterConnect`). Provided to fx by `app.CoreModule` with a lifecycle hook closing the pool.
- `db.WithUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(tx pgx.Tx) error) error`: begin, `select set_config('app.user_id', $1, true)`, `fn(tx)`, commit; rollback on error or panic (re-panic after rollback).
- `db.WithSystem(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error`: a transaction with no user set, for global tables (`ai_spend`, `payment_events`), River inserts outside a user, and SECURITY DEFINER functions only.
- `testdb.New(t *testing.T) *testdb.Env` with `Env.Pool` (app_rw), `Env.Owner` (owner pool, fixtures only), `Env.NewUser(t) testdb.User` where `User{ID uuid.UUID; Email, AccessToken string}` (creates the auth user via the local admin API `POST /auth/v1/admin/users` with `email_confirm: true` and a random password, signs in with `POST /auth/v1/token?grant_type=password`, inserts `app.users` through `WithUser`). Reads the local URL and service key from `supabase status -o env`. Skips with a clear message when the local Supabase isn't running, except when `CI=true` (then it fails).
- `sqlc.yaml`: version 2, one `sql:` entry per lane package (`engine: postgresql`, `schema: internal/db/migrations`, `queries: internal/<pkg>/queries.sql`, `gen.go: {package: dbgen, out: internal/<pkg>/dbgen, sql_package: pgx/v5, emit_json_tags: true, overrides: [{db_type: uuid, go_type: github.com/google/uuid.UUID}, {db_type: uuid, nullable: true, go_type: {import: github.com/google/uuid, type: NullUUID}}, {db_type: extensions.vector, go_type: github.com/pgvector/pgvector-go.Vector}]}`).

- [ ] **Step 1: Failing tests** in `db_test.go`: `TestWithUserSetsSetting` (inside `WithUser(u1)`, `select app.current_user_id()` = u1); `TestWithUserIsTransactionScoped` (after `WithUser` returns, `select current_setting('app.user_id', true)` on the pool returns `""` or NULL); `TestWithUserRollsBackOnError` (insert an item then return an error → item absent); `TestOutsideWithUserFails` (bare `select * from app.items` on the app_rw pool → error contains `app.user_id`).
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [ ] **Step 5:** `bun run gen` generates all 17 `dbgen` packages.

**Done when:** `cd server && go test ./internal/db/` passes and `ls internal/*/dbgen/querier.go | wc -l` = 17.

---

### A-06: Auth

Depends on: A-03, A-05 · Blocks: A-07, A-09 · Parallel with: A-08, A-10 · Size: 45 min

**Files:** Create `server/pkg/authjwt/{authjwt.go,module.go,README.md,authjwt_test.go}` (the generic block) and `server/internal/auth/{auth.go,huma.go,auth_test.go}` (Snipple's use of it).

**Interfaces (block, `pkg/authjwt`, knows nothing about Snipple):**
- `authjwt.Config{Issuer, JWKSURL string; Audiences []string; Refresh time.Duration}`; `authjwt.New(ctx context.Context, cfg authjwt.Config) (*authjwt.Verifier, error)` (jwx `jwk.Cache`).
- `(*Verifier).Verify(ctx context.Context, token string) (authjwt.Claims, error)` with `Claims{Subject, Issuer string; Audience []string; ClientID, Role, Email string; Expiry time.Time; Raw map[string]any}`; checks signature, `exp`, `iss`, audience. Tests sign tokens with a key generated in the test and serve a JWKS from `httptest` (no Supabase needed).
- `authjwt.Module` (fx) provides `*Verifier` from an `authjwt.Config` supplied by the caller.

**Interfaces (domain, `internal/auth`):**
- `auth.NewVerifier(lc fx.Lifecycle, cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) (*auth.Verifier, error)`: wraps `authjwt.Verifier` with Issuer `<SUPABASE_URL>/auth/v1`, JWKS `<SUPABASE_URL>/auth/v1/.well-known/jwks.json`, audience `authenticated`, refresh 15 min.
- `type auth.Kind int`: `auth.KindApp` (app, extension, web sessions), `auth.KindMCP` (OAuth access tokens).
- `(*Verifier).Verify(ctx context.Context, bearer string, kind Kind) (uuid.UUID, error)`: `authjwt.Verify`, then `role == authenticated` and `sub` is a UUID. `KindApp` rejects tokens carrying a client-id claim; `KindMCP` requires it (constant `auth.ClientIDClaim = "client_id"`, confirmed or corrected by S1). On success calls `EnsureUser` once per user per process (`sync.Map`): `insert into app.users (id, email) values ($1, $2) on conflict (id) do nothing` inside `WithUser`.
- `auth.HumaMiddleware(api huma.API, v *Verifier) func(huma.Context, func(huma.Context))`: applies to operations whose `Security` names `bearer`; on success sets the user id on the context (`huma.WithValue`); on failure `huma.WriteErr(api, ctx, 401, …)` with code `unauthorized`.
- `(*Verifier).HTTPMiddleware(kind Kind, next http.Handler) http.Handler` for raw routes; for `KindMCP` a 401 carries `WWW-Authenticate: Bearer resource_metadata="<PUBLIC_URL>/.well-known/oauth-protected-resource"`.
- Deleted accounts: a token stays valid until it expires, but its user is gone. `EnsureUser` maps a foreign-key violation (no `auth.users` row) to 401 `account_deleted`, and `auth.Forget(userID uuid.UUID)` drops the user from the per-process cache (Lane 1's `deleteMe` calls it; there is one API instance, so that cache is the only one).
- `auth.UserID(ctx context.Context) uuid.UUID` (panics if absent: only behind the middleware), `auth.ClientID(ctx) string`, `auth.WithUserID(ctx, id) context.Context` (tests, workers).

- [ ] **Step 1: Failing tests** (local Supabase, `testdb.NewUser`): `TestValidSessionToken` (Huma op behind `bearer` sees `UserID == user.ID`; `app.users` row exists); `TestExpiredToken` (signed with the private key in `supabase/signing_keys.json`, `exp` in the past → 401); `TestWrongIssuer` → 401; `TestAnonKeyRejected` (anon key, role `anon` → 401); `TestAppRejectsClientIDToken` (locally signed token with `client_id` → 401 on an app operation); `TestMCPRequiresClientID` (session token on `HTTPMiddleware(KindMCP)` → 401 with the `WWW-Authenticate` header); `TestNoAuthOperationOpen` (`GET /v1/config` without a token reaches the handler); `TestDeletedUserGets401` (delete the auth user via the admin API, call `auth.Forget`, the old token → 401 `account_deleted`).
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `go test ./pkg/authjwt/ ./internal/auth/` passes.

---

### A-07: Job kinds, ports, lane modules, HTTP and worker wiring

Depends on: A-03, A-05, A-06 · Blocks: A-09, all lanes · Parallel with: A-08, A-10 · Size: 1.25 h

**Files:**
- Create: `server/pkg/media/{media.go,module.go,README.md,media_test.go}`, `server/pkg/notify/{notify.go,README.md}`, empty block skeletons (`module.go` + `README.md` stating the interface from architecture.md "Blocks and layers") for `server/pkg/{ai,hybridsearch,fetch,mcpgw,payments}`, `server/internal/jobs/jobs.go`, `server/internal/jobs/middleware.go`, `server/internal/ports/ports.go`, `server/internal/ports/portstest/fakes.go`, `server/internal/ports/portstest/fakes_test.go`, `server/internal/app/modules.go` (CoreModule, HTTPModule, WorkerModule, fx group types), `server/cmd/snipple/modes.go`, `server/cmd/snipple/modes_test.go`, and for each lane package a `module.go` skeleton (list below).

**`internal/jobs`** (River `JobArgs`; every lane enqueues through these types and never imports another lane's package):

| Type | `Kind()` | Fields | Queue / priority | Worker owner |
|---|---|---|---|---|
| `ProcessItem` | `process_item` | `UserID, ItemID uuid.UUID; Depth string` (`text`/`full`); `Live bool` | `live` p1 when `Live`, else `bulk` p3 (imports, requeues) | Lane 1 |
| `FetchItem` | `fetch_item` | `UserID uuid.UUID; ItemIDs []uuid.UUID` (1, or ≤50 YouTube ids of one user); `Want string` (`metadata`/`media`/`prepare`); `Live bool` | `fetch`; p1 when `Live`, else p3 | Lane 2 |
| `ImportFile` | `import_file` | `UserID, ImportID uuid.UUID` | `bulk` | Lane 2 |
| `ImportTick` | `import_tick` | none; periodic 30 s | `periodic` | Lane 2 |
| `DeepenItem` | `deepen_item` | `UserID, ItemID uuid.UUID` | `live` p2 | Lane 1 |
| `Reembed` | `reembed` | `UserID uuid.UUID; ItemIDs []uuid.UUID` (empty = all the user's items) | `bulk` | Lane 1 |
| `MediaSweep` | `media_sweep` | none; periodic 1 h | `periodic` | Lane 2 |
| `TelegramItemReady` | `telegram_item_ready` | `UserID, ItemID uuid.UUID` | `live` p1 | Lane 3 |
| `OpsAlerts` | `ops_alerts` | none; periodic 5 min | `periodic` | Lane 3 |
| `DigestTick` | `digest_tick` | none; periodic hourly at :00 | `periodic` | Lane 6 |
| `WeeklyDigest` | `weekly_digest` | `UserID uuid.UUID` | `live` p4 | Lane 6 |
| `SendReminder` | `send_reminder` | `UserID, ReminderID uuid.UUID`; inserted with `ScheduledAt = due_at` | `live` p2 | Lane 6 |
| `MonthlyQuotaReset` | `monthly_quota_reset` | none; periodic daily 00:05 UTC, acts on day 1 | `periodic` | Lane 7 |
| `RequeueOverQuota` | `requeue_over_quota` | `UserID uuid.UUID` | `bulk` | Lane 7 |

- Constants: `jobs.QueueLive = "live"` (MaxWorkers 8), `jobs.QueueBulk = "bulk"` (3), `jobs.QueueFetch = "fetch"` (4), `jobs.QueuePeriodic = "periodic"` (2); `jobs.PriorityLive = 1`, `jobs.PriorityImport = 3`. `jobs.AllKinds() []string`.
- Each args type implements `InsertOpts() river.InsertOpts` (queue, priority, `UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{Available, Pending, Running, Retryable, Scheduled}}` (unique only among unfinished jobs: River's default also counts `completed`, which would silently drop a legitimate re-run such as a requeue after `over_quota` or a second upgrade; test `TestUniqueIgnoresCompleted`) for `process_item`, `fetch_item`, `deepen_item`, `reembed`, `requeue_over_quota`, `weekly_digest`; `MaxAttempts` 6 for `process_item`, `deepen_item` and `fetch_item`, 5 for `send_reminder`, `weekly_digest` and `telegram_item_ready`, River's default elsewhere, so a stuck item reaches `failed` within hours, not weeks).
- `jobs.LoggingMiddleware(logger *zap.Logger)` (River worker middleware): logs `job_started` / `job_finished` with `job_kind`, `job_id`, `attempt`, `duration_ms`, `user_id` (when the args have one), `outcome` (`ok`, `snoozed`, `error`, `cancelled`); errors and panics go to PostHog exception capture (`analytics.CaptureError`) tagged `job_id`.
- `telegram_item_ready`, `digest_tick`, `weekly_digest`, `requeue_over_quota`, `ops_alerts` are additions to the architecture's job list (README P5).

**`pkg/media`** (block, complete in Phase A): `media.New(dir string) *media.Store`; `Put(ctx, key string, r io.Reader, maxBytes int64) (n int64, err error)` (writes `<dir>/<key>` atomically via a temp file + rename, refuses keys with `..` or a leading `/`, `ErrTooLarge` past `maxBytes`); `Open(key) (*os.File, error)`; `Path(key) (string, error)` (for ffmpeg and the fetcher, which need a file path); `Delete(prefix string) error` (removes a key or a key prefix such as `items/<id>/`); `Sweep(olderThan time.Duration, prefix string) (removed int, err error)`. Keys follow the "Media volume" layout above. Tests on `t.TempDir()`: `TestPutRejectsTraversal`, `TestPutTooLarge`, `TestSweepOlderThan`.

**`pkg/notify`** (block; interface only in Phase A): `type Recipient struct{ Channel string; Address string }` (`Channel` `fcm` or `telegram`; `Address` an FCM token or a chat id); `type Message struct{ Title, Body string; Data map[string]string; AndroidChannel string; ID string }`; `type Outcome string` (`delivered`, `gone`, `failed`); `type Sender interface{ Send(ctx context.Context, to Recipient, m Message) (Outcome, error) }`. Lane 6 implements `pkg/notify/fcm`, Lane 3 `pkg/notify/telegram`; each subpackage has its own `fx.Module` and tests against `httptest`. Rule for every block module: provide the concrete type (`*fcm.Sender`, `*telegram.Sender`), never the shared interface, so two blocks can't both provide `notify.Sender` and crash fx; domain code that wants the interface asks for the concrete type and stores it as `notify.Sender`.

**`internal/ports`** (implemented by the named lane; fakes in `portstest` for other lanes' tests):

```go
type QuotaKind string // "saves" | "audio_seconds" | "ai_tokens" | "asks"

type Quota interface { // Lane 1 (quota)
    Reserve(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) (ok bool, err error)
    Record(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) error // no limit check
}

type CompleteRequest struct {
    Model, System, Prompt string
    Images     [][]byte       // JPEG/PNG/WebP bytes, ≤3
    JSONSchema map[string]any // nil = plain text
    MaxTokens  int
    UserID     uuid.UUID      // for ai_tokens usage; uuid.Nil = not billed to a user
    Purpose    string         // "understand" | "rerank" | "ask", for logs and spend
}
type CompleteResponse struct { Text string; JSON json.RawMessage; Refused bool; InputTokens, OutputTokens int64 }
type Transcript struct { Text, Language string; Seconds int }
type EmbedKind string // "document" | "query"

type AI interface { // Lane 1 (ai)
    Complete(ctx context.Context, r CompleteRequest) (CompleteResponse, error)
    Embed(ctx context.Context, texts []string, kind EmbedKind) ([][]float32, error) // 1024 dims, unit length
    Transcribe(ctx context.Context, audioPath string, userID uuid.UUID) (Transcript, error)
}
var ErrAIDisabled = errors.New("ai disabled")                       // AI_ENABLED=false
type AIUnavailableError struct{ RetryAt time.Time; Reason string } // spend cap or open circuit: snooze until RetryAt
var ErrAIPermanent = errors.New("ai permanent failure")             // wrapped with the reason: invalid output, unsupported audio (a refusal is CompleteResponse.Refused with a nil error)

type SearchParams struct {
    Query string; Mode string; Limit int
    Platforms []string; Author, Tag string; CollectionID *uuid.UUID; From, To *time.Time
}
type SearchResult struct { Items []contract.ItemCard; Scores []float64; ModeUsed string; FellBackToKeyword bool }
type Searcher interface { // Lane 1 (search)
    Search(ctx context.Context, userID uuid.UUID, p SearchParams) (SearchResult, error)
    // Related: up to n nearest items saved before itemID (exact cosine); empty when itemID has no embedding yet.
    Related(ctx context.Context, userID, itemID uuid.UUID, n int) ([]contract.ItemCard, error)
}

type SaveRequest struct { Post sources.SavedPost; Source, ThumbnailURL, Note string } // same shape as CreateItemRequest
type SaveResult struct { ItemID uuid.UUID; Duplicate, Requeued bool; Status, Title string }
type ItemSaver interface { // Lane 1 (items); same path as POST /v1/items
    SaveURL(ctx context.Context, userID uuid.UUID, r SaveRequest) (SaveResult, error)
}

type BillingAccount interface { // Lane 7; no-op when BILLING=off
    CancelSubscription(ctx context.Context, userID uuid.UUID) error // account deletion; idempotent
}

type TelegramSender interface { // Lane 3; (false, nil) when the user has no linked chat or the bot is off
    SendToUser(ctx context.Context, userID uuid.UUID, text string) (sent bool, err error)
}
```

- `portstest`: `FakeAI` (deterministic `Embed`: SHA-256 of the text expanded to 1024 floats and normalised; `Complete` returns a configured response or error; records calls), `FakeQuota`, `FakeSearcher`, `FakeSaver`, `FakeBilling`, `FakeTelegram` (records messages). Test `TestFakeEmbedDeterministicUnitLength`.

**fx groups and modules (`internal/app/modules.go`):**
- Group types: `contract.Handlers` in group `"handlers"` (a lane's partial set of operations); `app.Route{Pattern string; Handler http.Handler}` in group `"routes"`; `app.WorkerReg func(*river.Workers)` in group `"workers"`; `[]*river.PeriodicJob` in group `"periodic,flatten"` (every producer, even with one job, provides a slice: `fx.Provide(fx.Annotate(func(…) []*river.PeriodicJob {…}, fx.ResultTags(`group:"periodic,flatten"`)))`; a single `*river.PeriodicJob` or a group without `flatten` would be silently ignored); `app.Background` (`interface{ Start(context.Context) error; Stop(context.Context) error }`) in group `"background"`.
- `app.CoreModule`: provides `*config.Configuration` (via `config.New` then `Check(mode)`), `*pgxpool.Pool`, `*auth.Verifier`, `*analytics.Client` (flushed on stop).
- `app.HTTPModule` (api mode): `*http.ServeMux`, `contract.NewAPI`, `auth.HumaMiddleware`, `contract.Merge` of group `"handlers"` → `contract.Register`, every `"routes"` entry on the mux, `app.Health`, `app.RequestLog` + the PostHog recover-and-report middleware around the mux, a CORS middleware for `/v1/*` that allows only `chrome-extension://*` and `moz-extension://*` origins (methods GET, POST, PATCH, DELETE; headers `Authorization`, `Content-Type`; no credentials; user decision D27: the extension needs no host permissions), test `TestCORSExtensionOnly` (an extension origin gets `Access-Control-Allow-Origin`, `https://evil.example` does not), an insert-only `*river.Client[pgx.Tx]` (`river.Config{Schema: "river"}`, no queues), and the HTTP server lifecycle from kip's `serve` (`ReadHeaderTimeout` 5 s, `ReadTimeout` 60 s for uploads, `WriteTimeout` 60 s, `IdleTimeout` 60 s; no global `MaxBytesHandler`: Huma's per-operation `MaxBodyBytes` caps bodies).
- `app.WorkerModule` (worker mode): a full `*river.Client[pgx.Tx]` with the four queues (graceful stop, architecture decision 39: on stop it calls `client.Stop` with a 110 s context so running jobs finish, then `StopAndCancel`; worker mode runs with `fx.StopTimeout(115*time.Second)`, under Kamal's `stop_wait_time: 120`; River's stuck-job rescue picks up anything cut off; periodic jobs run only on River's elected leader), `river.NewWorkers()` filled from group `"workers"`, periodic jobs from `"periodic"`, `jobs.LoggingMiddleware`; starts/stops River and every `"background"` entry with the fx lifecycle.

**Web bundle (architecture decision 39):** `internal/webui` (Phase A): `//go:embed all:dist` of the SvelteKit build, served by `app.HTTPModule` as the mux's catch-all `GET /` with `try {path}`, `{path}.html`, then `index.html` (so prerendered `/privacy` and `/delete-account` work), long cache headers for `/_app/immutable/*`, no-cache for HTML. `dist/` holds a placeholder `index.html` in git; the server Dockerfile builds `apps/web` with bun and copies `apps/web/build/` into `internal/webui/dist/` before `go build`. API, MCP, public-page and icon routes are registered first and win. Test `TestWebFallback` (`/settings` → index.html; `/v1/nope` → JSON 404, not HTML).

**Lane module skeletons** (Phase A writes each `internal/<pkg>/module.go`; the `Module` variable name and the port constructors are frozen, lanes fill bodies and add provides):

| Package | Lane | `var Module = fx.Module(...)` provides in Phase A |
|---|---|---|
| `ai` | 1 | `fx.Annotate(ai.NewClient, fx.As(new(ports.AI)))` returning a stub (`ErrAIDisabled`) |
| `quota` | 1 | `fx.Annotate(quota.New, fx.As(new(ports.Quota)))` stub (always ok) |
| `search` | 1 | `fx.Annotate(search.NewSearcher, fx.As(new(ports.Searcher)))` stub (empty) |
| `items` | 1 | `fx.Annotate(items.NewSaver, fx.As(new(ports.ItemSaver)))` stub (error) |
| `pipeline` | 1 | nothing |
| `export`, `account` | 7 (moved from Lane 1, D45) | nothing |
| `fetcher` | 2 | `fetcher.Module` (worker side) nothing; `fetcher.ServerModule` (fetcher mode) the internal HTTP server with only `/healthz` |
| `imports` | 2 | nothing |
| `telegram` | 3 | `fx.Annotate(telegram.NewSender, fx.As(new(ports.TelegramSender)))` stub (false, nil) |
| `ops` | 3 | nothing |
| `mcp`, `ask`, `resurface`, `collections`, `public` | 6 | nothing |
| `billing` | 7 | `fx.Annotate(billing.NewAccount, fx.As(new(ports.BillingAccount)))` stub (nil) |

A lane adds to its own module: `fx.Provide(fx.Annotate(newHandlers, fx.ResultTags(`group:"handlers"`)))`, routes, worker registrations, periodic jobs, background services. It never edits another module or `cmd/snipple`.

**Modes (`cmd/snipple/modes.go`):**
- `api`: `app.CoreModule`, `app.HTTPModule`, every block module (`authjwt`, `sources`, `media`, `ai`, `hybridsearch`, `fetch` client side, `mcpgw`, `notify/fcm`, `notify/telegram`, `payments`) and every domain module.
- `worker`: `app.CoreModule`, `app.WorkerModule`, the same block and domain modules.
- `fetcher`: config (`Check("fetcher")`), `media.Module`, `sources.Module` and `fetcher.ServerModule` (Lane 2's service built on `pkg/fetch`) only: no DB, no secrets.
- `migrate`: config and `fx.Invoke(db.Migrate)`, then shutdown.
- `openapi`: no fx graph; builds the Huma API with empty handlers (A-03).

- [ ] **Step 1: Failing tests:** `modes_test.go` `TestModesResolve` (`fx.ValidateApp(apiOptions()...)`, same for `worker`, `fetcher`, `migrate` → nil; this test is the lanes' guard against broken provides); `TestAPIStartsAndServes501` (start the api graph against local Supabase on a random port; `GET /v1/items` without a token → 401; with a `testdb` user's token → 501); `TestWorkerKindsListed` (`len(jobs.AllKinds()) == 14`); `TestWorkerPeriodicKinds` (the worker graph's periodic jobs cover exactly `import_tick`, `media_sweep`, `ops_alerts`, `digest_tick`, `monthly_quota_reset`: fails until every lane provides its periodic job in the right shape, so it runs green from C-01); `portstest` `TestFakeEmbedDeterministicUnitLength`; `jobs` `TestLoggingMiddlewareFields` (zap observer: `job_finished` with `job_kind`, `outcome = "ok"`).
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go build ./... && go test ./cmd/... ./internal/app/ ./internal/jobs/ ./internal/ports/...` passes.

---

### A-08: Platform sources core (`pkg/sources`)

Depends on: A-01 · Blocks: A-03 (the contract reuses `SavedPost`), Lanes 1, 2, 3 · Parallel with: A-02, A-04 … A-07 · Size: 1.25 h

The platform-neutral data layer (architecture decision 34). Phase A writes the core and the URL part of each built-in adapter, because Lane 1 (`createItem`), Lane 2 (imports) and Lane 3 (Telegram) must agree on platforms and dedupe keys from hour 4. Lane 2 later adds each adapter's `ExportParser`, `MetadataSource` and `FetchPolicy`. The canonical rules port `savebench/urls.py` plus the architecture's per-platform rules.

**Files:** Create `server/pkg/sources/{sources.go,registry.go,parse.go,module.go,README.md,sources_test.go}` and, per adapter, `server/pkg/sources/<slug>/{adapter.go,icon.svg,adapter_test.go}` for `instagram`, `tiktok`, `youtube`, `linkedin`, `x`, `reddit`, `web`.

**Interfaces (block; no Snipple types):**
- `type SavedPost struct` with exactly the fields of the A-03 `SavedPost` schema (`URL`, `Platform`, `ExternalID`, `Kind`, `Subtype`, `Title`, `Text`, `TextPartial`, `Summary`, `Language`, `Tags`, `Author *Author`, `Community`, `SiteName`, `PublishedAt`, `EditedAt`, `SavedAt *time.Time`, `Sensitive`, `Note`, `Collections []string`, `Media []MediaHint`, `Transcript`, `Captions []CaptionTrack`, `Card *LinkCard`, `Quote *PostRef`, `InReplyTo *PostRef`, `Extra map[string]any`), plus `Author`, `MediaHint`, `CaptionTrack`, `LinkCard` and `PostRef` (D43), JSON tags `snake_case`, Huma schema tags for the limits; `const Format = "snipple.post.v1"`; known kinds as constants (`KindPost` … `KindText`). The rules in `docs/research/savedpost-shape.md` section 4 go in the type's doc comment and the schema `description`s.
- `type Info struct{ Slug, Name string; Icon []byte; HasMedia bool }` (`HasMedia` false for text-first sources such as `web` and `linkedin`, so core can skip media fetching without naming a platform).
- `type Adapter interface{ Info() Info; Match(u *url.URL) bool; Canonical(u *url.URL) (externalID, canonical string, needsResolve bool, err error) }`.
- Optional capabilities (Lane 2 implements `ExportParser`, `FetchMapper` and `FetchPolicy`; Lane 7 implements `MetadataSource` for YouTube, TikTok and Reddit, D45): `ExportParser{ Detect(name string, head []byte) bool; Parse(ctx context.Context, files fs.FS, emit func(SavedPost) error) error }`, `MetadataSource{ Lookup(ctx context.Context, hc *http.Client, posts []SavedPost) ([]SavedPost, error) }` (batched; YouTube ≤50; returns `sources.ErrNoMetadata` when it can't help, so the worker falls back to the fetcher without naming a platform), `FetchPolicy{ Pace() (min, max time.Duration); Blocked(stderr string) bool; Extractors() []string }`, `FetchMapper{ MapFetch(base SavedPost, entries []json.RawMessage) (SavedPost, error) }` (D43: yt-dlp fields mean different things per extractor, so the mapping is adapter knowledge; Lane 2 L2-16 implements it per adapter).
- `type Registry`: `NewRegistry(adapters ...Adapter) *Registry`; `Lookup(slug string) (Adapter, bool)`; `All() []Info`; `Parse(raw string) (Ref, error)` with `type Ref struct{ Original, Canonical, Platform, ExternalID string; NeedsResolve bool }`: matches the first adapter whose `Match` is true, `web` last as the catch-all. Errors: not http/https, no host, longer than 2048, host an IP literal or `localhost` (the egress proxy re-checks at connect time).
- `Normalize(p SavedPost, r *Registry) (SavedPost, Ref, error)`: fills `Platform` from the URL when empty, keeps a given unknown slug (decision 34: accepted) with `web`'s canonical rules, validates the slug pattern.
- `sources.Module` (fx) provides `*Registry` with the seven built-ins, built from a `sources.Config{YouTubeAPIKey string}` that `internal/app` supplies from `youtube.api_key` (blocks never read Snipple config).
- Adapter URL rules (hosts after stripping `www.`, `m.`, `mobile.`):
  - `youtube` (`youtube.com`, `youtu.be`, `music.youtube.com`): `youtu.be/<id>`, `watch?v=<id>`, `shorts/<id>`, `live/<id>`, `embed/<id>` → `https://youtube.com/watch?v=<id>`, external id `<id>`; `HasMedia` true.
  - `instagram` (`instagram.com`): `/(p|reel|reels|tv)/<code>` → `https://instagram.com/p/<code>`; when `len(code) > 28`, keep the first `len(code)-28` characters (export share suffix, `docs/research/instagram-export.md`); `Original` stays verbatim for opening; `HasMedia` true.
  - `tiktok` (`tiktok.com`, `vm.tiktok.com`, `vt.tiktok.com`, `tiktokv.com`): `/@<user>/video/<id>` and `tiktokv.com/…/video/<id>` → `https://tiktok.com/video/<id>`; `vm.`/`vt.` → `needsResolve`, canonical = the short link (Lane 2 resolves through the fetcher and re-parses); `HasMedia` true.
  - `x` (`x.com`, `twitter.com`): `/<user>/status/<id>` → `https://x.com/i/status/<id>`; `HasMedia` true.
  - `reddit` (`reddit.com`, `old.reddit.com`, `redd.it`): `/r/<sub>/comments/<id>/…`, `redd.it/<id>` → `https://reddit.com/comments/<id>`, external id `t3_<id>`; a comment permalink `/r/<sub>/comments/<id>/<slug>/<cid>/` → `https://reddit.com/comments/<id>/_/<cid>`, external id `t1_<cid>`; `HasMedia` true.
  - `linkedin` (`linkedin.com`; `HasMedia` false): `/feed/update/urn:li:activity:<n>` and `/posts/<slug>-activity-<n>-<x>` → `https://linkedin.com/feed/update/urn:li:activity:<n>`, external id `urn:li:activity:<n>`; `/feed/update/urn:li:(ugcPost|share):<n>` → that URN as external id and `https://linkedin.com/feed/update/<urn>` as canonical (shortcut in savedpost-shape.md rule 1); other LinkedIn URLs use the `web` rules.
  - `web` (everything else): lowercase host, drop fragment, drop `utm_*`, `fbclid`, `gclid`, `igsh`, `si`, `ref` params, drop trailing slash, sort remaining params; `HasMedia` false.

- [ ] **Step 1: Failing tests:** `TestParse` (table, in `sources_test.go`): the cases in `tests/test_urls.py`; `https://youtu.be/abc123?si=x` → `https://youtube.com/watch?v=abc123`, external id `abc123`; `https://www.youtube.com/shorts/abc123` → same; `https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz` → `https://instagram.com/p/C1a2B3c4D5e`; an Instagram code of 11 + 28 characters → first 11; `https://vm.tiktok.com/ZMabc/` → `NeedsResolve`; `https://www.tiktok.com/@u/video/123` → `https://tiktok.com/video/123`; `https://twitter.com/u/status/123?s=20` → `https://x.com/i/status/123`; `https://old.reddit.com/r/golang/comments/abc/title/` → `https://reddit.com/comments/abc`, external id `t3_abc`; `https://www.reddit.com/r/golang/comments/abc/title/def/` → `https://reddit.com/comments/abc/_/def`, external id `t1_def`; `https://www.linkedin.com/posts/jane_go-activity-7123456789012345678-AbCd` → external id `urn:li:activity:7123456789012345678`; `https://www.tiktok.com/@u/video/7253412088251534594` → external id the string `7253412088251534594`; `http://127.0.0.1/x`, `file:///etc/passwd`, `javascript:alert(1)`, `http://localhost:8080` → error. `TestNormalizeUnknownSlug` (`{url: "https://forum.example/t/1", platform: "my-forum"}` keeps `my-forum`; `platform: "Bad Slug"` → error). `TestRegistryAllHasIcons` (seven `Info`s, each with a non-empty SVG). Per adapter, `adapter_test.go` repeats that adapter's rows.
- [ ] **Step 2:** FAIL. **Step 3:** Implement with `net/url`. **Step 4:** PASS.

**Done when:** `go test ./pkg/sources/...` passes and `golangci-lint run ./pkg/...` reports no depguard violation.

---

### A-09: Isolation tests (deploy gate)

Depends on: A-04, A-05, A-06, A-07 · Blocks: A-11, Phase C deploy · Parallel with: A-10 · Size: 45 min

**Files:** Create `server/internal/db/isolation_test.go`, `server/internal/db/anon_test.go`.

These are the architecture's required tests. They read the catalog, so tables and functions lanes add later are covered without editing this file.

- [ ] **Step 1: Write the tests:**
  - `TestEveryAppTableHasRLS`: every table in `pg_tables where schemaname='app'` except `ai_spend`, `payment_events`, `fetch_pacing` (Lane 2's global pacing state), `goose_db_version` has `relrowsecurity = true` and at least one policy.
  - `TestAppRWCannotBypassRLS`: `rolbypassrls = false` and `rolsuper = false` for `app_rw`; `app_rw` owns no table in `app`.
  - `TestCrossUserRowsInvisible`: users A and B; as owner, insert one row for B into every user-scoped table (fixture builder keyed by table name; a table without a fixture fails with "add a fixture for <table>"); inside `WithUser(A)`: `select count(*) … where user_id = B` = 0 (`users`: `where id = B`), `update … where user_id = B` affects 0 rows, `delete … where user_id = B` affects 0 rows, an insert with `user_id = B` fails with `new row violates row-level security policy`.
  - `TestEveryAppTableHasMetadata`: every table in `pg_tables where schemaname='app'` except `goose_db_version` has a column `metadata` of type `jsonb`, `not null`, default `'{}'::jsonb` (so a lane table without it fails the gate).
  - `TestSoftDeleteColumns`: exactly `items`, `collections`, `collection_items`, `imports`, `reminders`, `devices` have `record_status` with the check and default `active`; none of `usage`, `usage_daily`, `ai_spend`, `payment_events`, `digest_events`, `telegram_link_codes` has it.
  - `TestQueriesFilterArchived` (static, the decision-37 gate): parses every `server/internal/*/queries.sql`; each query that reads one of the six tables (`from`/`join app.<t>`) must mention `record_status` or carry a `-- reads-archived: <reason>` comment; a failure names the file and query. Each lane adds behavioural tests named `TestArchived…` (archive a row, call its read paths, expect it gone); C-02 runs `go test ./internal/... -run Archived`.
  - `TestQueriesNoMetadataPredicates` (static, decision 44, same parser): in every `server/internal/*/queries.sql` query and every `security definer` function body in `migrations/*.sql`, a `metadata` reference followed by `->`, `->>`, `#>`, `#>>`, `@>`, `?`, `?|` or `?&` inside a `where`, `join … on`, `order by`, `group by` or `having` clause fails, naming the file and query. Reading keys in the select list and writing with `metadata || jsonb_build_object(…)` pass. Fixtures: `where metadata->>'x' = 'y'` fails, `order by metadata->'n'` fails, `select metadata->>'x'` passes.
  - `TestPublicViewColumns`: the view's columns are exactly `slug, collection_name, title, summary, note, url, added_at`; rows only for collections with a slug; B's unpublished collection invisible; a published empty collection yields one row with null item columns; an archived item or link is not in the view; an archived collection's slug yields no rows.
  - `TestCrossUserForeignKeysRefused`: inside `WithUser(A)`, inserting `collection_items` with A's collection and B's item, `collection_items` with B's collection and A's item, a `reminders` row for B's item, and an `item_embeddings` row for B's item each fail with a foreign-key violation.
  - `TestSecurityDefinerFunctionsLocked`: for every `app` function with `prosecdef`, `has_function_privilege('anon' | 'authenticated', oid, 'execute')` false, `('app_rw', …)` true.
  - `TestAnonKeySeesNothing` (`anon_test.go`): with the anon key (from env `SUPABASE_URL`/`SUPABASE_ANON_KEY` when set, else the local ones, so C-04 can run it against hosted): `GET /rest/v1/items` with `Accept-Profile: app` → 406; for each `app` table, `GET` and `POST /rest/v1/<t>` → 404; `GET /rest/v1/` lists none of them; `POST /rest/v1/rpc/<each app function>` → 404.
- [ ] **Step 2:** `go test ./internal/db/ -run 'RLS|CrossUser|Anon|PublicView|SecurityDefiner|BypassRLS|Metadata' -count=1` → PASS (A-04 wrote the policies; a failure here is a real hole to fix before A-14).

**Done when:** that command passes on a fresh `bun run db:reset`.

---

### A-10: Kamal (hosted), Compose (self-host), Dockerfiles, Infisical

Depends on: A-02 · Blocks: A-11, Lane 2 (fetcher image), Phase C deploy · Parallel with: A-03 … A-09 · Size: 45 min

**Files:**
- Create (hosted, architecture decision 39, Kamal 2.12.0): `config/deploy.yml` (service `snipple`, image `ghcr.io/caygnus/snipple-server`; roles `api` (`cmd: api`, behind kamal-proxy: `proxy: {host: <domain>, ssl: true, app_port: 8080, healthcheck: {path: /healthz}}`, request draining), `worker` (`cmd: worker`, `proxy: false`, `stop_wait_time: 120`), `fetcher` (image `ghcr.io/caygnus/snipple-fetcher`, `cmd: fetcher`, `proxy: false`, `options: {network: fetchnet}`, no secrets); accessory `egress-proxy` (smokescreen image, on `fetchnet` and the default network); volume `media` shared by api, worker and fetcher; env `clear` and `secret` names exactly as `deploy/.env.example`), `.kamal/secrets` (each secret read with `infisical export --env=prod --format=dotenv` through the CI machine identity), `.kamal/hooks/pre-deploy` (runs the new image's `migrate` mode as a one-off container with only `MIGRATE_DATABASE_URL` and `APP_RW_PASSWORD`; a non-zero exit aborts the deploy; exact `kamal app exec` / `docker run` invocation verified against Kamal 2.12.0 when writing it), `deploy/check-parity.ts` (bun script: the image names and env variable names in `config/deploy.yml`, `deploy/compose.yaml` and `deploy/.env.example` agree; CI runs it).
- Create (self-host): `deploy/compose.yaml`, `deploy/.env.example` (every variable from A-02 plus Caddy's `SITE_DOMAIN` (self-host), placeholder values, comments mark secrets), `deploy/server.Dockerfile` (stage 1 `golang:1.27` build `CGO_ENABLED=0 go build -trimpath -o /snipple ./cmd/snipple`; stage 2 `gcr.io/distroless/static-debian12:nonroot`), `deploy/fetcher.Dockerfile` (skeleton: `debian:bookworm-slim`, non-root uid 65532 (the same uid as the distroless api/worker image, so all three can write the shared `media` volume; the server image creates `/media` owned by 65532), the same binary, `CMD ["fetcher"]`; Lane 2 adds yt-dlp, ffmpeg and deno), `deploy/egress-proxy/` (skeleton Dockerfile building smokescreen from a pinned commit of `github.com/stripe/smokescreen`, since there is no official image; Lane 2 owns its ACL and tests; the compose service uses `build: ./egress-proxy`), `deploy/caddy/Caddyfile` (self-host only). Root script `up`: `docker compose -f deploy/compose.yaml --profile tools run --rm migrate && docker compose -f deploy/compose.yaml up --build -d`.

**Secrets:** each service lists the variable *names* it needs under `environment:` (pass-through, no values). Hosted runs `infisical run --env=prod -- docker compose …` on the VPS (machine identity); self-hosters put the same names in `deploy/.env`. The `fetcher` and `egress-proxy` services get no secrets at all.

**Compose services** (each with CPU/memory limits, `restart: unless-stopped`, `logging: {driver: json-file, options: {max-size: 50m, max-file: "5"}}` (architecture Deployment), `read_only: true` where the image allows):

| Service | Image | Command | Networks | Volumes | Notes |
|---|---|---|---|---|---|
| `migrate` | server | `migrate` | `egress` | none | `profiles: [tools]` so `up` never starts it; `restart: "no"`; only service with `MIGRATE_DATABASE_URL`, `APP_RW_PASSWORD` |
| `api` | server | `api` | `internal`, `egress` | `media:/media` | `TMPDIR=/media/tmp` (multipart uploads spill to disk; the root filesystem is read-only); 1 CPU / 512 MB |
| `worker` | server | `worker` | `internal`, `egress` | `media:/media` | exactly one replica (Telegram long-poller); 1 CPU / 768 MB |
| `fetcher` | fetcher (`build.target: final`; the Dockerfile also has an `ssrf-gate` stage) | `fetcher` | `internal`, `fetchnet` | `media:/media` | `HTTP_PROXY`/`HTTPS_PROXY=http://egress-proxy:4750`; `tmpfs: /tmp:size=256m`; 2 CPU / 1 GB |
| `egress-proxy` | smokescreen | default | `fetchnet`, `egress` | none | 0.5 CPU / 128 MB |
| `caddy` | `caddy:2` pinned | default | `internal`, `egress` | `caddy_data`, `caddy_config` | ports 80, 443 |

Networks: `internal` and `fetchnet` are `internal: true`; `egress` is a normal bridge. The fetcher's only route out is the proxy.

**Caddyfile (self-host only; hosted uses kamal-proxy):** `{$SITE_DOMAIN}` → `reverse_proxy api:8080` for everything (the api serves the web bundle itself); `encode zstd gzip`; headers `Strict-Transport-Security`, `X-Content-Type-Options nosniff`, `Referrer-Policy strict-origin-when-cross-origin`. Local runs use `SITE_DOMAIN=localhost`. The River dashboard's basic auth lives in the app (Phase C), so it works the same behind kamal-proxy and Caddy.

- [ ] **Step 1:** Write the files. **Step 2:** `cp deploy/.env.example deploy/.env`, point it at the local Supabase (`host.docker.internal:54322`), `bun run up`.

**Done when:** `docker compose -f deploy/compose.yaml ps` shows `api`, `worker`, `fetcher`, `egress-proxy`, `caddy` running (and the migrate run exited 0); `curl -sk https://localhost/healthz` → `{"ok":true}`; `docker run --rm --network snipple_fetchnet busybox wget -qO- -T 5 http://example.com` fails (no direct route) while the same with `-e http_proxy=http://egress-proxy:4750` succeeds.

---

### A-11: CI

Depends on: A-09, A-10 · Blocks: A-14 · Parallel with: A-12 · Size: 30 min

**Files:** Create `.github/workflows/ci.yml`.

Jobs (on `pull_request` and `push` to `main`):
- `ci`: checkout (fetch-depth 0 for `--affected`); `jdx/mise-action`; `bun install --frozen-lockfile`; `supabase start -x studio,imgproxy,inbucket,edge-runtime,logflare,vector`; `bun run --cwd server migrate:local`; `bun run ci` (format, oxlint, `gen:check`, `turbo run check-types test --affected`) with `CI=true` (local-Supabase tests may not skip). Secrets for CI-only needs come from an Infisical machine identity (none needed for tests in Phase A).
- `server-tests-full`: on `push` to `main` only, `go test -race ./...` (not just affected).
- `images`: build `server` and `fetcher` Dockerfiles (no push on PRs) and run `bun deploy/check-parity.ts`.
- No Android job on push or pull requests (architecture decision 31): the `ci` turbo command runs with `--filter='!android'`, so Gradle never runs in push CI. Android unit tests run locally (`turbo run test --filter=android`) and in Lane 4a's release workflow.
- `ssrf`: written by the integration owner (Phase A): runs Lane 2's gate `docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate` on every PR and push (no path filter, so the required check always reports); until Lane 2's `compose.ssrf.yaml` exists the step prints "ssrf gate not present yet" and passes. `images` builds the fetcher with `--target final`.
- Required checks on `main`: `ci`, `images`, `ssrf` (branch protection set in C-02).

**Done when:** a PR touching only a comment runs green, and a PR that removes an RLS policy fails `ci` with `TestEveryAppTableHasRLS`.

---

### A-12: S1 spike: AI Gateway and Supabase OAuth

Depends on: accounts (roadmap "Before hour 0") · Blocks: A-14 (embed and transcribe model ids, `auth.ClientIDClaim`), Lane 1 (`internal/ai`), Lane 6 (MCP path) · Parallel with: A-01 … A-11 · Size: 3 h

Throwaway code in `spikes/s1/` (deleted in C-02); results in `docs/research/s1-results.md`.

- [ ] **AI 1 (understand):** `anthropic-sdk-go/v2` with `option.WithBaseURL("https://ai-gateway.vercel.sh")` and the Gateway key: one call with 3 JPEG frames + caption + transcript, JSON-schema structured output (the architecture's understand schema: title, summary, summary_original, key_points, tags, language, content_type, ocr_text, structured). Record: structured output passes through; `stop_reason: "refusal"` passes through; the exact Gateway model ids for `claude-haiku-5-5` and `claude-sonnet-5-5`.
- [ ] **AI 2 (confirm Haiku for understand):** run Haiku 5.5 on 20 real posts including Hindi/Marathi and posts with on-screen text (team supplies the URLs; frames and transcripts captured by hand with yt-dlp on a laptop); score title/summary/tags/OCR/structured by eye on a 1-3 scale; record cost from returned usage. If Haiku falls short, the fix is `MODEL_UNDERSTAND=claude-sonnet-5-5`, no code change (decision 17); record the call. Haiku 5.5 has no server-side refusal fallback: confirm a refusal arrives as `stop_reason: "refusal"` (Lane 1 maps it to `needs_retry`).
- [ ] **AI 3 (embeddings):** plain `net/http` `POST https://ai-gateway.vercel.sh/v1/embeddings` with model `voyage/voyage-4` (the Voyage key added in the Gateway's settings): confirm 1024 dims (`dimensions` field if needed), whether `input_type` (query/document) passes through, and the usage field for cost. Record the exact request and response JSON.
- [ ] **AI 4 (transcription):** plain `net/http` `POST https://ai-gateway.vercel.sh/v4/ai/transcription-model` with headers `ai-model-id: openai/gpt-transcribe` and `ai-transcription-model-specification-version: 4`, audio base64 in JSON (not OpenAI-compatible; beta), on 5 Hindi/Marathi reels + 2 English; compare with MAI-Transcribe and Gemini Transcribe; record the exact request/response JSON, the returned language and duration fields, size limits, and the per-second price.
- [ ] **OAuth 1:** in the hosted Supabase project enable the OAuth 2.1 server, dynamic client registration on, authorization URL `https://<domain>/oauth/consent`. Serve a stub consent page (static HTML using supabase-js from a CDN, calling the OAuth server's get-details / approve / deny methods) and a stub `/mcp` (go-sdk, one `echo` tool, JWT check) from the VPS behind Caddy.
- [ ] **OAuth 2:** add the connector in claude.ai and in ChatGPT (developer mode); complete sign-in; call `echo`. Record: token `iss`, `aud`, the client-id claim name, lifetime, refresh behaviour, and the exact supabase-js method names the consent page used.
- [ ] **Decision:** write `docs/research/s1-results.md` with the Gateway model ids (embed and transcribe become `config.yaml` defaults), prices for `internal/ai`'s price table, the client-id claim name, and **OAuth: go / no-go**. No-go means Lane 6 runs its API-token fallback ticket and claude.ai/ChatGPT move to post-v1 (architecture "MCP endpoint").

**Done when:** `docs/research/s1-results.md` exists with every field above filled and a go/no-go line.

---

### A-13: S3 spike: fetching from the VPS (background)

Depends on: VPS access · Blocks: nothing (informs Lane 2 pacing and Phase C) · Parallel with: everything · Size: 30 min setup, runs into day 1

- [ ] **Step 1:** Team supplies 20 public post URLs per platform (Instagram reels, Instagram photo posts, TikTok, YouTube, LinkedIn, X, Reddit) in `docs/research/s3-urls.txt` (public posts only).
- [ ] **Step 2:** On the VPS: smokescreen (built from a pinned commit) and a `debian:bookworm-slim` container with the pinned yt-dlp and deno binaries on an internal network (A-10 topology); `spikes/s3/run.sh` runs `yt-dlp --proxy http://egress-proxy:4750 --use-extractors <platform> --skip-download --dump-json` per URL, 20-45 s apart for Instagram, then `-f bestaudio` for the video URLs, logging exit code and the first error line.
- [ ] **Step 3:** Write `docs/research/s3-vps-fetch.md`: per platform, metadata success rate, audio success rate, block signatures seen, time to first block.

**Done when:** `docs/research/s3-vps-fetch.md` has a table with all seven platforms, by the end of day 1.

---

### A-14: Contract freeze and lane kickoff (A-GATE)

Depends on: A-01 … A-12 · Blocks: every Phase B ticket · Size: 15 min

- [ ] Merge Phase A to `main`; tag `phase-a`.
- [ ] Post in the team channel: lane owners, the migration blocks, the shared-files list, and the contract-change process (README).
- [ ] Each lane owner creates a worktree and branch from `phase-a` (`git worktree add ../snipple-lane-<n> -b lane-<n>-<name> phase-a`).

**Done when:** `git tag --list phase-a` exists, CI on `main` is green, and every lane branch exists.
