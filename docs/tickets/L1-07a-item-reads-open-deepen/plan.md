# L1-07a: Item reads, note, delete, open, transcribe, deepen_item Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Item reads, note, delete, open, transcribe, deepen_item

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-07a: Item reads, note, delete, open, transcribe, deepen_item

Split from L1-07 (part 1 of 2; L1-07b adds the bulk endpoint). Depends on: L1-05 · Blocks: L1-07b, L1-08b, L1-14 · Parallel with: L1-06, L1-08a, L1-09 · Size: 2 h · Features: F10, F14

**Files**
- Create: `server/internal/service/items/read.go`, `server/internal/service/items/deepen.go`, `server/internal/service/items/read_test.go`, `server/internal/service/items/isolation_test.go`
- Modify: `server/internal/api/v1/items/handlers.go`, `server/internal/repository/postgres/items/queries.sql`, `server/internal/app/services.go`, `server/internal/service/items/cards.go` (L1-01's mapping gains `opened_at`)

**Interfaces**
- Consumes: `ports.Searcher.Related` (L1-09; `portstest.FakeSearcher` until then).
- `listItems`: keyset on `(saved_at desc, id desc)`; cursor = base64url of `<saved_at RFC3339Nano>|<id>`, malformed → 400 `bad_cursor`; `limit` default 30 max 100, query `limit+1` to set `next_cursor`; filters `platform[]`, `author` (matches name or handle: `lower(author_name) = lower(@author) or lower(author_handle) = lower(ltrim(@author, '@'))`), `collection_id` (`exists` on `collection_items`), `tag` (`@tag = any(tags)`), `from`/`to` on `saved_at`, `status[]`, `opened` (decision 51: `false` → `opened_at is null`, `true` → `opened_at is not null`, absent → no filter). `sort` (decision 51): `newest` (default) keeps `(saved_at desc, id desc)` and the cursor condition `(saved_at, id) < (@cursor_saved_at, @cursor_id)`; `oldest` orders `(saved_at asc, id asc)` with `(saved_at, id) > (@cursor_saved_at, @cursor_id)`; the cursor format is the same and the client sends the same `sort` on every page. `opened` and `sort` are `listItems` only. The same filter SQL fragment (without `opened`) is used by `search` (copied into its `queries.sql`; sqlc cannot share fragments).
- `items.Cards`: `CardsByIDs` also selects `opened_at`; the card's `opened_at` is always present: the time (RFC 3339) or `null` when never opened (A-03's `ItemCard`, decision 51, Clean-up mode).
- `getItem` → `ItemDetail` with `collections` (each `{id, name, origin}`, `origin` from `app.collections.origin`; A-03 D46) and `source_gone_at` (from the column, key omitted when null; A-03 decision 48) and `related = Searcher.Related(user, id, 3)` (empty when the item has no embedding). The D43 source fields map back from their columns: `subtype`, `source_summary`, `source_tags` (`[]`, never null), `community`, `site_name`, `edited_at`, `text_partial`, and `card`, `quote`, `in_reply_to` read from `relations`. `media_hints` and `caption_hints` are never returned (fetch hints).
- `updateItem` → replaces `note`; if the item has an embedding, `InsertTx(jobs.Reembed{UserID, ItemIDs: [id]})`.
- Every query here reads only `record_status = 'active'` items (and active `collection_items` for `collections` and the collection filter); an archived item is 404 everywhere.
- `deleteItem` → `update … set record_status = 'archived', updated_at = now() where id = @id and record_status = 'active'`, then `store.Delete("items/<id>/")`; 0 rows → 404. Embeddings, collection links and reminders stay (archived items are hidden by the parent filter).
- `deepenable(it)`: `depth = 'text'` and `reg.Lookup(platform)` reports `HasMedia` (unknown slug → false) and status ∈ `ready`, `failed`, `needs_retry`.
- `openItem` → `opened_at = coalesce(opened_at, now())` (the first open is kept); if `deepenable`, `InsertTx(jobs.DeepenItem)` and `deepening = true`.
- `transcribeItems` → for the user's items among `item_ids`, `InsertManyTx(DeepenItem)` for deepenable ones; `queued` = inserted, `skipped` = the rest (including ids that are not the user's: no existence leak).
- `deepen_item` worker (registered via `app.WorkerReg`): item not found or archived → `river.JobCancel`; not deepenable any more → return nil; else in one tx set `status = 'queued'` (Phase A lifecycle row "any → `queued` (deepen)"), `error = null` and `InsertTx(jobs.FetchItem{UserID, ItemIDs:[id], Want:"media", Live:true})`.
- Not found everywhere is 404 `not_found`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR):
  - `TestListKeyset`: 75 items → pages of 30/30/15, no repeats, last page has no `next_cursor`; two items with equal `saved_at` both appear.
  - `TestListFilters`: platform `[youtube, tiktok]`, author by name case-insensitive and by `@handle`, tag, collection, `from`/`to`, status each narrow correctly.
  - `TestListItemsUnopenedOldestFirst` (decision 51): 5 items with `saved_at` d1 < d2 < d3 < d4 < d5; `openItem` on d1 and d4 → `GET /v1/items?opened=false&sort=oldest&limit=2` → page 1 ids `[d2, d3]` with `next_cursor`; page 2 (same params + cursor) → `[d5]`, no `next_cursor`; `opened=true` → `[d4, d1]` (newest first); unfiltered list → cards d1 and d4 have `opened_at` set, the other three have `"opened_at": null`.
  - `TestGetItemRelated`: `FakeSearcher` returns 2 cards → `related` length 2; item without embedding → `related = []` (not null in JSON).
  - `TestGetItemSourceFields`: item with `relations = {card: {url, title}, quote: {url, text, author: {handle: "q"}}}`, `source_tags {poha}`, `community 'r/cooking'`, `media_hints` and `caption_hints` set, `source_gone_at = '2026-12-01T00:00Z'`, linked to one `origin = 'auto'` folder → JSON has `card.title`, `quote.author.handle = "q"`, `source_tags ["poha"]`, `community`, `source_gone_at` equal to that time, `collections[0].origin = "auto"`, and no `media_hints`/`caption_hints`/`captions` key; an item without them → `source_tags: []`, `text_partial: false`, no `card`, `quote`, `in_reply_to` or `source_gone_at` key.
  - `TestUpdateNoteEnqueuesReembed`: item with embedding → `Reembed` inserted; without → not.
  - `TestOpenDeepens`: text-depth instagram ready item → `deepening = true`, `DeepenItem` inserted, `opened_at` set; a second `openItem` (with `Now` 1 h later) leaves `opened_at` at the first time; web item and an unknown-slug item → `deepening = false`; `over_quota` item → false.
  - `TestTranscribeItemsCounts`: 2 deepenable + 1 full-depth + 1 random well-formed item id → `queued 2, skipped 2`.
  - `TestDeepenWorker`: queued + `FetchItem{Want:"media"}` inserted; deleted item → `JobCancel`.
  - `TestDeleteItemArchives`: 204, row kept with `record_status = 'archived'`, media removed; second delete → 404.
  - `TestArchivedItemHidden`: after archiving, `getItem`, `updateItem`, `openItem` → 404; `listItems` (also with each filter) omits it; `transcribeItems` counts it as skipped; `deepen_item` → `JobCancel`; an archived `collection_items` link is not listed in `collections` and not matched by the collection filter.
  - `TestIsolationItems`: users A, B; with A's token, B's id on get/update/delete/open → 404, B's row unchanged; `listItems` and `transcribeItems` never touch B's items; `deepen_item{UserID:A, ItemID:B's}` → cancelled, B unchanged.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/items/ -count=1` → `ok`.
