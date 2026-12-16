package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/fx"
)

const (
	defaultServerURL = "https://api.resend.com"
	requestTimeout   = 10 * time.Second
	maxErrorBody     = 4 << 10
)

var (
	ErrDisabled = errors.New("resend: no api key")
	ErrRequest  = errors.New("resend: request failed")
)

type Config struct {
	APIKey    string
	ServerURL string
}

type Client struct {
	key  string
	base string
	http *http.Client
}

func New(cfg Config) *Client {
	base := strings.TrimRight(cfg.ServerURL, "/")
	if base == "" {
		base = defaultServerURL
	}

	return &Client{key: cfg.APIKey, base: base, http: &http.Client{Timeout: requestTimeout}}
}

func (c *Client) Enabled() bool { return c.key != "" }

type segmentRef struct {
	ID string `json:"id"`
}

type createContact struct {
	Email    string       `json:"email"`
	Segments []segmentRef `json:"segments"`
}

func (c *Client) AddToSegment(ctx context.Context, email, segmentID string) error {
	if !c.Enabled() {
		return ErrDisabled
	}

	body, err := json.Marshal(createContact{Email: email, Segments: []segmentRef{{ID: segmentID}}})
	if err != nil {
		return fmt.Errorf("resend: encode contact: %w", err)
	}

	status, err := c.post(ctx, "/contacts", body)
	if err != nil {
		return err
	}

	if status < http.StatusBadRequest {
		return nil
	}

	if status != http.StatusConflict && status != http.StatusUnprocessableEntity {
		return fmt.Errorf("%w: create contact: status %d", ErrRequest, status)
	}

	path := "/contacts/" + url.PathEscape(email) + "/segments/" + url.PathEscape(segmentID)

	status, err = c.post(ctx, path, nil)
	if err != nil {
		return err
	}

	if status >= http.StatusBadRequest {
		return fmt.Errorf("%w: add to segment: status %d", ErrRequest, status)
	}

	return nil
}

func (c *Client) post(ctx context.Context, path string, body []byte) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("resend: build request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %s", ErrRequest, strings.ReplaceAll(err.Error(), c.key, "<key>"))
	}

	defer func() { _ = res.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxErrorBody))

	return res.StatusCode, nil
}

func Module() fx.Option { return fx.Module("resend", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option
