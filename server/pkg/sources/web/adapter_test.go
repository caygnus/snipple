package web_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/web"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://Example.com/post/?utm_source=x&b=1#top", "", "https://example.com/post?b=1", false},
		{"https://www.example.com:8080/a/?z=1&a=2&igsh=q", "", "https://example.com:8080/a?a=2&z=1", false},
	}
	var a web.Adapter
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
