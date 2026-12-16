package tiktok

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

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 3 * time.Second, MaxDelay: 8 * time.Second,
		BlockedBy: []string{},
		Names:     []string{"tiktok.*", `vm\.tiktok`},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }

const (
	extraMusic       = "music"
	subtypeSlideshow = "slideshow"
)

type music struct {
	Track   string   `json:"track,omitempty"`
	Artists []string `json:"artists,omitempty"`
	Album   string   `json:"album,omitempty"`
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
	post.Tags = ytdlp.Hashtags(first.Description)
	post.Author = ytdlp.Author(first.UploaderID, first.Channel, first.Uploader, first.UploaderURL)

	if m := (music{Track: first.Track, Artists: first.Artists, Album: first.Album}); m.Track != "" || len(m.Artists) > 0 || m.Album != "" {
		ytdlp.SetExtra(&post, extraMusic, m)
	}

	if first.HasVideo() {
		post.Kind = sources.KindVideo

		return post, nil
	}

	post.Kind, post.Subtype, post.Media = sources.KindImage, subtypeSlideshow, nil

	return post, nil
}
