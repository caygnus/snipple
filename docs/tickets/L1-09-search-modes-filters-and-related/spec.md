---
id: L1-09
title: "Search (modes, filters) and Related on `pkg/hybridsearch`"
lane: lane-1-server-core
size_h: 1.5
waits_for: [L1-01, L1-15]
blocks: [L1-10, L1-14]
features: [F09, F10, F14]
---

# L1-09: Search (modes, filters) and Related on `pkg/hybridsearch`

## Why

People find saves by describing what they half remember, in English or in Hindi or Marathi. This ticket is the search endpoint and the "related older saves" list, built on the generic `pkg/hybridsearch` builder and scoped to the user.

## What it must do

- `(*Searcher).Search` runs the query through `textclean.Clean` (L1-15) first (covering the handler, Telegram `/find` and Ask), so NUL bytes and invalid UTF-8 never reach Postgres: `q=%00` → 200 with no results.
- `GET /v1/search` with `mode` `keyword`, `embedding` or `hybrid`; limit default 10, max 50; results through `items.Cards`.
- No `mode`: use the flag `search_default_mode` via `analytics.FlagString`, with `cfg.Search.DefaultMode` as the default; a value outside the enum → the config value.
- `itemsSchema` over `app.items` and `app.item_embeddings`, `TSConfig: "simple"`, `DocScope: "d.record_status = 'active'"`; the built SQL runs with `tx.Query` inside `WithUser`.
- Filters as `hybridsearch.Cond`, same meaning as `listItems` minus `status`: platform, author (name or `@handle`), tag, collection (active links: `ci.record_status = 'active'`), `from`, `to`. They apply in every mode.
- Query embedding `Embed([q], "query")`; any error → keyword results, `mode_used = "keyword"`, `fell_back_to_keyword = true`, log `search_fell_back` with the error class.
- Hostile input returns 200, never 500. A Devanagari word finds a Hindi transcript, and a different word that only shares letters with it does not; an English word finds the English summary of a Hindi post.
- `Related(ctx, userID, itemID, n)`: the n nearest earlier active items by embedding, never the target, no threshold (D30). No embedding or archived target → `[]`.
- Log `search_done` (`mode_used`, `fell_back`, `results`, `duration_ms`; never the query). `analytics.Track` `search` with exactly `{mode, result_count, latency_ms}`.
- Archived items and other users' items never appear in any mode or in `Related`.

## Gives

- `search.NewSearcher(pool *pgxpool.Pool, ai ports.AI, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) *search.Searcher` (frozen name), provided as `fx.As(new(ports.Searcher))`.
- `(*Searcher).Related` (used by L1-07a, Lane 3) and handler `Search`. Lane 6's Ask uses the `Searcher` (hybrid top 8).

## Uses

- `hybridsearch.Schema`, `Query`, `Cond`, `Build` and `textclean.Clean` from L1-15.
- `items.Cards` from L1-01. The filters match `listItems` (L1-07a, built in parallel); sqlc cannot share the SQL, so it is copied.
- `ports.AI` (`Embed`; `portstest.FakeAI` in tests), `ports.Searcher` from A-07; `*analytics.Client` (`FlagString`, `Track`; tests use `analytics.Nop()`) from A-02.

## Out of scope

- Rerank mode: until L1-10, `mode=rerank` answers as `hybrid` with `mode_used = "hybrid"` (tested here).
- The SQL builder itself (L1-15); Ask (Lane 6, L6-04).

## Done when

`cd server && go test ./internal/service/search/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) (Review Focus 2 and 3)
- Plan: [plan.md](plan.md)
- Architecture ([docs/architecture.md](../../architecture.md)): "Search", "AI failure handling", "Tenant isolation (applies to every component)", "Product analytics, errors and flags (PostHog)"; decisions 8, 10, 14, 35, 37.
- Planning decisions ([docs/plans/README.md](../../plans/README.md)): D30.
