// Package webui serves the embedded web app as the fallback for every path no other route claims.
package webui

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:dist
var dist embed.FS

// Handler serves a file, its prerendered {path}.html, or index.html (the SPA shell), in that order.
func Handler() http.Handler {
	root, err := fs.Sub(dist, "dist")
	if err != nil {
		return http.NotFoundHandler()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

			return
		}

		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		switch {
		case name == "" || !exists(root, name) && !exists(root, name+".html"):
			name = "index.html"
		case !exists(root, name):
			name += ".html"
		}

		if strings.HasPrefix(name, "_app/immutable/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasSuffix(name, ".html") {
			w.Header().Set("Cache-Control", "no-cache")
		}

		serveFile(w, r, root, name)
	})
}

func exists(root fs.FS, name string) bool {
	info, err := fs.Stat(root, name)

	return err == nil && !info.IsDir()
}

// serveFile writes one embedded file; http.FileServer would redirect index.html to ./ in a loop here.
func serveFile(w http.ResponseWriter, r *http.Request, root fs.FS, name string) {
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)

		return
	}

	defer func() { _ = f.Close() }()

	seeker, ok := f.(io.ReadSeeker)
	if !ok {
		http.NotFound(w, r)

		return
	}

	http.ServeContent(w, r, name, time.Time{}, seeker)
}
