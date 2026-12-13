// Package builtin registers the seven built-in adapters. It sits beside sources, not inside it,
// because the adapters import sources and Go forbids the cycle.
package builtin

import (
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/pkg/sources"
	"github.com/caygnus/snipple/server/pkg/sources/instagram"
	"github.com/caygnus/snipple/server/pkg/sources/linkedin"
	"github.com/caygnus/snipple/server/pkg/sources/reddit"
	"github.com/caygnus/snipple/server/pkg/sources/tiktok"
	"github.com/caygnus/snipple/server/pkg/sources/web"
	"github.com/caygnus/snipple/server/pkg/sources/x"
	"github.com/caygnus/snipple/server/pkg/sources/youtube"
)

func New(cfg sources.Config) *sources.Registry {
	return sources.NewRegistry(
		instagram.Adapter{}, tiktok.Adapter{}, youtube.Adapter{APIKey: cfg.YouTubeAPIKey},
		linkedin.Adapter{}, x.Adapter{}, reddit.Adapter{}, web.Adapter{},
	)
}

//nolint:ireturn // fx modules are only available as fx.Option
func Module() fx.Option { return fx.Module("sources", fx.Provide(New)) }
