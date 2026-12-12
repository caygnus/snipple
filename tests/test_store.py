import sqlite3

import numpy as np
import pytest

from savebench.store import Store


def fields(**kw):
    base = {"url": "https://instagram.com/p/ABC123", "platform": "instagram"}
    return {**base, **kw}


def test_add_and_get_roundtrip():
    s = Store(":memory:")
    emb = np.array([0.1, 0.2, 0.3], dtype=np.float32)
    pid = s.add(fields(title="T", key_points=["a", "b"], tags=["x"], embedding=emb))
    p = s.get(pid)
    assert (p.id, p.title, p.status, p.note) == (pid, "T", "ok", "")
    assert p.key_points == ["a", "b"] and p.tags == ["x"]
    assert p.embedding.dtype == np.float32
    assert np.array_equal(p.embedding, emb)
    assert s.last_id() == pid


def test_find_by_url_matches_tracking_variant():
    s = Store(":memory:")
    pid = s.add(fields())
    assert s.find_by_url("https://www.instagram.com/reel/ABC123/?igsh=1").id == pid
    assert s.find_by_url("https://instagram.com/p/OTHER") is None


def test_add_duplicate_url_raises():
    s = Store(":memory:")
    s.add(fields())
    with pytest.raises(sqlite3.IntegrityError):
        s.add(fields())


def test_add_stores_canonical_url_so_variants_collide():
    s = Store(":memory:")
    s.add(fields(url="https://www.instagram.com/reel/ABC123/?igsh=1"))
    with pytest.raises(sqlite3.IntegrityError):
        s.add(fields(url="https://instagram.com/p/ABC123"))


def test_keyword_search_hits_note_and_text():
    s = Store(":memory:")
    pid = s.add(fields(text="usage based billing with Stripe"))
    assert s.keyword_search("stripe billing", 3) == [pid]
    s.add_note(pid, "pricing idea")
    assert s.keyword_search("pricing", 3) == [pid]
    assert s.keyword_search("stripe", 3) == [pid]  # note update keeps old text


def test_keyword_search_odd_input():
    s = Store(":memory:")
    s.add(fields(text="hello"))
    assert s.keyword_search('"; DROP', 3) == []
    assert s.keyword_search("", 3) == []


def test_embeddings():
    s = Store(":memory:")
    assert s.embeddings() == ([], pytest.approx(np.zeros((0, 0))))
    s.add(fields())
    b = s.add(fields(url="https://instagram.com/p/B", embedding=np.ones(4, dtype=np.float32)))
    ids, m = s.embeddings()
    assert ids == [b] and m.shape == (1, 4) and m.dtype == np.float32


def test_file_path_creates_parent(tmp_path):
    Store(tmp_path / "sub" / "db.sqlite").add(fields())
    assert (tmp_path / "sub" / "db.sqlite").exists()
