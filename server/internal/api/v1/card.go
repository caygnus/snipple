package v1

import (
	"encoding/json"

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

func Item(d items.Detail) (dto.Item, error) {
	var structured *dto.Structured
	if len(d.Structured) > 0 {
		if err := json.Unmarshal(d.Structured, &structured); err != nil {
			return dto.Item{}, err //nolint:wrapcheck // a malformed stored column is a generic 500
		}
	}

	return dto.Item{
		ItemCard: ItemCard(d.Card), CanonicalURL: d.CanonicalURL, Source: d.Source, ExternalID: d.ExternalID,
		PublishedAt: d.PublishedAt, Extra: d.Extra, SummaryOriginal: d.SummaryOriginal,
		KeyPoints: lo.Ternary(d.KeyPoints == nil, []string{}, d.KeyPoints), Language: d.Language,
		ContentType: d.ContentType, Structured: structured, Caption: d.Caption, PageText: d.PageText,
		Transcript: d.Transcript, OCRText: d.OCRText, Error: d.Error, CreatedAt: d.CreatedAt,
		Collections: lo.Map(d.Folders, func(f items.Folder, _ int) dto.FolderRef {
			return dto.FolderRef{ID: dto.FolderID(f.ID), Name: f.Name, Origin: f.Origin}
		}),
		Subtype: d.Subtype, SourceSummary: d.SourceSummary,
		SourceTags: lo.Ternary(d.SourceTags == nil, []string{}, d.SourceTags), Community: d.Community,
		SiteName: d.SiteName, EditedAt: d.EditedAt, TextPartial: d.TextPartial,
		Card: d.Relations.Card, Quote: d.Relations.Quote, InReplyTo: d.Relations.InReplyTo,
	}, nil
}
