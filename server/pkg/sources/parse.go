package sources

import "fmt"

const webSlug = "web"

// Normalize fills Platform (and ExternalID when empty) from the URL. A given unknown slug is kept with web's rules.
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

// validSlug reports whether s matches ^[a-z0-9][a-z0-9-]{0,39}$.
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
