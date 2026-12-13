# L1-05: createItem and ItemSaver.SaveURL Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** createItem and ItemSaver.SaveURL

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-05: createItem and ItemSaver.SaveURL

Depends on: L1-01 · Blocks: L1-06, L1-07a, L1-08b, L1-14 · Parallel with: L1-02, L1-03a, L1-03b, L1-09 · Size: 2.5 h · Features: F05, F15

**Files**
- Create: `server/internal/service/items/save.go`, `server/internal/service/items/firstjob.go`, `server/internal/service/items/ratelimit.go`, `server/internal/api/v1/items/handlers.go`, `server/internal/service/items/save_test.go`
- Modify: `server/internal/repository/postgres/items/queries.sql`, `server/internal/app/services.go`

**Interfaces**
- Produces: `items.NewSaver(pool *pgxpool.Pool, rc *river.Client[pgx.Tx], reg *sources.Registry, store *media.Store, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) *items.Saver` (frozen name; `fx.As(new(ports.ItemSaver))` and as `*items.Saver`); `(*Saver).SaveURL` (port); `(*Saver).save(ctx, userID uuid.UUID, r saveInput) (ports.SaveResult, error)` shared by createItem, uploadItem, SaveURL, where `saveInput` = `dto.CreateItemRequest` + `HasAudio bool`, `Frames int`, `writeMedia func(itemID uuid.UUID) error`.
- Mapping: A-04's `SavedPost` → columns line (Global Constraints above), written once in `items.postColumns(p sources.SavedPost) postCols` and used by both the insert and the existing-row fill. `CreateItemRequest` = `SavedPost` + `{source? (default app), thumbnail_url?, note?, collection_id?}`; `saved_at` defaults to now; `title` kept as given; `note` is the request's `note` (for `ports.SaveRequest`, `SaveRequest.Note` wins over `Post.Note`); `relations` is written only when at least one of `card`, `quote`, `in_reply_to` is set; `media_hints`, `caption_hints`, `relations` and `extra` are stored as the JSON received. `ports.SaveRequest{Post, Source, ThumbnailURL, Note}` (Telegram) has the same shape and goes through the same mapping.
- `firstJob(info sources.Info, hasText, hasAudio bool, frames int) river.JobArgs` (phase-a "which job comes first"; no platform names; `hasText` = the post has `text`, `summary` or `transcript`): audio → `jobs.FetchItem{Want:"prepare", Live:true}`; frames only, or `text` present and `info.HasMedia == false` → `jobs.ProcessItem{Depth:"full", Live:true}`; else `jobs.FetchItem{Want:"media", Live:true}`. `info` from `reg.Lookup(platform)`; an unknown slug gets `Info{HasMedia: false}`.
- Rate limiter: `newLimiter(perMinute int)`; per user `rate.NewLimiter(rate.Limit(float64(n)/60), n)`; applies to createItem and uploadItem only (Telegram has its own flood limits). Map pruned of entries idle > 10 min when it exceeds 10,000 users (known limit, state it in the PR: in-memory per api process; move to Postgres if api runs >1 replica).
- `save` algorithm, all in one `WithUser` tx so the job commits with the row:
  1. `sources.Normalize(post, reg)` → `(post, ref)`; URL error → 400 `bad_url`; bad slug → 422 `bad_platform` (the Huma pattern catches most). Unknown slugs are accepted with `web` canonical rules. `source = import` is not accepted (contract enum).
  2. `insert … on conflict (user_id, canonical_url) do nothing returning id` with `status = 'queued'`, `url = ref.Original`, `canonical_url = ref.Canonical`, `platform`, `external_id = coalesce(post.external_id, ref.ExternalID)`, mapped fields.
  3. New row: `writeMedia(id)` (uploads); collections: `collection_id` (not the user's → 404 `collection_not_found`) plus each name in `collections` (≤20: the contract's `maxItems: 20` makes 21 a 422 before `save` runs; `SaveURL` truncates to the first 20) upserted (the `id` is `types.GenerateUIDWithPrefix(types.PrefixFolder)`, unused on conflict) with `insert into app.collections (id, user_id, name) … on conflict (user_id, lower(name)) where record_status = 'active' do nothing` (A-04's partial unique index) then selected case-insensitively (`lower(name) = lower(@name)`); `collection_items` rows carry `user_id` (composite FKs); `InsertTx(firstJob)`; result `Duplicate=false`, HTTP 201.
  4. Existing row: append the note (`old + "\n" + new`, legacy `add_note`) when non-empty and not already the suffix; fill only empty `caption`, `title`, `author_*` (including `author_ext_id`, `author_avatar_url`), `external_id`, `kind`, `subtype`, `source_summary`, `language`, `source_tags` (when `{}`), `community`, `site_name`, `published_at`, `edited_at`, `transcript`, `thumbnail_url`, `media_hints`, `caption_hints`, `relations`, `extra`; `text_partial` is taken from the save only when it fills `caption`; `sensitive` becomes true when the save says so and is never cleared; add new collection names (never overwrite or null stored text: F15). If status ∈ `failed`, `needs_retry`, `blocked` → set `queued`, `error = null`, `writeMedia`, `InsertTx(firstJob)`, `Requeued=true`. Any other status → nothing enqueued, uploaded files discarded. HTTP 200, `Duplicate=true`.
  5. Archived row (`record_status = 'archived'`): reactivate it (`record_status = 'active'`, `restored = true`) keeping its data, then apply step 4 (fills, note, requeue only for `failed`/`needs_retry`/`blocked`; a `ready` item is not reprocessed). The collection upsert is the one in step 3 (`on conflict (user_id, lower(name)) where record_status = 'active'`); an archived `collection_items` link is reactivated on re-add.
  6. Log `item_saved` with `item_id`, `platform`, `source`, `duplicate`, `requeued`, `restored`; `s.an.Track(ctx, userID, "item_saved", map[string]any{"platform": platform, "source": source})` for new and restored rows.
- Handler `CreateItem` → limiter (429 `rate_limited`) → `save` → `CreateItemResponse{item: Cards([id])[0], duplicate, requeued, restored}`; status 201 or 200 by setting the output's status field per Phase A's type.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`humatest` over `api.Register` with this package's handlers + `rivertest`):
  - `TestCreateNewQueuesFetch`: `https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz` → 201, card `status = "queued"`, `platform = "instagram"`; `rivertest.RequireInsertedTx[*jobs.FetchItem]` with `Want = "media"`, `Live = true`.
  - `TestCreateTextPostQueuesProcess`: `https://blog.example/post` with `text` (web adapter, `HasMedia == false`) → `ProcessItem{Depth:"full", Live:true}` on queue `live` priority 1, no `FetchItem`; same URL without `text` → `FetchItem{Want:"media"}`.
  - `TestCreateSavedPostMapping`: a full D43 `SavedPost` (`author {id: "6582536342634676230", name, handle, url, avatar_url}`, `external_id: "7253412088251534594"`, `kind: "video"`, `subtype: "short"`, `text`, `text_partial: true`, `summary`, `language: "hi"`, `tags: ["poha"]`, `community`, `site_name`, `published_at`, `edited_at`, `saved_at`, `sensitive: true`, `note`, `transcript: "शब्द"`, `captions [{url, language: "hi", auto: true}]`, `card {url, title}`, `quote {url, text, author {handle}}`, `extra {"likes": 3}`, `media [{kind: video, url, duration: 31.5, thumbnail_url}]`, `collections ["recipes", "later"]`, `title`) → each column set as mapped (`external_id` = `'7253412088251534594'` exactly, `author_ext_id` the same string, `source_tags = {poha}`, `tags = {}`), `extra`, `media_hints` and `caption_hints` stored verbatim, `relations` = `{card, quote}` with no `in_reply_to` key; the response card has `kind: "video"`, `sensitive: true`, `author.id`; two collections created and linked; a second save naming `"Recipes"` reuses the `recipes` collection (case-insensitive, A-04's `(user_id, lower(name))` index).
  - `TestCreateUnknownPlatform`: `{url: "https://forum.example/t/1", platform: "my-forum", text: "…"}` → 201, `platform = "my-forum"`, canonical by web rules; `platform: "Bad Slug"` → 422.
  - `TestResaveReadyIsDuplicate` (F15): ready item with transcript "original words" and `language = 'mr'`; POST same URL variant (`?utm_source=x`) with empty caption, `transcript: "new"`, `language: "en"`, `summary: "s"` and `sensitive: true` → 200, `duplicate = true`, `requeued = false`; no job of any kind inserted; transcript, language and caption unchanged; `source_summary = 's'` and `sensitive = true` filled.
  - `TestResaveFailedRequeues`: for each of `failed`, `needs_retry`, `blocked` → 200, `requeued = true`, status `queued`, first job inserted again, existing `summary` and `note` kept, new note appended on a new line.
  - `TestArchivedResaveRestores`: archived ready item → 200, `restored = true`, `record_status = 'active'`, summary kept, no job inserted; archived `failed` item → `restored = true`, `requeued = true`, first job inserted.
  - `TestCreateItemSavedTracked`: `analytics.New` against a fake PostHog server gets one `item_saved` with props exactly `{platform, source}` (no URL, no text).
  - `TestResaveProcessingNoJob`: status `processing` → duplicate, nothing enqueued.
  - `TestCreateBadURL`: `javascript:alert(1)` and `http://127.0.0.1/x` → 400 `bad_url`.
  - `TestCreateRateLimited`: `RATE_LIMIT_ITEMS_PER_MINUTE=2` → third POST 429 `rate_limited`; another user still 201.
  - `TestCreateConcurrentSameURL`: 10 goroutines same URL → exactly one 201, nine 200, one row.
  - `TestCreateForeignCollection`: B's collection id → 404, no item row.
  - `TestCreateTooManyCollections`: 21 names → 422, no item row; `SaveURL` with 21 names → 20 collections linked.
  - `TestSaveURLTelegram`: `SaveURL(source:"telegram")` → `SaveResult.Status = "queued"`; no rate limit applied.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

Other tests build the saver with `analytics.Nop()` and `zap.NewNop()`.

**Done when:** `cd server && go test ./internal/service/items/ -run 'Create|Resave|SaveURL' -count=1` → `ok`.
