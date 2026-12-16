package fcm

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("notifications/fcm", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option
