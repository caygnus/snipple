import json
import sqlite3
from dataclasses import dataclass
from pathlib import Path

import numpy as np

from savebench.urls import canonical_url

SCHEMA = """
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY,
    url TEXT NOT NULL UNIQUE,
    platform TEXT NOT NULL DEFAULT '',
    author TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    key_points TEXT NOT NULL DEFAULT '[]',
    tags TEXT NOT NULL DEFAULT '[]',
    text TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'ok',
    error TEXT NOT NULL DEFAULT '',
    embedding BLOB
);
CREATE VIRTUAL TABLE IF NOT EXISTS posts_fts USING fts5(title, summary, tags, text, note);
"""
STR_FIELDS = ["platform", "author", "title", "summary", "text", "note", "error"]


@dataclass
class Post:
    id: int
    url: str
    platform: str
    author: str
    title: str
    summary: str
    key_points: list[str]
    tags: list[str]
    text: str
    note: str
    status: str
    error: str
    embedding: np.ndarray | None


def _post(r: sqlite3.Row) -> Post:
    emb = None if r["embedding"] is None else np.frombuffer(r["embedding"], dtype=np.float32)
    return Post(
        id=r["id"], url=r["url"], platform=r["platform"], author=r["author"],
        title=r["title"], summary=r["summary"], key_points=json.loads(r["key_points"]),
        tags=json.loads(r["tags"]), text=r["text"], note=r["note"], status=r["status"],
        error=r["error"], embedding=emb,
    )


class Store:
    def __init__(self, path: Path | str):
        if str(path) != ":memory:":
            Path(path).parent.mkdir(parents=True, exist_ok=True)
        self.db = sqlite3.connect(str(path))
        self.db.row_factory = sqlite3.Row
        self.db.executescript(SCHEMA)

    def _index(self, id: int, title, summary, tags: list[str], text, note) -> None:
        self.db.execute("DELETE FROM posts_fts WHERE rowid = ?", (id,))
        self.db.execute(
            "INSERT INTO posts_fts(rowid, title, summary, tags, text, note) VALUES (?,?,?,?,?,?)",
            (id, title, summary, " ".join(tags), text, note),
        )

    def add(self, post_fields: dict, replace_id: int | None = None) -> int:
        """Insert a post, or overwrite row replace_id (and its index entry) in place."""
        f = post_fields
        s = {k: f.get(k, "") for k in STR_FIELDS}
        key_points, tags = f.get("key_points", []), f.get("tags", [])
        emb = f.get("embedding")
        blob = None if emb is None else np.asarray(emb, dtype=np.float32).tobytes()
        with self.db:  # row and index commit together
            cur = self.db.execute(
                ("INSERT" if replace_id is None else "REPLACE") +
                " INTO posts(id, url, platform, author, title, summary, key_points, tags,"
                " text, note, status, error, embedding) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)",
                (replace_id, canonical_url(f["url"]), s["platform"], s["author"], s["title"], s["summary"],
                 json.dumps(key_points), json.dumps(tags), s["text"], s["note"],
                 f.get("status", "ok"), s["error"], blob),
            )
            self._index(cur.lastrowid, s["title"], s["summary"], tags, s["text"], s["note"])
        return cur.lastrowid

    def get(self, id: int) -> Post:
        r = self.db.execute("SELECT * FROM posts WHERE id = ?", (id,)).fetchone()
        if r is None:
            raise KeyError(id)
        return _post(r)

    def find_by_url(self, url: str) -> Post | None:
        r = self.db.execute("SELECT * FROM posts WHERE url = ?", (canonical_url(url),)).fetchone()
        return None if r is None else _post(r)

    def add_note(self, id: int, note: str) -> None:
        p = self.get(id)
        note = f"{p.note}\n{note}" if p.note else note
        with self.db:
            self.db.execute("UPDATE posts SET note = ? WHERE id = ?", (note, id))
            self._index(id, p.title, p.summary, p.tags, p.text, note)

    def last_id(self) -> int | None:
        return self.db.execute("SELECT MAX(id) FROM posts").fetchone()[0]

    def urls(self) -> list[str]:
        return [r[0] for r in self.db.execute("SELECT url FROM posts ORDER BY id")]

    def keyword_search(self, query: str, k: int) -> list[int]:
        # Quote every term so user input is never parsed as FTS5 syntax; OR for recall.
        terms = ['"%s"' % t.replace('"', '""') for t in query.split()]
        if not terms:
            return []
        rows = self.db.execute(
            "SELECT rowid FROM posts_fts WHERE posts_fts MATCH ? ORDER BY bm25(posts_fts) LIMIT ?",
            (" OR ".join(terms), k),
        )
        return [r[0] for r in rows]

    def embeddings(self) -> tuple[list[int], np.ndarray]:
        rows = self.db.execute(
            "SELECT id, embedding FROM posts WHERE embedding IS NOT NULL ORDER BY id"
        ).fetchall()
        if not rows:
            return [], np.zeros((0, 0), dtype=np.float32)
        return [r[0] for r in rows], np.stack([np.frombuffer(r[1], dtype=np.float32) for r in rows])
