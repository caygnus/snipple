package items

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

const (
	pruneAbove = 10_000
	idleAfter  = 10 * time.Minute
)

type limiter struct {
	mu        sync.Mutex
	perMinute int
	users     map[uuid.UUID]*userLimit
}

type userLimit struct {
	r    *rate.Limiter
	seen time.Time
}

func newLimiter(perMinute int) *limiter {
	return &limiter{perMinute: perMinute, users: map[uuid.UUID]*userLimit{}}
}

func (l *limiter) allow(userID uuid.UUID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	if len(l.users) > pruneAbove {
		for id, u := range l.users {
			if now.Sub(u.seen) > idleAfter {
				delete(l.users, id)
			}
		}
	}

	u, ok := l.users[userID]
	if !ok {
		u = &userLimit{r: rate.NewLimiter(rate.Limit(l.perMinute)/60, l.perMinute)}
		l.users[userID] = u
	}

	u.seen = now

	return u.r.AllowN(now, 1)
}
