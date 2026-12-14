package resurface

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
)

const (
	ageCapDays     = 365
	maxCoefficient = 10
	relatedFloor   = 0.3
	relatedSpan    = 0.5
	weightParts    = 3
)

type candidate = domain.DigestCandidate

type weights struct{ Ka, Ko, Ks float64 } //nolint:forbidigo // sampling coefficients, not money

//nolint:gochecknoglobals // a read-only default
var defaultWeights = weights{2, 1, 2}

func parseWeights(s string) weights {
	parts := strings.Split(s, ",")
	if len(parts) != weightParts {
		return defaultWeights
	}

	vals := make([]float64, 0, weightParts) //nolint:forbidigo // sampling coefficients, not money

	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64) //nolint:forbidigo // coefficients are tuning knobs, not money
		if err != nil || math.IsNaN(v) || v < 0 || v > maxCoefficient {
			return defaultWeights
		}

		vals = append(vals, v)
	}

	return weights{Ka: vals[0], Ko: vals[1], Ks: vals[2]}
}

//nolint:forbidigo // a sampling weight, not money
func weight(c candidate, now time.Time, w weights) float64 {
	age := min(now.Sub(c.SavedAt).Hours()/24, ageCapDays) / ageCapDays //nolint:mnd // hours per day
	age = max(age, 0)
	opened := lo.Ternary(c.Opened, 0.0, 1.0)
	related := min(max((c.Related-relatedFloor)/relatedSpan, 0), 1)

	return 1 + w.Ka*age + w.Ko*opened + w.Ks*related
}

func pick(cands []candidate, now time.Time, w weights, r *rand.Rand, n int) []string {
	type keyed struct {
		id  string
		key float64 //nolint:forbidigo // sampling key, not money
	}

	keys := lo.Map(cands, func(c candidate, _ int) keyed {
		return keyed{id: c.ID, key: math.Pow(1-r.Float64(), 1/weight(c, now, w))} //nolint:forbidigo // sampling key, not money
	})
	slices.SortStableFunc(keys, func(a, b keyed) int {
		switch {
		case a.key > b.key:
			return -1
		case a.key < b.key:
			return 1
		}

		return 0
	})

	return lo.Map(keys[:min(n, len(keys))], func(k keyed, _ int) string { return k.id })
}

func seedFor(now time.Time, userID uuid.UUID) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(now.UnixNano()), binary.BigEndian.Uint64(userID[8:]))) //nolint:gosec // seed, not a security value
}
