package sources

import (
	"bytes"
	"context"
	"encoding/csv"
	"io/fs"
	"path"
	"strings"
	"time"
)

func ReadFiles(ctx context.Context, files fs.FS, want func(name string) bool, fn func(name string, data []byte) error) error {
	return fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !want(name) {
			return err
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}

		return fn(name, data)
	})
}

func MatchBase(name string, patterns ...string) bool {
	base := path.Base(strings.ToLower(name))

	for _, p := range patterns {
		if ok, _ := path.Match(p, base); ok {
			return true
		}
	}

	return false
}

func ReadCSV(data []byte) ([][]string, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true

	return r.ReadAll()
}

func ParseTime(s string, layouts ...string) *time.Time {
	s = strings.TrimSpace(s)

	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			t = t.UTC()

			return &t
		}
	}

	return nil
}

func UnixTime(seconds int64) *time.Time {
	if seconds <= 0 {
		return nil
	}

	t := time.Unix(seconds, 0).UTC()

	return &t
}
