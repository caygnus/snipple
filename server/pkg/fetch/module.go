package fetch

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("fetch", fx.Provide(NewClient)) } //nolint:ireturn // fx modules are only available as fx.Option
