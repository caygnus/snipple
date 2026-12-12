# The search benchmark

The benchmark (still named savebench) compares keyword search, embedding search, a hybrid, and the hybrid re-ranked by Claude. It also measures how often Instagram, LinkedIn, X and YouTube let anyone reach a post's text at all.

Try it on the seed set first. That needs the [prototype's setup](../savebench/README.md) (ffmpeg, deno, and Claude access: `ant auth login`, or `ANTHROPIC_API_KEY` exported in your shell, since the benchmark doesn't read `.env`) but no Telegram token, and it writes to `data/` so it never touches real results:

```sh
uv run python bench/run.py --posts bench/seed/posts.csv --queries bench/seed/queries.jsonl \
  --db data/seed.db --out data/seed-results.md
```

To run it on your own saves, save posts through the prototype bot, then run `uv run python bench/export.py` and delete any rows that aren't public posts. Write queries into `bench/queries.jsonl` following [bench/PROTOCOL.md](PROTOCOL.md), from memory, at least two days after saving. Then run `uv run python bench/run.py`; it writes `bench/results.md`. The repo ships links and queries, never anyone's posts.
