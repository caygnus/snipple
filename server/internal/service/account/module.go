// Package account is the account lane's module, empty until the lane fills it.
package account

import "go.uber.org/fx"

// Module is where the account lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("account") } //nolint:ireturn // fx modules are only available as fx.Option
