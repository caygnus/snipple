package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	pathFetch   = "/fetch"
	pathPrepare = "/prepare"
	pathResolve = "/resolve"
	pathCaption = "/caption"
)

var ErrStatus = errors.New("unexpected status")

type Client struct {
	base string
	http *http.Client
}

func NewClient(c Config) *Client {
	return &Client{base: strings.TrimRight(c.ServiceURL, "/"), http: &http.Client{}}
}

func callTimeout(path string, want Want) time.Duration {
	switch {
	case path == pathFetch && want == WantMedia:
		return 200 * time.Second
	case path == pathPrepare:
		return 90 * time.Second
	case path == pathFetch:
		return 60 * time.Second
	default:
		return 30 * time.Second
	}
}

func post[B, R any](ctx context.Context, c *Client, path string, want Want, body B, onUnprocessable func(*R)) (R, error) {
	var out R

	ctx, cancel := context.WithTimeout(ctx, callTimeout(path, want))
	defer cancel()

	payload, err := json.Marshal(body)
	if err != nil {
		return out, fmt.Errorf("fetch %s: %w", path, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(payload))
	if err != nil {
		return out, fmt.Errorf("fetch %s: %w", path, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return out, fmt.Errorf("fetch %s: %w", path, err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, fmt.Errorf("fetch %s: %w", path, err)
	}

	if resp.StatusCode == http.StatusUnprocessableEntity && onUnprocessable != nil {
		onUnprocessable(&out)

		return out, nil
	}

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("fetch %s: %w: %d %s", path, ErrStatus, resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("fetch %s: decode: %w", path, err)
	}

	return out, nil
}

func (c *Client) Fetch(ctx context.Context, r FetchRequest) (FetchResponse, error) {
	return post[FetchRequest, FetchResponse](ctx, c, pathFetch, r.Want, r, nil)
}

func (c *Client) Prepare(ctx context.Context, r PrepareRequest) (PrepareResponse, error) {
	return post(ctx, c, pathPrepare, "", r, func(p *PrepareResponse) { p.Error = ErrUnsupportedMedia })
}

func (c *Client) Resolve(ctx context.Context, r ResolveRequest) (ResolveResponse, error) {
	return post[ResolveRequest, ResolveResponse](ctx, c, pathResolve, "", r, nil)
}

func (c *Client) Caption(ctx context.Context, r CaptionRequest) (CaptionResponse, error) {
	return post[CaptionRequest, CaptionResponse](ctx, c, pathCaption, "", r, nil)
}
