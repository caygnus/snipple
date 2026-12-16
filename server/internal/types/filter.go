package types

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"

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

type RecordScope string

const (
	RecordsActive RecordScope = "active"
	RecordsAny    RecordScope = "any"
)

type Expand string

const (
	ExpandItems Expand = "items"
	ExpandCards Expand = "cards"
)

type BaseFilter struct {
	IDs      []string
	Statuses []string
	Records  RecordScope
	Expand   []Expand

	Sort   SortOrder
	Limit  int
	Cursor string
	Offset int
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
