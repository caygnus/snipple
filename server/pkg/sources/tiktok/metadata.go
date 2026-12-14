package tiktok

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/httpmeta"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

//nolint:gochecknoglobals // tests point these at httptest and set the pace to zero
var (
	oembedBase = "https://www.tiktok.com/oembed"
	pace       = time.Second
)

func SetOEmbed(base string, gap time.Duration) func() {
	prevBase, prevPace := oembedBase, pace
	oembedBase, pace = base, gap

	return func() { oembedBase, pace = prevBase, prevPace }
}

type oembed struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ThumbnailURL string `json:"thumbnail_url"`
}

func (Adapter) Lookup(ctx context.Context, hc *http.Client, posts []sources.SavedPost) ([]sources.SavedPost, error) {
	hc = httpmeta.SameHost(hc)

	var out []sources.SavedPost

	for i := range posts {
		p := posts[i]

		if i > 0 {
			if err := httpmeta.Pause(ctx, pace); err != nil {
				return nil, fmt.Errorf("tiktok lookup: %w", err)
			}
		}

		resp, err := httpmeta.Get(ctx, hc, oembedBase+"?"+url.Values{"url": {p.URL}}.Encode(), nil)
		if err != nil {
			return nil, fmt.Errorf("tiktok lookup: %w", err)
		}

		switch {
		case resp.Status == http.StatusOK:
		case resp.Status == http.StatusTooManyRequests, resp.Status >= http.StatusInternalServerError:
			return nil, fmt.Errorf("tiktok lookup: %w", httpmeta.StatusError(resp.Status))
		default:
			continue
		}

		var o oembed
		if err := json.Unmarshal(resp.Body, &o); err != nil {
			return nil, fmt.Errorf("tiktok lookup: %w", err)
		}

		if o.Title == "" {
			return nil, sources.ErrNoMetadata
		}

		out = append(out, enrich(p, o))
	}

	return out, nil
}

func enrich(p sources.SavedPost, o oembed) sources.SavedPost {
	p.Kind, p.Text = sources.KindVideo, o.Title
	p.Tags = ytdlp.Hashtags(o.Title)
	p.Author = ytdlp.Author("", o.AuthorName, handle(o.AuthorURL), o.AuthorURL)
	p.Media = []sources.MediaHint{{Kind: "video", URL: p.URL, ThumbnailURL: o.ThumbnailURL}}

	return p
}

func handle(authorURL string) string {
	u, err := url.Parse(authorURL)
	if err != nil {
		return ""
	}

	h, _ := strings.CutPrefix(strings.Trim(u.Path, "/"), "@")

	return h
}
