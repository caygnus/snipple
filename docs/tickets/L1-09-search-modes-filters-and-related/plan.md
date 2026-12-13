# L1-09: Search (modes, filters) and Related on `pkg/hybridsearch` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Search (modes, filters) and Related on `pkg/hybridsearch`

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-09: Search (modes, filters) and Related on `pkg/hybridsearch`

Depends on: L1-01, L1-15 · Blocks: L1-10, L1-14 · Parallel with: L1-05, L1-07a, L1-07b, L1-08a, L1-08b · Size: 1.5 h · Features: F09, F10, F14

**Files**
- Create: `server/internal/service/search/searcher.go`, `server/internal/api/v1/search/handlers.go`, `server/internal/service/search/search_test.go`, `server/internal/service/search/isolation_test.go`
- Modify: `server/internal/repository/postgres/search/queries.sql`, `server/internal/app/services.go`

**Interfaces**
- Produces: `search.NewSearcher(pool *pgxpool.Pool, ai ports.AI, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) *search.Searcher` (frozen name; `fx.As(new(ports.Searcher))`); handler `Search` (mode default `cfg.Search.DefaultMode`, limit default 10 max 50); results via `items.Cards`.
- Input: `Search` sets `p.Query = textclean.Clean(p.Query)` (L1-15) before embedding or building SQL, so the handler, Lane 3's `/find` and Lane 6's Ask (all through `ports.Searcher`) are covered.
- `itemsSchema = hybridsearch.Schema{Docs: "app.items", ID: "id", Owner: "user_id", TSV: "search_tsv", Sort: "saved_at", Vecs: "app.item_embeddings", VecDoc: "item_id", VecOwner: "user_id", Vec: "embedding", TSConfig: "simple", DocScope: "d.record_status = 'active'"}` (the built SQL is not in `queries.sql`, so `TestArchivedNotSearchable` is this path's archive gate); `Owner` = the user id; built SQL runs with `tx.Query` inside `WithUser` (RLS applies on top of the owner condition).
- Mode: request `mode`, else `s.an.FlagString(ctx, "search_default_mode", userID, cfg.Search.DefaultMode)` (a value outside the enum → config value).
- Filters → `[]hybridsearch.Cond`, same semantics as `listItems` minus `status` (search covers every status, A-03; collection filter on active `collection_items`): `d.platform = any(?)`, author by name or handle, `? = any(d.tags)`, `exists (select 1 from app.collection_items ci where ci.item_id = d.id and ci.collection_id = ? and ci.record_status = 'active')`, `d.saved_at >= ?`, `d.saved_at < ?`.
- Query embedding: `Embed([q], "query")`; any error (including `ErrAIDisabled`, `AIUnavailableError`) in `embedding`/`hybrid`/`rerank` → keyword results, `ModeUsed = "keyword"`, `FellBackToKeyword = true`, log `search_fell_back` with the error class.
- `Related(ctx, userID, itemID, n)`: sqlc reads the active target's embedding and `saved_at` (none → empty slice); then `Build{Mode: embedding, Vector: target, Where: [d.saved_at < ?, d.id <> ?], Limit: n}`. Always the 3 nearest, no threshold (D30).
- Log `search_done` with `mode_used`, `fell_back`, `results`, `duration_ms` (never the query); `s.an.Track(ctx, userID, "search", map[string]any{"mode": modeUsed, "result_count": n, "latency_ms": ms})`. `mode=rerank` answers as `hybrid` until L1-10 (`ModeUsed = "hybrid"`).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb`; embeddings from `FakeAI.Embed` so neighbours are deterministic):
  - `TestSearchModes`: keyword, embedding, hybrid each return the expected top item; note text and `author_handle` are keyword-searchable.
  - `TestSearchHostileInput`: `GET /v1/search?q=` with each hostile string from L1-15 (URL-encoded) → 200; `q=%00` → 200 with `items: []`; `q=%FF%FE` → 200.
  - `TestKeywordDevanagari`: transcript "मराठी पाककृती पोहे" → q "पाककृती" finds it, and q "पाक" and q "कृती" (letters of that word, not words of the text) do not; English summary "Marathi poha recipe" → q "poha" finds it.
  - `TestQueryEmbedFailureFallsBack`: FakeAI.Embed error → `mode_used = "keyword"`, `fell_back_to_keyword = true`, 200.
  - `TestSearchFilters`: platform, author (name and `@handle`), tag, collection, from/to applied in all modes.
  - `TestArchivedNotSearchable`: an archived item matching in every mode is absent; `Related` never returns it and returns `[]` for an archived target; an active item whose only link to collection C is archived is absent from `collection_id=C` results in every mode.
  - `TestSearchRerankFallsToHybrid`: `mode=rerank` → 200, `mode_used = "hybrid"`, same ids as `mode=hybrid`.
  - `TestSearchTracked`: `analytics.New` against a fake PostHog server gets one `search` event, props exactly `{mode, result_count, latency_ms}`; `TestDefaultModeFlag`: fake flag `search_default_mode = keyword` → `mode_used = keyword` without `mode`; flag `bogus` → config default.
  - `TestRelatedEarlierOnly`: items saved t1 < t2 < t3 < t4, target t4 → ≤3 results, none after t4, never the target; target without embedding → `[]`.
  - `TestIsolationSearch`: B's item matching the query and nearest in vector space never appears in A's results in any mode; `Related(A, B's item)` → empty.
- [ ] Step 2: FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/search/ -count=1` → `ok`.
