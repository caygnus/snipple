package fetch

import "time"

const (
	InFlightHold  = 200 * time.Second
	firstBackoff  = 30 * time.Minute
	maxBackoff    = 24 * time.Hour
	backoffFactor = 2
)

type Gap struct {
	Min, Max time.Duration
	Serial   bool
}

type State struct {
	NextAllowedAt, PausedUntil time.Time
	Backoff                    time.Duration
}

func Acquire(s State, g Gap, now time.Time) (State, time.Duration) {
	until := s.NextAllowedAt
	if s.PausedUntil.After(until) {
		until = s.PausedUntil
	}

	if wait := until.Sub(now); wait > 0 {
		return s, wait
	}

	if g.Serial {
		s.NextAllowedAt = now.Add(InFlightHold + g.Max)
	}

	return s, 0
}

func Release(s State, g Gap, now time.Time, u float64) State { //nolint:forbidigo // u is a random fraction in [0,1)
	s.NextAllowedAt = now.Add(g.Min + time.Duration(u*float64(g.Max-g.Min))) //nolint:forbidigo // scaling a duration by a random fraction

	return s
}

func Block(s State, now time.Time) (State, time.Time) {
	s.Backoff = min(max(s.Backoff*backoffFactor, firstBackoff), maxBackoff)
	s.PausedUntil = now.Add(s.Backoff)

	return s, s.PausedUntil
}

func OK(s State) State {
	s.Backoff = 0

	return s
}
