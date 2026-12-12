import dataclasses
import json
from types import SimpleNamespace

import anthropic
import httpx

from savebench.summarize import Summary, summarize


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


def reply(text, stop_reason="end_turn"):
    blocks = [SimpleNamespace(type="thinking"), SimpleNamespace(type="text", text=text)]
    usage = SimpleNamespace(input_tokens=1, output_tokens=1)
    return SimpleNamespace(content=blocks, stop_reason=stop_reason, usage=usage, model="claude-opus-5-5")


def fallback(caption="a caption", url="https://x.com/p/1"):
    return Summary(title=caption[:80] or url, summary="", key_points=[], tags=[])


def is_fallback(out, reason):
    return reason in out.fallback and dataclasses.replace(out, fallback="") == fallback()


def test_parses_structured_output():
    data = {"title": "T", "summary": "S", "key_points": ["a", "b"], "tags": ["Foo", "BAR"]}
    c = FakeClient(reply(json.dumps(data)))
    out = summarize("body", "cap", "https://x.com/p/1", client=c)
    assert out == Summary("T", "S", ["a", "b"], ["foo", "bar"])
    kw = c.calls[0]
    assert kw["output_config"]["format"]["type"] == "json_schema"
    assert "<post>" in kw["messages"][0]["content"]
    assert kw["max_tokens"] == 16000 and out.fallback == ""


def test_api_error_falls_back():
    err = anthropic.APIConnectionError(request=httpx.Request("POST", "https://api.anthropic.com"))
    assert is_fallback(summarize("body", "a caption", "https://x.com/p/1", client=FakeClient(exc=err)), "APIConnectionError")


def test_refusal_falls_back():
    c = FakeClient(reply("{}", stop_reason="refusal"))
    assert is_fallback(summarize("body", "a caption", "https://x.com/p/1", client=c), "refusal")


def test_bad_json_falls_back():
    c = FakeClient(reply("not json"))
    assert is_fallback(summarize("body", "a caption", "https://x.com/p/1", client=c), "JSONDecodeError")


def test_empty_text_skips_api():
    c = FakeClient(reply("{}"))
    assert summarize("", "", "https://x.com/p/1", client=c) == fallback("", "https://x.com/p/1")
    assert c.calls == []


def test_long_text_is_capped():
    data = {"title": "T" * 200, "summary": "S", "key_points": [], "tags": []}
    c = FakeClient(reply(json.dumps(data)))
    out = summarize("x" * 100_000, "", "u", client=c)
    assert len(out.title) == 120
    assert len(c.calls[0]["messages"][0]["content"]) < 61_000


def test_missing_credentials_falls_back_and_logs(caplog):
    c = FakeClient(exc=anthropic.AnthropicError("no credentials"))
    with caplog.at_level("WARNING", logger="savebench.claude"):
        out = summarize("body", "a caption", "https://x.com/p/1", client=c)
    assert is_fallback(out, "no credentials")
    assert "AnthropicError" in caplog.text and "no credentials" in caplog.text


def test_refusal_logs_reason(caplog):
    with caplog.at_level("WARNING", logger="savebench.claude"):
        summarize("body", "c", "u", client=FakeClient(reply("{}", stop_reason="refusal")))
    assert "refusal" in caplog.text
