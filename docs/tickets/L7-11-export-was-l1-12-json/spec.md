---
id: L7-11
title: "Export (was L1-12) (JSON and CSV)"
lane: lane-7-billing
size_h: 1.0
waits_for: [A-GATE]
blocks: [L7-09]
features: [F16]
---

# L7-11: Export (was L1-12) (JSON and CSV)

## Why

Users own their saves and can take them anywhere (F16). This ticket streams everything they saved as JSON, or their items as CSV, without holding a long database transaction (moved from Lane 1 by D45).

## What it must do

- Stream with `huma.StreamResponse`. Headers: `Content-Type` `application/json` or `text/csv; charset=utf-8`; `Content-Disposition: attachment; filename="snipple-export-<YYYY-MM-DD>.<json|csv>"`; `Cache-Control: no-store`.
- Export only `record_status = 'active'` items, collections and collection links; reminders that are active and belong to active items.
- Read pages of 500 items by keyset, each page in its own `WithUser` transaction, and write as it goes. A mid-stream error is logged `export_failed` and the stream stops (truncated file; status already sent).
- JSON (D18): `exported_at`, `user` (`timezone`, `digest`, `plan`), `items` (the contract `Item` schema with author, `external_id`, `published_at`, `extra`, transcript, OCR, page text, note, structured; no embeddings), `collections` (`id`, `name`, `public_slug`, `created_at`, `item_ids`), `reminders` (`id`, `item_id`, `due_at`, `sent_at`).
- CSV (items only, header row) with the exact column list in the plan; tags and collection names joined with `; `; `extra` as compact JSON.
- Any cell starting with `=`, `+`, `-`, `@`, `\t` or `\r` gets a leading `'` (formula injection).
- Tests: `TestExportJSONStreams` (1,200 items), `TestExportCSV` (multi-line transcript, Devanagari, `extra` round-trip), `TestCSVNeutralisesFormulas`, `TestArchivedNotExported`, `TestIsolationExport`.

## Gives

- The `exportData` handler (`GET /v1/export?format=json|csv`, frozen in A-03) in `server/internal/service/export/`, with its own queries in `queries.sql`.
- Nothing other tickets call.

## Uses

- The `exportData` operation and `contract.Item` from A-03.
- Items, collections, collection links, reminders and the D43 columns from A-04.
- `WithUser`, sqlc layout, `testdb` from A-05; `auth.UserID` from A-06.
- No Lane 1 code: it maps rows to `contract.Item` itself.

## Out of scope

- Importing data: Lane 2.
- The export button in the web app: Lane 4b.

## Done when

`cd server && go test ./internal/service/export/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Data model (schema `app`)", "Tenant isolation (applies to every component)"; decisions 37, 38.
- docs/plans/README.md: D18, D43, D45.
