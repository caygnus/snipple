package linkedin_test

import (
	"net/url"
	"testing"

	"github.com/omkar273/snipple/server/pkg/sources/linkedin"
)

func TestAdapter(t *testing.T) {
	tests := []struct {
		raw, id, canonical string
		resolve            bool
	}{
		{"https://www.linkedin.com/feed/update/urn:li:activity:71", "urn:li:activity:71", "https://linkedin.com/feed/update/urn:li:activity:71", false},
		{"https://www.linkedin.com/posts/jane_go-activity-71-AbCd", "urn:li:activity:71", "https://linkedin.com/feed/update/urn:li:activity:71", false},
		{"https://www.linkedin.com/feed/update/urn:li:share:9", "urn:li:share:9", "https://linkedin.com/feed/update/urn:li:share:9", false},
		{"https://www.linkedin.com/in/jane/", "", "https://linkedin.com/in/jane", false},
	}
	var a linkedin.Adapter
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
