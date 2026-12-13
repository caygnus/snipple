// Package reddit holds Reddit's URL rules.
package reddit

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/caygnus/snipple/server/pkg/sources"
	"github.com/caygnus/snipple/server/pkg/sources/web"
)

//go:embed icon.svg
var icon []byte

// Adapter canonicalises Reddit URLs.
type Adapter struct{}

// Info describes the Reddit adapter.
func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "reddit", Name: "Reddit", Icon: icon, HasMedia: true}
}

// Match accepts reddit.com, old.reddit.com and redd.it.
func (Adapter) Match(u *url.URL) bool {
	switch sources.Host(u) {
	case "reddit.com", "old.reddit.com", "redd.it":
		return true
	}

	return false
}

// Canonical gives t3_<id> for posts and t1_<cid> for comment permalinks.
//
//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	seg := strings.Split(strings.Trim(u.Path, "/"), "/")

	var post, comment string

	switch {
	case sources.Host(u) == "redd.it":
		post = seg[0]
	case len(seg) >= 4 && seg[0] == "r" && seg[2] == "comments":
		post = seg[3]
		if len(seg) >= 6 {
			comment = seg[5]
		}
	}

	switch {
	case post == "":
		return "", web.Canonicalize(u), false, nil
	case comment != "":
		return "t1_" + comment, "https://reddit.com/comments/" + post + "/_/" + comment, false, nil
	}

	return "t3_" + post, "https://reddit.com/comments/" + post, false, nil
}
