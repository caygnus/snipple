//nolint:goconst // table rows repeat literals on purpose
package youtube_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/youtube"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://youtu.be/abc123?si=x", "abc123", "https://youtube.com/watch?v=abc123", false},
		{"https://music.youtube.com/watch?v=abc123&list=x", "abc123", "https://youtube.com/watch?v=abc123", false},
		{"https://www.youtube.com/live/abc123?feature=share", "abc123", "https://youtube.com/watch?v=abc123", false},
		{"https://www.youtube.com/embed/abc123", "abc123", "https://youtube.com/watch?v=abc123", false},
	}
	var a youtube.Adapter
	for _, tc := range tests {
		u, _ := url.Parse(tc.raw)
		id, canonical, resolve, err := a.Canonical(u)
		if !a.Match(u) || err != nil || id != tc.id || canonical != tc.canonical || resolve != tc.resolve {
			t.Errorf("%s: got %q %q %v %v", tc.raw, id, canonical, resolve, err)
		}
	}
	if !a.Info().HasMedia != (a.Info().Slug == "web" || a.Info().Slug == "linkedin") || len(a.Info().Icon) == 0 {
		t.Error("bad Info")
	}
}
