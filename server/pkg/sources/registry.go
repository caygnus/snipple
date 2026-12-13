package sources

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

// ErrInvalidURL marks a URL we refuse to save or fetch.
var ErrInvalidURL = errors.New("invalid url")

// ErrInvalidPlatform marks a platform that is not a valid slug.
var ErrInvalidPlatform = errors.New("invalid platform slug")

const maxURLLen = 2048

// Ref is a parsed URL: the verbatim original, the dedupe key and the platform's id.
type Ref struct {
	Original, Canonical, Platform, ExternalID string
	NeedsResolve                              bool
}

// Registry holds adapters in match order; the last one is the catch-all.
type Registry struct {
	adapters []Adapter
}

// NewRegistry keeps adapters in the given order; put the catch-all (web) last.
func NewRegistry(adapters ...Adapter) *Registry { return &Registry{adapters: adapters} }

// Lookup finds an adapter by slug.
//
//nolint:ireturn // the registry stores adapters behind their interface
func (r *Registry) Lookup(slug string) (Adapter, bool) {
	for _, a := range r.adapters {
		if a.Info().Slug == slug {
			return a, true
		}
	}

	return nil, false
}

// All lists every adapter's Info in match order.
func (r *Registry) All() []Info {
	out := make([]Info, len(r.adapters))
	for i, a := range r.adapters {
		out[i] = a.Info()
	}

	return out
}

// Parse validates raw and returns its Ref from the first adapter that matches.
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

// validate allows only http(s) URLs with a public-looking host; the egress proxy re-checks at connect time.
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
