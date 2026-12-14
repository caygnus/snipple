package fetcher

import "github.com/omkar273/snipple/server/pkg/sources"

type Item struct {
	ID, URL, CanonicalURL, Platform, ExternalID, Source, Status string
	Caption, PageText, Transcript                               string
	Processed                                                   bool
	CaptionHints                                                []sources.CaptionTrack
}

func (i Item) HasText() bool { return i.Caption != "" || i.PageText != "" || i.Transcript != "" }

type Fetched struct {
	PageText     string
	TextPartial  bool
	ThumbnailURL string
	AudioSeconds *int
	Transcript   string
	Language     string
}

type Outcome struct {
	Status, Error string
	Gone          bool
}
