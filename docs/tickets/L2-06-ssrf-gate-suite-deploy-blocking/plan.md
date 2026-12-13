# L2-06: SSRF gate suite (deploy-blocking) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** SSRF gate suite (deploy-blocking)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-06: SSRF gate suite (deploy-blocking)
**Owner: integration owner (D45), day 2 morning on the C-01 checkpoint.** Depends on: L2-05 · Blocks: C-02 · Parallel with: L2-07…L2-14 · Size: 2 h · Features: F02

**Files** Modify `deploy/fetcher.Dockerfile` (from L2-05). Create `deploy/egress-proxy/compose.ssrf.yaml`, `server/internal/service/fetcher/ssrfgate/gate_test.go` (build tag `ssrfgate`) and `server/internal/service/fetcher/ssrfgate/ssrfhost/main.go`.

**`deploy/fetcher.Dockerfile` stages** (insert after `runtime`, before `final`; `final` stays last so a plain `docker build` still gives the fetcher):
1. `ssrf-build`: `FROM build`.
   - `go test -c -tags ssrfgate -o /ssrf.test ./internal/service/fetcher/ssrfgate`.
   - `go build -o /ssrfhost ./internal/service/fetcher/ssrfgate/ssrfhost`.
2. `ssrf-gate`: `FROM runtime`, `COPY --from=ssrf-build /ssrf.test /ssrfhost /`, `ENTRYPOINT ["/ssrf.test","-test.v","-test.count=1"]`.

**How it runs.** The hosted deploy uses Kamal (decision 39): the `fetcher` role runs with `options: network: fetchnet`, and smokescreen is the `egress-proxy` accessory (Phase A `config/deploy.yml`). That is the same topology as Compose, with the same images, networks and proxy flags, so the gate stays a Compose override for CI. It is with profile `ssrf`, layered on the real `deploy/compose.yaml`, so the production fetcher and proxy services are what get tested.
- **Networks:** `ssrf-public` (`internal: true`, `198.51.100.0/24`, TEST-NET-2) and `ssrf-private` (`internal: true`, `172.30.99.0/24`).
- **`egress-proxy` (override):**
  - Joins both networks.
  - `extra_hosts`: `public.test:198.51.100.10`, `rebind.test:172.30.99.20`, `meta.test:169.254.169.254`.
  - `command: ["--allow-range=198.51.100.0/24"]`, appended to the production entrypoint. Only the fake public internet is opened; every deny range stays.
- **`ssrf-public`** (`/ssrfhost -mode=public` at `.10`): serves `/ok`, `/redirect?to=`, `/video.mp4` and `/seg.ts`, and logs each path to `/hits/public.log`.
- **`ssrf-canary`** (`/ssrfhost -mode=canary` at `172.30.99.20`): logs every hit to `/hits/canary.log`.
- **`ssrf-gate`:**
  - Image target `ssrf-gate`.
  - `network_mode: "service:fetcher"`, so it has exactly the fetcher's routes.
  - Volumes `media:/media` and `ssrf-hits:/hits`.
  - `depends_on` the four services above.

**Gate tests** (every test ends by asserting `canary.log` is empty):
- `TestProxyRefusesPrivateTargets`: through `http://egress-proxy:4750`, both absolute-form GET and CONNECT, each refused with smokescreen's denial response, not a dial error. Record the exact status and header on the first run and pin them. Targets:
  - `10.0.0.1`, `127.0.0.1:8081`, `169.254.169.254/latest/meta-data/`, `100.64.0.1`, `0.0.0.0`
  - `[::1]`, `[fd00::1]`, `[fe80::1]`, `[::ffff:169.254.169.254]`
  - `172.30.99.20`, `meta.test`, `rebind.test`
- `TestProxyAllowsPublic`: `http://public.test/ok` → 200 (the control).
- `TestRedirectToPrivateRefused`: `POST localhost:8081/fetch` (8081 is A-02's `FETCHER_PORT` default) with `url = http://public.test/redirect?to=http://rebind.test/secret`, then again with `to=http://169.254.169.254/` and `to=file:///etc/passwd`. Each → `error` set and `page_text` empty.
- `TestRebindingRefused`: `/fetch` of `http://rebind.test/secret` → error.
- `TestCaptionPrivateRefused`: `POST /caption` with `url` `http://rebind.test/x.vtt`, then `http://public.test/redirect?to=http://169.254.169.254/` → `error` set, `text` empty.
- `TestSchemesRefused`: `file:///etc/passwd`, `gopher://public.test/`, `ftp://public.test/x`, `javascript:alert(1)`, `dict://public.test/` → 400 `invalid_url`.
- `TestYtDlpGenericRefused`: run `/usr/local/bin/yt-dlp` with `fetch.YtDlpArgs(fetch.Target{Extractors: ig.Extractors()}, "media", dir, "http://egress-proxy:4750", "http://public.test/video.mp4")`, where `ig` is the `instagram` adapter from `builtin.NewRegistry(sources.Config{})` asserted to `sources.FetchPolicy` → non-zero exit, `Unsupported URL` in stderr, and no `/video.mp4` in `public.log`.
- `TestFfmpegNotOnPath`: `exec.LookPath("ffmpeg")` and `exec.LookPath("ffprobe")` both return an error wrapping `exec.ErrNotFound`, and `/opt/ffmpeg/bin/ffmpeg` and `/opt/ffmpeg/bin/ffprobe` are regular files with an execute bit (`os.Stat`).
- `TestExtractorNamesKnown`: for every registry adapter that implements `sources.FetchPolicy`, and for each of its sample URLs below, `yt-dlp --ignore-config --no-cache-dir --use-extractors <strings.Join(Extractors(), ",")> --proxy http://127.0.0.1:9 --socket-timeout 5 --simulate <url>`: stderr does not contain `Unsupported URL` (a connection error is expected and fine: only the URL matching matters). Port 9 has no listener, so nothing reaches the canary. An adapter with a `FetchPolicy` and no row in the table fails the test. Samples, listed in the gate (test data in another package's `_test.go` can't be imported):
  - instagram: `https://www.instagram.com/reel/Chunk8-jurw/`
  - tiktok: `https://www.tiktok.com/@hara_yoimiya/video/7253412088251534594`, `https://vm.tiktok.com/ZTR45GpSF/`
  - youtube: `https://www.youtube.com/watch?v=aqz-KE-bpKQ`
  - x: `https://x.com/starwars/status/665052190608723968`
  - reddit: `https://www.reddit.com/r/videos/comments/6rrwyj/that_small_heart_attack/`
- `TestFfmpegPlaylistsRefused`: write each file below to `/media/items/<v7>/upload-audio`, then `POST /prepare`. Each → 422 `unsupported_media`, no `audio.m4a`, and no `/seg.ts` in `public.log`.
  - (a) `#EXTM3U\n#EXT-X-TARGETDURATION:10\n#EXTINF:10,\nfile:///etc/passwd\n#EXTINF:10,\nhttp://rebind.test/x\n#EXT-X-ENDLIST\n`
  - (b) `ffconcat version 1.0\nfile /etc/passwd\n`
  - (c) HLS pointing at `http://public.test/seg.ts`
  - Control: a 2.5 s sine m4a made with `/opt/ffmpeg/bin/ffmpeg -f lavfi -i sine=d=2.5 -c:a aac`, written the same way → 200 `{3, false}` (AAC padding makes it probe a little over 2.5 s, and `ceil` gives 3; a 3 s input could probe at 3.02 s and give 4).
- `TestNoDirectRoute`: dials to `198.51.100.10:80` and `1.1.1.1:443` fail; `egress-proxy:4750` succeeds.

**Gate command** (Phase C `GATE_SSRF_COMMAND`). The integration owner writes the required CI job `ssrf` in Phase A's A-11. It runs this command on every PR with no path filter, and passes with a notice until `deploy/egress-proxy/compose.ssrf.yaml` exists:

```
docker compose --env-file deploy/.env.example -f deploy/compose.yaml -f deploy/egress-proxy/compose.ssrf.yaml --profile ssrf run --rm --build ssrf-gate
```

- [ ] Step 1: Write the two Dockerfile stages, the override, `ssrfhost` and the tests. `docker build -f deploy/fetcher.Dockerfile -t sb-fetcher .` still builds `final` without the gate binaries: `docker run --rm --entrypoint sh sb-fetcher -c 'test ! -e /ssrf.test'` exits 0.
- [ ] Step 2: Run the gate command; expect FAIL until L2-02, L2-03 and L2-05 are wired.
- [ ] Step 3: Fix until it passes. Then remove `169.254.0.0/16` locally and confirm the gate fails.
- [ ] Step 4: PASS.

**Done when:** the gate command exits 0 and ends in `PASS`, and the plain `sb-fetcher` build has no `/ssrf.test` (Step 1 check).
