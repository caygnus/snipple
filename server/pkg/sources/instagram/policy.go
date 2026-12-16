package instagram

import (
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
)

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 20 * time.Second, MaxDelay: 45 * time.Second,
		BlockedBy: []string{"empty media response", "rate-limit for accessing posts anonymously"},
		Names:     []string{"instagram.*"},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }
