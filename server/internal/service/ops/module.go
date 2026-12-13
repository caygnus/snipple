// Package ops is the ops lane's module, empty until the lane fills it.
package ops

import "go.uber.org/fx"

// Module is where the ops lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("ops") } //nolint:ireturn // fx modules are only available as fx.Option
