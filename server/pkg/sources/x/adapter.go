// Package x holds X (Twitter) URL rules.
package x

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
	"github.com/caygnus/snipple/server/pkg/sources/web"
)

//go:embed icon.svg
var icon []byte

// Adapter canonicalises X URLs.
type Adapter struct{}

// Info describes the X adapter.
func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "x", Name: "X", Icon: icon, HasMedia: true}
}

// Match accepts x.com and twitter.com.
func (Adapter) Match(u *url.URL) bool {
	h := sources.Host(u)

	return h == "x.com" || h == "twitter.com"
}

// Canonical maps /<user>/status/<id> to https://x.com/i/status/<id>.
//
//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	_, rest, ok := strings.Cut(u.Path, "/status/")
	id, _, _ := strings.Cut(rest, "/")

	if !ok || id == "" {
		return "", web.Canonicalize(u), false, nil
	}

	return id, "https://x.com/i/status/" + id, false, nil
}
