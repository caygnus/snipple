// Package analytics sends errors, product events and flag reads to PostHog. It
// does nothing without a key, and every method is safe on a nil *Client.
package analytics

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/posthog/posthog-go"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/config"
	"github.com/caygnus/snipple/server/internal/reqctx"
)

// optOutTTL is how long one user's share_usage_data answer is reused.
const optOutTTL = 5 * time.Minute

// UsageOptOut reports whether a user turned "Share usage data" off. A-07 provides
// the real one; this package takes a function because the pool comes later.
type UsageOptOut func(ctx context.Context, userID uuid.UUID) (optedOut bool, err error)

type cached struct {
	optedOut bool
	at       time.Time
}

// Client is the PostHog client. The zero value, Nop() and nil send nothing.
type Client struct {
	ph          posthog.Client
	environment string
	optOut      UsageOptOut
	logger      *zap.Logger

	mu    sync.Mutex
	cache map[uuid.UUID]cached
}

// Nop returns a client that sends nothing, for tests.
func Nop() *Client { return &Client{} }

// New builds the client from posthog.* config; with no key it sends nothing.
func New(cfg *config.Configuration, optOut UsageOptOut, logger *zap.Logger) *Client {
	c := &Client{optOut: optOut, logger: logger, cache: map[uuid.UUID]cached{}}
	if cfg.PostHog.Key == "" {
		return c
	}

	ph, err := posthog.NewWithConfig(cfg.PostHog.Key, posthog.Config{
		Endpoint:  cfg.PostHog.Host,
		SecretKey: cfg.PostHog.PersonalAPIKey,
	})
	if err != nil {
		logger.Warn("posthog_disabled", zap.Error(err))

		return c
	}

	c.ph = ph
	c.environment = cfg.PostHog.Environment

	return c
}

func (c *Client) on() bool { return c != nil && c.ph != nil }

// Track sends an event from Events with only its allowed props, unless the user opted out.
func (c *Client) Track(ctx context.Context, userID uuid.UUID, event string, props map[string]any) {
	if !c.on() {
		return
	}

	allowed, known := Events[event]
	if !known {
		c.logger.Warn("analytics_event_dropped", zap.String("event", event))

		return
	}

	kept := posthog.NewProperties()

	for _, name := range slices.Sorted(maps.Keys(props)) {
		if !slices.Contains(allowed, name) {
			c.logger.Warn("analytics_prop_dropped", zap.String("event", event), zap.String("prop", name))

			continue
		}

		kept.Set(name, props[name])
	}

	if c.optedOut(ctx, userID) {
		return
	}

	kept.Set("environment", c.environment)

	_ = c.ph.Enqueue(posthog.Capture{DistinctId: userID.String(), Event: event, Properties: kept})
}

// optedOut answers from the cache for 5 minutes; a lookup error counts as opted out.
func (c *Client) optedOut(ctx context.Context, userID uuid.UUID) bool {
	c.mu.Lock()
	hit, ok := c.cache[userID]
	c.mu.Unlock()

	if ok && time.Since(hit.at) < optOutTTL {
		return hit.optedOut
	}

	out, err := c.optOut(ctx, userID)
	if err != nil {
		c.logger.Warn("analytics_optout_failed", zap.String("user_id", userID.String()), zap.Error(err))

		return true
	}

	c.mu.Lock()
	c.cache[userID] = cached{optedOut: out, at: time.Now()}
	c.mu.Unlock()

	return out
}

// CaptureError sends err as an exception with tags. The user is the distinct id
// when the request context has one; no user content is attached.
func (c *Client) CaptureError(ctx context.Context, err error, tags map[string]string) {
	if !c.on() {
		return
	}

	distinct := "server"
	if info := reqctx.From(ctx); info != nil && info.UserID != "" {
		distinct = info.UserID
	}

	exc := posthog.NewDefaultException(time.Now(), distinct, fmt.Sprintf("%T", err), err.Error())
	exc.Properties = posthog.NewProperties().Set("environment", c.environment)

	for k, v := range tags {
		exc.Properties.Set(k, v)
	}

	_ = c.ph.Enqueue(exc)
}

// FlagBool reads a boolean flag from the local copy; any failure returns def.
func (c *Client) FlagBool(_ context.Context, key string, userID uuid.UUID, def bool) bool {
	res := c.flag(key, userID)
	if res == nil || res.Variant != nil {
		return def
	}

	return res.Enabled
}

// FlagString reads a multivariate flag's variant; any failure returns def.
func (c *Client) FlagString(_ context.Context, key string, userID uuid.UUID, def string) string {
	res := c.flag(key, userID)
	if res == nil || res.Variant == nil {
		return def
	}

	return *res.Variant
}

func (c *Client) flag(key string, userID uuid.UUID) *posthog.FeatureFlagResult {
	if !c.on() {
		return nil
	}

	noEvent := false

	res, err := c.ph.GetFeatureFlagResult(posthog.FeatureFlagPayload{
		Key: key, DistinctId: userID.String(), OnlyEvaluateLocally: true, SendFeatureFlagEvents: &noEvent,
	})
	if err != nil {
		return nil
	}

	return res
}

// Close flushes the PostHog queue.
func (c *Client) Close() error {
	if !c.on() {
		return nil
	}

	return c.ph.Close()
}
