package fetch

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const maxRedirects = 5

var (
	errNoProxy         = errors.New("fetch: no proxy configured")
	errProxyOnly       = errors.New("fetch: dial refused, not the proxy")
	errTooManyRedirect = errors.New("fetch: too many redirects")
	errBadRedirect     = errors.New("fetch: redirect target refused")
)

func newProxyClient(proxyURL string, timeout time.Duration) *http.Client {
	u, err := url.Parse(proxyURL)
	if err != nil || u.Hostname() == "" {
		u = nil
	}

	tr := &http.Transport{
		Proxy: func(*http.Request) (*url.URL, error) {
			if u == nil {
				return nil, errNoProxy
			}

			return u, nil
		},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if u == nil || !strings.EqualFold(addr, proxyAddr(u)) {
				return nil, fmt.Errorf("%w: %s", errProxyOnly, addr)
			}

			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, addr)
		},
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
	}

	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return errTooManyRedirect
			}

			return checkTarget(req.URL)
		},
	}
}

func proxyAddr(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}

	return net.JoinHostPort(u.Hostname(), port)
}

func guardedGet(ctx context.Context, rawURL string) (*http.Request, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errBadRedirect, err)
	}

	if err := checkTarget(u); err != nil {
		return nil, err
	}

	return http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
}

func checkTarget(u *url.URL) error {
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if _, err := netip.ParseAddr(host); err == nil {
		return fmt.Errorf("%w: ip literal", errBadRedirect)
	}

	if (u.Scheme != "http" && u.Scheme != "https") || host == "" || host == "localhost" {
		return fmt.Errorf("%w: %s", errBadRedirect, u.Redacted())
	}

	return nil
}
