package instagram

import (
	"encoding/json"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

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

	url := ""
	if first.Channel != "" {
		url = "https://www.instagram.com/" + first.Channel + "/"
	}

	post.Author = ytdlp.Author(first.UploaderID, first.Uploader, first.Channel, url)

	switch {
	case len(entries) > 1:
		post.Kind, post.Subtype = sources.KindPost, subtypeCarousel
	case len(post.Media) == 1:
		post.Kind = post.Media[0].Kind
	}

	return post, nil
}
