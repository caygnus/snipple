package telegram

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("notify-telegram", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option
