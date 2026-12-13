// Package pipeline is the pipeline lane's module, empty until the lane fills it.
package pipeline

import "go.uber.org/fx"

// Module is where the pipeline lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("pipeline") } //nolint:ireturn // fx modules are only available as fx.Option
