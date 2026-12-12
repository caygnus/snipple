# A-03: Huma contract, `openapi` mode, TS client Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Huma contract, `openapi` mode, TS client

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-03: Huma contract, `openapi` mode, TS client

Depends on: A-01, A-02 (`analytics`, `reqctx`), A-08 · Blocks: A-06, A-07a, A-14 · Parallel with: A-04, A-05 · Size: 2 h

The contract is code-first (architecture decision 18): Go types with Huma schema tags are the source; `api/openapi.yaml` is generated and committed.

**Files:**
- Create: `server/internal/contract/models.go` (shared schemas), `server/internal/contract/ops_<area>.go` (one file per lane area: `ops_items.go`, `ops_imports.go`, `ops_find.go`, `ops_resurface.go`, `ops_telegram.go`, `ops_billing.go`, `ops_account.go`), `server/internal/contract/handlers.go`, `server/internal/contract/errors.go`, `server/internal/contract/contract_test.go`, `server/internal/contract/jsonschema.go` (`SavedPostJSONSchema(api huma.API) ([]byte, error)`, below), `server/cmd/snipple/openapi.go`, generated `api/openapi.yaml` and `api/schemas/saved-post.v1.json`, `packages/api-client/package.json` (`@snipple/api-client`; dependencies `openapi-fetch`; devDependencies `openapi-typescript`, `vitest`, `typescript`; scripts `gen` = `openapi-typescript ../../api/openapi.yaml -o src/schema.d.ts`, `test` = `vitest run`, `check-types` = `tsc --noEmit`), `packages/api-client/src/{schema.d.ts,index.ts,index.test.ts}`.
- Modify: `server/cmd/snipple/main.go` (mode `openapi` calls `runOpenAPI()` before any config load or fx graph), `server/go.mod` (adds `github.com/danielgtaylor/huma/v2` if A-02 has not, and `gopkg.in/yaml.v3` only if Huma's `OpenAPI().YAML()` is not used).

**Interfaces:**
- Per operation: `contract.<Op>Input`, `contract.<Op>Output` (Huma input/output structs: `path`, `query`, `header` tags, `Body`, `RawBody`), and `contract.<Op>Op huma.Operation` (`OperationID`, `Method`, `Path`, `Summary`, `Tags`, `Security` = `[{"bearer": []}]` except the no-auth operations, `DefaultStatus`, `MaxBodyBytes`: 1 MB default, `uploadItem` 42 MB, `createImport` 100 MB, `dodoWebhook` 64 KB).
- `type contract.Handlers struct` with one function field per operation, field name = operationId in Go case, e.g. `CreateItem func(context.Context, *CreateItemInput) (*CreateItemOutput, error)`.
- `contract.Merge(parts []Handlers) (Handlers, error)`: field-wise; an error naming the operation if two parts set the same field.
- `contract.Register(api huma.API, h Handlers)`: registers every operation; a nil field registers a stub returning `501` with code `not_implemented`.
- `contract.NewAPI(mux *http.ServeMux, an *analytics.Client, logger *zap.Logger) huma.API` (the `openapi` mode and tests pass `analytics.Nop()`): `huma.DefaultConfig("snipple", version)`, docs/spec/schema paths off at runtime, `CreateHooks = nil` (kip `router.go`), the `bearer` security scheme (HTTP bearer, JWT) in `Components.SecuritySchemes`, and the error override below.
- Errors (`errors.go`): override `huma.NewError` / `huma.NewErrorWithContext` (extending kip's `hideServerErrors`) so every error body is `contract.APIError{Status int; Code string; Message string; Errors []*huma.ErrorDetail}` (JSON `status`, `code`, `message`, `errors`); `Code` defaults to the snake-case status text (`not_found`, `unprocessable_entity`, `too_many_requests`); handlers return `contract.Err(status int, code, message string) error` for specific codes; 5xx bodies are `{status, code: "internal_error", message: "internal error"}`; the cause is logged `api_failed` with `request_id` (from `reqctx.From(ctx)`, A-02; empty in `humatest`) and the error's Go type, and sent to `an.CaptureError(ctx, err, {"request_id": id})`.
- `snipple openapi` (mode): builds the API with empty `Handlers` (no DB, no env, no config load), writes `api.OpenAPI()` as YAML (OpenAPI 3.1) to `../api/openapi.yaml`, plus an `x-raw-routes` extension listing the raw routes below, and writes `contract.SavedPostJSONSchema(api)` to `../api/schemas/saved-post.v1.json`.
- `contract.SavedPostJSONSchema(api huma.API) ([]byte, error)`: takes the `SavedPost` schema from `api.OpenAPI().Components.Schemas` and every schema it reaches through `$ref` (`Author`, `MediaHint`, `CaptionTrack`, `LinkCard`, `PostRef`); returns indented JSON `{"$schema": "https://json-schema.org/draft/2020-12/schema", "$id": "https://github.com/caygnus/snipple/blob/main/api/schemas/saved-post.v1.json", "title": "snipple.post.v1", …SavedPost's own keywords…, "$defs": {"Author": …, …}}` with every `"$ref": "#/components/schemas/<Name>"` rewritten to `"#/$defs/<Name>"` (a walk over the decoded `map[string]any`). The `$id` follows architecture decision 43 (under `github.com/caygnus/snipple`) and is the URL L4B-07 links; no route serves the file. No new dependency: validation behaviour is tested through Huma's registry, the file's structure by walking it. Both are generated from the Go type `sources.SavedPost` (A-08 owns its field list, JSON names and limit tags; `contract` never restates them), and `contract` reuses it as the request type, so the HTTP contract and the published format can't drift.
- TS (web app and extension): `createApiClient(baseUrl: string, getAccessToken: () => Promise<string | null>)` returning an `openapi-fetch` client with a middleware adding `Authorization: Bearer <token>`; re-exports `components["schemas"]` types.
- Android (Lane 4a) writes its kotlinx.serialization classes by hand against `api/openapi.yaml` (architecture "Android app"); every field name in the spec is `snake_case` JSON so Kotlin `@SerialName` mappings are mechanical.

**Conventions:** base path `/v1`; ids `format: uuid`; times `format: date-time` UTC; keyset pagination `cursor` + `limit` (default 30, max 100) → `next_cursor` (absent at the end); Huma tags carry every limit below (`minLength`, `maxLength`, `maxItems`, `enum`, `minimum`, `maximum`, `format`).

**Schemas** (`?` = optional; enums exact):

```
Platform     = string, pattern ^[a-z0-9][a-z0-9-]{0,39}$ (a free-text slug; unknown slugs accepted; decision 34; the same pattern as SavedPost.platform in A-08)
SavedPost, Author, MediaHint, CaptionTrack, LinkCard, PostRef
             = generated by Huma from the Go types in pkg/sources (A-08 owns the field list, JSON names, limits and doc comments;
               format snipple.post.v1; also written to api/schemas/saved-post.v1.json). Not restated here.
PlatformInfo {slug, name, icon_url}
ItemStatus   = queued | fetching | processing | ready | failed | needs_retry | over_quota | blocked
ItemSource   = app | extension | telegram | import
Depth        = text | full
SearchMode   = keyword | embedding | hybrid | rerank
ItemCard     {id, url, platform, kind?, author?: Author, saved_at, opened_at: date-time | null (always present; null = never opened; D51),
              title?, summary?, tags: string[], thumbnail_url?, sensitive: bool, status, depth, note?,
              source_gone_at?: date-time (omitted while the original is still up; set when it was deleted or made private after the save, D48)}
Origin       = user | auto | import       # who filed it (D46)
Structured   {kind: recipe|place|product|tool|other, recipe?: {ingredients: string[], steps: string[]},
              places?: [{name, address?, city?, country?}], products?: [{name, brand?, price?, url?}],
              tools?: [{name, url?}]}
Item         = ItemCard + {canonical_url, source, external_id?, published_at?, extra?: object, summary_original?, key_points: string[],
              language?, content_type?, structured?: Structured, caption?, page_text?, transcript?,
              ocr_text?, error?, created_at, collections: [{id, name, origin: Origin}],
              subtype?, source_summary?, source_tags: string[], community?, site_name?, edited_at?, text_partial: bool,
              card?: LinkCard, quote?: PostRef, in_reply_to?: PostRef}   # source fields from the SavedPost (D43); `tags` stays the AI tags
ItemDetail   = Item + {related: ItemCard[]}            # 3 nearest earlier saves; [] until the item has an embedding
CreateItemRequest = Go struct { sources.SavedPost (anonymous, embedded); Source string `json:"source,omitempty" enum:"app,extension,telegram" default:"app"`;
              ThumbnailURL string `json:"thumbnail_url,omitempty" maxLength:"2048"`; CollectionID *uuid.UUID `json:"collection_id,omitempty" format:"uuid"` }
              # Huma flattens the embedded struct's fields into this one object schema (as encoding/json does), so a bare SavedPost
              # is a valid body; `note` (≤5000) is SavedPost's own field, there is no second one
CreateItemResponse {item: ItemCard, duplicate: bool, requeued: bool, restored: bool}
Filters      {platforms?: Platform[], author? (matches author name or handle), collection_id?, tag?, from?: date-time, to?: date-time}
SearchResult {item: ItemCard, score: number}
SearchResponse {results: SearchResult[], mode_used: SearchMode, fell_back_to_keyword: bool}
AskRequest   {question (1..500), filters?: Filters}
AskResponse  {answer: string, citations: [{n: int, item: ItemCard}], fallback_results: ItemCard[],
              fell_back: bool, over_quota: bool}
Import       {id, platform: Platform (detected adapter slug, or `snipple` for a SavedPost file), format: string (`<slug>-export` for an official export, or `snipple.post.v1`), filename, status: uploaded|parsing|running|done|failed,
              total: int, searchable: int, waiting: int, failed: int, error?, created_at, finished_at?}
Collection   {id, name (1..100), origin: Origin, item_count: int, public_slug?, public_url?, created_at}
OutcomeItem  {name, quantities?: string[] (shopping_list only; [] when none), item_ids?: uuid[] (shopping_list only),
              address?: string (map only), item_id?: uuid (map only)}   # one struct; fields of the other kind are omitted
FolderOutcome {kind: shopping_list|map, items: OutcomeItem[], maps_urls: string[] ([] for shopping_list; each URL ≤9 waypoints for map)}
Reminder     {id, item: ItemCard, due_at, sent_at?}
Digest       {id, sent_at, items: ItemCard[]}
Usage        {month: string (YYYY-MM), saves, audio_seconds, asks, ai_tokens,
              limits: {saves, audio_seconds, asks}}       # -1 = unlimited
Me           {id, email?, timezone, digest: {enabled: bool, day: 0..6 (0=Sunday), hour: 0..23},
              plan: free|paid, usage: Usage, telegram_linked: bool, share_usage_data: bool, auto_file: bool}
ServerConfig {supabase_url, supabase_anon_key, web_app_url, billing_enabled: bool, upgrade_enabled: bool, push_enabled: bool,
              telegram_bot_username?, mcp_url, version, posthog_key?, posthog_host?,
              play_url? (string; the Google Play listing, config key android.play_url (A-02); empty when unset)}   # PostHog fields absent when off
TelegramLinkCode {code, deep_link, expires_at}
UrlResponse  {url}
```

**Operations** (operationId · method path · request → response · owning lane). Error codes: `<status> \`code\`` is the exact `code` the handler returns with `contract.Err`; a status listed without a code uses the default (the snake-case status text, e.g. 413 `request_entity_too_large`, 422 `unprocessable_entity` for Huma's own validation). Every `bearer` operation can also answer 401 `unauthorized` (A-06) or 401 `account_deleted` (A-06, after `deleteMe`); every operation can answer 500 `internal_error`.

| operationId | Route | Request → Response | Lane |
|---|---|---|---|
| `getConfig` | GET `/v1/config` (no auth) | → 200 ServerConfig | 7 (L7-10) |
| `listPlatforms` | GET `/v1/platforms` (no auth) | → 200 PlatformInfo[] (every registered adapter, from `sources.Registry`; clients show a generic icon for unknown slugs) | 2 |
| `getMe` | GET `/v1/me` | → 200 Me | 7 (L7-10) |
| `updateMe` | PATCH `/v1/me` | `{timezone? (IANA), digest?: {enabled?, day?, hour?}, share_usage_data?: bool, auto_file?: bool}` → 200 Me; 422 `bad_timezone` | 7 (L7-10) |
| `deleteMe` | POST `/v1/me/delete` | `{confirm: "DELETE"}` (`enum: [DELETE]`) → 204; 422 (Huma validation, default code); 502 `upstream_failed` (safe to retry) | 7 (L7-10) |
| `createItem` | POST `/v1/items` | CreateItemRequest → 201 CreateItemResponse (new) / 200 (duplicate); 400 `bad_url` (`sources.Parse` refused it); 404 `collection_not_found`; 422 `bad_platform`; 429 `rate_limited` (`RATE_LIMIT_ITEMS_PER_MINUTE`; quota never refuses a save here, the item goes `over_quota` later) | 1 |
| `uploadItem` | POST `/v1/items/upload` | multipart (`huma.MultipartFormFiles`): `meta` (a text form field holding the CreateItemRequest JSON, not a file part), `audio`? (≤25 MB, audio/* or video/mp4), `frames`? (≤3 parts, each ≤5 MB, image/jpeg/png/webp) → 201/200 CreateItemResponse; 413 `audio_too_large` / `frame_too_large` / `too_many_frames`; 415 `unsupported_media_type`; 429 `rate_limited` | 1 |
| `listItems` | GET `/v1/items` | query: `platform` (repeatable), `author`, `collection_id`, `tag`, `from`, `to`, `status` (repeatable), `opened`? (bool; `false` = only items never opened, `opened_at is null`; `true` = only opened; absent = all), `sort`? (`newest` (default) \| `oldest`, by `saved_at`, ties by `id`; D51, Clean-up mode), `cursor`, `limit` → 200 `{items: ItemCard[], next_cursor?}`; 400 `bad_cursor` | 1 |
| `getItem` | GET `/v1/items/{id}` | → 200 ItemDetail; 404 | 1 |
| `updateItem` | PATCH `/v1/items/{id}` | `{note: string ≤5000}` → 200 ItemCard | 1 |
| `deleteItem` | DELETE `/v1/items/{id}` | → 204 (archives: `record_status = 'archived'`) | 1 |
| `openItem` | POST `/v1/items/{id}/open` | → 200 `{item: ItemCard, deepening: bool}` (sets `opened_at`; enqueues `deepen_item` when depth=text and the platform has media) | 1 |
| `transcribeItems` | POST `/v1/items/transcribe` | `{item_ids: uuid[] (1..100)}` → 202 `{queued: int, skipped: int}` | 1 |
| `bulkItems` | POST `/v1/items/bulk` | `{item_ids: uuid[] (1..200), action: archive \| restore \| remind \| move, days?: 1..365 (remind), collection_id?: uuid (move)}` → 200 `{done: int, reminder_ids: uuid[]}` (`reminder_ids`: the reminders action `remind` created, in `item_ids` order; `[]` for other actions; D48, D51). Clean-up mode's undo sends the inverse (`restore` after `archive`; `move` back; `deleteReminder` for each id in `reminder_ids`) | 1 |
| `search` | GET `/v1/search` | query: `q` (1..500), `mode`? (default `DEFAULT_SEARCH_MODE`), `limit`? (default 10, max 50), filter params as `listItems` except `status` (search covers every status) → 200 SearchResponse | 1 |
| `exportData` | GET `/v1/export` | query `format=json|csv` → 200 `application/json` or `text/csv` stream (Huma `StreamResponse`) with `Content-Disposition: attachment` | 7 (L7-11) |
| `ask` | POST `/v1/ask` | AskRequest → 200 AskResponse | 6 |
| `createImport` | POST `/v1/imports` | multipart: `file` (≤100 MB; .zip, .json, .ndjson or .csv — any official export a registered `ExportParser` detects, or a `snipple.post.v1` JSON array / NDJSON file; no content-type restriction: the server sniffs bytes, since browsers send CSV as `application/vnd.ms-excel`), `platform`? (a slug; detected when absent) → 202 Import; 413 (default code); 415 `unsupported_file`; 422 `unrecognised_export`; 429 `too_many_imports` (3 running per user) | 2 |
| `listImports` | GET `/v1/imports` | → 200 Import[] | 2 |
| `getImport` | GET `/v1/imports/{id}` | → 200 Import (clients poll every 2 s while status is uploaded, parsing or running) | 2 |
| `listCollections` | GET `/v1/collections` | → 200 Collection[] | 6 |
| `createCollection` | POST `/v1/collections` | `{name}` → 201 Collection; 409 `name_taken` | 6 |
| `updateCollection` | PATCH `/v1/collections/{id}` | `{name}` → 200 Collection; 409 `name_taken` | 6 |
| `deleteCollection` | DELETE `/v1/collections/{id}` | → 204 (archives: `record_status = 'archived'`) | 6 |
| `addCollectionItems` | POST `/v1/collections/{id}/items` | `{item_ids: uuid[] (1..200)}` → 204 | 6 |
| `removeCollectionItem` | DELETE `/v1/collections/{id}/items/{item_id}` | → 204 (archives: `record_status = 'archived'`) | 6 |
| `publishCollection` | POST `/v1/collections/{id}/publish` | → 200 Collection (slug set) | 6 |
| `unpublishCollection` | DELETE `/v1/collections/{id}/publish` | → 200 Collection | 6 |
| `getFolderOutcome` | GET `/v1/collections/{id}/outcome` | query `kind=shopping_list\|map` → 200 FolderOutcome; 402 `paid_feature` for a free user when `BILLING=on` (D48); 404 (folder not visible) | 6 |
| `createReminder` | POST `/v1/reminders` | `{item_id, days?: 1..365, due_at?}` (exactly one) → 201 Reminder; 422 `days_or_due_at` (none or both); 422 `invalid_due_at` (in the past) | 6 |
| `listReminders` | GET `/v1/reminders` | → 200 Reminder[] (unsent, by due_at) | 6 |
| `deleteReminder` | DELETE `/v1/reminders/{id}` | → 204 (archives: `record_status = 'archived'`) | 6 |
| `getLatestDigest` | GET `/v1/digests/latest` | → 200 Digest; 404 none yet | 6 |
| `markDigestOpened` | POST `/v1/digests/{id}/opened` | → 204 | 6 |
| `registerDevice` | POST `/v1/devices` | `{fcm_token (1..4096)}` → 204 (Android only; the web app has no push in v1) | 6 |
| `unregisterDevice` | DELETE `/v1/devices` | query `fcm_token` → 204 (sign-out; archives the device row, so no push goes to it) | 6 |
| `createTelegramLinkCode` | POST `/v1/telegram/link-code` | → 201 TelegramLinkCode (8 chars `[A-Z2-9]`, 15 min); 404 `telegram_disabled` (no bot token) | 3 |
| `unlinkTelegram` | DELETE `/v1/telegram/link` | → 204 | 3 |
| `createCheckoutSession` | POST `/v1/billing/checkout` | → 200 UrlResponse (Dodo hosted checkout); 404 `billing_disabled`; 409 `upgrade_unavailable` when `BILLING_UPGRADE_ENABLED=false` | 7 |
| `createPortalSession` | POST `/v1/billing/portal` | → 200 UrlResponse (Dodo customer portal); 404 `billing_disabled`; 409 `no_customer` | 7 |
| `dodoWebhook` | POST `/v1/payments/webhook` (no auth) | headers `webhook-id`, `webhook-timestamp`, `webhook-signature`; `RawBody []byte` (≤64 KB) → 200; 400 `invalid_signature` (bad signature or timestamp older than 5 min); 404 `not_found` when `BILLING=off` | 7 |

**Raw routes** (plain `http.Handler`s on the same mux, contributed by the owning lane's module through the `routes` fx group, A-07; listed in the spec's `x-raw-routes`):

| Route | Lane | Notes |
|---|---|---|
| `GET /healthz` | A | Huma op, no auth, not under `/v1` |
| `GET /platform-icons/{slug}.svg` | 2 | icons embedded in each adapter package; `PlatformInfo.icon_url` points here |
| `GET /c/{slug}` | 6 | server-rendered HTML, no auth, no JS |
| `POST /mcp`, `GET /mcp`, `DELETE /mcp` | 6 | streamable HTTP; MCP-token auth (A-06 `KindMCP`) |
| `GET /.well-known/oauth-protected-resource` (and `…/mcp`) | 6 | no auth |
| `GET /.well-known/assetlinks.json` | 7 (L7-10) | no auth; Android App Links for `/items/*` (D41) |
| `/admin/river/` | Phase C (C-04) | riverui; HTTP basic auth inside the app (user `admin`, password `ADMIN_PASSWORD`, constant-time compare; disabled when empty; architecture decisions 39, 41), since hosted has no Caddy and a browser dashboard cannot send bearer tokens |

If S1 rejects the Supabase OAuth server, Lane 6 adds `listTokens` GET `/v1/tokens`, `createToken` POST `/v1/tokens` (`{name}` → 201 `{id, name, token}` shown once), `revokeToken` DELETE `/v1/tokens/{id}` through the contract-change process (Lane 6 fallback ticket).

- [ ] **Step 1: Failing tests** in `contract_test.go`: `TestEveryOperationRegistered` (register with empty `Handlers`; `api.OpenAPI().Paths` contains every route in the table, and the set of operationIds equals `contract.OperationIDs()` (a list kept next to the operations, so Lane 6's conditional token operations extend it in one place) and includes the 41 in the table, among them `bulkItems` and `getFolderOutcome`; `len(contract.OperationIDs()) == 41` while the S1 token operations are absent); `TestSavedPostSchemaWritten` (on `contract.SavedPostJSONSchema(api)`: parses as JSON; `$schema` = `https://json-schema.org/draft/2020-12/schema`; `$id` = `https://github.com/caygnus/snipple/blob/main/api/schemas/saved-post.v1.json`; `$defs` has `Author`, `MediaHint`, `CaptionTrack`, `LinkCard`, `PostRef`; the bytes contain no `#/components/`; every `$ref` starts with `#/$defs/` and names a key of `$defs`. Behaviour through Huma's own validator (`huma.Validate` with the API's schema registry): accepts `{"url": "https://example.com/a"}`, rejects `{}` and `{"url": "x", "platform": "Not A Slug"}`); `TestCreateItemAcceptsBareSavedPost` (`humatest`: `POST /v1/items` with `{"url": "https://example.com/a"}` → 501, and with `{"url": "https://example.com/a", "note": "n", "source": "extension", "collection_id": "<a uuid>"}` → 501, i.e. both pass validation; the `CreateItemRequest` schema has `url` and `note` as direct properties and exactly one `note`); `TestFolderOutcomeSchema` (the `getFolderOutcome` 200 schema is `FolderOutcome`, requires `kind`, `items`, `maps_urls`; `OutcomeItem` requires only `name`); `TestFolderFields` (`Collection` requires `origin` with `enum: [user, auto, import]`; `Me` requires `auto_file`; the `updateMe` body has optional `auto_file`; `ItemCard` has optional `source_gone_at`, `format: date-time`); `TestStubReturns501` (`humatest`: `GET /v1/items` → 501, body `code = "not_implemented"`); `TestMergeConflictNamesOperation` (two parts both setting `CreateItem` → error contains `createItem`); `TestServerErrorBodyIsGeneric` (a handler returning `errors.New("db password=x")`, request wrapped in `reqctx.With(ctx, "req-1")` → 500 body has no `password`, log entry `api_failed` has `request_id = "req-1"`); `TestValidationFromTags` (`POST /v1/items` with a 3000-char `url` → 422); `TestCleanUpContract` (D51; from `api.OpenAPI()`: `listItems` has query parameter `opened` of type `boolean` and `sort` with `enum: [newest, oldest]` and `default: newest`; the `ItemCard` schema lists `opened_at` as required, `format: date-time`, and accepts `null`; the `bulkItems` 200 body schema requires `done` (integer) and `reminder_ids` (array of `format: uuid`); `humatest`: `GET /v1/items?sort=random` → 422, `GET /v1/items?opened=maybe` → 422, `GET /v1/items?opened=false&sort=oldest` → 501 `not_implemented`, i.e. it passed validation); `TestServerConfigPlayURL` (the `ServerConfig` schema has an optional string `play_url`).
- [ ] **Step 2:** FAIL. **Step 3:** Write the types, operations, `Handlers`, `Merge`, `Register`, `NewAPI`, error override, `openapi` mode. **Step 4:** PASS.
- [ ] **Step 5:** `bun run gen` writes `api/openapi.yaml` and `packages/api-client/src/schema.d.ts`; write `createApiClient` and its Vitest tests `adds bearer header when a token exists`, `omits header when getter returns null`.

Folders (D46) and the v1 additions (D48: `bulkItems`, `getFolderOutcome`, `source_gone_at`) are in the schemas and operations above. Apps label collections "Folders"; the API keeps the name `collections`.

**Done when:** `bun run gen:check` is clean after a second run; `cd server && go test ./internal/contract/` passes (including `TestEveryOperationRegistered` with 41 operations and `TestCleanUpContract`); `bun run --cwd packages/api-client test` passes.
