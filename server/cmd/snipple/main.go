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
// A-07 adds each mode's modules to modeOptions.
func run(mode string, logger *zap.Logger) error {
	app := fx.New(
		fx.NopLogger,
		fx.Supply(logger),
		fx.Provide(config.New),
		fx.Invoke(func(cfg *config.Configuration) error { return cfg.Check(mode) }),
		fx.Options(modeOptions(mode)...),
		// Requests in flight get 10 s, then their connections close.
		fx.StopTimeout(10*time.Second),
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

// modeOptions is what each mode starts on top of config; A-07 fills it in.
func modeOptions(string) []fx.Option { return nil }
