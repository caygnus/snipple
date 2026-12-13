// Package collections is the collections lane's module, empty until the lane fills it.
package collections

import "go.uber.org/fx"

// Module is where the collections lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("collections") } //nolint:ireturn // fx modules are only available as fx.Option
