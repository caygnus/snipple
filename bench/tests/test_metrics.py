from bench.metrics import hit_at, mrr


def test_hit_at():
    assert hit_at(["p2", "p1"], "p1", 1) == 0.0
    assert hit_at(["p2", "p1"], "p1", 3) == 1.0


def test_mrr():
    assert mrr(["p2", "p1"], "p1") == 0.5
    assert mrr(["p3"], "p1") == 0.0
