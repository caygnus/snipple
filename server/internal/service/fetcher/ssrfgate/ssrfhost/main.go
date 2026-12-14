package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const readHeaderTimeout = 5 * time.Second

type host struct {
	mu  sync.Mutex
	log *os.File
}

func (h *host) record(r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()

	_, _ = fmt.Fprintf(h.log, "%s %s\n", r.Method, r.URL.RequestURI())
	_ = h.log.Sync()
}

func (h *host) public() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		to := r.URL.Query().Get("to")

		for _, target := range []string{"http://rebind.test/secret", "http://169.254.169.254/", "file:///etc/passwd"} {
			if target == to {
				http.Redirect(w, r, target, http.StatusFound)

				return
			}
		}

		http.NotFound(w, r)
	})
	mux.HandleFunc("/video.mp4", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write([]byte("not a video"))
	})
	mux.HandleFunc("/seg.ts", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "video/mp2t")
		_, _ = w.Write([]byte("not a segment"))
	})

	return h.logged(mux)
}

func (h *host) canary() http.Handler {
	return h.logged(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("canary"))
	}))
}

func (h *host) logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.record(r)
		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err) //nolint:forbidigo // a standalone fixture binary with no logger
		os.Exit(1)                   //nolint:forbidigo // a standalone fixture binary
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("ssrfhost", flag.ContinueOnError)
	mode := flags.String("mode", "public", "public or canary")
	addr := flags.String("addr", ":80", "listen address")
	dir := flags.String("hits", "/hits", "directory for the hit log")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	log, err := os.OpenFile(filepath.Join(*dir, *mode+".log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open hit log: %w", err)
	}

	h := &host{log: log}
	handler := h.public()

	if *mode == "canary" {
		handler = h.canary()
	}

	server := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: readHeaderTimeout}

	return server.ListenAndServe() //nolint:wrapcheck // the listen error names the address
}
