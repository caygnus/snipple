package payments

import "go.uber.org/fx"

func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("payments", fx.Provide(fx.Annotate(NewDodo, fx.As(new(Provider)))))
}
