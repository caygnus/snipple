package fetch

import (
	"context"
	"fmt"
	"net/http"
)

func resolve(ctx context.Context, hc *http.Client, res Resolver, rawURL string) (string, error) {
	nc := *hc
	nc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	cur := rawURL

	for range maxRedirects {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, cur, http.NoBody)
		if err != nil {
			return "", fmt.Errorf("resolve: %w", err)
		}

		resp, err := nc.Do(req)
		if err != nil {
			return "", fmt.Errorf("resolve: %w", err)
		}

		_ = resp.Body.Close()

		loc, err := resp.Location()
		if err != nil {
			return "", fmt.Errorf("resolve: %w", err)
		}

		if err := checkTarget(loc); err != nil {
			return "", err
		}

		cur = loc.String()
		if res.Final(cur) {
			return cur, nil
		}
	}

	return "", fmt.Errorf("resolve: %w", errTooManyRedirect)
}
