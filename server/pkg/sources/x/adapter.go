package x

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/web"
)

//go:embed icon.svg
var icon []byte

type Adapter struct{}

func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "x", Name: "X", Icon: icon, HasMedia: true}
}

func (Adapter) Match(u *url.URL) bool {
	h := sources.Host(u)

	return h == "x.com" || h == "twitter.com"
}

//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	_, rest, ok := strings.Cut(u.Path, "/status/")
	id, _, _ := strings.Cut(rest, "/")

	if !ok || id == "" {
		return "", web.Canonicalize(u), false, nil
	}

	return id, "https://x.com/i/status/" + id, false, nil
}
