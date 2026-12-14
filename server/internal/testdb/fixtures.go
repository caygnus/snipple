package testdb

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/types"
)

const statusArchived = "archived"

type Item struct {
	Title, Summary, Note, Caption, URL string
	SavedAt                            time.Time
	Processed, Archived                bool
}

type Collection struct {
	Name, Slug string
	Archived   bool
}

func (e *Env) NewItem(t *testing.T, user uuid.UUID, it Item) string {
	t.Helper()

	id := types.GenerateUIDWithPrefix(types.PrefixItem)

	url := it.URL
	if url == "" {
		url = "https://example.test/" + id
	}

	var savedAt, processedAt *time.Time

	if !it.SavedAt.IsZero() {
		savedAt = &it.SavedAt
	}

	if it.Processed {
		now := time.Now()
		processedAt = &now
	}

	_, err := e.Owner.Exec(t.Context(), `
		insert into app.items (id, user_id, url, canonical_url, platform, source, title, summary, note, caption, saved_at, processed_at, record_status)
		values ($1, $2, $3, $1, 'web', 'app', nullif($4, ''), nullif($5, ''), nullif($6, ''), nullif($7, ''), coalesce($8, now()), $9, $10)`,
		id, user, url, it.Title, it.Summary, it.Note, it.Caption, savedAt, processedAt, recordStatus(it.Archived))
	if err != nil {
		t.Fatalf("insert item: %v", err)
	}

	return id
}

func (e *Env) NewCollection(t *testing.T, user uuid.UUID, c Collection) string {
	t.Helper()

	id := types.GenerateUIDWithPrefix(types.PrefixFolder)

	var slug *string
	if c.Slug != "" {
		slug = &c.Slug
	}

	_, err := e.Owner.Exec(t.Context(),
		`insert into app.collections (id, user_id, name, public_slug, record_status) values ($1, $2, $3, $4, $5)`,
		id, user, c.Name, slug, recordStatus(c.Archived))
	if err != nil {
		t.Fatalf("insert collection: %v", err)
	}

	return id
}

func (e *Env) Link(t *testing.T, user uuid.UUID, collectionID, itemID string, archived bool) {
	t.Helper()

	_, err := e.Owner.Exec(t.Context(),
		`insert into app.collection_items (collection_id, item_id, user_id, record_status) values ($1, $2, $3, $4)`,
		collectionID, itemID, user, recordStatus(archived))
	if err != nil {
		t.Fatalf("link item: %v", err)
	}
}

func recordStatus(archived bool) string {
	if archived {
		return statusArchived
	}

	return "active"
}
