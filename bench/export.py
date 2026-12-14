"""Append every post saved to the bench account to bench/posts.csv, keeping existing ids."""
import argparse
import csv
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))  # so `uv run python bench/export.py` finds `bench`

from bench.client import Client, client_from_env  # noqa: E402

FIELDS = ["id", "url", "platform"]


def export(client: Client, posts_path: Path | str) -> int:
    """Add saved items missing from posts_path; return how many were added."""
    path = Path(posts_path)
    existing = list(csv.DictReader(path.open(newline=""))) if path.exists() else []
    seen = {r["url"].rstrip("/") for r in existing}
    next_n = max((int(r["id"].lstrip("p")) for r in existing if r["id"].lstrip("p").isdigit()), default=0) + 1
    new = []
    for item in sorted(client.items(), key=lambda i: i["saved_at"]):
        if item["url"].rstrip("/") not in seen:
            new.append({"id": f"p{next_n:03d}", "url": item["url"], "platform": item["platform"]})
            seen.add(item["url"].rstrip("/"))
            next_n += 1
    with path.open("w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=FIELDS)
        w.writeheader()
        w.writerows(existing + new)
    return len(new)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--out", default="bench/posts.csv")
    args = ap.parse_args()
    added = export(client_from_env(), args.out)
    print(f"Added {added} post(s) to {args.out}. Only public posts belong in the published set (see PROTOCOL.md).")


if __name__ == "__main__":
    main()
