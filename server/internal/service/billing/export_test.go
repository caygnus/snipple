package billing

import (
	"github.com/riverqueue/river"

	"github.com/omkar273/snipple/server/internal/domain/jobs"
)

func NewRequeueWorker(s BillingService) river.Worker[jobs.RequeueOverQuota] {
	return &requeueWorker{service: s}
}
