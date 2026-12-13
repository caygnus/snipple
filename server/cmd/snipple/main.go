// Command snipple is the Snipple server binary: api, worker, fetcher, migrate or openapi.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"go.uber.org/dig"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/config"
)

var errStopped = errors.New("stopped after a failure")

func main() {
	modes := []string{config.ModeAPI, config.ModeWorker, config.ModeFetcher, config.ModeMigrate, config.ModeOpenAPI}
	if len(os.Args) != 2 || !slices.Contains(modes, os.Args[1]) {
		fmt.Fprintln(os.Stderr, "usage: snipple <api|worker|fetcher|migrate|openapi>")
		os.Exit(2)
	}

	// openapi needs no logger, config or database.
	if os.Args[1] == config.ModeOpenAPI {
		if err := runOpenAPI(); err != nil {
			fmt.Fprintln(os.Stderr, "openapi_failed", err)
			os.Exit(1)
		}

		return
	}

	logConfig := zap.NewProductionConfig()
	logConfig.OutputPaths = []string{"stdout"}

	logger, err := logConfig.Build()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logger_failed", err)
		os.Exit(1)
	}

	if os.Args[1] == config.ModeMigrate {
		err = runMigrate(logger)
	} else {
		err = run(os.Args[1], logger)
	}

	if err != nil {
		// The config error names a variable, never its value.
		logger.Error("process_crashed", zap.String("mode", os.Args[1]), zap.Error(err))
	}

	_ = logger.Sync()

	if err != nil {
		os.Exit(1)
	}
}

// run builds the fx graph for mode, serves until SIGINT or SIGTERM, then stops it.
func run(mode string, logger *zap.Logger) error {
	app := fx.New(
		fx.NopLogger,
		fx.Supply(logger),
		fx.Options(modeOptions(mode)...),
		fx.StopTimeout(stopTimeout(mode)),
	)

	startCtx, cancelStart := context.WithTimeout(context.Background(), app.StartTimeout())
	defer cancelStart()

	if err := app.Start(startCtx); err != nil {
		// Drop fx's wrapping, which names source files, and keep our error.
		return dig.RootCause(err)
	}

	signal := <-app.Wait()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancelStop()

	// A drain past the stop timeout closes the connections and still exits 0.
	if err := app.Stop(stopCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	if signal.ExitCode != 0 {
		return fmt.Errorf("%w: exit code %d", errStopped, signal.ExitCode)
	}

	return nil
}

// stopTimeout is how long a stop may take: requests in flight get 10 s, but a worker lets running jobs finish
// (under Kamal's stop_wait_time of 120 s).
func stopTimeout(mode string) time.Duration {
	if mode == config.ModeWorker {
		return 115 * time.Second
	}

	return 10 * time.Second
}
