package instagram_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/instagram"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://www.instagram.com/reel/ABC123/?igsh=xyz", "ABC123", "https://instagram.com/p/ABC123", false},
		{"https://instagram.com/tv/ABC123/", "ABC123", "https://instagram.com/p/ABC123", false},
		{"https://instagram.com/p/C1a2B3c4D5e0123456789012345678901234", "C1a2B3c4", "https://instagram.com/p/C1a2B3c4", false},
	}
	var a instagram.Adapter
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
