from dataclasses import dataclass
from functools import cache
from itertools import takewhile
from pathlib import Path

import trafilatura
import yt_dlp
from yt_dlp.utils import DownloadError

from savebench.config import MAX_AUDIO_SECONDS, WHISPER_MODEL
from savebench.urls import detect_platform

AUDIO_DIR = Path("data/audio")
PAGE_FALLBACK = ("linkedin", "x")  # text posts: yt-dlp finds no video, the page itself has the text


@dataclass
class Extracted:
    text: str = ""
    caption: str = ""
    author: str = ""
    kind: str = "video"  # "video" | "page"
    truncated: bool = False
    error: str = ""


def _ydl() -> yt_dlp.YoutubeDL:
    # One instance for metadata and download: a second instance lacks the extraction cookies and gets 403.
    # ignore_no_formats_error: image and text posts come back with no formats instead of raising.
    return yt_dlp.YoutubeDL({
        "quiet": True, "no_warnings": True, "noprogress": True, "socket_timeout": 30,
        "ignore_no_formats_error": True, "format": "bestaudio/best",
        "outtmpl": str(AUDIO_DIR / "%(id)s.%(ext)s"),
    })


def _video_info(ydl: yt_dlp.YoutubeDL, url: str) -> dict:
    return ydl.extract_info(url, download=False)


def _download_audio(ydl: yt_dlp.YoutubeDL, info: dict) -> Path:
    AUDIO_DIR.mkdir(parents=True, exist_ok=True)
    return Path(ydl.prepare_filename(ydl.process_ie_result(info, download=True)))  # no second metadata fetch


@cache
def _model():
    from faster_whisper import WhisperModel

    return WhisperModel(WHISPER_MODEL, device="cpu", compute_type="int8")


def _transcribe(path: Path) -> str:
    segments, _ = _model().transcribe(str(path))
    # segments is lazy: stopping here stops decoding past the cap
    kept = takewhile(lambda s: s.start < MAX_AUDIO_SECONDS, segments)
    return " ".join(s.text.strip() for s in kept).strip()


def _page_text(url: str) -> str:
    html = trafilatura.fetch_url(url)
    return (trafilatura.extract(html) if html else "") or ""


def _page(url: str) -> Extracted:
    text = _page_text(url)
    return Extracted(text=text, kind="page", error="" if text else "no text found on page")


def _video(ydl: yt_dlp.YoutubeDL, info: dict, platform: str) -> Extracted:
    caption = (info.get("description") or info.get("title") or "").strip()
    author = info.get("uploader") or info.get("channel") or ""
    if not info.get("formats"):
        if platform == "youtube":  # a YouTube video always has formats; none means extraction broke
            return Extracted(caption=caption, author=author, error="no video formats found")
        return Extracted(caption, caption, author, "page")  # text tweet, image post: caption only
    truncated = (info.get("duration") or 0) > MAX_AUDIO_SECONDS
    audio = _download_audio(ydl, info)
    try:
        transcript = _transcribe(audio)
    finally:
        audio.unlink(missing_ok=True)
    text = "\n\n".join(p for p in (caption, transcript) if p)
    return Extracted(text, caption, author, "video", truncated)


def extract(url: str) -> Extracted:
    try:
        platform = detect_platform(url)
        if platform == "web":
            return _page(url)
        with _ydl() as ydl:
            try:
                info = _video_info(ydl, url)
            except DownloadError as e:
                if platform in PAGE_FALLBACK or "Unsupported URL" in str(e):
                    text = _page_text(url)
                    if text:
                        return Extracted(text=text, kind="page")
                return Extracted(error=str(e))
            return _video(ydl, info, platform)
    except Exception as e:  # never raise: ingest stores the reason
        return Extracted(error=str(e) or type(e).__name__)
