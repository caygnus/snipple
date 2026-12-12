from dataclasses import dataclass

import anthropic

from savebench.embed import doc_text, embed
from savebench.extract import extract
from savebench.store import Store
from savebench.summarize import summarize
from savebench.urls import detect_platform


@dataclass
class IngestResult:
    post_id: int
    duplicate: bool
    failed: bool
    message: str


def ingest(store: Store, url: str, client: anthropic.Anthropic | None = None) -> IngestResult:
    old = store.find_by_url(url)
    if old:
        return IngestResult(old.id, True, False, f"This is already saved: {old.title}")

    ex = extract(url)
    error = ex.error or ("" if ex.text or ex.caption else "no speech and no caption")
    fields = {"url": url, "platform": detect_platform(url), "author": ex.author, "text": ex.text}
    if error:  # keep the link; skip Claude, the post is searchable by whatever we got
        title = ex.caption[:80] or url
        fields.update(title=title, status="failed", error=error,
                      embedding=embed([doc_text(title, "", [], ex.text, "")])[0])
        pid = store.add(fields)
        msg = f"Saved the link, but could not read it: {error}. To add context, reply with a note."
        return IngestResult(pid, False, True, msg)

    s = summarize(ex.text, ex.caption, url, client)
    fields.update(title=s.title, summary=s.summary, key_points=s.key_points, tags=s.tags,
                  embedding=embed([doc_text(s.title, s.summary, s.tags, ex.text, "")])[0])
    pid = store.add(fields)
    lines = [s.title, s.summary, " ".join(f"#{t}" for t in s.tags)]
    if ex.truncated:
        lines.append("(transcript cut at 20 min)")
    return IngestResult(pid, False, False, "\n".join(x for x in lines if x))
