// Package telegram is the telegram push channel; its body comes with its lane.
package telegram

import "go.uber.org/fx"

// Module is empty until the lane fills it with its concrete Sender.
func Module() fx.Option { return fx.Module("notifications/telegram") } //nolint:ireturn // fx modules are only available as fx.Option
