package ytdlp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	maxMedia   = 20
	maxTags    = 50
	maxTagLen  = 100
	adultAge   = 18
	noCodec    = "none"
	mediaShort = "short"
)

var hashtag = regexp.MustCompile(`#([\p{L}\p{M}\p{N}_]+)`)

type ID string

func (i *ID) UnmarshalJSON(b []byte) error {
	var s string
	if len(b) > 0 && b[0] == '"' {
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
	} else if string(b) != "null" {
		s = string(b)
	}

	*i = ID(s)

	return nil
}

type Track struct {
	Ext string `json:"ext"`
	URL string `json:"url"`
}

type Entry struct {
	ID                ID                 `json:"id"`
	DisplayID         ID                 `json:"display_id"`
	WebpageURL        string             `json:"webpage_url"`
	Title             string             `json:"title"`
	AltTitle          string             `json:"alt_title"`
	Description       string             `json:"description"`
	Uploader          string             `json:"uploader"`
	UploaderID        ID                 `json:"uploader_id"`
	UploaderURL       string             `json:"uploader_url"`
	Channel           string             `json:"channel"`
	ChannelID         ID                 `json:"channel_id"`
	Timestamp         json.Number        `json:"timestamp"`
	Duration          json.Number        `json:"duration"`
	Width             json.Number        `json:"width"`
	Height            json.Number        `json:"height"`
	AgeLimit          json.Number        `json:"age_limit"`
	Thumbnail         string             `json:"thumbnail"`
	VCodec            string             `json:"vcodec"`
	Tags              []string           `json:"tags"`
	MediaType         string             `json:"media_type"`
	LiveStatus        string             `json:"live_status"`
	Track             string             `json:"track"`
	Album             string             `json:"album"`
	Artists           []string           `json:"artists"`
	Subtitles         map[string][]Track `json:"subtitles"`
	AutomaticCaptions map[string][]Track `json:"automatic_captions"`
}

func Decode(raw []json.RawMessage) ([]Entry, error) {
	entries := make([]Entry, 0, len(raw))

	for i, r := range raw {
		dec := json.NewDecoder(bytes.NewReader(r))
		dec.UseNumber()

		var e Entry
		if err := dec.Decode(&e); err != nil {
			return nil, fmt.Errorf("ytdlp: entry %d: %w", i, err)
		}

		entries = append(entries, e)
	}

	return entries, nil
}

func (e Entry) HasVideo() bool { return e.VCodec != "" && e.VCodec != noCodec }

func (e Entry) Sensitive() bool { return int(number(e.AgeLimit)) >= adultAge }

func (e Entry) IsShort() bool { return e.MediaType == mediaShort }

func (e Entry) PublishedAt() *time.Time {
	secs := int64(number(e.Timestamp))
	if secs <= 0 {
		return nil
	}

	t := time.Unix(secs, 0).UTC()

	return &t
}

func (e Entry) Media() (sources.MediaHint, bool) {
	hint := sources.MediaHint{
		ID:           string(e.ID),
		Duration:     number(e.Duration),
		Width:        int(number(e.Width)),
		Height:       int(number(e.Height)),
		ThumbnailURL: e.Thumbnail,
	}

	switch {
	case e.HasVideo():
		hint.Kind, hint.URL = sources.KindVideo, e.WebpageURL
	case e.Thumbnail != "":
		hint.Kind, hint.URL = sources.KindImage, e.Thumbnail
	default:
		return hint, false
	}

	return hint, true
}

func Media(entries []Entry) []sources.MediaHint {
	var media []sources.MediaHint

	for i := range entries {
		if h, ok := entries[i].Media(); ok && len(media) < maxMedia {
			media = append(media, h)
		}
	}

	return media
}

func Common(base sources.SavedPost, entries []Entry) sources.SavedPost {
	first := entries[0]

	if first.Description != "" {
		base.Text = first.Description
	}

	if t := first.PublishedAt(); t != nil {
		base.PublishedAt = t
	}

	base.Media = Media(entries)

	return base
}

func Author(id ID, name, handle, url string) *sources.Author {
	a := sources.Author{ID: string(id), Name: name, Handle: handle, URL: url}
	if a == (sources.Author{}) {
		return nil
	}

	return &a
}

func Hashtags(caption string) []string {
	tags := lo.Uniq(lo.FilterMap(hashtag.FindAllStringSubmatch(caption, -1), func(m []string, _ int) (string, bool) {
		return m[1], utf8.RuneCountInString(m[1]) <= maxTagLen
	}))

	return CapTags(tags)
}

func CapTags(tags []string) []string { return tags[:min(len(tags), maxTags)] }

func SetExtra[T any](p *sources.SavedPost, key string, v T) {
	extra := maps.Clone(p.Extra)
	if extra == nil {
		extra = map[string]any{}
	}

	extra[key] = v
	p.Extra = extra
}

func VTT(tracks []Track) (string, bool) {
	i := slices.IndexFunc(tracks, func(t Track) bool { return t.Ext == "vtt" && t.URL != "" })
	if i < 0 {
		return "", false
	}

	return tracks[i].URL, true
}

func TrimOrig(lang string) (string, bool) { return strings.CutSuffix(lang, "-orig") }

func number(n json.Number) float64 { //nolint:forbidigo // seconds and pixel counts, not exact values
	f, err := n.Float64()
	if err != nil {
		return 0
	}

	return f
}
