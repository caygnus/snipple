package imports

import (
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/pkg/sources"
)

const iconPath = "/platform-icons/"

var iconName = regexp.MustCompile(`^[a-z0-9-]+\.svg$`)

type Platform struct {
	Slug    string
	Name    string
	IconURL string
}

func (s *Service) Platforms() []Platform {
	out := lo.Map(s.registry.All(), func(i sources.Info, _ int) Platform {
		return Platform{Slug: i.Slug, Name: i.Name, IconURL: s.cfg.Server.PublicURL + iconPath + i.Slug + ".svg"}
	})

	slices.SortFunc(out, func(a, b Platform) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })

	return out
}

func (s *Service) IconHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("slug")
		if !iconName.MatchString(name) {
			http.NotFound(w, r)

			return
		}

		a, ok := s.registry.Lookup(strings.TrimSuffix(name, ".svg"))
		if !ok {
			http.NotFound(w, r)

			return
		}

		h := w.Header()
		h.Set("Content-Type", "image/svg+xml")
		h.Set("Cache-Control", "public, max-age=86400")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")

		_, _ = w.Write(a.Info().Icon)
	})
}
