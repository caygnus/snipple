import numpy as np
import pytest

from savebench import ingest as ing
from savebench.extract import Extracted
from savebench.store import Store
from savebench.summarize import Summary

URL = "https://x.com/a/status/1"


@pytest.fixture
def calls(monkeypatch):
    c = {"extract": 0, "summarize": 0, "result": Extracted(text="body", caption="cap", author="al"), "fallback": ""}

    def fake_extract(url):
        c["extract"] += 1
        return c["result"]

    def fake_summarize(text, caption, url, client=None):
        c["summarize"] += 1
        if c["fallback"]:
            return Summary(title=caption or url, summary="", key_points=[], tags=[], fallback=c["fallback"])
        return Summary(title="Stripe tips", summary="About fees.", key_points=["a"], tags=["stripe", "fees"])

    monkeypatch.setattr(ing, "extract", fake_extract)
    monkeypatch.setattr(ing, "summarize", fake_summarize)
    monkeypatch.setattr(ing, "embed", lambda texts: np.ones((len(texts), 4), dtype=np.float32))
    return c


def test_ingest_stores_and_replies_with_title(calls):
    store = Store(":memory:")
    r = ing.ingest(store, URL)
    p = store.get(r.post_id)
    assert (p.status, p.title, p.author, p.platform) == ("ok", "Stripe tips", "al", "x")
    assert p.embedding is not None
    assert not r.duplicate and not r.failed
    assert "Stripe tips" in r.message and "About fees." in r.message and "#stripe #fees" in r.message


def test_ingest_truncated_notice(calls):
    calls["result"] = Extracted(text="body", truncated=True)
    assert "transcript cut at 20 min" in ing.ingest(Store(":memory:"), URL).message


def test_ingest_duplicate_returns_existing(calls):
    store = Store(":memory:")
    first = ing.ingest(store, URL)
    second = ing.ingest(store, URL + "?igsh=abc")
    assert second.duplicate and second.post_id == first.post_id
    assert "already saved" in second.message and "Stripe tips" in second.message
    assert calls["extract"] == 1 and calls["summarize"] == 1
    assert store.last_id() == first.post_id


def test_ingest_failed_extraction_keeps_link(calls):
    calls["result"] = Extracted(caption="a private reel", error="login required")
    store = Store(":memory:")
    r = ing.ingest(store, URL)
    p = store.get(r.post_id)
    assert r.failed and p.status == "failed" and p.error == "login required"
    assert p.title == "a private reel" and p.embedding is not None
    assert "login required" in r.message and "reply with a note" in r.message
    assert calls["summarize"] == 0


def test_ingest_empty_extraction_is_failed(calls):
    calls["result"] = Extracted()
    store = Store(":memory:")
    r = ing.ingest(store, URL)
    p = store.get(r.post_id)
    assert r.failed and p.error == "no speech and no caption" and p.title == URL
    assert calls["summarize"] == 0


def test_failed_post_is_retried_in_place_keeping_note(calls):
    store = Store(":memory:")
    calls["result"] = Extracted(error="HTTP Error 403")
    first = ing.ingest(store, URL)
    store.add_note(first.post_id, "from the podcast")
    calls["result"] = Extracted(text="body", caption="cap")
    again = ing.ingest(store, URL)
    p = store.get(first.post_id)
    assert again.post_id == first.post_id and not again.duplicate and not again.failed
    assert (p.status, p.error, p.title, p.note) == ("ok", "", "Stripe tips", "from the podcast")
    assert store.keyword_search("podcast", 3) == [p.id]
    assert calls["extract"] == 2


def test_summary_fallback_is_recorded_and_retried(calls):
    store = Store(":memory:")
    calls["fallback"] = "APIConnectionError: down"
    r = ing.ingest(store, URL)
    p = store.get(r.post_id)
    assert (p.status, p.error, p.title) == ("ok", "summary fallback: APIConnectionError: down", "cap")
    calls["fallback"] = ""
    ing.ingest(store, URL)
    p = store.get(r.post_id)
    assert (p.error, p.title, calls["summarize"]) == ("", "Stripe tips", 2)
    assert ing.ingest(store, URL).duplicate
