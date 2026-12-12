import csv

from bench.export import export
from savebench.store import Store

HEADER = "id,url,platform\n"


def rows(path):
    with open(path, newline="") as f:
        return list(csv.DictReader(f))


def test_export_appends_saves_in_order_with_platform(tmp_path):
    out = tmp_path / "posts.csv"
    out.write_text(HEADER)
    store = Store(":memory:")
    store.add({"url": "https://youtu.be/abc"})
    store.add({"url": "https://www.linkedin.com/posts/x", "status": "failed"})

    assert export(store, out) == 2
    assert rows(out) == [
        {"id": "p001", "url": "https://youtube.com/watch?v=abc", "platform": "youtube"},
        {"id": "p002", "url": "https://linkedin.com/posts/x", "platform": "linkedin"},
    ]


def test_export_is_idempotent_and_keeps_existing_ids(tmp_path):
    out = tmp_path / "posts.csv"
    out.write_text(HEADER + "p007,https://www.instagram.com/reel/ABC/?igsh=1,instagram\n")
    store = Store(":memory:")
    store.add({"url": "https://instagram.com/p/ABC"})  # same post as p007
    store.add({"url": "https://example.com/a"})

    assert export(store, out) == 1
    assert export(store, out) == 0
    assert [(r["id"], r["url"]) for r in rows(out)] == [
        ("p007", "https://www.instagram.com/reel/ABC/?igsh=1"),
        ("p008", "https://example.com/a"),
    ]


def test_export_creates_missing_file(tmp_path):
    out = tmp_path / "posts.csv"
    store = Store(":memory:")
    store.add({"url": "https://example.com/a"})

    assert export(store, out) == 1
    assert rows(out) == [{"id": "p001", "url": "https://example.com/a", "platform": "web"}]
