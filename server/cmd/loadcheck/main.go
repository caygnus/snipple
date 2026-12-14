package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type target struct {
	path string
	auth bool
}

func main() {
	os.Exit(realMain())
}

func realMain() int {
	url := flag.String("url", "", "API base URL, e.g. https://api.example.com")
	c := flag.Int("c", 20, "concurrent clients")
	d := flag.Duration("d", 180*time.Second, "how long to run")
	flag.Parse()

	token := os.Getenv("SNIPPLE_TOKEN") //nolint:forbidigo // standalone tool, not the server; the token is the one input it needs
	if *url == "" || token == "" || *c < 1 || *d <= 0 {
		fmt.Fprintln(os.Stderr, "usage: SNIPPLE_TOKEN=<jwt> loadcheck -url <base> [-c 20] [-d 180s]")

		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := &http.Client{Timeout: 30 * time.Second}
	if _, errs := run(ctx, *url, token, *c, *d, client, os.Stdout); errs > 0 {
		return 1
	}

	return 0
}

func run(ctx context.Context, base, token string, c int, d time.Duration, client *http.Client, out io.Writer) (requests, errors int) { //nolint:nonamedreturns // two ints read ambiguous unnamed
	targets := []target{
		{path: "/healthz"},
		{path: "/v1/config"},
		{path: "/v1/items?limit=1", auth: true},
	}
	base = strings.TrimRight(base, "/")
	deadline := time.Now().Add(d)

	var reqs, errs atomic.Int64
	var mu sync.Mutex
	fail := func(path, what string) {
		errs.Add(1)
		mu.Lock()
		defer mu.Unlock()
		_, _ = fmt.Fprintf(out, "ERR %s %s\n", path, what)
	}

	var wg sync.WaitGroup
	for range c {
		wg.Go(func() {
			for i := 0; time.Now().Before(deadline) && ctx.Err() == nil; i++ {
				t := targets[i%len(targets)]
				reqs.Add(1)
				if what := check(ctx, client, base+t.path, token, t.auth); what != "" && ctx.Err() == nil {
					fail(t.path, what)
				}
			}
		})
	}
	wg.Wait()

	_, _ = fmt.Fprintf(out, "requests=%d errors=%d\n", reqs.Load(), errs.Load())

	return int(reqs.Load()), int(errs.Load())
}

func check(ctx context.Context, client *http.Client, url, token string, auth bool) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err.Error()
	}
	if auth {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err.Error()
	}
	defer func() { _ = resp.Body.Close() }()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return err.Error()
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return strconv.Itoa(resp.StatusCode)
	}

	return ""
}
