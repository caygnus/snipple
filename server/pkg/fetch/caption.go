package fetch

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxCaptionBytes = 2 << 20

var captionTag = regexp.MustCompile(`<[^>]*>`)

func fetchCaption(ctx context.Context, hc *http.Client, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("fetch caption: %w", err)
	}

	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch caption: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return "", codeError(ErrGone)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch caption: %w: %d", ErrStatus, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxCaptionBytes+1))
	if err != nil {
		return "", fmt.Errorf("fetch caption: %w", err)
	}

	if len(body) > maxCaptionBytes {
		return "", codeError(ErrTooLarge)
	}

	return vttText(string(body))
}

func vttText(body string) (string, error) {
	body = strings.ReplaceAll(strings.TrimPrefix(body, "\ufeff"), "\r\n", "\n")
	if !strings.HasPrefix(body, "WEBVTT") {
		return "", codeError(ErrUnsupported)
	}

	var out []string

	for block := range strings.SplitSeq(body, "\n\n") {
		lines := strings.Split(block, "\n")

		timing := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "-->") })
		if timing < 0 {
			continue
		}

		for _, l := range lines[timing+1:] {
			text := strings.TrimSpace(html.UnescapeString(captionTag.ReplaceAllString(l, "")))
			if text != "" && (len(out) == 0 || out[len(out)-1] != text) {
				out = append(out, text)
			}
		}
	}

	text := clipRunes(strings.Join(out, "\n"), maxPageRunes)
	if text == "" {
		return "", codeError(ErrNoText)
	}

	return text, nil
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n])
}
