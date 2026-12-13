# L7-11: Export (was L1-12) (JSON and CSV) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Export (was L1-12) (JSON and CSV)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-11: Export (was L1-12) (JSON and CSV)

Depends on: A-GATE · Blocks: L7-09 · Parallel with: L7-10, L7-12 · Size: 1 h · Features: F16

**Files**
- Create: `server/internal/service/export/export.go`, `server/internal/service/export/export_test.go`, `server/internal/service/export/isolation_test.go`
- Modify: `server/internal/repository/postgres/export/queries.sql`, `server/internal/app/services.go`

**Interfaces**
- `huma.StreamResponse`; headers `Content-Type` (`application/json` / `text/csv; charset=utf-8`), `Content-Disposition: attachment; filename="snipple-export-<YYYY-MM-DD>.<json|csv>"`, `Cache-Control: no-store`.
- Exports only `record_status = 'active'` items, collections and collection links (reminders: active, of active items). Reads pages of 500 items by keyset, each page in its own `WithUser` tx (no long transaction); writes as it goes. A mid-stream error is logged `export_failed` and the stream stops (the client gets a truncated file; status already sent).
- JSON: `{"exported_at", "user": {timezone, digest, plan}, "items": [Item…], "collections": [{id, name, public_slug, created_at, item_ids}], "reminders": [{id, item_id, due_at, sent_at}]}` with `Item` as the contract schema (author object, `external_id`, `published_at`, `extra`, transcript, OCR, page text, note, structured included; embeddings excluded). Scope per D18.
- CSV (items only, header row): `id,url,canonical_url,platform,external_id,source,author_name,author_handle,author_url,saved_at,published_at,status,title,summary,summary_original,tags,note,caption,transcript,ocr_text,page_text,language,content_type,collections,extra` (tags and collection names joined with `; `; `extra` as compact JSON). Every cell starting with `=`, `+`, `-`, `@`, `\t` or `\r` gets a leading `'`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR): `TestExportJSONStreams` (1,200 items → valid JSON, 1,200 items, collections with `item_ids`, header `attachment`); `TestExportCSV` (`encoding/csv` re-read: header matches, a multi-line transcript round-trips, Devanagari intact, `extra` re-parses as the stored JSON); `TestCSVNeutralisesFormulas` (captions `=HYPERLINK("http://x")`, `+1`, `-2`, `@SUM(A1)`, `\tx` → each cell starts with `'`); `TestArchivedNotExported` (archived item, collection and link absent from JSON and CSV); `TestIsolationExport` (A's export contains none of B's ids or text in either format).
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/export/ -count=1` → `ok`.

Note: Lane 7 owns `server/internal/service/export/` from A-GATE. It reads the Phase A schema with its own queries and maps rows to `dto.Item` itself, so it needs no Lane 1 code; the D43 columns are all in A-04.
