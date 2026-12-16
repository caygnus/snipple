package sources

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

var ErrInvalidURL = errors.New("invalid url")

var ErrInvalidPlatform = errors.New("invalid platform slug")

const maxURLLen = 2048

type Ref struct {
	Original, Canonical, Platform, ExternalID string
	NeedsResolve                              bool
}

type Registry struct {
	adapters []Adapter
}

func NewRegistry(adapters ...Adapter) *Registry { return &Registry{adapters: adapters} }

//nolint:ireturn // the registry stores adapters behind their interface
func (r *Registry) Lookup(slug string) (Adapter, bool) {
	for _, a := range r.adapters {
		if a.Info().Slug == slug {
			return a, true
		}
	}

	return nil, false
}

func (r *Registry) All() []Info {
	out := make([]Info, len(r.adapters))
	for i, a := range r.adapters {
		out[i] = a.Info()
	}

	return out
}

func (r *Registry) Parse(raw string) (Ref, error) {
	u, err := validate(raw)
	if err != nil {
		return Ref{}, err
	}

	for _, a := range r.adapters {
		if !a.Match(u) {
			continue
		}

		id, canonical, resolve, err := a.Canonical(u)
		if err != nil {
			return Ref{}, fmt.Errorf("%s: %w", a.Info().Slug, err)
		}

		return Ref{raw, canonical, a.Info().Slug, id, resolve}, nil
	}

	return Ref{}, fmt.Errorf("%w: no adapter matches", ErrInvalidURL)
}

func validate(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxURLLen {
		return nil, fmt.Errorf("%w: unparseable or longer than %d", ErrInvalidURL, maxURLLen)
	}

	host := strings.ToLower(u.Hostname())
	_, ipErr := netip.ParseAddr(host)

	switch {
	case u.Scheme != "http" && u.Scheme != "https":
		return nil, fmt.Errorf("%w: scheme must be http or https", ErrInvalidURL)
	case host == "":
		return nil, fmt.Errorf("%w: no host", ErrInvalidURL)
	case ipErr == nil:
		return nil, fmt.Errorf("%w: ip literal host", ErrInvalidURL)
	case host == "localhost" || strings.HasSuffix(host, ".localhost"):
		return nil, fmt.Errorf("%w: localhost", ErrInvalidURL)
	}

	return u, nil
}

const webSlug = "web"

func Normalize(p SavedPost, r *Registry) (SavedPost, Ref, error) {
	if p.Platform != "" && !validSlug(p.Platform) {
		return p, Ref{}, fmt.Errorf("%w: %q", ErrInvalidPlatform, p.Platform)
	}

	ref, err := r.Parse(p.URL)
	if err != nil {
		return p, Ref{}, err
	}

	if _, known := r.Lookup(p.Platform); p.Platform != "" && !known {
		web, ok := r.Lookup(webSlug)
		if !ok {
			return p, Ref{}, fmt.Errorf("%w: no web adapter", ErrInvalidURL)
		}

		ref, err = NewRegistry(web).Parse(p.URL)
		if err != nil {
			return p, Ref{}, err
		}

		ref.Platform = p.Platform
	}

	if p.Platform == "" {
		p.Platform = ref.Platform
	}

	if p.ExternalID == "" {
		p.ExternalID = ref.ExternalID
	}

	return p, ref, nil
}

func validSlug(s string) bool {
	if s == "" || len(s) > 40 {
		return false
	}

	for i, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-' && i > 0:
		default:
			return false
		}
	}

	return true
}
