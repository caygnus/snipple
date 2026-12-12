"""Append every post saved through the bot to bench/posts.csv, keeping existing ids."""
import argparse
import csv
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))  # so `uv run python bench/export.py` finds savebench

from savebench.config import DB_PATH  # noqa: E402
from savebench.store import Store  # noqa: E402
from savebench.urls import canonical_url, detect_platform  # noqa: E402

FIELDS = ["id", "url", "platform"]


def export(store: Store, posts_path: Path | str) -> int:
    """Add saved posts missing from posts_path; return how many were added."""
    path = Path(posts_path)
    existing = list(csv.DictReader(path.open(newline=""))) if path.exists() else []
    seen = {canonical_url(r["url"]) for r in existing}
    next_n = max((int(r["id"].lstrip("p")) for r in existing if r["id"].lstrip("p").isdigit()), default=0) + 1
    new = []
    for url in store.urls():
        if url not in seen:
            new.append({"id": f"p{next_n:03d}", "url": url, "platform": detect_platform(url)})
            seen.add(url)
            next_n += 1
    with path.open("w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=FIELDS)
        w.writeheader()
        w.writerows(existing + new)
    return len(new)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--db", default=str(DB_PATH))
    ap.add_argument("--out", default="bench/posts.csv")
    args = ap.parse_args()
    if not Path(args.db).exists():
        raise SystemExit(f"No bot database at {args.db}: save some posts first.")
    added = export(Store(args.db), args.out)
    print(f"Added {added} post(s) to {args.out}. Only public posts belong in the published set (see PROTOCOL.md).")


if __name__ == "__main__":
    main()
