package imports

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	sniffBytes  = 512
	headBytes   = 4 << 10
	postFormat  = "snipple.post.v1"
	snippleSlug = "snipple"
)

var ErrUnrecognised = errors.New("not a supported export")

func readHead(r io.ReaderAt, size int64, n int) ([]byte, error) {
	head := make([]byte, min(int64(n), size))

	read, err := r.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err //nolint:wrapcheck // an unclassified read error is a generic 500
	}

	return head[:read], nil
}

func isZip(head []byte) bool { return bytes.HasPrefix(head, []byte("PK\x03\x04")) }

func supportedType(head []byte) bool {
	return isZip(head) || strings.HasPrefix(http.DetectContentType(head), "text/plain; charset=utf-8")
}

type parser struct {
	slug string
	sources.ExportParser
}

func parsers(reg *sources.Registry) []parser {
	return lo.FilterMap(reg.All(), func(info sources.Info, _ int) (parser, bool) {
		a, _ := reg.Lookup(info.Slug)
		p, ok := a.(sources.ExportParser)

		return parser{info.Slug, p}, ok
	})
}

func match(ps []parser, name string, head []byte) (string, bool) {
	p, ok := lo.Find(ps, func(p parser) bool { return p.Detect(name, head) })

	return p.slug, ok
}

func formatOf(slug string) string { return lo.Ternary(slug == snippleSlug, postFormat, slug+"-export") }

func detect(r io.ReaderAt, size int64, filename string, reg *sources.Registry) (slug, format string, err error) { //nolint:nonamedreturns // the ticket names the results
	head, err := readHead(r, size, headBytes)
	if err != nil {
		return "", "", err
	}

	ps := parsers(reg)

	if isZip(head) {
		slug, ok := detectZip(r, size, ps)

		return slug, formatOf(slug), lo.Ternary(ok, nil, ErrUnrecognised)
	}

	if slug, ok := match(ps, filename, head); ok {
		return slug, formatOf(slug), nil
	}

	if sources.LooksLikePostFile(head) {
		return snippleSlug, postFormat, nil
	}

	return "", "", ErrUnrecognised
}

func detectZip(r io.ReaderAt, size int64, ps []parser) (string, bool) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return "", false
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			continue
		}

		head, _ := io.ReadAll(io.LimitReader(rc, headBytes))
		_ = rc.Close()

		if slug, ok := match(ps, f.Name, head); ok {
			return slug, true
		}
	}

	return "", false
}
