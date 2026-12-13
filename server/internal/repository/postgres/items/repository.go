package items

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/repository/postgres/items/dbgen"
	"github.com/omkar273/snipple/server/pkg/sources"
)

func CardsByIDs(ctx context.Context, tx pgx.Tx, ids []string) ([]domain.Card, error) {
	rows, err := dbgen.New(tx).CardsByIDs(ctx, ids)
	if err != nil {
		return nil, err //nolint:wrapcheck // an unclassified database error is a generic 500
	}

	cards := make([]domain.Card, len(rows))
	for i := range rows {
		r := &rows[i]
		cards[i] = domain.Card{
			ID:           r.ID,
			URL:          r.Url,
			Platform:     r.Platform,
			Kind:         r.Kind.String,
			Author:       author(r),
			SavedAt:      r.SavedAt.Time,
			OpenedAt:     optionalTime(r.OpenedAt),
			Title:        r.Title.String,
			Summary:      r.Summary.String,
			Tags:         r.Tags,
			ThumbnailURL: r.ThumbnailUrl.String,
			Sensitive:    r.Sensitive,
			Status:       r.Status,
			Depth:        r.Depth,
			Note:         r.Note.String,
			SourceGoneAt: optionalTime(r.SourceGoneAt),
		}
	}

	return cards, nil
}

func author(r *dbgen.CardsByIDsRow) *sources.Author {
	a := sources.Author{
		Name:      r.AuthorName.String,
		Handle:    r.AuthorHandle.String,
		URL:       r.AuthorUrl.String,
		ID:        r.AuthorExtID.String,
		AvatarURL: r.AuthorAvatarUrl.String,
	}
	if a == (sources.Author{}) {
		return nil
	}

	return &a
}

func optionalTime(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}

	return &t.Time
}
