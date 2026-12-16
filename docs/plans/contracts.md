# Cross-lane contracts

The rules every lane builds against: global constraints, package ownership, the shared files, the item lifecycle, the fetcher API, the push payload and the migration-number blocks.

## Global Constraints

- Every table Snipple owns in schema `app`, in Phase A and in every lane migration, has `metadata jsonb not null default '{}'` (architecture decision 44, README D42). River's tables and `app.goose_db_version` are left alone. No query filters, joins or sorts on a `metadata` key (`TestQueriesNoMetadataPredicates`); a key that must be queried or required becomes a real column through a migration. Keys are snake_case, never secrets, and get a row in `docs/metadata-keys.md` in the same PR that first writes them. `items.extra` stays the home for source/SavedPost platform fields; `metadata` holds Snipple's own notes about the row.
- `<domain>` in this plan is the hosted web host, `<web-host>` (architecture decisions 43, 58, 63: one Cloudflare Worker with the marketing site at `/` and the web app at `/app`); the API, `/mcp` and OAuth redirects are on `<api-host>`. Hostnames are config, not written in the repo: code and config read the API host from `SNIPPLE_PUBLIC_URL` and the web app's from `SNIPPLE_WEB_APP_URL`; nothing hard-codes them.
- Only the packages in architecture.md "Tools and packages", plus: a pinned `deno` binary in the fetcher image only (user decision, README D5), and `github.com/google/uuid` for the UUID inside an id and for user ids (user decision D11).
- All app tables in schema `app`; never in `public`. Server connects as `app_rw` (`NOBYPASSRLS`). Never `FORCE ROW LEVEL SECURITY` (the public view relies on the owner bypass).
- Every user-scoped query runs inside `db.WithTx`. Cross-user reads only through `app.public_collection_items` or `SECURITY DEFINER` functions that return ids (README P2).
- Entity ids are **`<prefix>_<ulid>` strings** (user decision D11, format per decision 55): every entity `id` column is `text` with no database default; Go code that needs an id before inserting calls `types.GenerateUIDWithPrefix(types.Prefix<Kind>)`, never `uuid.New*`. User ids are Supabase's own (`auth.users.id`) and stay plain uuids (`format: uuid`); the API shows entity ids as prefixed strings with a per-kind pattern.
- Database URL is the Supabase **session** pooler or direct connection, never the transaction pooler.
- Embeddings are `vector(1024)`.
- Config: Viper with an embedded `config.yaml` of non-secret defaults; env vars override each key; validator checks at start; errors name the variable, never its value (kip `internal/config`).
- Logging: zap production JSON to stdout, one logger built in `main` and supplied to fx; `snake_case` event names; never log tokens, keys, emails, captions, transcripts, notes, Ask questions or full item URLs (architecture "Logging").
- 5xx response bodies are generic; detail goes to the log under the request's `request_id` (kip `hideServerErrors`).
- Go module path: `github.com/omkar273/snipple/server`.
- Blocks (`pkg/*`) never import `internal/*` or Snipple types, and don't import each other (only `pkg/mcpgw` may import `pkg/authjwt`); `depguard` in `.golangci.yaml` enforces it. Each block has its own `fx.Module`, README and tests that need no Snipple database. Domain code reaches blocks through `internal/domain/ports` or a thin adapter in its own package.
- Soft delete (architecture decision 37): `items`, `collections`, `collection_items`, `imports`, `reminders` and `devices` have `record_status` (`active` | `archived`). Delete means archive; nothing is purged. Every read query filters `record_status = 'active'` (lists, search, Ask, MCP, digests, related, public pages, export, workers picking work); a query that must see archived rows says so with a `-- reads-archived: <reason>` comment, which the isolation tests check. Account deletion still erases everything through the auth cascade.
- Core code never branches on a platform name (decision 34): platform-specific behaviour lives in a `pkg/sources/<platform>` adapter or in `items.extra`; core asks the adapter's capabilities (`sources.Info.HasMedia`, `FetchPolicy`).
- The files listed under "Shared files" change only through the integration owner.

## Review Focus

1. A query run without a user in the context must fail loudly, not return another user's rows: `current_setting('app.user_id')` without `missing_ok` raises; the isolation tests pin it.
2. A table added later by a lane without RLS: the isolation tests' catalog check fails for any `app` table without RLS and a policy (allowlist: `ai_spend`, `payment_events`, `fetch_pacing`, `goose_db_version`).
3. Supabase OAuth tokens (MCP) must not work on the REST API, and app session tokens must not work on `/mcp`: the auth tests cover both directions.
4. SECURITY DEFINER functions are callable by PUBLIC by default: the migrations revoke that, and the isolation tests check that `anon` cannot call them through PostgREST.
5. One operation registered twice in `internal/api/router.go`: the server stops at start, naming it. `TestModesResolve` does not catch it, because it checks the wiring without building the router; generating `api/openapi.yaml` does.

---

## Block and package ownership

| Package | Kind | Phase A writes | Owner |
|---|---|---|---|
| `pkg/authjwt` | block | complete | integration owner |
| `pkg/sources` (core: `SavedPost`, `Adapter` and capability interfaces, `Registry`, `Parse`) | block | complete | integration owner; Lane 2 adds `postfile.go` (`ParsePostFile` for `snipple.post.v1` JSON/NDJSON), reviewed by the integration owner |
| `pkg/sources/{instagram,tiktok,youtube,linkedin,x,reddit,web}` | block | `Adapter` part: `Info`, `Match`, `Canonical` | Lane 2 adds `ExportParser`, `FetchPolicy`; Lane 7 adds `MetadataSource` (D45) |
| `pkg/media` | block | complete: `Store` with `Put`, `Open`, `Delete`, `Sweep` over a directory | integration owner |
| `pkg/notifications` | block | the `Sender` interface and types only | `pkg/notifications/fcm`: Lane 6; `pkg/notifications/telegram`: Lane 3 |
| `pkg/ai`, `pkg/hybridsearch` | block | empty module skeleton | Lane 1 |
| `pkg/fetch` | block | empty module skeleton | Lane 2 |
| `pkg/mcpgw` | block | empty module skeleton | Lane 6 |
| `pkg/payments` | block | empty module skeleton | Lane 7 |
| `internal/{items,pipeline,search,quota,export,account,ai}` | domain | module skeletons | Lane 1 (`internal/service/ai` is the domain adapter over `pkg/ai`: spend store on `app.ai_spend`, usage recording, `ports.AI`) |
| `internal/{fetcher,imports}` | domain | module skeletons | Lane 2 |
| `internal/{telegram,ops}` | domain | module skeletons | Lane 3 |
| `internal/{mcp,ask,resurface,collections,public}` | domain | module skeletons | Lane 6 |
| `internal/service/billing` | domain | module skeleton | Lane 7 |

## Shared files (owned by the integration owner)

`mise.toml`, root `package.json`, `turbo.json`, `.oxlintrc.json`, `.golangci.yaml`, `api/openapi.yaml` (generated), `server/go.mod`, `server/package.json`, `server/sqlc.yaml`, `server/cmd/snipple/*`, `server/internal/{app,auth,analytics,config,db,errors,testdb,testutil,types}/*`, `server/internal/api/*.go` (`Merge`, `Register`, `OperationIDs`, the `<Op>Op()` definitions), `server/internal/domain/{ports,jobs}/*`, `server/internal/rest/middleware/*`, `server/pkg/{authjwt,media}/*`, `server/pkg/sources/*.go` (core only; adapters' extra files belong to Lane 2), `server/pkg/notifications/*.go` (interface only), `api/schemas/saved-post.v1.json` (generated), `server/internal/db/migrations/000*`, `packages/api-client/*` (generated; `packages/ui` belongs to Lane 4b), `deploy/compose.yaml`, `deploy/caddy/Caddyfile`, `deploy/.env.example`, `.github/workflows/*`.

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
- Lane 1's pipeline deletes `items/<item_id>/` when processing ends (any final status), and Lane 2's `fetch_item` does so when it ends without queuing the pipeline (decision 61: media is a cache, never backed up). Lane 2's `media_sweep` deletes anything older than 24 h and import uploads of finished imports.

**Fetcher internal API** (Lane 2 owns; only Lane 2's `fetch_item` worker calls it):
- `POST /fetch {url, want: "metadata"|"media", item_id}` → `{final_url, platform, kind: "video"|"image"|"text"|"page", entries: [yt-dlp JSON, display order, ≤20, trimmed], page?: {title, byline, excerpt, site_name, language, image_url, published_at?, modified_at?, text_partial}, duration_seconds, page_text, audio_file, frame_files, blocked, block_reason, error}` (file paths relative to `MEDIA_DIR`). Turning `entries` into `SavedPost` fields is the adapter's `FetchMapper` (D43), never `pkg/fetch`.
- `POST /caption {url, item_id}` → `{text, error?}`: downloads one caption track (a `captions[]` hint) through the egress proxy and returns WebVTT as plain text; used before paying for transcription.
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

All files live in `server/internal/db/migrations/`. Lanes 4 and 5 have no migrations. A lane migration may add functions, indexes or columns; it must not drop or rename anything another lane reads, and must be additive (rollback relies on it). A new table must have RLS and a policy, or the isolation tests fail.
