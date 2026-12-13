package x_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/x"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://twitter.com/u/status/123?s=20", "123", "https://x.com/i/status/123", false},
		{"https://x.com/u/status/123/photo/1", "123", "https://x.com/i/status/123", false},
	}
	var a x.Adapter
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
