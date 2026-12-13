---
id: L6-04
title: "Ask"
lane: lane-6-find-resurface
size_h: 2.5
waits_for: [A-GATE, L1-15]
blocks: [L6-11]
features: [F11]
---

# L6-04: Ask

## Why

People want to ask a question of their saves ("which paneer recipe had the cashew gravy?") and get a short answer that cites the saved posts. This ticket builds the `ask` endpoint: search, one model call over the top 8 items, and citations that always point at real rows.

## What it must do

- First clean the question with `textclean.Clean` (L1-15: strips NUL bytes and invalid UTF-8) and trim it. Empty after that (for example `"\u0000"` or `"   "`) → 200 with the no-results shape, no search, no quota.
- Search with `Mode: "hybrid"`, `Limit: 8` and the request's filters. 0 results → empty answer, no quota used. A search error → 500.
- Reserve 1 `asks` with `Quota.Reserve` before the AI call. Refused → `over_quota: true` with the 8 cards as `fallback_results`. Error → 500.
- Load item text inside `WithUser` (`record_status = 'active'`); drop cards whose item is now archived before numbering. If none is left → the no-results shape (outcome `no_results`), no AI call; the reserved ask still counts.
- Call `AI.Complete` with model `cfg.AI.Models.Ask` (`claude-sonnet-5-5`), `Purpose: "ask"`, `MaxTokens: 800`, 45 s timeout.
- Fall back (`fell_back: true`, cards as `fallback_results`) on any AI error, `Refused`, timeout or an empty parsed answer. The ask still counts (README D20).
- Prompt is pinned (system text and `<saved_items>` JSON block in the plan). `saved_at` is RFC 3339 UTC. `text` joins the non-empty caption, ocr_text, transcript and page_text with `"\n\n"`. Per-item caps in runes with `…`: summary 600, note 500, first 8 key points, `text` 2,500.
- Parsing: strip `https?://\S+` and `www\.\S+`; keep `[n]` only for `1 ≤ n ≤ len(items)`; citations are unique, in order of first appearance, and map to the n-th card from the DB.
- Track `ask {result_count, fell_back}` with `an.Track` (the `*analytics.Client` passed to `New`). Log `ask_done` with `user_id`, `results`, `citations`, `outcome`, `duration_ms`. Never log the question or answer.
- Question length: empty or over 500 runes → 422 (Huma tags, before cleaning).
- Tests: the twelve in the plan, including `TestAskStripsModelURLs`, `TestAskDropsOutOfRangeCitations`, `TestAskItemTextCannotCloseBlock`, `TestAskNeverLogsQuestion`.

## Gives

- `ask.New(pool *pgxpool.Pool, s ports.Searcher, ai ports.AI, q ports.Quota, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) contract.Handlers` (sets `Ask`).
- `buildPrompt(question string, items []askItem) (system, prompt string)` and `parseAnswer(text string, n int) (answer string, cited []int)` (package-internal).

## Uses

- `ports.Searcher` (Lane 1 `search`), `ports.AI` (Lane 1 `ai`, L1-04), `ports.Quota` (Lane 1 `quota`, L1-02); until merged, `portstest.FakeSearcher`, `FakeAI`, `FakeQuota` from A-07.
- `contract` Ask types (A-03), `*analytics.Client` with `Track` and `analytics.Nop()` (A-02), `db.WithUser` and `testdb` (A-05).
- `textclean.Clean` from L1-15.

## Out of scope

- Search ranking itself: Lane 1. The Ask screen: L4A-08.
- Refunding an ask on fallback: decided against (D20).

## Done when

`cd server && go test ./internal/service/ask/ -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Review Focus" 2)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Search" (Ask), "AI failure handling", "Billing and quotas (hosted only)", "Logging"; decisions 13, 35, 37.
- [docs/plans/README.md](../../plans/README.md): D20.
