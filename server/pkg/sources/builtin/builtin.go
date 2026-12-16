package builtin

import (
	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/instagram"
	"github.com/omkar273/snipple/server/pkg/sources/linkedin"
	"github.com/omkar273/snipple/server/pkg/sources/reddit"
	"github.com/omkar273/snipple/server/pkg/sources/tiktok"
	"github.com/omkar273/snipple/server/pkg/sources/web"
	"github.com/omkar273/snipple/server/pkg/sources/x"
	"github.com/omkar273/snipple/server/pkg/sources/youtube"
)

func New(cfg sources.Config) *sources.Registry {
	return sources.NewRegistry(
		instagram.Adapter{},
		tiktok.Adapter{},
		youtube.Adapter{APIKey: cfg.YouTubeAPIKey},
		linkedin.Adapter{},
		x.Adapter{},
		reddit.Adapter{},
		web.Adapter{},
	)
}

//nolint:ireturn // fx modules are only available as fx.Option
func Module() fx.Option { return fx.Module("sources", fx.Provide(New)) }
