package billing

import (
	"time"

	"github.com/omkar273/snipple/server/pkg/payments"
)

const (
	planPaid = "paid"
	planFree = "free"
)

func decide(status payments.Status, periodEnd time.Time, storedPaidUntil *time.Time, now time.Time) (string, *time.Time) { //nolint:unused // the webhook and sync callers land in L7-04, L7-05a, L7-06, L7-07
	if status == payments.StatusActive {
		return planPaid, &periodEnd
	}

	if storedPaidUntil != nil && now.Before(*storedPaidUntil) {
		return planPaid, storedPaidUntil
	}

	return planFree, storedPaidUntil
}
