from dataclasses import dataclass
from functools import cache
from pathlib import Path

import trafilatura
import yt_dlp
from yt_dlp.utils import DownloadError, download_range_func

from savebench.config import MAX_AUDIO_SECONDS, WHISPER_MODEL
from savebench.urls import detect_platform

AUDIO_DIR = Path("data/audio")
NO_VIDEO = ("Unsupported URL", "No video formats")


@dataclass
class Extracted:
    text: str = ""
    caption: str = ""
    author: str = ""
    kind: str = "video"  # "video" | "page"
    truncated: bool = False
    error: str = ""


def _video_info(url: str) -> dict:
    with yt_dlp.YoutubeDL({"quiet": True, "no_warnings": True}) as ydl:
        return ydl.extract_info(url, download=False)


def _download_audio(url: str, max_seconds: int) -> Path:
    AUDIO_DIR.mkdir(parents=True, exist_ok=True)
    opts = {
        "quiet": True,
        "no_warnings": True,
        "format": "bestaudio/best",
        "outtmpl": str(AUDIO_DIR / "%(id)s.%(ext)s"),
        "download_ranges": download_range_func(None, [(0, max_seconds)]),
    }
    with yt_dlp.YoutubeDL(opts) as ydl:
        return Path(ydl.prepare_filename(ydl.extract_info(url, download=True)))


@cache
def _model():
    from faster_whisper import WhisperModel

    return WhisperModel(WHISPER_MODEL, device="cpu", compute_type="int8")


def _transcribe(path: Path) -> str:
    segments, _ = _model().transcribe(str(path))
    return " ".join(s.text.strip() for s in segments).strip()


def _page_text(url: str) -> str:
    html = trafilatura.fetch_url(url)
    return (trafilatura.extract(html) if html else "") or ""


def _page(url: str) -> Extracted:
    text = _page_text(url)
    return Extracted(text=text, kind="page", error="" if text else "no text found on page")


def _video(url: str, info: dict) -> Extracted:
    caption = (info.get("description") or info.get("title") or "").strip()
    author = info.get("uploader") or info.get("channel") or ""
    truncated = (info.get("duration") or 0) > MAX_AUDIO_SECONDS
    audio = _download_audio(url, MAX_AUDIO_SECONDS)
    try:
        transcript = _transcribe(audio)
    finally:
        audio.unlink(missing_ok=True)
    text = "\n\n".join(p for p in (caption, transcript) if p)
    return Extracted(text, caption, author, "video", truncated)


def extract(url: str) -> Extracted:
    try:
        if detect_platform(url) == "web":
            return _page(url)
        try:
            info = _video_info(url)
        except DownloadError as e:
            if any(m in str(e) for m in NO_VIDEO):
                return _page(url)
            return Extracted(error=str(e))
        return _video(url, info)
    except Exception as e:  # never raise: ingest stores the reason
        return Extracted(error=str(e) or type(e).__name__)
