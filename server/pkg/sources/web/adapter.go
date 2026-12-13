package web

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
)

//go:embed icon.svg
var icon []byte

type Adapter struct{}

func (Adapter) Info() sources.Info { return sources.Info{Slug: "web", Name: "Web", Icon: icon} }

func (Adapter) Match(*url.URL) bool { return true }

//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	return "", Canonicalize(u), false, nil
}

func Canonicalize(u *url.URL) string {
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(k, "utm_") {
			q.Del(k)
		}
	}

	for _, k := range []string{"fbclid", "gclid", "igsh", "si", "ref"} {
		q.Del(k)
	}

	host := sources.Host(u)
	if port := u.Port(); port != "" {
		host += ":" + port
	}

	out := "https://" + host + strings.TrimRight(u.EscapedPath(), "/")
	if len(q) > 0 {
		out += "?" + q.Encode() // Encode sorts by key
	}

	return out
}
