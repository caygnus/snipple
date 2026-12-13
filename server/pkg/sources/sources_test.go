//nolint:goconst // table rows repeat literals on purpose
package sources_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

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

func TestRegistryAllHasIcons(t *testing.T) {
	infos := newRegistry().All()
	if len(infos) != 7 {
		t.Fatalf("want 7 adapters, got %d", len(infos))
	}
	for _, i := range infos {
		if len(i.Icon) == 0 || i.Name == "" {
			t.Errorf("%s: missing icon or name", i.Slug)
		}
		if i.HasMedia == (i.Slug == "web" || i.Slug == "linkedin") {
			t.Errorf("%s: wrong HasMedia", i.Slug)
		}
	}
}

func TestSavedPostJSONNames(t *testing.T) {
	b, err := json.Marshal(sources.SavedPost{URL: "https://example.com/a"})
	if err != nil {
		t.Fatal(err)
	}

	if string(b) != `{"url":"https://example.com/a"}` {
		t.Fatalf("got %s", b)
	}
	now := time.Now()
	ref := sources.PostRef{
		URL: "u", Platform: "p", ExternalID: "e", Kind: "k", Subtype: "s", Title: "t", Text: "x",
		TextPartial: true, Summary: "s", Language: "en", Tags: []string{"a"}, Author: &sources.Author{ID: "i"},
		Community: "c", SiteName: "n", PublishedAt: &now, EditedAt: &now, Sensitive: true,
		Media: []sources.MediaHint{{Kind: "video", URL: "u"}}, Transcript: "t",
		Captions: []sources.CaptionTrack{{URL: "u"}}, Card: &sources.LinkCard{URL: "u"}, Extra: map[string]any{"a": 1},
	}
	post := sources.SavedPost{
		URL: "u", Platform: "p", ExternalID: "e", Kind: "k", Subtype: "s", Title: "t", Text: "x",
		TextPartial: true, Summary: "s", Language: "en", Tags: []string{"a"}, Author: &sources.Author{ID: "i"},
		Community: "c", SiteName: "n", PublishedAt: &now, EditedAt: &now, SavedAt: &now, Sensitive: true, Note: "n",
		Collections: []string{"c"}, Media: ref.Media, Transcript: "t", Captions: ref.Captions, Card: ref.Card,
		Quote: &ref, InReplyTo: &ref, Extra: ref.Extra,
	}
	want := []string{
		"author", "captions", "card", "collections", "community", "edited_at", "external_id", "extra",
		"in_reply_to", "kind", "language", "media", "note", "platform", "published_at", "quote", "saved_at",
		"sensitive", "site_name", "subtype", "summary", "tags", "text", "text_partial", "title", "transcript", "url",
	}
	if got := keys(t, post); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	refWant := slices.DeleteFunc(slices.Clone(want), func(k string) bool {
		return slices.Contains([]string{"collections", "in_reply_to", "note", "quote", "saved_at"}, k)
	})
	if got := keys(t, ref); !slices.Equal(got, refWant) {
		t.Fatalf("ref got %v", got)
	}
}

func keys(t *testing.T, v any) []string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}

	return slices.Sorted(maps.Keys(m))
}
