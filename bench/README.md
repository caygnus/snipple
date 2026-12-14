# The search benchmark

The benchmark (still named savebench) compares Snipple's four search modes: keyword, embedding, hybrid, and hybrid re-ranked by Claude. It also measures how often Instagram, LinkedIn, X and YouTube let anyone reach a post's text at all.

The runner calls a Snipple server's API as a paid bench account, so it needs `SNIPPLE_URL`, `SNIPPLE_EMAIL` and `SNIPPLE_PASSWORD` (the hosted values live in Infisical `prod`, folder `/bench`). Try it on the seed set first; it writes to `data/` so it never touches real results:

```sh
infisical run --env=prod --path=/bench -- uv run --project bench python bench/run.py \
  --posts bench/seed/posts.csv --queries bench/seed/queries.jsonl --out data/seed-results.md
```

To run it on your own saves, save posts to the bench account, then run `bench/export.py` and delete any rows that aren't public posts. Write queries into `bench/queries.jsonl` following [bench/PROTOCOL.md](PROTOCOL.md), from memory, at least two days after saving. Then run `bench/run.py`; it writes `bench/results.md`. The repo ships links and queries, never anyone's posts. Tests: `cd bench && uv run pytest`.
