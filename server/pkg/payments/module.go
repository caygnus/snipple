package payments

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("payments") } //nolint:ireturn // fx modules are only available as fx.Option
