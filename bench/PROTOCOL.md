# Benchmark protocol

- Public posts only. Nothing private goes in `posts.csv`.
- A query is written from memory at least 2 days after saving the post, without looking at it.
- One expected post per query.
- No retriever setting is tuned on these queries.

Files: `posts.csv` (`id,url,platform`), `queries.jsonl` (`{"query": "...", "expected": "p001"}` per line).
Collect: `uv run python bench/export.py` appends everything saved through the bot to `posts.csv` (existing ids kept); delete rows that aren't public before publishing.
Run: `uv run python bench/run.py` (writes `bench/results.md`). `bench/seed/` is a smoke test only, not part of the results.

## Before you re-run

- Install [deno](https://deno.com) (`brew install deno` or see deno.com). yt-dlp needs a JavaScript runtime for reliable YouTube extraction; without one some videos fail or lose formats.
- `run.py` refuses to write results if any rerank call fell back to hybrid order (Claude refused, errored or no credentials). Fix the cause and re-run; `--allow-fallbacks` publishes anyway with a warning in the header.
- Re-runs are not identical. Claude summaries are not deterministic, so keyword, embedding and rerank scores move a little. Posts get deleted or made private, so extraction rates drift over time. The header records the date, models and library versions.
- A re-run retries posts that failed extraction or whose summary fell back, and keeps the rest.
