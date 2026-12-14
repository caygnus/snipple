"""Replay public links and vague-memory queries through a Snipple server's real save and search API."""
import argparse
import csv
import json
import re
import sys
import time
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
from datetime import date
from pathlib import Path
from statistics import mean, median

import httpx

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))  # so `uv run python bench/run.py` finds `bench`

from bench.client import Client, client_from_env, fell_back  # noqa: E402
from bench.metrics import hit_at, mrr  # noqa: E402

K = 10
MODES = ["keyword", "embedding", "hybrid", "rerank"]


def load_inputs(posts_path, queries_path) -> tuple[list[dict], list[dict]]:
    with open(posts_path, newline="") as f:
        posts = list(csv.DictReader(f))
    with open(queries_path) as f:
        queries = [json.loads(line) for line in f if line.strip()]
    if not posts or not queries:
        raise SystemExit(f"Refusing to run: {posts_path} has {len(posts)} posts and {queries_path} has {len(queries)} queries; both must be non-empty.")
    for key, label in ((lambda p: p["id"], "id"), (lambda p: p["url"].rstrip("/"), "url")):
        dupes = sorted(k for k, n in Counter(map(key, posts)).items() if n > 1)
        if dupes:
            raise SystemExit(f"Refusing to run: duplicate {label} in {posts_path}: {', '.join(dupes)}")
    ids = {p["id"] for p in posts}
    missing = sorted({q["expected"] for q in queries} - ids)
    if missing:
        raise SystemExit(f"Refusing to run: expected ids not in posts.csv: {', '.join(missing)}")
    return posts, queries


def ingest_one(client: Client, post: dict, item_timeout: float) -> dict:
    try:
        saved = client.save(post["url"])
        return {**client.wait(saved.item_id, item_timeout), "id": saved.item_id}
    except httpx.HTTPError as e:
        return {"id": "", "status": "save_failed", "error": str(e)}


def ingest(client: Client, posts: list[dict], workers: int, item_timeout: float) -> dict[str, dict]:
    """Save every post and wait for it; return the final item (status, error) per bench id."""
    with ThreadPoolExecutor(max_workers=workers) as pool:
        finals = list(pool.map(lambda p: ingest_one(client, p, item_timeout), posts))
    out = dict(zip((p["id"] for p in posts), finals))
    for pid, item in out.items():
        print(f"{pid} {item['status']}", flush=True)
    return out


def mode_cost_per_query(mode: str, before: dict, after: dict, n: int, price_embed: float, price_rerank: float) -> float | None:
    if mode == "keyword":
        return 0.0
    if before["month"] != after["month"]:
        return None
    price = price_rerank if mode == "rerank" else price_embed
    return (after["ai_tokens"] - before["ai_tokens"]) * price / 1e6 / n


def evaluate(client: Client, queries: list[dict], to_bench: dict[str, str], modes: list[str],
             price_embed: float, price_rerank: float) -> dict[str, dict]:
    """Per mode: hit@1, hit@3, MRR@10, median latency in ms, cost per query in USD, fallbacks."""
    exp = [q["expected"] for q in queries]
    out = {}
    for mode in modes:
        before = client.usage()
        rows, times, fallbacks = [], [], 0
        for q in queries:
            t = time.perf_counter()
            o = client.search(q["query"], mode, K)
            times.append((time.perf_counter() - t) * 1000)
            fallbacks += fell_back(mode, o)
            rows.append([to_bench.get(i, "") for i in o.ids])
        out[mode] = {
            "hit1": mean(hit_at(r, e, 1) for r, e in zip(rows, exp)),
            "hit3": mean(hit_at(r, e, 3) for r, e in zip(rows, exp)),
            "mrr": mean(mrr(r, e) for r, e in zip(rows, exp)),
            "latency_ms": median(times),
            "cost": mode_cost_per_query(mode, before, client.usage(), len(queries), price_embed, price_rerank),
            "fallbacks": fallbacks,
        }
    return out


def results_table(results: dict[str, dict]) -> str:
    lines = ["| mode | hit@1 | hit@3 | MRR@10 | median latency (ms) | cost/query (USD) | fallbacks |",
             "|---|---|---|---|---|---|---|"]
    for name, r in results.items():
        cost = "n/a (month changed)" if r["cost"] is None else f"${r['cost']:.6f}"
        lines.append(f"| {name} | {r['hit1']:.3f} | {r['hit3']:.3f} | {r['mrr']:.3f} | {r['latency_ms']:.1f}"
                     f" | {cost} | {r['fallbacks']} |")
    return "\n".join(lines)


def reason(error: str) -> str:
    """One short table-safe line per failure kind, so the same failure on different posts groups."""
    line = (error.strip().splitlines() or [""])[0]
    line = re.sub(r"^ERROR:\s*", "", line)
    line = re.sub(r"^\[[^\]]+\]\s*[^:\s]+:\s*", "", line)  # "[youtube] abc123: "
    return line[:80].replace("|", "\\|")


def platform_table(posts: list[dict], finals: dict[str, dict]) -> str:
    by_platform: dict[str, list[dict]] = {}
    for p in posts:
        by_platform.setdefault(p.get("platform") or "unknown", []).append(finals[p["id"]])
    lines = ["| platform | posts | extracted OK | success rate | timeout | top failure reasons |", "|---|---|---|---|---|---|"]
    for plat, items in sorted(by_platform.items()):
        ok = sum(1 for x in items if x["status"] == "ready")
        timeouts = sum(1 for x in items if x["status"] == "timeout")
        errors = Counter(reason(x.get("error", "")) or x["status"] for x in items if x["status"] not in ("ready", "timeout"))
        top = "; ".join(f"{e} ({n})" for e, n in errors.most_common(3)) or "-"
        lines.append(f"| {plat} | {len(items)} | {ok} | {ok / len(items):.3f} | {timeouts} | {top} |")
    return "\n".join(lines)


def failed_queries(posts: list[dict], finals: dict[str, dict], queries: list[dict]) -> int:
    return sum(finals[q["expected"]]["status"] != "ready" for q in queries)


def render(a, config: dict, posts, queries, finals, results) -> str:
    n_fb = sum(r["fallbacks"] for r in results.values())
    warn = [f"**WARNING: run with --allow-fallbacks. {n_fb} queries were not answered in the requested mode, "
            "so the affected rows are not clean measurements.**\n"] if n_fb else []
    return "\n".join([
        "# Benchmark results\n",
        *warn,
        f"Date: {date.today()}. Server version: {config.get('version', 'unknown')}. Posts: {len(posts)}. "
        f"Queries: {len(queries)} ({failed_queries(posts, finals, queries)} point at posts that failed extraction). "
        f"Models: {a.embed_model} (embeddings), {a.rerank_model} (rerank). MRR@10 counts only the top {K}. "
        "Cost comes from one `ai_tokens` counter: keyword is free, embedding and hybrid are priced at "
        f"${a.price_embed}/M tokens, rerank at ${a.price_rerank}/M; rerank's output tokens and its query embedding "
        "are priced at that one rate.\n",
        "## Table 1: retrieval\n", results_table(results), "",
        "## Table 2: extraction by platform\n", platform_table(posts, finals), "",
    ])


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--posts", default="bench/posts.csv")
    ap.add_argument("--queries", default="bench/queries.jsonl")
    ap.add_argument("--out", default="bench/results.md")
    ap.add_argument("--workers", type=int, default=4, help="concurrent saves")
    ap.add_argument("--item-timeout", type=float, default=600, help="seconds to wait for one item")
    ap.add_argument("--modes", default=",".join(MODES))
    ap.add_argument("--price-embed", type=float, default=0.06, help="USD per M tokens, Voyage 4")
    ap.add_argument("--price-rerank", type=float, default=0.10, help="USD per M tokens, Haiku 5.5 input")
    ap.add_argument("--embed-model", default="voyage-4")
    ap.add_argument("--rerank-model", default="claude-haiku-5-5")
    ap.add_argument("--allow-fallbacks", action="store_true",
                    help="write results even if some searches were not answered in the requested mode")
    a = ap.parse_args()
    posts, queries = load_inputs(a.posts, a.queries)
    client = client_from_env()
    finals = ingest(client, posts, a.workers, a.item_timeout)
    to_bench = {}
    for pid, item in finals.items():
        if item["id"] in to_bench:
            raise SystemExit(f"Refusing to run: {pid} and {to_bench[item['id']]} resolved to the same saved item.")
        if item["id"]:
            to_bench[item["id"]] = pid
    modes = a.modes.split(",")
    results = evaluate(client, queries, to_bench, modes, a.price_embed, a.price_rerank)
    n = sum(r["fallbacks"] for r in results.values())
    if n and not a.allow_fallbacks:
        print(results_table(results))
        raise SystemExit(f"Refusing to write {a.out}: {n} searches fell back from the requested mode. "
                         "Fix the cause and re-run, or pass --allow-fallbacks to publish anyway.")
    text = render(a, client.config(), posts, queries, finals, results)
    Path(a.out).parent.mkdir(parents=True, exist_ok=True)
    Path(a.out).write_text(text)
    print(text)


if __name__ == "__main__":
    main()
