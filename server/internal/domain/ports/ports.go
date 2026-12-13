package ports

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/caygnus/snipple/server/internal/domain/items"
	"github.com/caygnus/snipple/server/pkg/sources"
)

type QuotaKind string

type Quota interface {
	Reserve(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) (ok bool, err error)
	Record(ctx context.Context, userID uuid.UUID, kind QuotaKind, n int64) error // no limit check
}

type CompleteRequest struct {
	Model, System, Prompt string
	Images                [][]byte       // JPEG, PNG or WebP bytes, at most 3
	JSONSchema            map[string]any // nil means plain text
	MaxTokens             int
	UserID                uuid.UUID // for ai_tokens usage; uuid.Nil is not billed to a user
	Purpose               string    // understand, rerank or ask: for logs and spend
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

// ErrAIPermanent wraps a failure retrying cannot fix: invalid output, unsupported audio.
// A refusal is CompleteResponse.Refused with a nil error.
var ErrAIPermanent = errors.New("ai permanent failure")

// AIUnavailableError means the spend cap or an open circuit: snooze until RetryAt.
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
	// Related is up to n nearest items saved before itemID (exact cosine); empty when itemID has no embedding yet.
	Related(ctx context.Context, userID uuid.UUID, itemID string, n int) ([]items.Card, error)
}

// SaveRequest is a save from any caller: CreateItemRequest's fields, plus Note for callers that build no SavedPost note.
type SaveRequest struct {
	Post         sources.SavedPost
	Source       string // app, extension or telegram
	ThumbnailURL string
	Note         string  // non-empty wins over Post.Note
	CollectionID *string // optional: file the item into this folder
}

type SaveResult struct {
	ItemID              string
	Duplicate, Requeued bool
	Status, Title       string
}

type ItemSaver interface {
	SaveURL(ctx context.Context, userID uuid.UUID, r SaveRequest) (SaveResult, error)
}

type BillingAccount interface {
	CancelSubscription(ctx context.Context, userID uuid.UUID) error // idempotent
}

type TelegramSender interface {
	// SendToUser is (false, nil) when the user has no linked chat or the bot is off.
	SendToUser(ctx context.Context, userID uuid.UUID, text string) (sent bool, err error)
}
