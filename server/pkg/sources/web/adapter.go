// Package web is the catch-all adapter: any URL no other adapter claims.
package web

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
)

//go:embed icon.svg
var icon []byte

// Adapter canonicalises generic web URLs.
type Adapter struct{}

// Info describes the web adapter.
func (Adapter) Info() sources.Info { return sources.Info{Slug: "web", Name: "Web", Icon: icon} }

// Match accepts every URL; register it last.
func (Adapter) Match(*url.URL) bool { return true }

// Canonical applies the generic rules; it never fails.
//
//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	return "", Canonicalize(u), false, nil
}

// Canonicalize lowercases the host, drops the fragment, tracking params and trailing slash, and sorts the query.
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
