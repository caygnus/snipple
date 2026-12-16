package logger

import (
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
)

func NewLogger(cfg *config.Configuration) (*zap.Logger, error) {
	if !cfg.Logging.Enabled {
		return zap.NewNop(), nil
	}

	level, err := zap.ParseAtomicLevel(cfg.Logging.Level)
	if err != nil {
		return nil, err
	}

	logConfig := zap.NewProductionConfig()
	logConfig.Level = level
	logConfig.OutputPaths = []string{"stdout"}

	return logConfig.Build()
}

func NewStartupLogger() (fxevent.Logger, error) { //nolint:ireturn // fx.WithLogger takes a constructor of this interface
	logConfig := zap.NewProductionConfig()
	logConfig.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	logConfig.DisableStacktrace = true

	log, err := logConfig.Build()
	if err != nil {
		return nil, err
	}

	return &fxevent.ZapLogger{Logger: log}, nil
}
