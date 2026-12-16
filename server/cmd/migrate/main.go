package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/logger"
)

const timeout = 5 * time.Minute

func main() {
	if err := migrate(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate_failed:", err)
		os.Exit(1)
	}
}

func migrate() error {
	cfg, err := config.New()
	if err != nil {
		return err
	}

	if err := cfg.CheckMigrate(); err != nil {
		return err
	}

	log, err := logger.NewLogger(cfg)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return db.Migrate(ctx, cfg.Database.MigrateURL, cfg.Database.AppRWPassword, log)
}
