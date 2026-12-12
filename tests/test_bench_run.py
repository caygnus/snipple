import json

import pytest

from bench import run
from savebench.store import Store


def make_store():
    s = Store(":memory:")
    s.add({"url": "https://a.com/1", "platform": "web", "title": "one"})
    s.add({"url": "https://a.com/2", "platform": "web", "title": "two", "status": "failed", "error": "login wall"})
    s.add({"url": "https://youtube.com/watch?v=x", "platform": "youtube", "title": "yt", "status": "failed", "error": "login wall"})
    return s


POSTS = [{"id": "p1", "url": "https://a.com/1", "platform": "web"},
         {"id": "p2", "url": "https://a.com/2", "platform": "web"},
         {"id": "p3", "url": "https://youtube.com/watch?v=x", "platform": "youtube"},
         {"id": "p4", "url": "https://a.com/never", "platform": "web"}]


def test_evaluate_and_table():
    s = make_store()
    queries = [{"query": "q", "expected": "p1"}, {"query": "q2", "expected": "p2"}]

    def fake(store, q, k):
        return [2, 1]  # p2 first, p1 second

    def fake_rerank(store, q, k, usage):
        usage["input_tokens"] = usage.get("input_tokens", 0) + 1_000_000
        usage["output_tokens"] = usage.get("output_tokens", 0) + 100_000
        return [1]

    res = run.evaluate(s, POSTS, queries, {"fake": fake, "rerank": fake_rerank})
    assert res["fake"]["hit1"] == 0.5 and res["fake"]["mrr"] == 0.75
    assert res["rerank"]["hit1"] == 0.5 and res["rerank"]["hit3"] == 0.5
    assert res["rerank"]["cost"] == pytest.approx((4.0 + 2.0) * 2 / 2)
    table = run.results_table(res)
    assert "| fake | 0.500 | 1.000 | 0.750 |" in table
    assert "$6.0000 |" in table


def test_platform_table_counts():
    s = make_store()
    t = run.platform_table(s, POSTS)
    assert "| web | 3 | 1 | 0.333 | login wall (1); not ingested (1) |" in t
    assert "| youtube | 1 | 0 | 0.000 | login wall (1) |" in t
    assert run.failed_queries(s, POSTS, [{"query": "q", "expected": "p2"}, {"query": "q", "expected": "p1"}]) == 1


def test_refuses_empty_queries(tmp_path):
    posts, queries = tmp_path / "p.csv", tmp_path / "q.jsonl"
    posts.write_text("id,url,platform\np1,https://a.com/1,web\n")
    queries.write_text("")
    with pytest.raises(SystemExit, match="Refusing"):
        run.load_inputs(posts, queries)
    queries.write_text(json.dumps({"query": "x", "expected": "p9"}) + "\n")
    with pytest.raises(SystemExit, match="p9"):
        run.load_inputs(posts, queries)
