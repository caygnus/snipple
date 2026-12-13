package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
)

// Outcomes logged by the middleware.
const (
	outcomeOK        = "ok"
	outcomeSnoozed   = "snoozed"
	outcomeError     = "error"
	outcomeCancelled = "cancelled" //nolint:misspell // the logged outcome is spelled so
)

var errPanic = errors.New("job panicked")

// LoggingMiddleware logs job_started and job_finished for every job and reports errors and panics to PostHog.
func LoggingMiddleware(an *analytics.Client, logger *zap.Logger) rivertype.WorkerMiddleware { //nolint:ireturn // River takes its middleware as an interface
	return river.WorkerMiddlewareFunc(func(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) (err error) {
		start := time.Now()

		fields := []zap.Field{
			zap.String("job_kind", job.Kind), zap.Int64("job_id", job.ID), zap.Int("attempt", job.Attempt),
		}

		var args struct {
			UserID uuid.UUID `json:"user_id"`
		}

		if json.Unmarshal(job.EncodedArgs, &args) == nil && args.UserID != uuid.Nil {
			fields = append(fields, zap.String("user_id", args.UserID.String()))
		}

		logger.Info("job_started", fields...)

		defer func() {
			recovered := recover()
			if recovered != nil {
				err = fmt.Errorf("%w: %v", errPanic, recovered)
			}

			outcome := outcomeOf(err)
			if outcome == outcomeError {
				an.CaptureError(ctx, err, map[string]string{"job_id": strconv.FormatInt(job.ID, 10), "job_kind": job.Kind})
			}

			logger.Info("job_finished", append(fields,
				zap.Int64("duration_ms", time.Since(start).Milliseconds()), zap.String("outcome", outcome))...)

			if recovered != nil {
				panic(recovered) //nolint:forbidigo // re-raise after reporting, so River records the panic
			}
		}()

		return doInner(ctx)
	})
}

func outcomeOf(err error) string {
	if err == nil {
		return outcomeOK
	}

	if _, ok := errors.AsType[*rivertype.JobSnoozeError](err); ok {
		return outcomeSnoozed
	}

	if _, ok := errors.AsType[*rivertype.JobCancelError](err); ok {
		return outcomeCancelled
	}

	return outcomeError
}
