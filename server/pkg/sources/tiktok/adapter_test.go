package tiktok_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/tiktok"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://www.tiktok.com/@u/video/123?lang=en", "123", "https://tiktok.com/video/123", false},
		{"https://vt.tiktok.com/ZSabc/", "", "https://vt.tiktok.com/ZSabc", true},
	}
	var a tiktok.Adapter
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
