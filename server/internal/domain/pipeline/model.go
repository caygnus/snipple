package pipeline

import (
	"context"
	"encoding/json"
)

type Item struct {
	ID                                                  string
	Platform, Source, Status, Depth                     string
	Title, Language, Caption, SourceSummary, PageText   string
	AuthorName, AuthorHandle, Community, SiteName, Note string
	Summary, SummaryOriginal, OCRText, UnderstoodDepth  string
	Transcript                                          *string
	AudioSeconds                                        *int
	SavesCharged, AudioCharged                          bool
	SourceTags, Tags                                    []string
}

type Transcript struct {
	Text, Language string
	Seconds        int
}

type Understood struct {
	Title, Summary, Language, ContentType, Depth string
	SummaryOriginal, OCRText                     *string
	KeyPoints                                    json.RawMessage
	Structured                                   json.RawMessage
	Tags                                         []string
}

type Saved struct {
	Title, Summary, SummaryOriginal, OCRText string
	Tags                                     []string
}

type Embedding struct {
	ItemID string
	Vector []float32 //nolint:forbidigo // embedding vectors are floats
}

type Repository interface {
	Items(ctx context.Context, ids []string) ([]Item, error)
	SetProcessing(ctx context.Context, itemID string) error
	RequeueProcessing(ctx context.Context, itemID string) error
	MarkSavesCharged(ctx context.Context, itemID string) error
	MarkAudioCharged(ctx context.Context, itemID string) error
	SaveTranscript(ctx context.Context, itemID string, t Transcript) error
	SaveUnderstood(ctx context.Context, itemID string, u Understood) (*Saved, error)
	SaveEmbeddings(ctx context.Context, model string, embeddings []Embedding) error
	Finalize(ctx context.Context, itemID, status, reason, depth string) error

	AutoFileEligible(ctx context.Context, itemID string) (bool, error)
	AddAutoFolder(ctx context.Context, id, name string) error
	LinkAutoFolder(ctx context.Context, itemID, name string) (linked bool, err error)
}
