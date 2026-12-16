package ai

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("ai", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option
