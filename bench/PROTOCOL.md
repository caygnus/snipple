# Benchmark protocol

- Public posts only. Nothing private goes in `posts.csv`.
- A query is written from memory at least 2 days after saving the post, without looking at it.
- One expected post per query.
- No retriever setting is tuned on these queries.

Files: `posts.csv` (`id,url,platform`), `queries.jsonl` (`{"query": "...", "expected": "p001"}` per line).
Run: `uv run python bench/run.py` (writes `bench/results.md`). `bench/seed/` is a smoke test only, not part of the results.
