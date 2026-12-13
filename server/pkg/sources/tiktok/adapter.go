package tiktok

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
	return sources.Info{Slug: "tiktok", Name: "TikTok", Icon: icon, HasMedia: true}
}

func (Adapter) Match(u *url.URL) bool {
	switch sources.Host(u) {
	case "tiktok.com", "vm.tiktok.com", "vt.tiktok.com", "tiktokv.com":
		return true
	}

	return false
}

//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	host := sources.Host(u)
	if host == "vm.tiktok.com" || host == "vt.tiktok.com" {
		return "", web.Canonicalize(u), true, nil
	}

	_, rest, ok := strings.Cut(u.Path, "/video/")
	id, _, _ := strings.Cut(rest, "/")

	if !ok || id == "" {
		return "", web.Canonicalize(u), false, nil
	}

	return id, "https://tiktok.com/video/" + id, false, nil
}
