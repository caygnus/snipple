package reddit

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
	return sources.Info{Slug: "reddit", Name: "Reddit", Icon: icon, HasMedia: true}
}

func (Adapter) Match(u *url.URL) bool {
	switch sources.Host(u) {
	case "reddit.com", "old.reddit.com", "redd.it":
		return true
	}

	return false
}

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

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 3 * time.Second, MaxDelay: 8 * time.Second,
		BlockedBy: []string{},
		Names:     []string{"reddit"},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }

const (
	commentPrefix = "t1_"
	subtypeVideo  = "video"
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
	post := sources.PostRef{
		URL:         first.WebpageURL,
		Kind:        sources.KindPost,
		Subtype:     subtypeVideo,
		Title:       first.AltTitle,
		Text:        first.Description,
		Author:      ytdlp.Author("", "", first.Uploader, ""),
		Community:   string(first.ChannelID),
		PublishedAt: first.PublishedAt(),
		Sensitive:   first.Sensitive(),
		Media:       ytdlp.Media(entries),
	}

	if post.Title == "" {
		post.Title = first.Title
	}

	if strings.HasPrefix(base.ExternalID, commentPrefix) {
		base.InReplyTo = &post

		return base, nil
	}

	base.Kind, base.Subtype, base.Title, base.Text = post.Kind, post.Subtype, post.Title, post.Text
	base.Author, base.Community, base.Sensitive = post.Author, post.Community, post.Sensitive
	base.Media = post.Media

	if post.PublishedAt != nil {
		base.PublishedAt = post.PublishedAt
	}

	return base, nil
}
