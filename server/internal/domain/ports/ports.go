package ports

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/omkar273/snipple/server/internal/domain/items"
)

type QuotaKind string

type QuotaService interface {
	Reserve(ctx context.Context, kind QuotaKind, n int64) (ok bool, err error)
	Record(ctx context.Context, kind QuotaKind, n int64) error
}

type CompleteRequest struct {
	Model, System, Prompt string
	Images                [][]byte
	JSONSchema            map[string]any
	MaxTokens             int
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

type AIService interface {
	Complete(ctx context.Context, r CompleteRequest) (*CompleteResponse, error)
	Embed(ctx context.Context, texts []string, kind EmbedKind) ([][]float32, error)
	Transcribe(ctx context.Context, audioPath string) (*Transcript, error)
}

var ErrAIDisabled = errors.New("ai disabled")

var ErrAIPermanent = errors.New("ai permanent failure")

type AIUnavailableError struct {
	RetryAt time.Time
	Reason  string
}

func (e *AIUnavailableError) Error() string { return "ai unavailable: " + e.Reason }

type SearchParams struct {
	items.Filter

	Query, Mode string
	Limit       int
}

type SearchResult struct {
	Items             []items.Card
	Scores            []float64
	ModeUsed          string
	FellBackToKeyword bool
}

type SearchService interface {
	Search(ctx context.Context, p SearchParams) (*SearchResult, error)

	Related(ctx context.Context, itemID string, n int) ([]items.Card, error)
}

type SaveResult struct {
	ItemID              string
	Duplicate, Requeued bool
	Restored            bool
	Status, Title       string
}

type ItemService interface {
	SaveURL(ctx context.Context, url, source string) (*SaveResult, error)
}

type BillingService interface {
	CancelSubscription(ctx context.Context) error
	IsPaid(ctx context.Context) (bool, error)
}

type TelegramService interface {
	SendToUser(ctx context.Context, text string) (sent bool, err error)
}

type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type JobQueue interface {
	Insert(ctx context.Context, job river.JobArgs, opts *river.InsertOpts) error
	InsertMany(ctx context.Context, jobs []river.InsertManyParams) (queued int, err error)
}
