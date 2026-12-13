// Package youtube holds YouTube's URL rules.
package youtube

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
	"github.com/caygnus/snipple/server/pkg/sources/web"
)

//go:embed icon.svg
var icon []byte

// Adapter canonicalises YouTube URLs.
type Adapter struct {
	// APIKey is for the Data API MetadataSource that Lane 7 adds.
	APIKey string
}

// Info describes the YouTube adapter.
func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "youtube", Name: "YouTube", Icon: icon, HasMedia: true}
}

// Match accepts youtube.com, music.youtube.com and youtu.be.
func (Adapter) Match(u *url.URL) bool {
	switch sources.Host(u) {
	case "youtube.com", "music.youtube.com", "youtu.be":
		return true
	}

	return false
}

// Canonical maps every video form to https://youtube.com/watch?v=<id>.
//
//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	id := u.Query().Get("v")
	if sources.Host(u) == "youtu.be" {
		id = strings.Trim(u.Path, "/")
	}

	for _, p := range []string{"/shorts/", "/live/", "/embed/"} {
		if rest, ok := strings.CutPrefix(u.Path, p); ok {
			id, _, _ = strings.Cut(rest, "/")
		}
	}

	if id == "" {
		return "", web.Canonicalize(u), false, nil
	}

	return id, "https://youtube.com/watch?v=" + id, false, nil
}
