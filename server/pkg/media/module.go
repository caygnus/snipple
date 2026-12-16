package media

import "go.uber.org/fx"

type Config struct{ Dir string }

func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("media", fx.Provide(func(c Config) *Store { return New(c.Dir) }))
}
