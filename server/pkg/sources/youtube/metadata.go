package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/httpmeta"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

const (
	maxIDsPerCall = 50
	reasonQuota   = "quotaExceeded"
	channelURL    = "https://www.youtube.com/channel/"
)

//nolint:gochecknoglobals // tests point it at httptest
var apiBase = "https://www.googleapis.com/youtube/v3/videos"

type video struct {
	ID      string `json:"id"`
	Snippet struct {
		PublishedAt          time.Time `json:"publishedAt"`
		ChannelID            string    `json:"channelId"`
		ChannelTitle         string    `json:"channelTitle"`
		Title                string    `json:"title"`
		Description          string    `json:"description"`
		Tags                 []string  `json:"tags"`
		DefaultLanguage      string    `json:"defaultLanguage"`
		DefaultAudioLanguage string    `json:"defaultAudioLanguage"`
	} `json:"snippet"`
}

type videoList struct {
	Items []video `json:"items"`
	Error struct {
		Errors []apiReason `json:"errors"`
	} `json:"error"`
}

type apiReason struct {
	Reason string `json:"reason"`
}

func (a Adapter) Lookup(ctx context.Context, hc *http.Client, posts []sources.SavedPost) ([]sources.SavedPost, error) {
	if a.APIKey == "" {
		return nil, sources.ErrNoMetadata
	}

	hc = httpmeta.SameHost(hc)
	byID := map[string]video{}

	for _, ids := range lo.Chunk(lo.Compact(lo.Map(posts, func(p sources.SavedPost, _ int) string { return p.ExternalID })), maxIDsPerCall) {
		items, err := a.videos(ctx, hc, ids)
		if err != nil {
			return nil, err
		}

		for i := range items {
			byID[items[i].ID] = items[i]
		}
	}

	var out []sources.SavedPost

	for i := range posts {
		if v, ok := byID[posts[i].ExternalID]; ok {
			out = append(out, enrich(posts[i], v))
		}
	}

	return out, nil
}

func (a Adapter) videos(ctx context.Context, hc *http.Client, ids []string) ([]video, error) {
	q := url.Values{"part": {"snippet"}, "id": {strings.Join(ids, ",")}, "key": {a.APIKey}}

	resp, err := httpmeta.Get(ctx, hc, apiBase+"?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("youtube lookup: %w", err)
	}

	var list videoList
	if err := json.Unmarshal(resp.Body, &list); err != nil && resp.Status == http.StatusOK {
		return nil, fmt.Errorf("youtube lookup: %w", err)
	}

	switch {
	case resp.Status == http.StatusOK:
		return list.Items, nil
	case resp.Status == http.StatusForbidden && lo.ContainsBy(list.Error.Errors, func(e apiReason) bool { return e.Reason == reasonQuota }):
		return nil, sources.ErrNoMetadata
	}

	return nil, fmt.Errorf("youtube lookup: %w", httpmeta.StatusError(resp.Status))
}

func enrich(p sources.SavedPost, v video) sources.SavedPost {
	s := v.Snippet
	p.Kind, p.Title, p.Text = sources.KindVideo, s.Title, s.Description
	p.Language = lo.CoalesceOrEmpty(s.DefaultAudioLanguage, s.DefaultLanguage)
	p.Tags = ytdlp.CapTags(s.Tags)

	if !s.PublishedAt.IsZero() {
		p.PublishedAt = &s.PublishedAt
	}

	if s.ChannelID != "" {
		p.Author = ytdlp.Author(ytdlp.ID(s.ChannelID), s.ChannelTitle, "", channelURL+s.ChannelID)
	}

	return p
}
