import json
from types import SimpleNamespace as NS

import anthropic
import httpx
import pytest

from savebench.claude import claude_json
from tests.test_summarize import FakeClient

SCHEMA = {"type": "object"}


def resp(text='{"a": 1}', stop_reason="end_turn", iterations=None, model="claude-opus-5-5"):
    usage = NS(input_tokens=5, output_tokens=2)
    if iterations is not None:
        usage.iterations = [NS(type=t) for t in iterations]
    return NS(content=[NS(type="text", text=text)], stop_reason=stop_reason, usage=usage, model=model)


def test_success_counts_tokens_only():
    usage = {}
    assert claude_json("p", SCHEMA, 100, client=FakeClient(resp()), usage=usage) == {"a": 1}
    assert usage == {"input_tokens": 5, "output_tokens": 2}


@pytest.mark.parametrize("client,parse,reason", [
    (FakeClient(exc=anthropic.APIConnectionError(request=httpx.Request("POST", "http://x"))), None, "APIConnectionError"),
    (FakeClient(exc=anthropic.AnthropicError("no credentials")), None, "no credentials"),
    (FakeClient(resp(stop_reason="refusal")), None, "refusal"),
    (FakeClient(resp(stop_reason="max_tokens")), None, "max_tokens"),
    (FakeClient(resp(text="nope")), None, "JSONDecodeError"),
    (FakeClient(resp()), lambda d: d["missing"], "KeyError"),
])
def test_every_failure_counts_a_fallback(client, parse, reason, caplog):
    usage = {}
    with caplog.at_level("WARNING", logger="savebench.claude"):
        out = claude_json("p", SCHEMA, 100, parse or (lambda d: d), client, usage)
    assert out is None and usage["fallbacks"] == 1 and reason in usage["last_fallback"]
    assert reason in caplog.text


def test_fallback_model_answer_is_counted(caplog):
    usage = {}
    c = FakeClient(resp(iterations=["message", "fallback_message"], model="claude-opus-4-8"))
    with caplog.at_level("WARNING", logger="savebench.claude"):
        assert claude_json("p", SCHEMA, 100, client=c, usage=usage) == {"a": 1}
    assert usage["fallback_model_answers"] == 1 and "fallbacks" not in usage
    assert "claude-opus-4-8" in caplog.text


def test_plain_iterations_are_not_fallbacks():
    usage = {}
    claude_json("p", SCHEMA, 100, client=FakeClient(resp(iterations=["message"])), usage=usage)
    assert "fallback_model_answers" not in usage


def test_request_shape():
    c = FakeClient(resp(json.dumps({"x": 1})))
    claude_json("hello", SCHEMA, 123, client=c)
    kw = c.calls[0]
    assert kw["max_tokens"] == 123 and kw["output_config"]["format"]["schema"] is SCHEMA
    assert kw["fallbacks"] == "default" and "thinking" not in kw and "temperature" not in kw
