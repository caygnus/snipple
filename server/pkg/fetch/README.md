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
- `/fetch` for a target with `HasMedia` runs yt-dlp (`YtDlpArgs` builds the exact argv) with only `Target.Extractors`; an empty list is `unsupported` without running it. Metadata runs get 45 s, media runs 170 s. Each stdout line becomes one raw entry in `Entries` (at most 20), stripped of `formats`, `thumbnails` and other bulky keys, with `automatic_captions` cut to `-orig` languages and every caption track to `vtt`. `Kind` is `video` when an entry has formats, else `image` with a thumbnail, else `text`; `DurationSeconds` comes from the first entry with formats. A failed run is sorted by stderr: `Target.Blocked`, then HTTP 429 (both blocks), then `private`, `gone`, `unsupported`, `too_large`, `timeout`, else `fetch_failed`. With no formats and no block, the page text is fetched as a fallback.
- `want: media` downloads into `<MediaDir>/items/<item_id>/dl.*`, then writes `audio.m4a` (mono 16 kHz AAC 48 kbit/s, at most 600 s) and `frame-1..3.jpg` (10/50/90 %, width at most 1280), deletes `dl.*` and returns paths relative to `MediaDir`. A media run killed by its timeout after printing JSON keeps the metadata and reports `too_large`.
- ffmpeg runs start `-nostdin -protocol_whitelist file -format_whitelist mov,mp4,m4a,3gp,3g2,mj2,matroska,webm,ogg,mp3,aac,wav,flac`, ffprobe runs the same without `-nostdin` (ffprobe has no such option); every input must be a regular file directly inside the item directory. Each run gets 60 s.
- `/prepare` turns `items/<item_id>/upload-audio` into `audio.m4a`; a symlink, a missing file or a refused format is 422 `unsupported_media`.
- `/caption` GETs a WebVTT file through the proxy (20 s, at most 2 MB) and returns its plain text: no header, notes, styles, cue ids, timings or tags, entities decoded, a line equal to the one before dropped, at most 200,000 runes. Not WebVTT is `unsupported`, no text is `no_text`, over 2 MB is `too_large`; a URL that is an IP literal, `localhost` or not http(s) is 400 `invalid_url`.
- `/fetch` for a target without media returns the page text and a `Page` (`Kind: "page"`). Only `text/html` and `application/xhtml+xml` are read, at most 5 MB, text trimmed to 200,000 runes; a login-wall path (`/login`, `/authwall`, `/checkpoint`) is `private`, a 404 or 410 is `gone`.
- `/resolve` follows redirects (at most 5) until `Resolver.Final(location)` is true and returns that location; no final location is `fetch_failed`.

`Client` returns an error only for transport failures, 400 and 5xx; a 422 on prepare becomes `Error: "unsupported_media"` with a nil error. It sets each call's timeout itself: fetch 60 s (`metadata`) or 200 s (`media`), prepare 90 s, resolve 30 s, caption 30 s. `Entries` stay raw JSON, so 19-digit ids stay exact.

## Security model

The fetcher has no direct network access: every request goes through the configured proxy (`Config.ProxyURL`; the HTTP client dials only the proxy's host and port, and with no proxy it refuses to connect; redirects stop at 5, at non-http(s) schemes, at IP literals and at `localhost`), yt-dlp may only use the extractors in `Target.Extractors`, and ffmpeg and ffprobe run with whitelisted protocols and formats. Tools run through `Tools.Run` (`NewServer` defaults it to `ExecRun`, which kills the process when the context ends and still returns the stdout read before the kill).

## Run it outside Snipple

```go
srv := fetch.NewServer(fetch.Config{MediaDir: "/media"}, myResolver)
http.ListenAndServe(":8080", srv.Handler())

client := fetch.NewClient(fetch.Config{ServiceURL: "http://localhost:8080"})
```

`myResolver` implements `Target(rawURL) (fetch.Target, error)` and `Final(location) bool`. In an fx app, `fetch.Module()` provides the client from a `fetch.Config`.
