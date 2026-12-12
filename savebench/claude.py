import json
import logging
from typing import Callable

import anthropic

from savebench.config import CLAUDE_EXTRA, EFFORT, MODEL

log = logging.getLogger(__name__)


def _count(usage: dict, key: str, n: int = 1) -> None:
    usage[key] = usage.get(key, 0) + n


def claude_json(prompt: str, schema: dict, max_tokens: int, parse: Callable = lambda d: d,
                client: anthropic.Anthropic | None = None, usage: dict | None = None):
    """Structured-output call; returns parse(json) or None.

    usage collects input_tokens, output_tokens, fallbacks (failed calls), fallback_model_answers
    (answers served by the server-side fallback model) and last_fallback (reason of the latest failure).
    """
    usage = {} if usage is None else usage
    try:
        client = client or anthropic.Anthropic()
        resp = client.beta.messages.create(
            model=MODEL,
            max_tokens=max_tokens,
            output_config={"effort": EFFORT, "format": {"type": "json_schema", "schema": schema}},
            messages=[{"role": "user", "content": prompt}],
            **CLAUDE_EXTRA,
        )
        _count(usage, "input_tokens", resp.usage.input_tokens)
        _count(usage, "output_tokens", resp.usage.output_tokens)
        if resp.stop_reason in ("refusal", "max_tokens"):
            raise ValueError(f"stop_reason={resp.stop_reason}")
        if any(e.type == "fallback_message" for e in getattr(resp.usage, "iterations", None) or []):
            _count(usage, "fallback_model_answers")
            log.warning("claude answer served by fallback model %s", resp.model)
        raw = next(b.text for b in resp.content if b.type == "text")
        return parse(json.loads(raw))
    except (anthropic.AnthropicError, StopIteration, ValueError, KeyError, TypeError, AttributeError) as e:
        # ValueError covers invalid JSON; API error messages hold no post text or key
        reason = f"{type(e).__name__}: {e}"
        _count(usage, "fallbacks")
        usage["last_fallback"] = reason
        log.warning("claude fallback: %s", reason)
        return None
