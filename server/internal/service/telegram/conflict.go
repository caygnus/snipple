package telegram

import (
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	pollTimeout      = time.Minute
	pollClientMargin = 5 * time.Second
	conflictBase     = 5 * time.Second
	conflictCap      = time.Minute
	getUpdatesSuffix = "/getUpdates"
	jitterFloorPct   = 80
	jitterSpanPct    = 41
)

type conflictClient struct {
	inner *http.Client
	base  time.Duration
	cap   time.Duration

	mu      sync.Mutex
	delay   time.Duration
	pending time.Duration
	waits   []time.Duration

	conflict atomic.Bool
}

func newConflictClient() *conflictClient {
	return &conflictClient{
		inner: &http.Client{Timeout: pollTimeout + pollClientMargin},
		base:  conflictBase,
		cap:   conflictCap,
	}
}

func (c *conflictClient) Do(req *http.Request) (*http.Response, error) {
	if !strings.HasSuffix(req.URL.Path, getUpdatesSuffix) {
		return c.inner.Do(req) //nolint:gosec // the library builds the request to the configured Telegram URL
	}

	if err := c.wait(req); err != nil {
		return nil, err
	}

	resp, err := c.inner.Do(req) //nolint:gosec // the library builds the request to the configured Telegram URL
	if err != nil {
		c.conflict.Store(false)

		return nil, err
	}

	c.record(resp.StatusCode == http.StatusConflict)

	return resp, nil
}

func (c *conflictClient) wait(req *http.Request) error {
	c.mu.Lock()
	d := c.pending
	c.mu.Unlock()

	if d <= 0 {
		return nil
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-t.C:
		return nil
	case <-req.Context().Done():
		return req.Context().Err()
	}
}

func (c *conflictClient) record(conflict bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.conflict.Store(conflict)

	if !conflict {
		c.delay, c.pending = 0, 0

		return
	}

	c.delay = min(max(2*c.delay, c.base), c.cap)
	c.pending = time.Duration(int64(c.delay) * (jitterFloorPct + rand.Int64N(jitterSpanPct)) / 100) //nolint:gosec // retry jitter, not security
	c.waits = append(c.waits, c.pending)
}

func (c *conflictClient) pendingWait() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.pending
}
