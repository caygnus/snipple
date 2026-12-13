package export

import (
	"encoding/json"
	"io"
	"time"

	"github.com/samber/lo"

	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	domain "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/items"
)

type jsonUser struct {
	Timezone string     `json:"timezone"`
	Digest   jsonDigest `json:"digest"`
	Plan     string     `json:"plan"`
}

type jsonDigest struct {
	Enabled bool `json:"enabled"`
	Day     int  `json:"day"`
	Hour    int  `json:"hour"`
}

type jsonCollection struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	PublicSlug *string   `json:"public_slug"`
	CreatedAt  time.Time `json:"created_at"`
	ItemIDs    []string  `json:"item_ids"`
}

type jsonReminder struct {
	ID     string     `json:"id"`
	ItemID string     `json:"item_id"`
	DueAt  time.Time  `json:"due_at"`
	SentAt *time.Time `json:"sent_at"`
}

type jsonSink struct {
	w     io.Writer
	at    time.Time
	wrote bool
}

func newJSON(w io.Writer, at time.Time) *jsonSink { return &jsonSink{w: w, at: at} }

func (s *jsonSink) Start(u domain.User) error {
	head, err := json.Marshal(struct {
		ExportedAt time.Time `json:"exported_at"`
		User       jsonUser  `json:"user"`
	}{s.at, jsonUser{Timezone: u.Timezone, Digest: jsonDigest{Enabled: u.DigestEnabled, Day: u.DigestDay, Hour: u.DigestHour}, Plan: u.Plan}})
	if err != nil {
		return err //nolint:wrapcheck // the service logs it
	}

	_, err = io.WriteString(s.w, string(head[:len(head)-1])+`,"items":[`)

	return err //nolint:wrapcheck // see above
}

func (s *jsonSink) Page(page []items.Detail) error {
	for i := range page {
		item, err := v1.Item(page[i])
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		b, err := json.Marshal(item)
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		if s.wrote {
			b = append([]byte{','}, b...)
		}

		s.wrote = true

		if _, err := s.w.Write(b); err != nil {
			return err //nolint:wrapcheck // see above
		}
	}

	return nil
}

func (s *jsonSink) Finish(collections []domain.Collection, reminders []domain.Reminder) error {
	tail, err := json.Marshal(struct {
		Collections []jsonCollection `json:"collections"`
		Reminders   []jsonReminder   `json:"reminders"`
	}{
		lo.Map(collections, func(c domain.Collection, _ int) jsonCollection {
			return jsonCollection{ID: c.ID, Name: c.Name, PublicSlug: c.PublicSlug, CreatedAt: c.CreatedAt, ItemIDs: lo.Ternary(c.ItemIDs == nil, []string{}, c.ItemIDs)}
		}),
		lo.Map(reminders, func(r domain.Reminder, _ int) jsonReminder {
			return jsonReminder{ID: r.ID, ItemID: r.ItemID, DueAt: r.DueAt, SentAt: r.SentAt}
		}),
	})
	if err != nil {
		return err //nolint:wrapcheck // see above
	}

	_, err = io.WriteString(s.w, "],"+string(tail[1:]))

	return err //nolint:wrapcheck // see above
}
