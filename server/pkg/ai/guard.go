package ai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

func (c *Client) today() time.Time {
	return c.cfg.Now().UTC().Truncate(24 * time.Hour)
}

func (c *Client) admit(ctx context.Context) error {
	if !c.cfg.Enabled {
		return ErrDisabled
	}
	c.mu.Lock()
	openUntil := c.openUntil
	c.mu.Unlock()
	if c.cfg.Now().Before(openUntil) {
		return &UnavailableError{RetryAt: openUntil, Reason: ReasonCircuitOpen}
	}
	day := c.today()
	spent, err := c.spend.SpentOn(ctx, day)
	if err != nil {
		return fmt.Errorf("ai: read spend: %w", err)
	}
	if decimal.NewFromInt(spent).GreaterThanOrEqual(c.cfg.DailyBudgetUSD.Mul(decimal.NewFromInt(microsPerUSD))) {
		return &UnavailableError{RetryAt: day.Add(24 * time.Hour), Reason: ReasonSpendCap}
	}

	return nil
}

func (c *Client) settle(err error, refused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case errors.Is(err, errTransient):
		c.failures++
		if c.failures >= c.cfg.BreakerFailures {
			c.openUntil = c.cfg.Now().Add(c.cfg.BreakerOpen)
		}
	case err == nil && !refused:
		c.failures = 0
	}
}
