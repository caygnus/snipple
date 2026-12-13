// Package ask is the ask lane's module, empty until the lane fills it.
package ask

import "go.uber.org/fx"

// Module is where the ask lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("ask") } //nolint:ireturn // fx modules are only available as fx.Option
