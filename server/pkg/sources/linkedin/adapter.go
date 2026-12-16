package linkedin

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
	return sources.Info{Slug: "linkedin", Name: "LinkedIn", Icon: icon}
}

func (Adapter) Match(u *url.URL) bool { return sources.Host(u) == "linkedin.com" }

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

func isPostURN(urn string) bool {
	for _, kind := range []string{"activity", "ugcPost", "share"} {
		if n, ok := strings.CutPrefix(urn, "urn:li:"+kind+":"); ok && n != "" {
			return strings.Trim(n, "0123456789") == ""
		}
	}

	return false
}
