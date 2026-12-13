// Package instagram holds Instagram's URL rules.
package instagram

import (
	_ "embed"
	"net/url"
	"slices"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
	"github.com/caygnus/snipple/server/pkg/sources/web"
)

//go:embed icon.svg
var icon []byte

// shareSuffix is the export's share suffix appended to some shortcodes.
const shareSuffix = 28

// Adapter canonicalises Instagram URLs.
type Adapter struct{}

// Info describes the Instagram adapter.
func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "instagram", Name: "Instagram", Icon: icon, HasMedia: true}
}

// Match accepts instagram.com.
func (Adapter) Match(u *url.URL) bool { return sources.Host(u) == "instagram.com" }

// Canonical maps /p, /reel, /reels and /tv to https://instagram.com/p/<code>.
//
//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	seg := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(seg) < 2 || !slices.Contains([]string{"p", "reel", "reels", "tv"}, seg[0]) || seg[1] == "" {
		return "", web.Canonicalize(u), false, nil
	}

	code := seg[1]
	if len(code) > shareSuffix {
		code = code[:len(code)-shareSuffix]
	}

	return code, "https://instagram.com/p/" + code, false, nil
}
