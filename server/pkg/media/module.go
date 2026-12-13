package media

import "go.uber.org/fx"

// Config is where the store lives; the host builds it from its own settings.
type Config struct{ Dir string }

// Module provides *Store from a Config the host supplies.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("media", fx.Provide(func(c Config) *Store { return New(c.Dir) }))
}
