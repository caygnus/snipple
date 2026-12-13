// Package imports is the imports lane's module, empty until the lane fills it.
package imports

import "go.uber.org/fx"

// Module is where the imports lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("imports") } //nolint:ireturn // fx modules are only available as fx.Option
