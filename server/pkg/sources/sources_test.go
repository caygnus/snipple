package sources_test

import (
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

func newRegistry() *sources.Registry { return builtin.New(sources.Config{}) }

func TestParse(t *testing.T) {
	tests := []struct {
		raw, canonical, platform, id string
		resolve                      bool
	}{
		{"https://www.instagram.com/reel/ABC123/?igsh=xyz", "https://instagram.com/p/ABC123", "instagram", "ABC123", false},
		{"https://instagram.com/p/ABC123/", "https://instagram.com/p/ABC123", "instagram", "ABC123", false},
		{"https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz", "https://instagram.com/p/C1a2B3c4D5e", "instagram", "C1a2B3c4D5e", false},
		{"https://instagram.com/p/C1a2B3c4D5e" + "0123456789012345678901234567", "https://instagram.com/p/C1a2B3c4D5e", "instagram", "C1a2B3c4D5e", false},
		{"https://youtu.be/dQw4w9WgXcQ?si=abc", "https://youtube.com/watch?v=dQw4w9WgXcQ", "youtube", "dQw4w9WgXcQ", false},
		{"https://youtu.be/abc123?si=x", "https://youtube.com/watch?v=abc123", "youtube", "abc123", false},
		{"https://www.youtube.com/shorts/abc123", "https://youtube.com/watch?v=abc123", "youtube", "abc123", false},
		{"https://m.youtube.com/watch?v=1", "https://youtube.com/watch?v=1", "youtube", "1", false},
		{"https://vm.tiktok.com/ZMabc/", "https://vm.tiktok.com/ZMabc", "tiktok", "", true},
		{"https://www.tiktok.com/@u/video/123", "https://tiktok.com/video/123", "tiktok", "123", false},
		{"https://www.tiktok.com/@u/video/7253412088251534594", "https://tiktok.com/video/7253412088251534594", "tiktok", "7253412088251534594", false},
		{"https://twitter.com/a/status/1?s=20", "https://x.com/i/status/1", "x", "1", false},
		{"https://twitter.com/u/status/123?s=20", "https://x.com/i/status/123", "x", "123", false},
		{"https://old.reddit.com/r/golang/comments/abc/title/", "https://reddit.com/comments/abc", "reddit", "t3_abc", false},
		{"https://www.reddit.com/r/golang/comments/abc/title/def/", "https://reddit.com/comments/abc/_/def", "reddit", "t1_def", false},
		{"https://redd.it/abc", "https://reddit.com/comments/abc", "reddit", "t3_abc", false},
		{"https://www.linkedin.com/posts/jane_go-activity-7123456789012345678-AbCd", "https://linkedin.com/feed/update/urn:li:activity:7123456789012345678", "linkedin", "urn:li:activity:7123456789012345678", false},
		{"https://www.linkedin.com/feed/update/urn:li:ugcPost:55", "https://linkedin.com/feed/update/urn:li:ugcPost:55", "linkedin", "urn:li:ugcPost:55", false},
		{"https://www.linkedin.com/posts/foo", "https://linkedin.com/posts/foo", "linkedin", "", false},
		{"https://Example.com/post/?utm_source=x#top", "https://example.com/post", "web", "", false},
		{"https://example.com/a?z=1&b=2&fbclid=q", "https://example.com/a?b=2&z=1", "web", "", false},
		{"https://blog.example.com/a", "https://blog.example.com/a", "web", "", false},
		{"https://instagram.com/tv/ABC123/", "https://instagram.com/p/ABC123", "instagram", "ABC123", false},
		{"https://music.youtube.com/watch?v=abc123&list=x", "https://youtube.com/watch?v=abc123", "youtube", "abc123", false},
		{"https://www.youtube.com/live/abc123?feature=share", "https://youtube.com/watch?v=abc123", "youtube", "abc123", false},
		{"https://www.youtube.com/embed/abc123", "https://youtube.com/watch?v=abc123", "youtube", "abc123", false},
		{"https://vt.tiktok.com/ZSabc/", "https://vt.tiktok.com/ZSabc", "tiktok", "", true},
		{"https://x.com/u/status/123/photo/1", "https://x.com/i/status/123", "x", "123", false},
		{"https://www.linkedin.com/feed/update/urn:li:share:9", "https://linkedin.com/feed/update/urn:li:share:9", "linkedin", "urn:li:share:9", false},
		{"https://www.linkedin.com/in/jane/", "https://linkedin.com/in/jane", "linkedin", "", false},
		{"https://www.example.com:8080/a/?z=1&a=2&igsh=q", "https://example.com:8080/a?a=2&z=1", "web", "", false},
	}
	r := newRegistry()
	for _, tc := range tests {
		got, err := r.Parse(tc.raw)
		if err != nil {
			t.Errorf("%s: %v", tc.raw, err)

			continue
		}
		if got.Original != tc.raw || got.Canonical != tc.canonical || got.Platform != tc.platform ||
			got.ExternalID != tc.id || got.NeedsResolve != tc.resolve {
			t.Errorf("%s: got %+v", tc.raw, got)
		}
	}
}

func TestParseRejects(t *testing.T) {
	long := "https://example.com/" + string(make([]byte, 2049))
	for _, raw := range []string{
		"http://127.0.0.1/x", "file:///etc/passwd", "javascript:alert(1)", "http://localhost:8080",
		"http://[::1]/x", "https:///nohost", "ftp://example.com/a", "", long,
	} {
		if _, err := newRegistry().Parse(raw); err == nil {
			t.Errorf("%q: want error", raw)
		}
	}
}

func TestNormalizeUnknownSlug(t *testing.T) {
	r := newRegistry()
	p, ref, err := sources.Normalize(sources.SavedPost{URL: "https://forum.example/t/1#x", Platform: "my-forum"}, r)
	if err != nil || p.Platform != "my-forum" || ref.Canonical != "https://forum.example/t/1" {
		t.Fatalf("got %+v %+v %v", p, ref, err)
	}
	if _, _, err = sources.Normalize(sources.SavedPost{URL: "https://forum.example/t/1", Platform: "Bad Slug"}, r); err == nil {
		t.Fatal("bad slug accepted")
	}
	p, _, err = sources.Normalize(sources.SavedPost{URL: "https://youtu.be/abc"}, r)
	if err != nil || p.Platform != "youtube" || p.ExternalID != "abc" {
		t.Fatalf("got %+v %v", p, err)
	}
}
