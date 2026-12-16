package x

import (
	_ "embed"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/web"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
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

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 3 * time.Second, MaxDelay: 8 * time.Second,
		BlockedBy: []string{},
		Names:     []string{"twitter"},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }

const extraRepostedBy = "reposted_by"

type repostedBy struct {
	Handle string `json:"handle"`
}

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
	post.Kind = sources.KindPost
	post.Tags = ytdlp.CapTags(first.Tags)
	post.Sensitive = first.Sensitive()
	post.Author = ytdlp.Author(first.ChannelID, first.Uploader, string(first.UploaderID), first.UploaderURL)

	if base.ExternalID != "" && first.DisplayID != "" && base.ExternalID != string(first.DisplayID) {
		if handle := pathHandle(base.URL); handle != "" {
			ytdlp.SetExtra(&post, extraRepostedBy, repostedBy{Handle: handle})
		}
	}

	return post, nil
}

func pathHandle(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	seg, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	if seg == "i" {
		return ""
	}

	return seg
}
