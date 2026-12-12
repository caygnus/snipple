from urllib.parse import parse_qs, urlsplit

_PLATFORMS = {
    "instagram.com": "instagram",
    "linkedin.com": "linkedin",
    "x.com": "x",
    "twitter.com": "x",
    "youtube.com": "youtube",
    "youtu.be": "youtube",
}


def _host(parts) -> str:
    host = (parts.hostname or "").lower()
    for prefix in ("www.", "m."):
        host = host.removeprefix(prefix)
    return host


def detect_platform(url: str) -> str:
    return _PLATFORMS.get(_host(urlsplit(url)), "web")


def canonical_url(url: str) -> str:
    parts = urlsplit(url)
    host = _host(parts)
    path = parts.path.rstrip("/")
    if host == "youtu.be":
        return f"https://youtube.com/watch?v={path.lstrip('/')}"
    if host == "youtube.com":
        v = parse_qs(parts.query).get("v", [""])[0]
        return f"https://youtube.com{path}" + (f"?v={v}" if v else "")
    if host == "twitter.com":
        host = "x.com"
    if host == "instagram.com":
        path = path.replace("/reels/", "/p/", 1).replace("/reel/", "/p/", 1)
    return f"https://{host}{path}"
