package instagram

import (
	_ "embed"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/web"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

//go:embed icon.svg
var icon []byte

const shareSuffix = 28

type Adapter struct{}

func (Adapter) Info() sources.Info {
	return sources.Info{Slug: "instagram", Name: "Instagram", Icon: icon, HasMedia: true}
}

func (Adapter) Match(u *url.URL) bool { return sources.Host(u) == "instagram.com" }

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

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 20 * time.Second, MaxDelay: 45 * time.Second,
		BlockedBy: []string{"empty media response", "rate-limit for accessing posts anonymously"},
		Names:     []string{"instagram.*"},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }

const subtypeCarousel = "carousel"

func (Adapter) MapFetch(base sources.SavedPost, raw []json.RawMessage) (sources.SavedPost, error) {
	if len(raw) == 0 {
		return base, nil
	}

	entries, err := ytdlp.Decode(raw)
	if err != nil {
		return base, err
	}

	first := entries[0]
	post := ytdlp.Common(base, entries)
	post.Tags = ytdlp.Hashtags(first.Description)

	link := ""
	if first.Channel != "" {
		link = "https://www.instagram.com/" + first.Channel + "/"
	}

	post.Author = ytdlp.Author(first.UploaderID, first.Uploader, first.Channel, link)

	switch {
	case len(entries) > 1:
		post.Kind, post.Subtype = sources.KindPost, subtypeCarousel
	case len(post.Media) == 1:
		post.Kind = post.Media[0].Kind
	}

	return post, nil
}
