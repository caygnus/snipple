def hit_at(ranked: list[str], expected: str, k: int) -> float:
    return float(expected in ranked[:k])


def mrr(ranked: list[str], expected: str) -> float:
    return 1.0 / (ranked.index(expected) + 1) if expected in ranked else 0.0
