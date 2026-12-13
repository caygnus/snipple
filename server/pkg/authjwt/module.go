package authjwt

import (
	"context"

	"go.uber.org/fx"
)

func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Provide(func(lc fx.Lifecycle, cfg Config) (*Verifier, error) {
		ctx, cancel := context.WithCancel(context.Background()) //nolint:forbidigo // the cache outlives start-up and stops with the app
		lc.Append(fx.Hook{OnStop: func(context.Context) error {
			cancel()

			return nil
		}})

		return New(ctx, cfg)
	})
}
