package youtube

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/ytdlp"
)

const (
	maxCaptions  = 10
	subtypeShort = "short"
	subtypeLive  = "live"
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

func subtype(e ytdlp.Entry) string {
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
