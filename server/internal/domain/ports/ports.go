package ports

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/pkg/sources"
)

type QuotaKind string

type Quota interface {
	Reserve(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) (ok bool, err error)
	Record(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) error
}

type CompleteRequest struct {
	Model, System, Prompt string
	Images                [][]byte
	JSONSchema            map[string]any
	MaxTokens             int
	UserID                uuid.UUID
	Purpose               string
}

type CompleteResponse struct {
	Text                      string
	JSON                      json.RawMessage
	Refused                   bool
	InputTokens, OutputTokens int64
}

type Transcript struct {
	Text, Language string
	Seconds        int
}

type EmbedKind string

type AI interface {
	Complete(ctx context.Context, r CompleteRequest) (CompleteResponse, error)
	Embed(ctx context.Context, texts []string, kind EmbedKind) ([][]float32, error) //nolint:forbidigo // embedding vectors are 1024 unit-length floats
	Transcribe(ctx context.Context, audioPath string, userID uuid.UUID) (Transcript, error)
}

var ErrAIDisabled = errors.New("ai disabled")

var ErrAIPermanent = errors.New("ai permanent failure")

type AIUnavailableError struct {
	RetryAt time.Time
	Reason  string
}

func (e *AIUnavailableError) Error() string { return "ai unavailable: " + e.Reason }

type SearchParams struct {
	Query, Mode  string
	Limit        int
	Platforms    []string
	Author, Tag  string
	CollectionID *string
	From, To     *time.Time
}

type SearchResult struct {
	Items             []items.Card
	Scores            []float64 //nolint:forbidigo // relevance ranks, not exact values
	ModeUsed          string
	FellBackToKeyword bool
}

type Searcher interface {
	Search(ctx context.Context, userID uuid.UUID, p SearchParams) (SearchResult, error)

	Related(ctx context.Context, userID uuid.UUID, itemID string, n int) ([]items.Card, error)
}

type SaveRequest struct {
	Post         sources.SavedPost
	Source       string
	ThumbnailURL string
	Note         string
	CollectionID *string
}

type SaveResult struct {
	ItemID              string
	Duplicate, Requeued bool
	Restored            bool
	Status, Title       string
}

type ItemSaver interface {
	SaveURL(ctx context.Context, userID uuid.UUID, r SaveRequest) (SaveResult, error)
}

type BillingAccount interface {
	CancelSubscription(ctx context.Context, userID uuid.UUID) error
	IsPaid(ctx context.Context, userID uuid.UUID) (bool, error)
}

type TelegramSender interface {
	SendToUser(ctx context.Context, userID uuid.UUID, text string) (sent bool, err error)
}
