import json

import pytest

from bench import run
from savebench.ingest import IngestResult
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


def test_rejects_duplicate_ids_and_canonical_urls(tmp_path):
    posts, queries = tmp_path / "p.csv", tmp_path / "q.jsonl"
    queries.write_text(json.dumps({"query": "x", "expected": "p1"}) + "\n")
    posts.write_text("id,url,platform\np1,https://a.com/1,web\np1,https://a.com/2,web\n")
    with pytest.raises(SystemExit, match="duplicate id.*p1"):
        run.load_inputs(posts, queries)
    posts.write_text("id,url,platform\np1,https://youtu.be/abc?si=1,youtube\np2,https://www.youtube.com/watch?v=abc,youtube\n")
    with pytest.raises(SystemExit, match="duplicate url"):
        run.load_inputs(posts, queries)


def test_platform_comes_from_url_and_mismatch_warns(tmp_path, capsys):
    posts, queries = tmp_path / "p.csv", tmp_path / "q.jsonl"
    queries.write_text(json.dumps({"query": "x", "expected": "p1"}) + "\n")
    posts.write_text("id,url,platform\np1,https://youtube.com/watch?v=x,instagram\n")
    loaded, _ = run.load_inputs(posts, queries)
    assert "says platform instagram, URL says youtube" in capsys.readouterr().err
    assert "| youtube | 1 | 0 |" in run.platform_table(make_store(), loaded)


def test_reason_is_one_short_table_safe_line():
    raw = "ERROR: [youtube] jNQXAC9IVRw: Sign in | to confirm\nyou're not a bot " + "x" * 200
    assert run.reason(raw) == "Sign in \\| to confirm"
    assert run.reason("ERROR: unable to download video data: HTTP Error 403: Forbidden") == \
        "unable to download video data: HTTP Error 403: Forbidden"
    assert len(run.reason("y" * 300)) == 80 and run.reason("") == ""


def _main(monkeypatch, tmp_path, fallbacks, *flags):
    posts, queries = tmp_path / "p.csv", tmp_path / "q.jsonl"
    posts.write_text("id,url,platform\np1,https://a.com/1,web\n")
    queries.write_text(json.dumps({"query": "x", "expected": "p1"}) + "\n")
    out = tmp_path / "results.md"
    res = {"hit1": 1, "hit3": 1, "mrr": 1, "latency_ms": 1, "cost": 0, "fallbacks": 0, "fallback_model_answers": 0}
    monkeypatch.setattr(run, "ingest", lambda store, url: IngestResult(1, True, False, ""))
    monkeypatch.setattr(run, "embed", lambda t: None)
    monkeypatch.setattr(run, "evaluate", lambda *a: {"hybrid": res, "rerank": {**res, "fallbacks": fallbacks}})
    monkeypatch.setattr(run.sys, "argv", ["run.py", "--posts", str(posts), "--queries", str(queries),
                                          "--db", str(tmp_path / "b.db"), "--out", str(out), *flags])
    run.main()
    return out


def test_main_refuses_to_publish_rerank_fallbacks(monkeypatch, tmp_path):
    with pytest.raises(SystemExit, match="1 rerank calls fell back"):
        _main(monkeypatch, tmp_path, 1)
    assert not (tmp_path / "results.md").exists()
    text = _main(monkeypatch, tmp_path, 1, "--allow-fallbacks").read_text()
    assert "WARNING: run with --allow-fallbacks" in text and "| rerank | 1.000 | 1.000 | 1.000 | 1.0 | $0.0000 | 1 |" in text
    assert "MRR@10" in text and "yt-dlp 20" in text and "faster-whisper" in text and "fastembed" in text


def test_main_writes_clean_results(monkeypatch, tmp_path):
    assert "WARNING" not in _main(monkeypatch, tmp_path, 0).read_text()


def test_summary_fallbacks_are_counted():
    s = make_store()
    s.add({"url": "https://a.com/never", "title": "t", "error": "summary fallback: refusal"})
    assert run.summary_fallbacks(s, POSTS) == 1
    assert "Summaries that fell back to the caption: 1" in run.render(s, POSTS, [{"query": "q", "expected": "p1"}], {})
