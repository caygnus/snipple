package types

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/samber/lo"

	ierr "github.com/omkar273/snipple/server/internal/errors"
)

const (
	NoLimit         = -1
	DefaultPageSize = 30
	MaxPageSize     = 500
)

type SortOrder string

const (
	SortNewest SortOrder = "newest"
	SortOldest SortOrder = "oldest"
)

type SortField string

const (
	SortCreatedAt SortField = "created_at"
	SortSavedAt   SortField = "saved_at"
	SortDueAt     SortField = "due_at"
	SortSentAt    SortField = "sent_at"
)

type RecordStatus string

const (
	RecordActive   RecordStatus = "active"
	RecordArchived RecordStatus = "archived"
)

var AnyRecord = []RecordStatus{RecordActive, RecordArchived}

type Only struct {
	RecordStatuses []RecordStatus
	Statuses       []string
}

func (o Only) Records() []string {
	return lo.Map(lo.Ternary(len(o.RecordStatuses) > 0, o.RecordStatuses, AnyRecord[:1]), func(s RecordStatus, _ int) string { return string(s) })
}

type Expand string

const (
	ExpandItems Expand = "items"
	ExpandCards Expand = "cards"
)

type BaseFilter struct {
	IDs            []string
	RecordStatuses []RecordStatus
	Statuses       []string
	From, To       *time.Time

	SortBy    SortField
	SortOrder SortOrder
	Limit     int
	Cursor    string
	Offset    int

	Expand []Expand
}

func (f BaseFilter) Base() BaseFilter { return f }

type Reader[T, F any] interface {
	Get(ctx context.Context, id string, expand ...Expand) (*T, error)
	List(ctx context.Context, f F) (*Page[T], error)
	Count(ctx context.Context, f F) (int, error)
}

type Repository[T, F, C any] interface {
	Reader[T, F]
	Create(ctx context.Context, record T) (*T, error)
	Update(ctx context.Context, id string, changes C) (*T, error)
	Delete(ctx context.Context, id string) error
}

type Page[T any] struct {
	Items      []T
	NextCursor string
	HasMore    bool
}

func PageWith[T, K any](keys *Page[K], items []T) *Page[T] {
	return &Page[T]{Items: items, NextCursor: keys.NextCursor, HasMore: keys.HasMore}
}

type Cursor struct {
	At time.Time
	ID string
}

func (c Cursor) String() string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.At.Format(time.RFC3339Nano) + "|" + c.ID))
}

var errMalformedCursor = errors.New("malformed cursor")

func ParseCursor(s string) (*Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, badCursor(err)
	}

	at, id, ok := strings.Cut(string(raw), "|")
	if !ok || id == "" {
		return nil, badCursor(errMalformedCursor)
	}

	parsed, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, badCursor(err)
	}

	return &Cursor{At: parsed, ID: id}, nil
}

func badCursor(err error) error {
	return ierr.Wrap(err, ierr.CodeBadCursor, "cursor is not a next_cursor from this list")
}
