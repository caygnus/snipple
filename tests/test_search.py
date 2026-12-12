import json
import zlib
from types import SimpleNamespace

import anthropic
import httpx
import numpy as np
import pytest

from savebench import search
from savebench.embed import doc_text
from savebench.search import RETRIEVERS, rrf
from savebench.store import Store


def fake_embed(texts):
    out = np.zeros((len(texts), 32), dtype=np.float32)
    for i, t in enumerate(texts):
        for w in t.lower().split():
            out[i, zlib.crc32(w.encode()) % 32] += 1
    return out / np.maximum(np.linalg.norm(out, axis=1, keepdims=True), 1e-9)


@pytest.fixture(autouse=True)
def _fake(monkeypatch):
    monkeypatch.setattr(search, "embed", fake_embed)


def add(store, n, title, summary="", tags=()):
    emb = fake_embed([doc_text(title, summary, list(tags), "", "")])[0]
    return store.add({"url": f"https://x.com/p/{n}", "platform": "x", "title": title,
                      "summary": summary, "tags": list(tags), "embedding": emb})


@pytest.fixture
def store():
    s = Store(":memory:")
    add(s, 1, "sourdough starter guide", "feeding a starter", ["bread"])
    add(s, 2, "rust borrow checker", "ownership explained", ["rust"])
    add(s, 3, "tokyo ramen spots", "best ramen in tokyo", ["food"])
    return s


class FakeClient:
    def __init__(self, response=None, exc=None):
        self.calls = []
        self.beta = SimpleNamespace(messages=SimpleNamespace(create=self._create))
        self._response, self._exc = response, exc

    def _create(self, **kw):
        self.calls.append(kw)
        if self._exc:
            raise self._exc
        return self._response


def reply(ids, stop_reason="end_turn", text=None):
    blocks = [SimpleNamespace(type="text", text=text or json.dumps({"ids": ids}))]
    usage = SimpleNamespace(input_tokens=11, output_tokens=3)
    return SimpleNamespace(content=blocks, stop_reason=stop_reason, usage=usage)


def test_rrf_merges():
    assert rrf([[1, 2, 3], [3, 1]])[:2] == [1, 3]


def test_doc_text_joins_non_empty_and_caps_text():
    assert doc_text("T", "", ["a", "b"], "body", "") == "T\na b\nbody"
    assert len(doc_text("", "", [], "x" * 20_000, "")) == 8_000


def test_embedding_ranks_nearest_first(store):
    assert embedding_top(store, "ramen in tokyo") == 3


def embedding_top(store, q):
    return search.embedding(store, q, 3)[0]


def test_hybrid_returns_k_unique_ids(store):
    ids = search.hybrid(store, "tokyo ramen", 2)
    assert len(ids) == 2 and len(set(ids)) == 2 and ids[0] == 3


def test_rerank_uses_claude_order(store):
    usage = {}
    c = FakeClient(reply([2, 3]))
    out = search.rerank(store, "q", 3, client=c, usage=usage)
    assert out[:2] == [2, 3] and sorted(out) == [1, 2, 3]
    assert usage == {"input_tokens": 11, "output_tokens": 3}
    kw = c.calls[0]
    assert kw["output_config"]["format"]["type"] == "json_schema"
    assert "<candidates>" in kw["messages"][0]["content"] and kw["max_tokens"] == 8000


def test_rerank_ignores_unknown_ids(store):
    out = search.rerank(store, "q", 3, client=FakeClient(reply([99, 2])))
    assert 99 not in out and out[0] == 2 and len(out) == 3


@pytest.mark.parametrize("client", [
    FakeClient(exc=anthropic.APIConnectionError(request=httpx.Request("POST", "http://x"))),
    FakeClient(reply([], stop_reason="refusal")),
    FakeClient(reply([], text="not json")),
])
def test_rerank_falls_back_to_hybrid(store, client):
    usage = {}
    assert search.rerank(store, "tokyo ramen", 3, client=client, usage=usage) == search.hybrid(store, "tokyo ramen", 3)
    assert usage["fallbacks"] == 1


@pytest.mark.parametrize("name", list(RETRIEVERS))
def test_empty_store_returns_empty(name):
    s = Store(":memory:")
    assert RETRIEVERS[name](s, "anything", 5) == []
    assert RETRIEVERS[name](s, "anything", 5) == []


def test_retrievers_registry():
    assert list(RETRIEVERS) == ["keyword", "embedding", "hybrid", "rerank"]


@pytest.mark.network
def test_real_embed_model():
    from savebench.embed import embed
    v = embed(["hello world", "a second sentence"])
    assert v.shape == (2, 384) and v.dtype == np.float32
    assert np.allclose(np.linalg.norm(v, axis=1), 1, atol=1e-4)
