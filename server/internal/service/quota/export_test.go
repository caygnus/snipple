package quota

import "time"

func SetNow(s QuotaService, now time.Time) { s.(*quotaService).now = func() time.Time { return now } } //nolint:errcheck // the test built it
