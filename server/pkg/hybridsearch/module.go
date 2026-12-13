package hybridsearch

import "go.uber.org/fx"

func Module() fx.Option { return fx.Module("hybridsearch") } //nolint:ireturn // fx modules are only available as fx.Option
