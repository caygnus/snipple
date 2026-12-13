package reddit_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/reddit"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://old.reddit.com/r/golang/comments/abc/title/", "t3_abc", "https://reddit.com/comments/abc", false},
		{"https://reddit.com/r/golang/comments/abc/title/def/", "t1_def", "https://reddit.com/comments/abc/_/def", false},
		{"https://redd.it/abc", "t3_abc", "https://reddit.com/comments/abc", false},
	}
	var a reddit.Adapter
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
