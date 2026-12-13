// Package public is the public lane's module, empty until the lane fills it.
package public

import "go.uber.org/fx"

// Module is where the public lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("public") } //nolint:ireturn // fx modules are only available as fx.Option
