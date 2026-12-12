from savebench.urls import canonical_url, detect_platform


def test_canonical_instagram_reel_and_post_match():
    assert canonical_url("https://www.instagram.com/reel/ABC123/?igsh=xyz") == "https://instagram.com/p/ABC123"
    assert canonical_url("https://instagram.com/p/ABC123/") == "https://instagram.com/p/ABC123"


def test_canonical_youtube_short_link():
    assert canonical_url("https://youtu.be/dQw4w9WgXcQ?si=abc") == "https://youtube.com/watch?v=dQw4w9WgXcQ"


def test_canonical_x_and_twitter_match():
    assert canonical_url("https://twitter.com/a/status/1?s=20") == "https://x.com/a/status/1"


def test_canonical_web_drops_query_and_fragment():
    assert canonical_url("https://Example.com/post/?utm_source=x#top") == "https://example.com/post"


def test_detect_platform():
    assert detect_platform("https://www.linkedin.com/posts/foo") == "linkedin"
    assert detect_platform("https://m.youtube.com/watch?v=1") == "youtube"
    assert detect_platform("https://blog.example.com/a") == "web"
