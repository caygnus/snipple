// Package hybridsearch is a block skeleton; its lane fills it.
package hybridsearch

import "go.uber.org/fx"

// Module is empty until the owning lane fills it.
func Module() fx.Option { return fx.Module("hybridsearch") } //nolint:ireturn // fx modules are only available as fx.Option
