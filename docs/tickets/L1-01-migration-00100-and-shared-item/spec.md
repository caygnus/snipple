---
id: L1-01
title: "Migration 00100 and shared item cards"
lane: lane-1-server-core
size_h: 0.75
waits_for: [A-GATE]
blocks: [L1-02, L1-05, L1-09, L1-14, L6-08a]
features: [F05, F09]
---

# L1-01: Migration 00100 and shared item cards

## Why

The pipeline needs three item columns to remember what it has already charged and understood, so a retry never charges twice. Every list, search and detail screen shows items the same way, so one function builds the item card for all of them.

## What it must do

- Add migration `00100_lane1_pipeline_steps.sql`: one additive `alter table` on `app.items` with `saves_charged_at`, `audio_charged_at` and `understood_depth` (`'text'` or `'full'`). The Down step drops exactly these three.
- No function bodies in the migration. The OR-keyword search lives in `pkg/hybridsearch` (L1-15), not in SQL.
- Replace the `Ping` query with `CardsByIDs` (active items only, `id = any(@ids)`).
- `items.Cards` returns cards in the order of the ids given and drops ids the user cannot see (unknown, archived, another user's).
- `tags` is `[]`, never null.
- `author` is `{name, handle, url, id, avatar_url}` from the five `author_*` columns; left out when all five are null. `id` is a JSON string.
- `sensitive` is always present; `kind` only when set.
- `source_gone_at` from the column (A-03 `ItemCard.source_gone_at?`, decision 48); key left out when null.

## Gives

- Columns `app.items.saves_charged_at timestamptz`, `app.items.audio_charged_at timestamptz`, `app.items.understood_depth text`.
- `items.Cards(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) ([]contract.ItemCard, error)`, used by search, export, `Related` and every items handler.

## Uses

- `app.items` table and its `author_*`, `kind`, `sensitive`, `source_gone_at` columns from A-04.
- `contract.ItemCard` from A-03.
- `db.WithUser`, `testdb` from A-05.

## Out of scope

- Quota reservation (L1-02) and the pipeline that writes these columns (L1-08b).
- Search SQL (L1-15, L1-09).

## Done when

`cd server && go test ./internal/service/items/ -run Cards -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Data model (schema `app`)", "Tenant isolation (applies to every component)", "Platform-neutral data layer"; decisions 37, 38, 45.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D43.
