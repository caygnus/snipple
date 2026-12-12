from pathlib import Path

import pytest
from yt_dlp.utils import DownloadError

from savebench import extract as ex
from savebench.config import MAX_AUDIO_SECONDS

IG = "https://www.instagram.com/reel/abc/"
WEB = "https://example.com/post"


def _video(monkeypatch, info, transcript="spoken words", calls=None):
    def download(url, max_seconds):
        if calls is not None:
            calls.append(max_seconds)
        return Path("fake.m4a")

    monkeypatch.setattr(ex, "_video_info", lambda url: info)
    monkeypatch.setattr(ex, "_download_audio", download)
    monkeypatch.setattr(ex, "_transcribe", lambda path: transcript)


def test_video_post_returns_caption_plus_transcript(monkeypatch):
    _video(monkeypatch, {"description": "my caption", "uploader": "alice", "duration": 30})
    r = ex.extract(IG)
    assert r.error == "" and r.kind == "video" and not r.truncated
    assert r.caption == "my caption" and r.author == "alice"
    assert r.text == "my caption\n\nspoken words"


def test_caption_and_author_fallbacks(monkeypatch):
    _video(monkeypatch, {"title": "a title", "channel": "chan", "duration": 5}, transcript="")
    r = ex.extract(IG)
    assert (r.caption, r.author, r.text, r.error) == ("a title", "chan", "a title", "")


def test_private_post_returns_error_not_exception(monkeypatch):
    def boom(url):
        raise DownloadError("login required")

    monkeypatch.setattr(ex, "_video_info", boom)
    r = ex.extract(IG)
    assert "login required" in r.error and r.text == ""


def test_unexpected_exception_becomes_error(monkeypatch):
    _video(monkeypatch, {"duration": 5})
    monkeypatch.setattr(ex, "_transcribe", lambda p: 1 / 0)
    assert "division" in ex.extract(IG).error


def test_long_audio_is_truncated(monkeypatch):
    calls = []
    _video(monkeypatch, {"description": "c", "duration": 3600}, calls=calls)
    r = ex.extract(IG)
    assert calls == [MAX_AUDIO_SECONDS] and r.truncated is True


def test_page_falls_back_to_trafilatura(monkeypatch):
    def nope(url):
        raise DownloadError("Unsupported URL: " + url)

    monkeypatch.setattr(ex, "_video_info", nope)
    monkeypatch.setattr(ex, "_page_text", lambda url: "article body")
    r = ex.extract(IG)
    assert r.kind == "page" and r.text == "article body" and r.error == ""


def test_web_url_skips_ytdlp(monkeypatch):
    monkeypatch.setattr(ex, "_video_info", lambda url: 1 / 0)
    monkeypatch.setattr(ex, "_page_text", lambda url: "")
    r = ex.extract(WEB)
    assert r.kind == "page" and r.error == "no text found on page"


@pytest.mark.network
def test_real_public_youtube():
    # "Me at the zoo", 19 seconds
    r = ex.extract("https://www.youtube.com/watch?v=jNQXAC9IVRw")
    assert r.error == "" and r.text.strip()
