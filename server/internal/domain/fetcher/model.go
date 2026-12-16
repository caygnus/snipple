package fetcher

import (
	"context"

	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/sources"
)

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

type Repository interface {
	Items(ctx context.Context, ids []string) ([]Item, error)
	StartAttempts(ctx context.Context, ids []string) (attemptsByID map[string]int, err error)
	SaveFetched(ctx context.Context, id string, f Fetched) error
	MoveInto(ctx context.Context, fromID, intoID string) error
	UpdatePacing(ctx context.Context, key string, rule func(fetch.State) fetch.State) error
}
