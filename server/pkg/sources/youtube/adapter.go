package youtube

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/web"
)

const slug = "youtube"

//go:embed icon.svg
var icon []byte

type Adapter struct {
	APIKey string
}

func (Adapter) Info() sources.Info {
	return sources.Info{Slug: slug, Name: "YouTube", Icon: icon, HasMedia: true}
}

func (Adapter) Match(u *url.URL) bool {
	switch sources.Host(u) {
	case "youtube.com", "music.youtube.com", "youtu.be":
		return true
	}

	return false
}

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
