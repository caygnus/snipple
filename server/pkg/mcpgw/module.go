package mcpgw

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("mcpgw") } //nolint:ireturn // fx modules are only available as fx.Option
