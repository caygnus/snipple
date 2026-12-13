// Package linkedin holds LinkedIn's URL rules.
package linkedin

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
	"github.com/caygnus/snipple/server/pkg/sources/web"
)

//go:embed icon.svg
var icon []byte

// Adapter canonicalises LinkedIn URLs; it is text-first, so HasMedia is false.
type Adapter struct{}

// Info describes the LinkedIn adapter.
func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "linkedin", Name: "LinkedIn", Icon: icon}
}

// Match accepts linkedin.com.
func (Adapter) Match(u *url.URL) bool { return sources.Host(u) == "linkedin.com" }

// Canonical maps activity, ugcPost and share URNs to /feed/update/<urn>; other URLs use web rules.
//
//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	urn := ""

	if rest, ok := strings.CutPrefix(u.Path, "/feed/update/"); ok {
		urn, _, _ = strings.Cut(rest, "/")
	} else if _, rest, ok := strings.Cut(u.Path, "-activity-"); ok && strings.HasPrefix(u.Path, "/posts/") {
		n, _, _ := strings.Cut(rest, "-")
		urn = "urn:li:activity:" + n
	}

	if !isPostURN(urn) {
		return "", web.Canonicalize(u), false, nil
	}

	return urn, "https://linkedin.com/feed/update/" + urn, false, nil
}

// isPostURN accepts urn:li:(activity|ugcPost|share):<digits>.
func isPostURN(urn string) bool {
	for _, kind := range []string{"activity", "ugcPost", "share"} {
		if n, ok := strings.CutPrefix(urn, "urn:li:"+kind+":"); ok && n != "" {
			return strings.Trim(n, "0123456789") == ""
		}
	}

	return false
}
