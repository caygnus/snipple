package youtube

import (
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
)

func policy() sources.Policy {
	return sources.Policy{
		MinDelay: 3 * time.Second, MaxDelay: 8 * time.Second,
		BlockedBy: []string{"Sign in to confirm you"},
		Names:     []string{"youtube"},
	}
}

//nolint:revive,gocritic // the pair is fixed by sources.FetchPolicy
func (Adapter) Pace() (time.Duration, time.Duration) { return policy().Pace() }

func (Adapter) Blocked(stderr string) bool { return policy().Blocked(stderr) }

func (Adapter) Extractors() []string { return policy().Extractors() }
