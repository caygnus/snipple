# C-06b: Benchmark runner and results Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Benchmark against the new server (split from C-06: the benchmark part)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-06b: Benchmark runner and results

Split from C-06 · Depends on: C-04a (paid bench account), L1-10 (rerank merged and deployed by the deploy job; or out of time: three modes) · Blocks: C-09 · Size: 2.5 h (was 2 h, D45; +0.5 h for concurrent ingest, per-mode pricing and the fallback flags) · Owner: Lane 1 owner after C-02

The runner keeps `bench/metrics.py` and the protocol; it stops importing the Python bot and calls the API instead.

**Files:**
- Modify: `bench/run.py`, `bench/export.py`, `bench/PROTOCOL.md` ("Before you re-run": needs a Snipple server with a Gateway key, and a bench account on a plan whose limits fit the dataset; commands below).
- Create: `bench/pyproject.toml`, `bench/client.py`, `bench/archive/python-era/`. The archive takes the old `bench/results.md` and `data/smoke-results.md`, if present.
  - `pyproject.toml` holds `httpx` and `pytest`, Python ≥3.12, and `[tool.pytest.ini_options] pythonpath = [".."]`, `testpaths = ["tests"]`. With that, `from bench import run, metrics, client` works from `cd bench`.
- Move: `tests/test_metrics.py`, `tests/test_bench_run.py`, `tests/test_bench_export.py` → `bench/tests/` with `git mv`. Rewrite the last two so they import nothing from `savebench`.

**Interfaces:**
- `bench/client.py`:
  - `@dataclass SaveResult(item_id: str, canonical_url: str, duplicate: bool)` and `@dataclass SearchOutcome(ids: list[str], mode_used: str, fell_back_to_keyword: bool)`, plus `def fell_back(requested: str, out: SearchOutcome) -> bool` (true when `out.mode_used != requested or out.fell_back_to_keyword`).
  - `class Client(base_url: str, email: str, password: str, http: httpx.Client | None = None)`. Tests pass `httpx.Client(transport=httpx.MockTransport(...))`.
  - `sign_in()`: a Supabase password grant, `POST <supabase_url>/auth/v1/token?grant_type=password` with header `apikey: <supabase_anon_key>`, both read from `GET /v1/config`. On a 401 from the API it signs in again once and retries.
  - `save(url) -> SaveResult`: `POST /v1/items`.
  - `wait(item_id, timeout_s=600) -> dict`: polls `GET /v1/items/{id}` every 2 s until `status` is one of `ready|failed|blocked|over_quota|needs_retry`; `needs_retry` is terminal for the benchmark. On timeout it returns `{"id": item_id, "status": "timeout"}`.
  - `search(q, mode, k=10) -> SearchOutcome`: `GET /v1/search?q=…&mode=…&limit=k`.
  - `usage() -> dict`: `/v1/me` `usage`, including `month` and `ai_tokens`.
  - `items() -> list[dict]`: `/v1/items`, all pages.
  - `config() -> dict`: `/v1/config`.
- `bench/run.py` CLI: `--posts bench/posts.csv`, `--queries bench/queries.jsonl`, `--out bench/results.md`, `--workers 4`, `--item-timeout 600`, `--price-embed 0.06`, `--price-rerank 0.10` (both USD per M tokens; architecture's AI price table: Voyage 4, Haiku 5.5 input), `--allow-fallbacks`, `--modes keyword,embedding,hybrid,rerank`. `--db` is removed. Env: `SNIPPLE_URL`, `SNIPPLE_EMAIL`, `SNIPPLE_PASSWORD`.
- `def mode_cost_per_query(mode: str, before: dict, after: dict, n: int, price_embed: float, price_rerank: float) -> float | None`:
  - `keyword` → `0.0`;
  - a different `usage.month` before and after → `None`, rendered `n/a (month changed)`;
  - otherwise `(after.ai_tokens - before.ai_tokens) * price / 1e6 / n`, where `price` is `price_embed` for `embedding`/`hybrid` and `price_rerank` for `rerank`.
- Run from the repo root: `infisical run --env=prod --path=/bench -- uv run --project bench python bench/run.py`, and likewise `bench/export.py --out bench/posts.csv`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) in `bench/tests/`, all with `httpx.MockTransport`:
  - `test_bench_run.py`:
    - `test_wait_stops_on_terminal_status`: parametrized over `ready`, `failed`, `blocked`, `over_quota`, `needs_retry`. The transport answers `processing` once, then the status → `wait` returns that status after 2 polls.
    - `test_wait_times_out`: always `processing`, `timeout_s=0` → `status == "timeout"`.
    - `test_search_passes_mode`: the request has `mode=rerank`, and a reply `{"results": [...], "mode_used": "hybrid", "fell_back_to_keyword": false}` gives a `SearchOutcome` with `mode_used == "hybrid"`.
    - `test_fell_back_detects_mode_change`: `fell_back("rerank", SearchOutcome([], "hybrid", False))` is true; `fell_back("hybrid", SearchOutcome([], "keyword", True))` is true; `fell_back("hybrid", SearchOutcome([], "hybrid", False))` is false.
    - `test_cost_from_usage_delta`: `mode_cost_per_query("rerank", {"month": "2026-12", "ai_tokens": 1000}, {"month": "2026-12", "ai_tokens": 3000}, 10, 0.06, 0.10) == pytest.approx(0.00002)`; the same delta for `embedding` gives `pytest.approx(0.000012)`; `keyword` gives `0.0`.
    - `test_cost_void_when_month_changes`: months `2026-12` → `2027-01` → `None`.
    - `test_refuses_without_queries`: existing behaviour kept.
    - `test_ingest_runs_concurrently`: the transport counts in-flight `POST /v1/items` calls; ingest 8 URLs with `workers=4` → the peak is greater than 1. A URL whose item never finishes, with `item_timeout=0`, ends as `timeout` and the run continues.
    - `test_refuses_publish_on_fallback`: one rerank query answered with `mode_used: "hybrid"` → `run.main` exits non-zero and writes no `results.md`; with `--allow-fallbacks` it writes one whose header has the warning.
  - `test_bench_export.py`:
    - `test_export_appends_new_items`: `posts.csv` with `p001`; `items()` returns that URL plus a new one → one row `p002,<url>,<platform>` is appended and `p001` is unchanged.
  - Run `cd bench && uv run pytest` → FAIL.
- [ ] **Step 2: Implement** `client.py`, then `run.py`:
  - Ingest every `posts.csv` URL through `save` + `wait` on a `concurrent.futures.ThreadPoolExecutor(max_workers=--workers)`.
  - Map bench ids to item ids by the server's `canonical_url` (`duplicate` when the URL was already saved).
  - For each mode in `--modes`, read `usage()`, run every query, then read `usage()` again. Record hit@1, hit@3 and MRR@10 via `bench/metrics.py`, median latency, and `mode_cost_per_query`.
  - Build the platform extraction table from final item statuses and `error` (`timeout` counted as its own column).
  - The header has: the date, the server version (`config()["version"]`), the models (CLI flags, defaults from architecture decision 17), and the note "cost from one ai_tokens counter; rerank output tokens priced at the input rate".
  - Refuse to publish if `fell_back(mode, outcome)` for any query, unless `--allow-fallbacks` is given.
  Run `cd bench && uv run pytest` → PASS.
- [ ] **Step 3:** `bench/export.py` reads the bench account's items via `items()` instead of SQLite and appends to `posts.csv`, keeping existing ids. It uses the same env and account as `run.py`.
- [ ] **Step 4:** `git mv` the old `bench/results.md` (and `data/smoke-results.md` if present) into `bench/archive/python-era/`. Update `bench/PROTOCOL.md` "Collect" and "Run" with the commands above, and "Before you re-run" with the server, account and plan needs.
- [ ] **Step 5: Run on the hosted instance** with the public `bench/posts.csv` and `queries.jsonl`.
  1. Set `LIMIT_PAID_DAILY_SAVES=-1` and `LIMIT_PAID_DAILY_AUDIO_SECONDS=-1` in Infisical `prod` and redeploy (`deploy/README.md` "Change an env value and redeploy"). `-1` means unlimited (A-02).
  2. Run.
  3. Restore `LIMIT_PAID_DAILY_SAVES=300` and `LIMIT_PAID_DAILY_AUDIO_SECONDS=7200` and redeploy.
  If fewer than ~200 posts / 50 queries exist yet, run `bench/seed/` as a smoke test (the cap change isn't needed) and record "not published: dataset incomplete".
- [ ] **Step 6:** Set `DEFAULT_SEARCH_MODE` in Infisical `prod` to the mode with the best MRR@10 (rerank only if it wins, architecture decision 14) and redeploy. Check: `GET /v1/search?q=test` without `mode` → `mode_used` is that mode.

**Done when:**
- `cd bench && uv run pytest` passes.
- One of these holds:
  - `bench/results.md` exists with the new header (models, date) and four rows (three if L1-10 ran out of time);
  - the seed smoke result is recorded with "not published: dataset incomplete".
- `LIMIT_PAID_DAILY_SAVES=300` and `LIMIT_PAID_DAILY_AUDIO_SECONDS=7200` are in Infisical `prod` again.
