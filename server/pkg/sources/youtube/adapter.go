package youtube

import (
	_ "embed"
	"encoding/json"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/web"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

const slug = "youtube"

//go:embed icon.svg
var icon []byte

type Adapter struct {
	APIKey string
}

func (Adapter) Info() sources.Info {
	return sources.Info{Slug: slug, Name: "YouTube", Icon: icon, HasMedia: true}
}

func (Adapter) Match(u *url.URL) bool {
	switch sources.Host(u) {
	case "youtube.com", "music.youtube.com", "youtu.be":
		return true
	}

	return false
}

//nolint:revive,gocritic // result names would trip nonamedreturns; the order is fixed by Adapter.Canonical
func (Adapter) Canonical(u *url.URL) (string, string, bool, error) {
	id := u.Query().Get("v")
	if sources.Host(u) == "youtu.be" {
		id = strings.Trim(u.Path, "/")
	}

	for _, p := range []string{"/shorts/", "/live/", "/embed/"} {
		if rest, ok := strings.CutPrefix(u.Path, p); ok {
			id, _, _ = strings.Cut(rest, "/")
		}
	}

	if id == "" {
		return "", web.Canonicalize(u), false, nil
	}

	return id, "https://youtube.com/watch?v=" + id, false, nil
}

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 3 * time.Second, MaxDelay: 8 * time.Second,
		BlockedBy: []string{"Sign in to confirm you"},
		Names:     []string{slug},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }

const (
	maxCaptions                  = 10
	subtypeShort sources.Subtype = "short"
	subtypeLive  sources.Subtype = "live"
)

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
	post.Kind, post.Subtype = sources.KindVideo, subtype(first)
	post.Title = first.Title
	post.Tags = ytdlp.CapTags(first.Tags)
	post.Sensitive = first.Sensitive()
	post.Author = ytdlp.Author(first.ChannelID, first.Channel, string(first.UploaderID), first.UploaderURL)

	if o, ok := origCaption(first); ok {
		post.Language = o.Language
		post.Captions = captions(first, o.Language)
	} else {
		post.Captions = captions(first, "")
	}

	return post, nil
}

func subtype(e ytdlp.Entry) sources.Subtype {
	switch {
	case e.IsShort():
		return subtypeShort
	case e.MediaType == "livestream", slices.Contains([]string{"is_live", "is_upcoming", "was_live", "post_live"}, e.LiveStatus):
		return subtypeLive
	}

	return ""
}

func origCaption(e ytdlp.Entry) (sources.CaptionTrack, bool) {
	for _, key := range slices.Sorted(maps.Keys(e.AutomaticCaptions)) {
		lang, ok := ytdlp.TrimOrig(key)
		if !ok {
			continue
		}

		if u, ok := ytdlp.VTT(e.AutomaticCaptions[key]); ok {
			return sources.CaptionTrack{URL: u, Language: lang, Auto: true}, true
		}
	}

	return sources.CaptionTrack{}, false
}

func captions(e ytdlp.Entry, orig string) []sources.CaptionTrack {
	var tracks []sources.CaptionTrack

	if o, ok := origCaption(e); ok {
		tracks = append(tracks, o)
	}

	langs := slices.SortedFunc(maps.Keys(e.Subtitles), func(a, b string) int {
		switch {
		case a == orig && b != orig:
			return -1
		case b == orig && a != orig:
			return 1
		}

		return strings.Compare(a, b)
	})

	for _, lang := range langs {
		if u, ok := ytdlp.VTT(e.Subtitles[lang]); ok {
			tracks = append(tracks, sources.CaptionTrack{URL: u, Language: lang})
		}
	}

	return tracks[:min(len(tracks), maxCaptions)]
}
