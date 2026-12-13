package tiktok

import (
	"encoding/json"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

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
