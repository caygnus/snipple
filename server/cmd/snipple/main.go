package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"go.uber.org/dig"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
)

var errStopped = errors.New("stopped after a failure")

func main() {
	modes := []string{config.ModeAPI, config.ModeWorker, config.ModeFetcher, config.ModeMigrate, config.ModeOpenAPI}
	if len(os.Args) != 2 || !slices.Contains(modes, os.Args[1]) {
		fmt.Fprintln(os.Stderr, "usage: snipple <api|worker|fetcher|migrate|openapi>")
		os.Exit(2)
	}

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
		logger.Error("process_crashed", zap.String("mode", os.Args[1]), zap.Error(err))
	}

	_ = logger.Sync()

	if err != nil {
		os.Exit(1)
	}
}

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
		return dig.RootCause(err)
	}

	signal := <-app.Wait()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancelStop()

	if err := app.Stop(stopCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	if signal.ExitCode != 0 {
		return fmt.Errorf("%w: exit code %d", errStopped, signal.ExitCode)
	}

	return nil
}

func stopTimeout(mode string) time.Duration {
	if mode == config.ModeWorker {
		return 115 * time.Second
	}

	return 10 * time.Second
}

const migrateTimeout = 5 * time.Minute

func runMigrate(logger *zap.Logger) error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	if err := cfg.Check(config.ModeMigrate); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout)
	defer cancel()

	return db.Migrate(ctx, cfg.Database.MigrateURL, cfg.Database.AppRWPassword, logger)
}

func runOpenAPI() error {
	files, err := api.Spec()
	if err != nil {
		return err
	}

	out := map[string][]byte{
		filepath.Join("..", "api", "openapi.yaml"):                  files.OpenAPI,
		filepath.Join("..", "api", "schemas", "saved-post.v1.json"): files.SavedPost,
	}

	for path, data := range out {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
		}

		if err := os.WriteFile(path, data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}
