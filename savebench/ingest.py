from dataclasses import dataclass

import anthropic

from savebench.config import MAX_AUDIO_SECONDS
from savebench.embed import doc_text, embed
from savebench.extract import extract
from savebench.store import Post, Store
from savebench.summarize import summarize
from savebench.urls import detect_platform

SUMMARY_FALLBACK = "summary fallback: "


@dataclass
class IngestResult:
    post_id: int
    duplicate: bool
    failed: bool
    message: str


def needs_retry(p: Post) -> bool:
    return p.status == "failed" or p.error.startswith(SUMMARY_FALLBACK)


def ingest(store: Store, url: str, client: anthropic.Anthropic | None = None) -> IngestResult:
    old = store.find_by_url(url)
    if old and not needs_retry(old):
        return IngestResult(old.id, True, False, f"This is already saved: {old.title}")
    # a failed or unsummarised save is extracted again and replaced in place, keeping the note
    note, replace_id = (old.note, old.id) if old else ("", None)

    ex = extract(url)
    error = ex.error or ("" if ex.text or ex.caption else "no speech and no caption")
    fields = {"url": url, "platform": detect_platform(url), "author": ex.author, "text": ex.text, "note": note}
    if error:  # keep the link; skip Claude, the post is searchable by whatever we got
        title = ex.caption[:80] or url
        fields.update(title=title, status="failed", error=error,
                      embedding=embed([doc_text(title, "", [], ex.text, note)])[0])
        pid = store.add(fields, replace_id)
        msg = f"Saved the link, but could not read it: {error}. To add context, reply with a note."
        return IngestResult(pid, False, True, msg)

    s = summarize(ex.text, ex.caption, url, client)
    fields.update(title=s.title, summary=s.summary, key_points=s.key_points, tags=s.tags,
                  error=SUMMARY_FALLBACK + s.fallback if s.fallback else "",
                  embedding=embed([doc_text(s.title, s.summary, s.tags, ex.text, note)])[0])
    pid = store.add(fields, replace_id)
    lines = [s.title, s.summary, " ".join(f"#{t}" for t in s.tags)]
    if ex.truncated:
        lines.append(f"(transcript cut at {MAX_AUDIO_SECONDS // 60} min)")
    return IngestResult(pid, False, False, "\n".join(x for x in lines if x))
