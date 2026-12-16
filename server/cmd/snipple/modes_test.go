package main

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
)

func TestModesResolve(t *testing.T) {
	for mode, start := range serverModes {
		t.Run(mode, func(t *testing.T) {
			require.NoError(t, fx.ValidateApp(fx.NopLogger, fx.Supply(&config.Configuration{}, zap.NewNop()), providers(), start))
		})
	}
}
