// Package resurface is the resurface lane's module, empty until the lane fills it.
package resurface

import "go.uber.org/fx"

// Module is where the resurface lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("resurface") } //nolint:ireturn // fx modules are only available as fx.Option
