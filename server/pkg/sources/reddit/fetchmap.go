package reddit

import (
	"encoding/json"
	"strings"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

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
