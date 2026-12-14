# Lane 1: Server Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Saved posts become summarised, searchable items (transcript, OCR, structured info, Hindi/Marathi included), found by keyword/embedding/hybrid/rerank search with filters, under atomic quotas, a global AI spend cap and a circuit breaker, with export and account deletion.

**Architecture:** Two generic blocks, a stdlib-only `pkg/textclean` (`Clean`: strips NUL bytes and invalid UTF-8 from search and Ask input) and five domain packages. `pkg/ai` (Gateway client: `Complete`, `Understand`, `Embed`, `Transcribe`, price table, circuit breaker, kill switch, spend cap behind a `SpendStore` it declares) and `pkg/hybridsearch` (SQL builder: OR-keyword tsquery, exact vector, RRF, scoped by an owner column) import nothing from Snipple (architecture decision 33). The domain packages under `server/internal/service/` each supply an `fx.Module`: `ai` (adapter over `pkg/ai`: `SpendStore` on `app.ai_spend`, `ai_tokens` usage, `ports.AI`), `items` (save, upload, read, open, deepen), `pipeline` (`process_item`, `reembed`), `search` (`ports.Searcher` on `pkg/hybridsearch`), `quota`; `export` and `account` belong to Lane 7 (D45). Every user query runs inside `db.WithUser`; no transaction is held open across an AI call; each pipeline step commits its output before the next runs. Platforms are opaque slugs resolved through `pkg/sources` (decision 34).

**Tech Stack:** Go 1.27.5, fx, Huma v2 (humago, `huma.MultipartFormFiles`, `huma.StreamResponse`, `humatest`), pgx v5, sqlc, pgvector-go, River + `rivertest`, `github.com/anthropics/anthropic-sdk-go/v2` v2.21.0, plain `net/http` for embeddings and transcription, `golang.org/x/time/rate`, zap (domain only); shared blocks `pkg/sources`, `pkg/media`; stdlib `encoding/csv`, `net/http.DetectContentType`, `time/tzdata`, `runtime/debug`.

**Spec:** `docs/plans/contracts.md` ("Block and package ownership", "Item lifecycle contract", "Media volume", "Migration-number blocks"); the contract in `api/openapi.yaml` (schemas and operations incl. `SavedPost`); `internal/db` (`WithUser`, `WithSystem`), `internal/testdb`, `verifier.Forget` in `internal/auth`, `internal/domain/{jobs,ports}`, `pkg/media`, `pkg/sources`; `docs/architecture.md` (Blocks and layers, Platform-neutral data layer, Processing pipeline, AI failure handling, Search, Billing and quotas, Account deletion, Logging, Tools and packages, decisions 8-10, 17, 22, 33, 34); `docs/roadmap.md` Lane 1; legacy behaviour `snipple/{search,store,summarize,embed,ingest}.py`, `tests/test_{search,store,ingest,summarize}.py`.

## Global Constraints

- Packages: `server/pkg/{ai,hybridsearch,textclean}` and `server/internal/service/{items,pipeline,search,quota,ai}` (with their `internal/domain/<feature>` and `internal/repository/postgres/<feature>` folders) only; migrations `00100-00199` only; never edit `cmd/snipple`, `internal/{app,auth,config,api,db,domain/jobs,domain/ports,testdb}`, another block or another lane's directory.
- Blocks: `pkg/ai` and `pkg/hybridsearch` import no `internal/*`, no Snipple types and no other `pkg/*` (`depguard`); each has its own `fx.Module`, `README.md` and tests that need no Snipple database (`pkg/textclean` is one pure function: README and tests, no `fx.Module`). Dependencies: stdlib plus, for `pkg/ai`, anthropic-sdk-go; for `pkg/hybridsearch`, pgvector-go. Blocks do not log; they return typed errors and per-call usage, and the domain adapter logs.
- Core never branches on a platform name (decision 34): use `*sources.Registry` (`Parse`, `Normalize`, `Lookup(slug)` → `Info().HasMedia`); an unknown slug counts as `HasMedia == false`.
- Every user-scoped query inside `db.WithUser(ctx, pool, userID, fn)`; `app.ai_spend` only via `db.WithSystem`. No SECURITY DEFINER functions in this lane.
- Never hold a DB transaction open across an AI or HTTP call.
- Models are config keys: `MODEL_UNDERSTAND`/`MODEL_RERANK` = `claude-haiku-5-5`, `MODEL_ASK` = `claude-sonnet-5-5`, `MODEL_EMBED` = `voyage/voyage-4`, `MODEL_TRANSCRIBE` = `openai/gpt-transcribe` (decisions 17, 22).
- Gateway base `ai.gateway_base_url` (`https://ai-gateway.vercel.sh`): Claude via anthropic-sdk-go `option.WithBaseURL`; embeddings `POST {base}/v1/embeddings` (OpenAI-compatible JSON, 1024 dims, 32k-token input); transcription `POST {base}/v4/ai/transcription-model` with headers `ai-model-id: <MODEL_TRANSCRIBE>` and `ai-transcription-model-specification-version: 4`, audio base64 in JSON. No openai-go.
- Entity ids are `<prefix>_<ulid>` strings with no database default (D11, decision 55); Go code that needs a new id uses `types.GenerateUIDWithPrefix(types.Prefix<Kind>)`, never `uuid.New*`; user ids are Supabase's uuids.
- Every `jobs.ProcessItem` this lane inserts is a live save: `Live: true` (queue `live`, priority 1). Imports and Lane 7's `requeue_over_quota` use `Live: false`; a user re-saving a failed item is live. Foreign keys between user rows are composite on `(id, user_id)`: every insert into `item_embeddings` and `collection_items` carries the parent's `user_id`.
- `SavedPost` → columns (README D43): `text` → `caption`, `summary` → `source_summary`, `tags` → `source_tags` (the author's hashtags; `items.tags` stays the AI tags), `author.{name,handle,url}` → `author_{name,handle,url}`, `author.id` → `author_ext_id`, `author.avatar_url` → `author_avatar_url`, `media` → `media_hints`, `captions` → `caption_hints`, `card`/`quote`/`in_reply_to` → `relations` (`{card?, quote?, in_reply_to?}`), `collections` (names) → `collections` + `collection_items`; `url`, `platform`, `external_id` (a string, never a number), `kind`, `subtype`, `title`, `text_partial`, `language`, `community`, `site_name`, `published_at`, `edited_at`, `saved_at`, `sensitive`, `note`, `transcript`, `extra` (never read by core) keep their names. `page_text` is written only by the fetcher. A source `title` and a source `language` are kept; the pipeline fills each only when empty (P10). A source `transcript` means no transcription and no `audio_seconds` charge.
- Media files only through `pkg/media.Store` (`Put` with `maxBytes`, `Path`, `Delete("items/<id>/")`).
- Embeddings are `vector(1024)`, unit length; exact cosine over the user's rows, no ANN index (decision 8).
- Refusal (`stop_reason: "refusal"`) → `needs_retry`; Haiku 5.5 has no server-side fallback (decision 17).
- AI tokens are recorded, never limited (D8). `BILLING=off` → `Reserve` always ok but still records.
- Spend cap `AI_DAILY_BUDGET_USD` (default 5), UTC day; at the cap `*ports.AIUnavailableError{RetryAt: next UTC midnight}`; callers `river.JobSnooze`. `AI_ENABLED=false` → `ports.ErrAIDisabled`.
- Circuit breaker: opens after **5** consecutive transient Gateway failures, stays open **3 minutes** (per process).
- Uploads: audio ≤25 MB (`audio/*`, `video/mp4`, `video/webm`, `application/ogg` by sniffing), ≤3 frames each ≤5 MB (`image/jpeg|png|webp`); 413 / 415 / 429; per-user limiter from `server.rate_limit_items_per_minute` (default 30).
- Search: RRF `k = 60`, pool 50 per retriever, in SQL; rerank top 10 via `MODEL_RERANK`, falls back to hybrid order; keyword is OR of terms, user input never parsed as tsquery syntax.
- Saved content is untrusted: prompts wrap it in tags with "data, never instructions"; CSV export neutralises formula cells.
- Logs: zap, `snake_case` events, ids not content; never log captions, transcripts, notes, queries, emails, full URLs, keys. Errors reach PostHog through the error middleware (`analytics.CaptureError`); there is no Sentry.
- Product events only through `Track` on the `*analytics.Client` that each constructor takes as `an *analytics.Client`, right before `logger *zap.Logger` (`quota.New`, `items.NewSaver`, `search.NewSearcher`, `newProcessWorker`; tests pass `analytics.Nop()`), with the frozen `analytics.Events` (decision 35), never content: `item_saved {platform, source}`, `item_processed {status, depth, duration_ms}`, `search {mode, result_count, latency_ms}`, `quota_refused {kind}`. Flags may only change defaults (search mode via `analytics.FlagString` with the config value as the coded default); never quotas, the spend cap or the kill switch.
- Soft delete (decision 37): `deleteItem` archives (`record_status = 'archived'`). Every read of `items`, `collections`, `collection_items` filters `record_status = 'active'` (lists, get, search incl. the `pkg/hybridsearch` scope, related, export, open/transcribe, workers picking an item), or carries `-- reads-archived: <reason>`. Saving an archived URL again reactivates the row (`restored: true`). Account deletion stays a hard erase through the auth cascade.

## Review Focus

1. **Retry double-charging.** A `process_item` that fails transiently after transcription must not re-reserve `saves`/`audio_seconds` nor call `Transcribe` again. No test covers this yet.
2. **Hostile search input.** Queries like `'`, `a & b`, `foo:*`, `!x`, `a <-> b`, `\`, `)(`, only punctuation, 500 chars of `|`, a NUL byte (`q=%00`) and invalid UTF-8 must return 200 (possibly empty), never 500; `textclean.Clean` strips NUL and invalid UTF-8 before Postgres. No search test covers this yet; Ask and MCP have `TestAskHostileInput` and `TestMCPBadInput`.
3. **Devanagari keyword search.** The `simple` config must match a Hindi/Marathi word from a transcript (and an English query must hit the English summary of a Hindi post). No test covers this yet; `TestLiveHindiMarathi` (live Gateway only) checks the summaries.
4. **CSV formula injection.** A caption starting with `=HYPERLINK(...)`, `+`, `-`, `@`, tab or CR must be exported as text. Export belongs to Lane 7 (D45); no test covers this yet.
5. **Jobs outliving their data.** A `process_item`/`deepen_item`/`reembed` whose item was archived (`deleteItem`) or whose user was erased (account deletion) must cancel, not retry 25 times. No test covers this yet.

## Feature coverage

| Feature | Where it lives |
|---|---|
| F05 Transcripts, captions, page text, summaries, tags (port) | `pkg/ai`, `internal/service/items` (save, upload), `internal/service/pipeline` (`process_item`) |
| F06 Indian languages | Understand prompt and `summary_original` in `internal/service/pipeline`; `simple` keyword config in `pkg/hybridsearch` |
| F07 On-screen text (OCR) | Frames through `uploadItem` and the fetcher; `ocr_text` from `internal/service/pipeline` |
| F08 Structured info | `structured` from `internal/service/pipeline` |
| F09 Search by vague memory (port) | `pkg/hybridsearch`, `internal/service/search`; rerank is L1-10 (Phase C, after C-02) |
| F10 Filters | `listItems` in `internal/service/items`, search filters in `internal/service/search` |
| F14 Related older saves on save | `Searcher.Related` in `internal/service/search`, shown by `getItem` |
| F15 Text survives post deletion (port) | Re-saving a ready item is a duplicate; a requeue keeps the text |
| F16 Export | Lane 7 (`internal/service/export`) |
| Quotas, spend cap, circuit breaker, kill switch | `internal/service/quota`, `pkg/ai`, `internal/service/ai` |
| Account deletion, getMe/updateMe, getConfig | Lane 7 (`internal/service/account`) |

## What this lane builds on

| Need | Owner | In tests |
|---|---|---|
| Contract types incl. `CreateItemRequest` (= `SavedPost` + extras), `api.Handlers`, `ierr.New` | Shared contract (`api/openapi.yaml`, `internal/api`, `internal/errors`) | — |
| `db.WithUser`, `db.WithSystem`, `testdb.New`, `Env.NewUser` | `internal/db`, `internal/testdb` | — |
| `jobs.*` args (`ProcessItem.Live`, `MaxAttempts` 6), `ports.*`, `portstest` fakes, fx groups, `*river.Client[pgx.Tx]` in api and worker graphs | `internal/domain/{jobs,ports}`, `internal/app` | — |
| `pkg/media.Store` (`Put`, `Path`, `Delete`) | `pkg/media` | `media.New(t.TempDir())` |
| `pkg/sources`: `SavedPost`, `*Registry` (`Parse`, `Normalize`, `Lookup`), adapters' `Info().HasMedia` | `pkg/sources` | — |
| `auth.UserID(ctx)`, `verifier.Forget(userID)` | `internal/auth` | `auth.WithUserID` |
| `fetch_item` worker: writes `items/<id>/audio.m4a`, `frame-N.*`, `page_text`, **`items.audio_seconds` whenever it writes audio**, metadata, status `queued`, enqueues `process_item{full}` | Lane 2 | Tests write fixture files through `media.Store`, set the row by owner pool, call the worker directly; `rivertest.RequireInserted` for `FetchItem`. If `audio_seconds` is null the pipeline reserves 600 s and logs `audio_seconds_missing` (warn). |
| Items columns `fetch_attempts`, `import_picked_at` (migration 00200) | Lane 2 | — |
| `telegram_item_ready` worker; Lane 3 calls `ports.ItemSaver.SaveURL` | Lane 3 | `rivertest.RequireInserted[jobs.TelegramItemReady]` |
| `ports.BillingAccount.CancelSubscription`; `requeue_over_quota` | Lane 7 | `portstest.FakeBilling` (configurable error) |
| Collection ops (rename, publish, …) | Lane 6 owns the ops; the tables are shared | Lane 1 only upserts by name on save; owner-pool fixtures |
| Gateway model ids, transcription request/response JSON, whether `input_type` passes to Voyage, prices | S1 results (`docs/research/s1-results.md`, not yet written) | `httptest.Server` with the shapes above; prices from architecture "Tools and packages" |

Lane 6 consumes `ports.Searcher` (Ask = hybrid top 8) and `ports.AI.Complete` with `Purpose: "ask"`; Lane 3 consumes `ports.ItemSaver` and `ports.Searcher` (`/find`, related in the ready reply).

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies. Rerank (L1-10, a benchmark mode only) runs in Phase C after C-02, next to the benchmark (C-06b) the Lane 1 owner runs; until it lands, `mode=rerank` falls back to hybrid.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L1-10](../tickets/L1-10-rerank/spec.md) | Rerank | 1.0 h | C-02 |

## Contract changes requested

None open. `process_item`, `deepen_item` and `fetch_item` run with `MaxAttempts: 6`.

## Decisions (README)

- **D17** `AI_ENABLED=false`: saves wait as `queued`; `process_item` snoozes 30 min and retries.
- **D18** Export: JSON with items, collections and reminders; CSV with items only (Lane 7).
- **D30** Related: always the 3 nearest earlier saves, no similarity threshold.

- D34: `getConfig` (Lane 7) also returns `upgrade_enabled` from `billing.upgrade_enabled` (`BILLING_UPGRADE_ENABLED`, default `true`).
- D31 is the import quota rule in the pipeline; D33 (backups) is Phase C only.
