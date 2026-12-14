package main

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
)

func TestModesResolve(t *testing.T) {
	for _, mode := range []string{config.ModeAPI, config.ModeWorker, config.ModeFetcher} {
		t.Run(mode, func(t *testing.T) {
			require.NotEmpty(t, modeOptions(mode))
			require.NoError(t, fx.ValidateApp(fx.NopLogger, fx.Supply(zap.NewNop()), fx.Options(modeOptions(mode)...)))
		})
	}
}
