package export

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	domain "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/items"
)

func csvHeader() []string {
	return []string{
		"id", "url", "canonical_url", "platform", "external_id", "source", "author_name", "author_handle", "author_url",
		"saved_at", "published_at", "status", "title", "summary", "summary_original", "tags", "note", "caption", "transcript",
		"ocr_text", "page_text", "language", "content_type", "collections", "extra",
	}
}

type csvSink struct{ w *csv.Writer }

func newCSV(w io.Writer) *csvSink { return &csvSink{w: csv.NewWriter(w)} }

func (s *csvSink) Start(domain.User) error { return s.w.Write(csvHeader()) } //nolint:wrapcheck // the service logs it

func (s *csvSink) Page(page []items.Detail) error {
	for i := range page {
		item, err := v1.Item(page[i])
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		row, err := csvRow(item)
		if err != nil {
			return err
		}

		if err := s.w.Write(lo.Map(row, func(c string, _ int) string { return escapeFormula(c) })); err != nil {
			return err //nolint:wrapcheck // see above
		}
	}

	s.w.Flush()

	return s.w.Error() //nolint:wrapcheck // see above
}

func (s *csvSink) Finish([]domain.Collection, []domain.Reminder) error {
	s.w.Flush()

	return s.w.Error() //nolint:wrapcheck // see above
}

func csvRow(it dto.Item) ([]string, error) {
	var extra []byte

	if len(it.Extra) > 0 {
		var err error
		if extra, err = json.Marshal(it.Extra); err != nil {
			return nil, err //nolint:wrapcheck // see above
		}
	}

	a, published := lo.FromPtr(it.Author), ""
	if it.PublishedAt != nil {
		published = it.PublishedAt.UTC().Format(time.RFC3339)
	}

	return []string{
		string(it.ID), it.URL, it.CanonicalURL, it.Platform, it.ExternalID, it.Source, a.Name, a.Handle, a.URL,
		it.SavedAt.UTC().Format(time.RFC3339), published, it.Status, it.Title,
		it.Summary, it.SummaryOriginal, strings.Join(it.Tags, "; "), it.Note, it.Caption, it.Transcript, it.OCRText,
		it.PageText, it.Language, it.ContentType,
		strings.Join(lo.Map(it.Collections, func(f dto.FolderRef, _ int) string { return f.Name }), "; "), string(extra),
	}, nil
}

func escapeFormula(cell string) string {
	if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}

	return cell
}
