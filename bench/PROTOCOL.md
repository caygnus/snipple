# Benchmark protocol

- Public posts only. Nothing private goes in `posts.csv`.
- A query is written from memory at least 2 days after saving the post, without looking at it.
- One expected post per query.
- No retriever setting is tuned on these queries.
- The benchmark calls the hosted Snipple API as a paid bench account; it never reads a database.

Files: `posts.csv` (`id,url,platform`), `queries.jsonl` (`{"query": "...", "expected": "p001"}` per line).
Collect: `infisical run --env=prod --path=/bench -- uv run --project bench python bench/export.py` appends everything saved to the bench account to `posts.csv` (existing ids kept); delete rows that aren't public before publishing.
Run: `infisical run --env=prod --path=/bench -- uv run --project bench python bench/run.py` (writes `bench/results.md`). `bench/seed/` is a smoke test only, not part of the results.
Test: `cd bench && uv run pytest`.

Both scripts read `SNIPPLE_URL`, `SNIPPLE_EMAIL` and `SNIPPLE_PASSWORD` from Infisical `prod`, folder `/bench`.

## Before you re-run

- You need a Snipple server with a Gateway key, and a bench account on a paid plan whose limits fit the dataset. The paid daily caps (300 saves, 7,200 audio seconds) can stop a ~200-reel ingest: for the ingest only, set `LIMIT_PAID_DAILY_SAVES=-1` and `LIMIT_PAID_DAILY_AUDIO_SECONDS=-1` in Infisical `prod` and redeploy, then restore `300` and `7200` and redeploy.
- The bench account runs nothing else during the query phase: cost per query is the `/v1/me` `usage.ai_tokens` delta over that mode's queries.
- `run.py` refuses to write results if any search was answered in a different mode than requested, or fell back to keyword (`mode_used` or `fell_back_to_keyword` in the reply). Fix the cause and re-run; `--allow-fallbacks` publishes anyway with a warning in the header.
- `--workers` (default 4) sets how many saves run at once; `--item-timeout` (default 600 s) how long one item may take before it is recorded as `timeout`.
- Cost is priced per mode from one `ai_tokens` counter: keyword is free, embedding and hybrid use `--price-embed` ($0.06 per M tokens, Voyage 4), rerank uses `--price-rerank` ($0.10 per M, Haiku 5.5 input). If the month changes during a mode, its cost cell says `n/a (month changed)`.
- Re-runs are not identical. Summaries are not deterministic, so scores move a little. Posts get deleted or made private, so extraction rates drift over time. The header records the date, the server version and the models.
- A re-run keeps already saved posts (the server answers `duplicate`) and waits for them again.
- Fewer than ~200 posts or 50 queries: run `bench/seed/` as a smoke test and publish nothing ("not published: dataset incomplete").
- Python-era results (the prototype bot) are archived in `bench/archive/python-era/`, not compared.
