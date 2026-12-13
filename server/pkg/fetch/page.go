package fetch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"codeberg.org/readeck/go-readability/v2"
	"github.com/samber/lo"
)

const (
	maxPageBytes     = 5 << 20
	maxPageRunes     = 200_000
	partialTextRunes = 300
)

type codeError string

func (e codeError) Error() string { return string(e) }

func fetchPage(ctx context.Context, hc *http.Client, rawURL string) (page Page, text, finalURL string, err error) { //nolint:nonamedreturns // the results are documented by name
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, http.NoBody)
	if err != nil {
		return Page{}, "", "", fmt.Errorf("fetch page: %w", err)
	}

	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := hc.Do(req)
	if err != nil {
		return Page{}, "", "", fmt.Errorf("fetch page: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	final := resp.Request.URL
	finalURL = final.String()

	if err := classify(resp); err != nil {
		return Page{}, "", finalURL, err
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes))
	if err != nil {
		return Page{}, "", finalURL, fmt.Errorf("fetch page: %w", err)
	}

	page, text, err = extractPage(body, final)

	return page, text, finalURL, err
}

func classify(resp *http.Response) error {
	if lo.SomeBy([]string{"/login", "/authwall", "/checkpoint"}, func(p string) bool { return strings.HasPrefix(resp.Request.URL.Path, p) }) {
		return codeError(ErrPrivate)
	}

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return codeError(ErrGone)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("fetch page: %w: %d", ErrStatus, resp.StatusCode)
	}

	if mt, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err != nil || (mt != "text/html" && mt != "application/xhtml+xml") {
		return codeError(ErrUnsupported)
	}

	return nil
}

func extractPage(body []byte, pageURL *url.URL) (Page, string, error) {
	article, err := readability.FromReader(bytes.NewReader(body), pageURL)
	if err != nil {
		return Page{}, "", fmt.Errorf("fetch page: readability: %w", err)
	}

	var buf bytes.Buffer
	if article.Node != nil {
		if err := article.RenderText(&buf); err != nil {
			return Page{}, "", fmt.Errorf("fetch page: render text: %w", err)
		}
	}

	text := strings.TrimSpace(buf.String())
	if utf8.RuneCountInString(text) > maxPageRunes {
		text = string([]rune(text)[:maxPageRunes])
	}

	excerpt := article.Excerpt()
	if text == "" && excerpt == "" {
		return Page{}, "", codeError(ErrNoText)
	}

	return Page{
		Title:       article.Title(),
		Byline:      article.Byline(),
		Excerpt:     excerpt,
		SiteName:    article.SiteName(),
		Language:    article.Language(),
		ImageURL:    article.ImageURL(),
		PublishedAt: timePtr(article.PublishedTime()),
		ModifiedAt:  timePtr(article.ModifiedTime()),
		TextPartial: utf8.RuneCountInString(text) < partialTextRunes && excerpt != "",
	}, text, nil
}

func timePtr(t time.Time, err error) *time.Time {
	if err != nil {
		return nil
	}

	return &t
}

func errorCode(err error) string {
	if ce, ok := errors.AsType[codeError](err); ok {
		return string(ce)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return ErrTimeout
	}

	return ErrFetchFailed
}
