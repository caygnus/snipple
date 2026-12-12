import numpy as np
import pytest

from savebench import bot, search
from savebench.embed import doc_text
from savebench.ingest import IngestResult
from savebench.store import Store

ME = 42


@pytest.fixture(autouse=True)
def _no_model(monkeypatch):
    monkeypatch.setattr(search, "embed", lambda t: np.ones((len(t), 4), dtype=np.float32))


def fake_ingest(store, url):
    store.add({"url": url, "title": "saved " + url})
    return IngestResult(store.last_id(), False, False, "ok " + url)


def add(store, title, url):
    return store.add({"url": url, "title": title, "summary": "", "text": ""})


def test_bot_ignores_other_users():
    store = Store(":memory:")
    assert bot.handle_message(store, 999, "https://x.com/a/status/1", ME, fake_ingest) is None
    assert store.last_id() is None


def test_bot_find_returns_top3_with_links():
    store = Store(":memory:")
    for i in range(5):
        add(store, f"Stripe pricing {i}", f"https://example.com/{i}")
    lines = bot.handle_message(store, ME, "/find stripe", ME).splitlines()
    assert len(lines) == 6 and lines[0].startswith("1. Stripe pricing") and lines[1].startswith("https://example.com/")


def test_bot_find_no_results():
    assert bot.handle_message(Store(":memory:"), ME, "/find stripe", ME) == "Nothing found"


def test_bot_find_usage():
    assert "/find" in bot.handle_message(Store(":memory:"), ME, "/find", ME)


def test_bot_help():
    assert "/find" in bot.handle_message(Store(":memory:"), ME, "/start", ME)


def test_bot_plain_text_becomes_note_on_last_save():
    store = Store(":memory:")
    i = add(store, "Thing", "https://example.com/1")
    assert bot.handle_message(store, ME, "from the podcast", ME) == "Note added to: Thing"
    assert store.get(i).note == "from the podcast"


def test_bot_note_without_saves():
    assert "No saves yet" in bot.handle_message(Store(":memory:"), ME, "hello", ME)


def test_bot_link_inside_text_is_extracted():
    store = Store(":memory:")
    reply = bot.handle_message(store, ME, "look at this https://youtu.be/x", ME, fake_ingest)
    assert reply == "ok https://youtu.be/x"


def test_load_env_sets_missing_only(tmp_path, monkeypatch):
    f = tmp_path / ".env"
    f.write_text("# c\n\nA_KEY=1\nB_KEY=two=2\nC_KEY=keep\n")
    monkeypatch.delenv("A_KEY", raising=False)
    monkeypatch.delenv("B_KEY", raising=False)
    monkeypatch.setenv("C_KEY", "orig")
    bot.load_env(f)
    import os
    assert (os.environ["A_KEY"], os.environ["B_KEY"], os.environ["C_KEY"]) == ("1", "two=2", "orig")
    monkeypatch.delenv("A_KEY")
    monkeypatch.delenv("B_KEY")


def test_load_env_missing_file(tmp_path):
    bot.load_env(tmp_path / "nope")


def test_message_text_appends_hidden_links():
    msg = {"text": "see this", "entities": [{"type": "text_link", "url": "https://a.com/p"}, {"type": "bold"}]}
    assert bot.message_text(msg) == "see this https://a.com/p"
    cap = {"caption": "pic", "caption_entities": [{"type": "text_link", "url": "https://b.com"}]}
    assert bot.message_text(cap) == "pic https://b.com"
    assert bot.message_text({"sticker": {}}) == ""
