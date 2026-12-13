package v1

import (
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/domain/items"
)

func ItemCard(c items.Card) dto.ItemCard {
	return dto.ItemCard{
		ID: dto.ItemID(c.ID), URL: c.URL, Platform: c.Platform, Kind: c.Kind, Author: c.Author, SavedAt: c.SavedAt,
		OpenedAt: c.OpenedAt, Title: c.Title, Summary: c.Summary, Tags: lo.Ternary(c.Tags == nil, []string{}, c.Tags),
		ThumbnailURL: c.ThumbnailURL, Sensitive: c.Sensitive, Status: c.Status, Depth: c.Depth, Note: c.Note,
		SourceGoneAt: c.SourceGoneAt,
	}
}
