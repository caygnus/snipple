from functools import lru_cache

import numpy as np

from savebench.config import EMBED_MODEL

# shortcut: text cut at 8k chars; bge-small sees 512 tokens, the rest is wasted. Chunk if long posts matter.
MAX_TEXT = 8_000


def doc_text(title: str, summary: str, tags: list[str], text: str, note: str) -> str:
    parts = [title, summary, " ".join(tags), text[:MAX_TEXT], note]
    return "\n".join(p for p in parts if p)


@lru_cache(maxsize=1)
def _model():
    from fastembed import TextEmbedding

    return TextEmbedding(EMBED_MODEL)


def embed(texts: list[str]) -> np.ndarray:
    v = np.array(list(_model().embed(texts)), dtype=np.float32)
    return v / np.maximum(np.linalg.norm(v, axis=1, keepdims=True), 1e-12)
