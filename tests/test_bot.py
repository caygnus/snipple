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


def test_bot_find_with_botname_and_unknown_commands():
    store = Store(":memory:")
    i = add(store, "Stripe pricing", "https://example.com/1")
    assert bot.handle_message(store, ME, "/find@savebench_bot stripe", ME).startswith("1. Stripe pricing")
    assert bot.handle_message(store, ME, "/find\nstripe", ME).startswith("1. Stripe pricing")
    assert bot.handle_message(store, ME, "/settings", ME) == bot.HELP
    assert store.get(i).note == ""


def test_bot_link_strips_trailing_punctuation():
    urls = []

    def ingest(store, url):
        urls.append(url)
        return IngestResult(1, False, False, "ok")

    for t in ("see https://a.com/p.", "(https://a.com/p)", "https://a.com/p, nice", "'https://a.com/p'"):
        bot.handle_message(Store(":memory:"), ME, t, ME, ingest)
    assert urls == ["https://a.com/p"] * 4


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


def test_bot_saves_every_link_in_a_message():
    store = Store(":memory:")
    text = "https://a.com/1\nhttps://b.com/2 and https://a.com/1 again, https://c.com/3."
    reply = bot.handle_message(store, ME, text, ME, fake_ingest)
    assert reply == "ok https://a.com/1\n\nok https://b.com/2\n\nok https://c.com/3"
    assert store.last_id() == 3


def test_bot_one_bad_link_does_not_stop_the_others():
    def ingest(store, url):
        if "bad" in url:
            raise RuntimeError("boom")
        return fake_ingest(store, url)

    store = Store(":memory:")
    reply = bot.handle_message(store, ME, "https://bad.com/x https://good.com/y", ME, ingest)
    assert reply == "Something went wrong saving https://bad.com/x, try again\n\nok https://good.com/y"
    assert store.last_id() == 1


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


class FakeHttp:
    """get() replays outcomes: an Exception is raised, a dict is returned as the JSON body."""

    def __init__(self, outcomes, post_failures=0):
        self.outcomes = list(outcomes)
        self.sent, self.post_failures = [], post_failures

    def post(self, url, json):
        if self.post_failures:
            self.post_failures -= 1
            raise RuntimeError("send failed")
        self.sent.append(json["text"])
        return type("R", (), {"raise_for_status": lambda s: None})()

    def get(self, url, params=None):
        o = self.outcomes.pop(0)
        if isinstance(o, Exception):
            raise o
        return type("R", (), {"raise_for_status": lambda s: None, "json": lambda s: o})()


def test_backoff_doubles_caps_and_resets():
    ok = {"result": []}
    err = RuntimeError("boom")
    http = FakeHttp([err, err, ok, err] + [err] * 6)
    sleeps = []
    bot.run(http, "tok", Store(":memory:"), ME, sleep=sleeps.append, stop=lambda: not http.outcomes)
    assert sleeps == [2, 4, 2, 4, 8, 16, 32, 60, 60]


def test_token_redacted_from_logs(caplog):
    token = "123:SECRETTOKEN"
    http = FakeHttp([RuntimeError(f"failed: https://api.telegram.org/bot{token}/getUpdates")])
    with caplog.at_level("ERROR", logger="savebench.bot"):
        bot.run(http, token, Store(":memory:"), ME, sleep=lambda s: None, stop=lambda: not http.outcomes)
    assert "<token>" in caplog.text and token not in caplog.text


def test_token_redacted_from_update_traceback(caplog):
    token = "123:SECRETTOKEN"

    class Boom(FakeHttp):
        def post(self, *a, **k):
            raise RuntimeError(f"https://api.telegram.org/bot{token}/sendMessage")

    upd = {"result": [{"update_id": 1, "message": {"text": "hi", "from": {"id": ME}, "chat": {"id": 1}}}]}
    http = Boom([upd])
    store = Store(":memory:")
    add(store, "T", "https://example.com/1")
    with caplog.at_level("ERROR", logger="savebench.bot"):
        bot.run(http, token, store, ME, sleep=lambda s: None, stop=lambda: not http.outcomes)
    assert "<token>" in caplog.text and token not in caplog.text


def _updates(*texts, uid=ME):
    return {"result": [{"update_id": n, "message": {"text": t, "from": {"id": uid}, "chat": {"id": 1}}}
                       for n, t in enumerate(texts, 1)]}


def test_loop_reports_errors_and_survives_failed_progress_note(monkeypatch):
    def handle(store, uid, text, allowed):
        if "boom" in text:
            raise RuntimeError("ingest blew up")
        return "saved"

    monkeypatch.setattr(bot, "handle_message", handle)
    http = FakeHttp([_updates("https://a.com/boom", "https://a.com/ok")], post_failures=0)
    bot.run(http, "tok", Store(":memory:"), ME, sleep=lambda s: None, stop=lambda: not http.outcomes)
    assert http.sent == ["Saving...", "Something went wrong saving that, try again", "Saving...", "saved"]

    http = FakeHttp([_updates("https://a.com/ok")], post_failures=1)  # "Saving..." send fails
    bot.run(http, "tok", Store(":memory:"), ME, sleep=lambda s: None, stop=lambda: not http.outcomes)
    assert http.sent == ["saved"]


def test_loop_never_replies_to_strangers_even_on_error(monkeypatch):
    monkeypatch.setattr(bot, "handle_message", lambda *a: 1 / 0)
    http = FakeHttp([_updates("https://a.com/x", uid=999)])
    bot.run(http, "tok", Store(":memory:"), ME, sleep=lambda s: None, stop=lambda: not http.outcomes)
    assert http.sent == []
