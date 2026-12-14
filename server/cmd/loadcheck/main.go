package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type target struct {
	path string
	auth bool
}

var targets = []target{
	{path: "/healthz"},
	{path: "/v1/config"},
	{path: "/v1/items?limit=1", auth: true},
}

func main() {
	url := flag.String("url", "", "API base URL, e.g. https://api.example.com")
	c := flag.Int("c", 20, "concurrent clients")
	d := flag.Duration("d", 180*time.Second, "how long to run")
	flag.Parse()

	token := os.Getenv("SNIPPLE_TOKEN")
	if *url == "" || token == "" || *c < 1 || *d <= 0 {
		fmt.Fprintln(os.Stderr, "usage: SNIPPLE_TOKEN=<jwt> loadcheck -url <base> [-c 20] [-d 180s]")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := &http.Client{Timeout: 30 * time.Second}
	_, errs := run(ctx, *url, token, *c, *d, client, os.Stdout)
	if errs > 0 {
		os.Exit(1)
	}
}

func run(ctx context.Context, base, token string, c int, d time.Duration, client *http.Client, out io.Writer) (requests, errors int) {
	base = strings.TrimRight(base, "/")
	deadline := time.Now().Add(d)

	var reqs, errs atomic.Int64
	var mu sync.Mutex
	fail := func(path, what string) {
		errs.Add(1)
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(out, "ERR %s %s\n", path, what)
	}

	var wg sync.WaitGroup
	for range c {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; time.Now().Before(deadline) && ctx.Err() == nil; i++ {
				t := targets[i%len(targets)]
				reqs.Add(1)
				if status, err := get(ctx, client, base+t.path, token, t.auth); err != nil {
					if ctx.Err() == nil {
						fail(t.path, err.Error())
					}
				} else if status < 200 || status > 299 {
					fail(t.path, fmt.Sprint(status))
				}
			}
		}()
	}
	wg.Wait()

	fmt.Fprintf(out, "requests=%d errors=%d\n", reqs.Load(), errs.Load())
	return int(reqs.Load()), int(errs.Load())
}

func get(ctx context.Context, client *http.Client, url, token string, auth bool) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	if auth {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, err
}
