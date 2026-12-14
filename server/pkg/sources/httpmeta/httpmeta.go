package httpmeta

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	maxBody      = 8 << 20
	defaultLimit = 10
)

var (
	ErrStatus    = errors.New("unexpected status")
	errCrossHost = errors.New("httpmeta: redirect to another host")
	errRedirects = errors.New("httpmeta: too many redirects")
)

func SameHost(hc *http.Client) *http.Client {
	c := *hc
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Host != via[0].URL.Host {
			return errCrossHost
		}

		if hc.CheckRedirect != nil {
			return hc.CheckRedirect(req, via)
		}

		if len(via) >= defaultLimit {
			return errRedirects
		}

		return nil
	}

	return &c
}

type Response struct {
	Status int
	Body   []byte
}

func Get(ctx context.Context, hc *http.Client, rawURL string, header http.Header) (Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, http.NoBody)
	if err != nil {
		return Response{}, fmt.Errorf("httpmeta: %w", err)
	}

	req.Header = header.Clone()
	if req.Header == nil {
		req.Header = http.Header{}
	}

	resp, err := hc.Do(req)
	if err != nil {
		if errors.Is(err, errCrossHost) {
			return Response{}, sources.ErrNoMetadata
		}

		return Response{}, fmt.Errorf("httpmeta: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return Response{}, fmt.Errorf("httpmeta: %w", err)
	}

	return Response{Status: resp.StatusCode, Body: body}, nil
}

func Pause(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return fmt.Errorf("httpmeta: %w", ctx.Err())
	case <-t.C:
		return nil
	}
}

func StatusError(status int) error {
	return fmt.Errorf("httpmeta: %w: %d", ErrStatus, status)
}
