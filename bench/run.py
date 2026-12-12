"""Replay public links and vague-memory queries through the real ingest and retrievers."""
import argparse
import csv
import json
import re
import sys
import time
from collections import Counter
from datetime import date
from importlib.metadata import version
from pathlib import Path
from statistics import mean, median

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))  # so `uv run python bench/run.py` finds savebench

from bench.metrics import hit_at, mrr  # noqa: E402
from savebench.config import EMBED_MODEL, MODEL, WHISPER_MODEL  # noqa: E402
from savebench.embed import embed  # noqa: E402
from savebench.ingest import SUMMARY_FALLBACK, ingest  # noqa: E402
from savebench.search import RETRIEVERS  # noqa: E402
from savebench.store import Store  # noqa: E402
from savebench.urls import canonical_url, detect_platform  # noqa: E402

# shortcut: answers served by the fallback model are priced at Opus rates too; their count is in the header.
PRICE_IN = 4.0   # USD per million input tokens, Claude Opus 5.5
PRICE_OUT = 20.0  # USD per million output tokens
K = 10


def load_inputs(posts_path, queries_path) -> tuple[list[dict], list[dict]]:
    with open(posts_path, newline="") as f:
        posts = list(csv.DictReader(f))
    with open(queries_path) as f:
        queries = [json.loads(line) for line in f if line.strip()]
    if not posts or not queries:
        raise SystemExit(f"Refusing to run: {posts_path} has {len(posts)} posts and {queries_path} has {len(queries)} queries; both must be non-empty.")
    for key, label in ((lambda p: p["id"], "id"), (lambda p: canonical_url(p["url"]), "url")):
        dupes = sorted(k for k, n in Counter(map(key, posts)).items() if n > 1)
        if dupes:
            raise SystemExit(f"Refusing to run: duplicate {label} in {posts_path}: {', '.join(dupes)}")
    for p in posts:
        if p.get("platform") and p["platform"] != detect_platform(p["url"]):
            print(f"warning: {p['id']} says platform {p['platform']}, URL says {detect_platform(p['url'])}; using the URL",
                  file=sys.stderr)
    ids = {p["id"] for p in posts}
    missing = sorted({q["expected"] for q in queries} - ids)
    if missing:
        raise SystemExit(f"Refusing to run: expected ids not in posts.csv: {', '.join(missing)}")
    return posts, queries


def evaluate(store: Store, posts: list[dict], queries: list[dict], retrievers: dict) -> dict[str, dict]:
    """Per retriever: hit@1, hit@3, MRR@10, median latency in ms, cost per query in USD, Claude fallbacks."""
    to_bench = {}
    for p in posts:
        post = store.find_by_url(p["url"])
        if post:
            to_bench[post.id] = p["id"]
    out = {}
    for name, fn in retrievers.items():
        rows, times, usage = [], [], {}
        for q in queries:
            kwargs = {"usage": usage} if name == "rerank" else {}
            t = time.perf_counter()
            ids = fn(store, q["query"], K, **kwargs)
            times.append((time.perf_counter() - t) * 1000)
            rows.append([to_bench.get(i, "") for i in ids])
        cost = (usage.get("input_tokens", 0) * PRICE_IN + usage.get("output_tokens", 0) * PRICE_OUT) / 1e6
        exp = [q["expected"] for q in queries]
        out[name] = {
            "hit1": mean(hit_at(r, e, 1) for r, e in zip(rows, exp)),
            "hit3": mean(hit_at(r, e, 3) for r, e in zip(rows, exp)),
            "mrr": mean(mrr(r, e) for r, e in zip(rows, exp)),
            "latency_ms": median(times),
            "cost": cost / len(queries),
            "fallbacks": usage.get("fallbacks", 0),
            "fallback_model_answers": usage.get("fallback_model_answers", 0),
        }
    return out


def results_table(results: dict[str, dict]) -> str:
    lines = ["| retriever | hit@1 | hit@3 | MRR@10 | median latency (ms) | cost/query (USD) | fallbacks |",
             "|---|---|---|---|---|---|---|"]
    for name, r in results.items():
        lines.append(f"| {name} | {r['hit1']:.3f} | {r['hit3']:.3f} | {r['mrr']:.3f} | {r['latency_ms']:.1f}"
                     f" | ${r['cost']:.4f} | {r['fallbacks']} |")
    return "\n".join(lines)


def reason(error: str) -> str:
    """One short table-safe line per failure kind, so the same failure on different posts groups."""
    line = (error.strip().splitlines() or [""])[0]
    line = re.sub(r"^ERROR:\s*", "", line)
    line = re.sub(r"^\[[^\]]+\]\s*[^:\s]+:\s*", "", line)  # "[youtube] abc123: "
    return line[:80].replace("|", "\\|")


def platform_table(store: Store, posts: list[dict]) -> str:
    by_platform: dict[str, list] = {}
    for p in posts:
        by_platform.setdefault(detect_platform(p["url"]), []).append(store.find_by_url(p["url"]))
    lines = ["| platform | posts | extracted OK | success rate | top failure reasons |", "|---|---|---|---|---|"]
    for plat, found in sorted(by_platform.items()):
        ok = sum(1 for x in found if x and x.status == "ok")
        errors = Counter(reason(x.error) if x else "not ingested" for x in found if not (x and x.status == "ok"))
        top = "; ".join(f"{e} ({n})" for e, n in errors.most_common(3)) or "-"
        lines.append(f"| {plat} | {len(found)} | {ok} | {ok / len(found):.3f} | {top} |")
    return "\n".join(lines)


def failed_queries(store: Store, posts: list[dict], queries: list[dict]) -> int:
    url = {p["id"]: p["url"] for p in posts}
    n = 0
    for q in queries:
        post = store.find_by_url(url[q["expected"]])
        n += not (post and post.status == "ok")
    return n


def summary_fallbacks(store: Store, posts: list[dict]) -> int:
    return sum(1 for p in posts if (x := store.find_by_url(p["url"])) and x.error.startswith(SUMMARY_FALLBACK))


def render(store: Store, posts, queries, results) -> str:
    rr = results.get("rerank", {})
    warn = []
    if rr.get("fallbacks"):
        warn.append(f"**WARNING: run with --allow-fallbacks. {rr['fallbacks']} of {len(queries)} rerank queries "
                    "fell back to hybrid order, so the rerank row is not a clean measurement.**\n")
    if rr.get("fallback_model_answers"):
        warn.append(f"{rr['fallback_model_answers']} rerank answers came from the server-side fallback model "
                    f"(priced at {MODEL} rates).\n")
    return "\n".join([
        f"# Benchmark results\n",
        *warn,
        f"Date: {date.today()}. Posts: {len(posts)}. Queries: {len(queries)} "
        f"({failed_queries(store, posts, queries)} point at posts that failed extraction). "
        f"Summaries that fell back to the caption: {summary_fallbacks(store, posts)} (retried on the next run). "
        f"Models: {MODEL} (summaries, rerank), {EMBED_MODEL} (embeddings), whisper {WHISPER_MODEL} (transcripts). "
        f"Versions: yt-dlp {version('yt-dlp')}, faster-whisper {version('faster-whisper')}, "
        f"fastembed {version('fastembed')}. MRR@10 counts only the top {K}.\n",
        "## Table 1: retrieval\n", results_table(results), "",
        "## Table 2: extraction by platform\n", platform_table(store, posts), "",
    ])


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--posts", default="bench/posts.csv")
    ap.add_argument("--queries", default="bench/queries.jsonl")
    ap.add_argument("--db", default="data/bench.db")
    ap.add_argument("--out", default="bench/results.md")
    ap.add_argument("--allow-fallbacks", action="store_true",
                    help="write results even if some rerank calls fell back to hybrid order")
    a = ap.parse_args()
    posts, queries = load_inputs(a.posts, a.queries)
    store = Store(a.db)
    for p in posts:  # ingest skips saved posts and retries failed or unsummarised ones
        r = ingest(store, p["url"])
        if not r.duplicate:
            print(f"ingested {p['id']} {p['url']}{' (failed)' if r.failed else ''}", flush=True)
    embed(["warm up"])  # keep the model load out of the latency numbers
    results = evaluate(store, posts, queries, RETRIEVERS)
    n = results["rerank"]["fallbacks"]
    if n and not a.allow_fallbacks:
        print(results_table(results))
        raise SystemExit(f"Refusing to write {a.out}: {n} rerank calls fell back to hybrid order (see warnings above). "
                         "Fix the cause and re-run, or pass --allow-fallbacks to publish anyway.")
    text = render(store, posts, queries, results)
    Path(a.out).parent.mkdir(parents=True, exist_ok=True)
    Path(a.out).write_text(text)
    print(text)


if __name__ == "__main__":
    main()
