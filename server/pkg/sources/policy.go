package sources

import (
	"strings"
	"time"
)

type Policy struct {
	MinDelay, MaxDelay time.Duration
	BlockedBy          []string
	Names              []string
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (p Policy) Pace() (time.Duration, time.Duration) { return p.MinDelay, p.MaxDelay }

func (p Policy) Extractors() []string { return p.Names }

func (p Policy) Blocked(stderr string) bool {
	low := strings.ToLower(stderr)
	for _, s := range p.BlockedBy {
		if strings.Contains(low, strings.ToLower(s)) {
			return true
		}
	}

	return false
}
