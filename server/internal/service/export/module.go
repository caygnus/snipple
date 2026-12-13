// Package export is the export lane's module, empty until the lane fills it.
package export

import "go.uber.org/fx"

// Module is where the export lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("export") } //nolint:ireturn // fx modules are only available as fx.Option
