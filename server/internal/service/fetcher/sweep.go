package fetcher

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/pkg/fetch"
	"github.com/omkar273/snipple/server/pkg/media"
)

const (
	mediaRetention = 24 * time.Hour
	sweepInterval  = time.Hour
	httpTimeout    = 30 * time.Second
)

type MediaSweepWorker struct {
	river.WorkerDefaults[jobs.MediaSweep]

	store  *media.Store
	logger *zap.Logger
}

func newSweepWorker(store *media.Store, logger *zap.Logger) *MediaSweepWorker {
	return &MediaSweepWorker{store: store, logger: logger}
}

func (w *MediaSweepWorker) Work(context.Context, *river.Job[jobs.MediaSweep]) error {
	var errs []error

	removed := lo.Sum(lo.FilterMap([]string{"items/", "imports/", "tmp/"}, func(prefix string, _ int) (int, bool) {
		n, err := w.store.Sweep(mediaRetention, prefix)
		errs = append(errs, err)

		return n, err == nil
	}))

	w.logger.Info("media_swept", zap.Int("removed", removed))

	return errors.Join(errs...)
}

func RegisterFetch(w *FetchWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func RegisterSweep(w *MediaSweepWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{river.NewPeriodicJob(
		river.PeriodicInterval(sweepInterval),
		func() (river.JobArgs, *river.InsertOpts) { return jobs.MediaSweep{}, nil },
		nil,
	)}
}

func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("fetcher", fetch.Module(), fx.Provide(
		newFetchConfig, func() *http.Client { return &http.Client{Timeout: httpTimeout} }, NewPacing, NewFetchWorker, newSweepWorker,
	))
}
