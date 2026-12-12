from pathlib import Path
from types import SimpleNamespace

import pytest
from yt_dlp.utils import DownloadError

from savebench import extract as ex
from savebench.config import MAX_AUDIO_SECONDS

IG = "https://www.instagram.com/reel/abc/"
WEB = "https://example.com/post"
FMT = [{"format_id": "a"}]


def _video(monkeypatch, info, transcript="spoken words", calls=None):
    def download(ydl, info):
        if calls is not None:
            calls.append(info)
        return Path("fake.m4a")

    monkeypatch.setattr(ex, "_video_info", lambda ydl, url: {"formats": FMT, **info})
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
    def boom(ydl, url):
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
    assert calls[0]["duration"] == 3600 and r.truncated is True


def test_transcription_stops_at_cap(monkeypatch):
    seen = []

    def segments():
        for start in (0, MAX_AUDIO_SECONDS - 5, MAX_AUDIO_SECONDS, 3000):
            seen.append(start)
            yield SimpleNamespace(start=start, text=f" s{start} ")

    model = SimpleNamespace(transcribe=lambda path: (segments(), None))
    monkeypatch.setattr(ex, "_model", lambda: model)
    assert ex._transcribe(Path("a.m4a")) == f"s0 s{MAX_AUDIO_SECONDS - 5}"
    assert 3000 not in seen  # generator not drained past the cap


class FakeYDL:
    opts = []

    def __init__(self, opts):
        FakeYDL.opts.append(opts)

    def __enter__(self):
        return self

    def __exit__(self, *a):
        pass

    def extract_info(self, url, download):
        assert download is False
        return {"id": "x", "formats": FMT}

    def process_ie_result(self, info, download):
        assert download is True
        return info

    def prepare_filename(self, info):
        return "data/audio/x.m4a"


def test_ytdlp_one_instance_native_downloader_with_timeout(monkeypatch, tmp_path):
    FakeYDL.opts = []
    monkeypatch.setattr(ex.yt_dlp, "YoutubeDL", FakeYDL)
    monkeypatch.setattr(ex, "AUDIO_DIR", tmp_path)
    monkeypatch.setattr(ex, "_transcribe", lambda p: "words")
    r = ex.extract(IG)
    assert r.error == "" and r.text == "words"
    (o,) = FakeYDL.opts  # metadata and download share one instance
    assert o["socket_timeout"] == 30 and o["ignore_no_formats_error"] is True
    assert "download_ranges" not in o and "external_downloader" not in o


@pytest.mark.parametrize("url", ["https://x.com/a/status/1", "https://www.instagram.com/p/abc/"])
def test_no_video_post_is_caption_only(monkeypatch, url):
    # "No video could be found in this tweet" / "There is no video in this post" become no formats
    monkeypatch.setattr(ex, "_video_info", lambda ydl, u: {"formats": [], "description": "just text", "uploader": "al"})
    monkeypatch.setattr(ex, "_download_audio", lambda ydl, info: 1 / 0)
    r = ex.extract(url)
    assert (r.text, r.caption, r.author, r.kind, r.error) == ("just text", "just text", "al", "page", "")


def test_youtube_without_formats_is_an_error(monkeypatch):
    monkeypatch.setattr(ex, "_video_info", lambda ydl, u: {"formats": [], "title": "t"})
    r = ex.extract("https://youtu.be/abc")
    assert r.error == "no video formats found" and r.caption == "t"


@pytest.mark.parametrize("url,msg", [
    ("https://www.linkedin.com/posts/al_activity-1", "ERROR: [LinkedIn] 1: Unable to extract video"),
    ("https://x.com/a/status/1", "ERROR: [twitter] 1: No video could be found in this tweet"),
])
def test_linkedin_and_x_errors_try_page_text(monkeypatch, url, msg):
    def boom(ydl, u):
        raise DownloadError(msg)

    monkeypatch.setattr(ex, "_video_info", boom)
    monkeypatch.setattr(ex, "_page_text", lambda u: "post text")
    r = ex.extract(url)
    assert (r.text, r.kind, r.error) == ("post text", "page", "")
    monkeypatch.setattr(ex, "_page_text", lambda u: "")
    assert ex.extract(url).error == msg


def test_instagram_error_does_not_try_page(monkeypatch):
    def boom(ydl, u):
        raise DownloadError("login required")

    monkeypatch.setattr(ex, "_video_info", boom)
    monkeypatch.setattr(ex, "_page_text", lambda u: 1 / 0)
    assert ex.extract(IG).error == "login required"


def test_page_falls_back_to_trafilatura(monkeypatch):
    def nope(ydl, url):
        raise DownloadError("Unsupported URL: " + url)

    monkeypatch.setattr(ex, "_video_info", nope)
    monkeypatch.setattr(ex, "_page_text", lambda url: "article body")
    r = ex.extract(IG)
    assert r.kind == "page" and r.text == "article body" and r.error == ""


def test_web_url_skips_ytdlp(monkeypatch):
    monkeypatch.setattr(ex, "_video_info", lambda ydl, url: 1 / 0)
    monkeypatch.setattr(ex, "_page_text", lambda url: "")
    r = ex.extract(WEB)
    assert r.kind == "page" and r.error == "no text found on page"


@pytest.mark.network
def test_real_public_youtube():
    # "Me at the zoo", 19 seconds
    r = ex.extract("https://www.youtube.com/watch?v=jNQXAC9IVRw")
    assert r.error == "" and r.text.strip()
