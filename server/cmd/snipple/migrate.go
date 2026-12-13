package main

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/config"
	"github.com/caygnus/snipple/server/internal/db"
)

// migrateTimeout bounds one deploy-step run.
const migrateTimeout = 5 * time.Minute

// runMigrate is the migrate mode: a deploy step with owner credentials, no fx graph.
func runMigrate(logger *zap.Logger) error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	if err := cfg.Check(config.ModeMigrate); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout) //nolint:forbidigo // a deploy step is its own root
	defer cancel()

	return db.Migrate(ctx, cfg.Database.MigrateURL, cfg.Database.AppRWPassword, logger)
}
