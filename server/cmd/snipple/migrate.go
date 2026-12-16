package main

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
)

const migrateTimeout = 5 * time.Minute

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
