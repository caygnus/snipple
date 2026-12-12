---
id: C-06b
title: "Benchmark runner and results"
lane: phase-c-integrate-ship
size_h: 2.5
waits_for: [C-04a, L1-10]
blocks: [C-09]
features: []
split_from: C-06
---

# C-06b: Benchmark runner and results

## Why

Snipple publishes fresh retrieval results for the new stack, labelled with models and date; Python-era results are archived, not compared. The run also picks the default search mode the hosted instance uses. Owner: the Lane 1 owner after C-02.

## What it must do

- Keep `bench/metrics.py` and the protocol; stop importing the Python bot (`savebench.*`) and call the API through `bench/client.py`.
- Run on the hosted instance as the paid benchmark account from C-04a. It is paid so the free plan's 100 saves a month can't stop the ingest.
  - The paid daily caps (300 saves, 7,200 audio seconds) could still stop a ~200-reel ingest. So for the ingest only, set `LIMIT_PAID_DAILY_SAVES=-1` and `LIMIT_PAID_DAILY_AUDIO_SECONDS=-1` in Infisical `prod` and redeploy ("Change an env value and redeploy").
  - Afterwards, restore `300` and `7200` and redeploy. C-09 checks they are back.
- Tests first with `httpx.MockTransport`:
  - `test_wait_stops_on_terminal_status`: `ready`, `failed`, `blocked`, `over_quota` and `needs_retry` all stop.
  - `test_search_passes_mode`: `mode=rerank`, and the result carries `mode_used` and `fell_back_to_keyword`.
  - `test_fell_back_detects_mode_change`.
  - `test_cost_from_usage_delta`.
  - `test_cost_void_when_month_changes`.
  - `test_refuses_without_queries`.
  - `test_ingest_runs_concurrently`.
  - `test_export_appends_new_items`.
- Ingest every `posts.csv` URL with `save` + `wait`, with `--workers` (default 4) concurrent saves and `--item-timeout` (default 600 s) per item. A timeout is recorded as status `timeout`, not a crash.
- Map bench ids to item ids by the canonical URL the server returns (`duplicate` for a URL already saved).
- For each mode in `keyword, embedding, hybrid, rerank`, record:
  - hit@1, hit@3, MRR@10 and median latency;
  - cost per query from the `/v1/me` `usage.ai_tokens` delta over that mode's queries. `ai_tokens` is one total counter, so each mode is priced with the one model it calls: `keyword` costs 0, `embedding` and `hybrid` use `--price-embed` (default $0.06 per M tokens, Voyage 4), and `rerank` uses `--price-rerank` (default $0.10 per M, Haiku 5.5 input).
  - Rerank's few output tokens and its query embedding are priced at that one rate too; the header says so.
  - If `usage.month` differs before and after a mode, the cost cell says `n/a (month changed)`.
  - The benchmark account runs nothing else during the query phase.
- Platform extraction table from item statuses and `error`. Header with date, server version (`/v1/config` `version`), and models.
- A search fell back when `mode_used != mode` or `fell_back_to_keyword`. Refuse to publish if any did (`--allow-fallbacks` publishes with a warning, as today).
- `bench/export.py` reads the bench account's items via `items()` and appends to `posts.csv`, keeping existing ids. It uses the same env and account as `run.py`; `--db` goes away.
- With fewer than ~200 posts / 50 queries, run `bench/seed/` as a smoke test and publish nothing.
- Archive old results in `bench/archive/python-era/`; move bench tests to `bench/tests/`.
- Set `DEFAULT_SEARCH_MODE` in Infisical `prod` to the best MRR@10 (rerank only if it wins); redeploy.

## Gives

- `bench/client.py`:
  - `class Client(base_url: str, email: str, password: str, http: httpx.Client | None = None)`;
  - `sign_in()`, and refresh on 401;
  - `save(url) -> SaveResult(item_id, canonical_url, duplicate)`;
  - `wait(item_id, timeout_s=600) -> dict`;
  - `search(q, mode, k=10) -> SearchOutcome(ids, mode_used, fell_back_to_keyword)`;
  - `usage() -> dict`, `items() -> list[dict]`, `config() -> dict`.
- Env: `SNIPPLE_URL`, `SNIPPLE_EMAIL`, `SNIPPLE_PASSWORD`, read from Infisical `prod` folder `/bench`.
- `bench/pyproject.toml` (with `[tool.pytest.ini_options] pythonpath = [".."]`, `testpaths = ["tests"]`), `bench/tests/`, `bench/results.md`, updated `bench/PROTOCOL.md`.
- The hosted `DEFAULT_SEARCH_MODE` value.

## Uses

- Hosted instance, deploy, the paid bench account and Infisical `/bench` from C-04a; "Change an env value and redeploy" from C-01's `deploy/README.md`.
- `mode=rerank` from L1-10 (built after C-02 by the Lane 1 owner, D45); `SearchResponse.mode_used`/`fell_back_to_keyword` from L1-09.
- `GET /v1/config`, `/v1/me`, `/v1/items`, `/v1/search` from A-03, L1-07a, L1-09 and L7-10; paid limits from A-02.

## Out of scope

- Building rerank: L1-10.
- Moving the rest of `tests/` to `legacy/python/`: C-07.
- Linking the results from the README: C-09.

## Done when

- `cd bench && uv run pytest` passes.
- One of these holds:
  - `bench/results.md` exists with the new header (models, date) and four rows (three if L1-10 ran out of time);
  - the seed smoke result is recorded with "not published: dataset incomplete".
- The paid daily limits are back at `300`/`7200`.

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- `bench/PROTOCOL.md`
- `docs/architecture.md`: Search; Billing and quotas (hosted only); Calls made for the builder (open to change) ("Benchmark"); AI price table; Decision log 14, 17
- `docs/plans/README.md`: Decisions taken D45
