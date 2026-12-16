package app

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

	"github.com/omkar273/snipple/server/internal/analytics"
)

type jobOutcome string

const (
	outcomeOK        jobOutcome = "ok"
	outcomeSnoozed   jobOutcome = "snoozed"
	outcomeError     jobOutcome = "error"
	outcomeCancelled jobOutcome = "cancelled" //nolint:misspell // the logged outcome is spelled so
)

var errPanic = errors.New("job panicked")

func jobLogging(an *analytics.Client, logger *zap.Logger) river.WorkerMiddlewareFunc {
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
				zap.Int64("duration_ms", time.Since(start).Milliseconds()), zap.String("outcome", string(outcome)))...)

			if recovered != nil {
				panic(recovered) //nolint:forbidigo // re-raise after reporting, so River records the panic
			}
		}()

		return doInner(ctx)
	})
}

func outcomeOf(err error) jobOutcome {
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
