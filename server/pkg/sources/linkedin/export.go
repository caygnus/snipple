package linkedin

import (
	"bytes"
	"context"
	"io/fs"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
)

var _ sources.ExportParser = Adapter{}

type layout struct{ url, date int }

func (Adapter) Detect(name string, head []byte) bool {
	return sources.MatchBase(name, "*saved*.csv") || bytes.Contains(head, []byte("linkedin.com"))
}

func (Adapter) Parse(ctx context.Context, files fs.FS, emit func(sources.SavedPost) error) error {
	return sources.ReadFiles(ctx, files, func(name string) bool { return sources.MatchBase(name, "*saved*.csv") },
		func(_ string, data []byte) error {
			rows, err := sources.ReadCSV(data)
			if err != nil {
				return nil //nolint:nilerr // a CSV that does not parse holds no saved items
			}

			return emitRows(rows, emit)
		})
}

func emitRows(rows [][]string, emit func(sources.SavedPost) error) error {
	cols := layout{url: -1, date: -1}

	if len(rows) > 0 && !lo.ContainsBy(rows[0], isLink) {
		cols = columns(rows[0])
		rows = rows[1:]
	}

	for _, row := range rows {
		p, ok := savedPost(row, cols)
		if !ok {
			continue
		}

		if err := emit(p); err != nil {
			return err
		}
	}

	return nil
}

func savedPost(row []string, cols layout) (sources.SavedPost, bool) {
	raw, found := lo.Find(row, isLink)
	if cols.url >= 0 && cols.url < len(row) && isLink(row[cols.url]) {
		raw, found = row[cols.url], true
	}

	if !found {
		return sources.SavedPost{}, false
	}

	p := sources.SavedPost{URL: strings.TrimSpace(raw), Platform: "linkedin", Kind: sources.KindPost}
	if cols.date >= 0 && cols.date < len(row) {
		p.SavedAt = sources.ParseTime(row[cols.date],
			"2006-01-02 15:04:05 MST", "2006-01-02 15:04:05", time.DateOnly, "01/02/06, 3:04 PM", "Jan 2, 2006")
	}

	return p, true
}

func isLink(cell string) bool { return strings.HasPrefix(strings.TrimSpace(cell), "http") }

func columns(header []string) layout {
	names := lo.Map(header, func(h string, _ int) string {
		return strings.NewReplacer(" ", "", "_", "").Replace(strings.ToLower(strings.TrimSpace(h)))
	})

	_, urlCol, _ := lo.FindIndexOf(names, func(n string) bool {
		return n == "saveditem" || strings.Contains(n, "url") || strings.Contains(n, "link")
	})
	cols := layout{url: urlCol, date: -1}

	for i, n := range names {
		if i != urlCol && (n == "savedat" || strings.Contains(n, "date") || strings.Contains(n, "time")) {
			cols.date = i

			break
		}
	}

	return cols
}
