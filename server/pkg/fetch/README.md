# pkg/fetch

A generic, locked-down fetcher block: the HTTP API a worker uses to fetch a link, the client for it and the server skeleton. It imports no Snipple code and no other block. The caller supplies what it knows about a URL through a `Resolver`, so the block knows no platform.

## HTTP API

All bodies are JSON. The four POST routes share one 4-slot semaphore taken before the body is read; a fifth concurrent request gets 503 `{"error":"busy"}`. Bodies over 16 KB get 400.

| Route | Request | Response |
| --- | --- | --- |
| `POST /fetch` | `url`, `want` (`metadata` or `media`), `item_id` | `FetchResponse` |
| `POST /prepare` | `item_id` | `PrepareResponse`; 422 when the input is refused |
| `POST /resolve` | `url` | `ResolveResponse` |
| `POST /caption` | `url`, `item_id` | `CaptionResponse` |
| `GET /healthz` | none | 200 `{"ok":true}`, takes no slot |

- 200 carries every classified outcome: the error codes `invalid_url`, `unsupported`, `gone`, `private`, `too_large`, `no_text`, `timeout`, `fetch_failed`, `unsupported_media`, or a block with reason `platform_block` or `rate_limited`.
- 400: bad JSON, bad `want`, bad `item_id` (it is the media directory key, so it must be an item id), or a `Resolver.Target` error (`invalid_url`).
- 501 `not_implemented`: the routes validate and stop there until the page, media, prepare and caption logic lands.

`Client` returns an error only for transport failures, 400 and 5xx; a 422 on prepare becomes `Error: "unsupported_media"` with a nil error. It sets each call's timeout itself: fetch 60 s (`metadata`) or 200 s (`media`), prepare 90 s, resolve 30 s, caption 30 s. `Entries` stay raw JSON, so 19-digit ids stay exact.

## Security model

The fetcher has no direct network access: every request goes through the configured proxy (`Config.ProxyURL`), yt-dlp may only use the extractors in `Target.Extractors`, and ffmpeg and ffprobe run with whitelisted protocols and formats. Tools run through `Tools.Run` (default `ExecRun`, which kills the process when the context ends).

## Run it outside Snipple

```go
srv := fetch.NewServer(fetch.Config{MediaDir: "/media"}, myResolver)
http.ListenAndServe(":8080", srv.Handler())

client := fetch.NewClient(fetch.Config{ServiceURL: "http://localhost:8080"})
```

`myResolver` implements `Target(rawURL) (fetch.Target, error)` and `Final(location) bool`. In an fx app, `fetch.Module()` provides the client from a `fetch.Config`.
