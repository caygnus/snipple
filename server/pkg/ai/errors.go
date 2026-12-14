package ai

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

var (
	ErrDisabled   = errors.New("ai: disabled")
	ErrPermanent  = errors.New("ai: permanent failure")
	errTransient  = errors.New("ai: transient failure")
	errBadRequest = errors.New("ai: request needs a json schema")
	errNoSpend    = errors.New("ai: spend store is required")
)

type Reason string

const (
	ReasonCircuitOpen Reason = "circuit_open"
	ReasonSpendCap    Reason = "spend_cap"
)

type UnavailableError struct {
	RetryAt time.Time
	Reason  Reason
}

func (e *UnavailableError) Error() string {
	return fmt.Sprintf("ai: unavailable (%s) until %s", e.Reason, e.RetryAt.Format(time.RFC3339))
}

func classify(status int, note string) error {
	switch {
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests,
		status == http.StatusUnauthorized, status == http.StatusForbidden, status >= 500:
		return fmt.Errorf("%w: status %d", errTransient, status)
	case status >= 400:
		return fmt.Errorf("%w: %s (status %d)", ErrPermanent, note, status)
	}

	return nil
}
