// Package fetcher is the fetcher lane: Module is the worker side, ServerModule the fetcher mode's service.
package fetcher

import "go.uber.org/fx"

// Module is where the fetcher lane adds its workers; empty until Lane 2 fills it.
func Module() fx.Option { return fx.Module("fetcher") } //nolint:ireturn // fx modules are only available as fx.Option
