// Package mcp is the mcp lane's module, empty until the lane fills it.
package mcp

import "go.uber.org/fx"

// Module is where the mcp lane adds its handlers, routes, workers and jobs.
func Module() fx.Option { return fx.Module("mcp") } //nolint:ireturn // fx modules are only available as fx.Option
