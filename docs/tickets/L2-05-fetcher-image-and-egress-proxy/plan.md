# L2-05: Fetcher image and egress-proxy image Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fetcher image and egress-proxy image

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-2-fetcher-import.md](../../plans/lane-2-fetcher-import.md) ("Global Constraints" apply to this ticket).

---

### L2-05: Fetcher image and egress-proxy image
**Owner: integration owner (D45).** Depends on: L2-04 · Blocks: L2-06 · Parallel with: L2-07…L2-14 · Size: 1 h · Features: F02

**Files** Modify `deploy/fetcher.Dockerfile` and `deploy/egress-proxy/Dockerfile` (both Phase A skeletons). Create `deploy/egress-proxy/acl.yaml`.

**`deploy/fetcher.Dockerfile` stages:**
1. `build` (`FROM --platform=$BUILDPLATFORM golang:1.27`, `GOARCH=$TARGETARCH CGO_ENABLED=0`): the server binary `/snipple` only, cross-compiled so the arm64 image needs no emulated Go build (D58). The SSRF gate binaries are built in L2-06's `ssrf-build` stage, because L2-06 creates their packages.
2. `tools` (`debian:bookworm-slim` + `curl ca-certificates xz-utils unzip`):
   - Per `TARGETARCH` (amd64, arm64): `YTDLP_VERSION`/`YTDLP_SHA256_*`. Use the onedir `yt-dlp_linux.zip` / `yt-dlp_linux_aarch64.zip` if the release ships it, else the onefile `yt-dlp_linux`.
   - `FFMPEG_URL_*`/`FFMPEG_SHA256_*`: a BtbN `autobuild-…` tag, static `linux64-gpl` (amd64) and `linuxarm64-gpl` (arm64).
   - `DENO_VERSION`/`DENO_SHA256_*`.
   - Check every download with `sha256sum -c`. Pin the latest stable releases on the build day and record the versions in the PR; if S3 shows Instagram failing on stable yt-dlp, pin a nightly the same way.
3. `runtime` (`debian:bookworm-slim` + `ca-certificates`):
   - uid/gid 65532, `/opt/yt-dlp` with `/usr/local/bin/yt-dlp`, `/usr/local/bin/deno`, `/opt/ffmpeg/bin/{ffmpeg,ffprobe}` (not on PATH), `/snipple`.
   - `ENV HOME=/tmp XDG_CACHE_HOME=/tmp/cache DENO_DIR=/tmp/deno PATH=/usr/local/bin:/usr/bin:/bin`.
   - `/media` owned by 65532, `USER 65532:65532`, `ENTRYPOINT ["/snipple"]`, `CMD ["fetcher"]`.
4. `final`: `FROM runtime`, with nothing added. It stays the last stage (L2-06 inserts `ssrf-build` and `ssrf-gate` above it), so a plain `docker build` produces the fetcher (Phase A's compose also sets `target: final`).

**`deploy/egress-proxy/Dockerfile`**: `ARG SMOKESCREEN_COMMIT=<40-character sha>` at the top. Keep the value A-10's skeleton pinned; if the skeleton has none, pin the head of `https://github.com/stripe/smokescreen` master on build day and comment the date. Build stage `FROM --platform=$BUILDPLATFORM golang:1.27` with `GOARCH=$TARGETARCH` (D58): `git clone https://github.com/stripe/smokescreen /src && git -C /src checkout $SMOKESCREEN_COMMIT && cd /src && CGO_ENABLED=0 go build -trimpath -o /smokescreen .`. It copies `/smokescreen` and `acl.yaml` (to `/etc/smokescreen/acl.yaml`) into `distroless/static:nonroot`, with `ENTRYPOINT ["/smokescreen","--listen-ip=0.0.0.0","--listen-port=4750","--egress-acl-file=/etc/smokescreen/acl.yaml","--allow-missing-role", …deny ranges]`. One `--deny-range` per entry:
- IPv4: `0.0.0.0/8 10.0.0.0/8 100.64.0.0/10 127.0.0.0/8 169.254.0.0/16 172.16.0.0/12 192.0.0.0/24 192.168.0.0/16 198.18.0.0/15 224.0.0.0/4 240.0.0.0/4`
- IPv6: `::/128 ::1/128 ::ffff:0:0/96 64:ff9b::/96 fc00::/7 fe80::/10 ff00::/8`

**`acl.yaml`:** `version: v1`, `services: []`, `default: {project: snipple, action: open}`, `global_deny_list: [localhost, "*.localhost", "*.internal", "*.local"]`.

- [ ] Step 1: Write the files and build both images. **Step 2:** Check each "Done when" line.

**Done when:**
- `docker build -f deploy/fetcher.Dockerfile -t sb-fetcher .` and `docker build -t sb-proxy deploy/egress-proxy` both succeed.
- `docker buildx build --platform linux/amd64,linux/arm64 -f deploy/fetcher.Dockerfile .` and `docker buildx build --platform linux/amd64,linux/arm64 deploy/egress-proxy` both succeed (D58).
- `docker run --rm --read-only --tmpfs /tmp --entrypoint yt-dlp sb-fetcher --version` prints the pinned version.
- The same for `deno --version` and `/opt/ffmpeg/bin/ffmpeg -version`.
- `docker run --rm --entrypoint id sb-fetcher -u` prints `65532`.
- `docker run --rm --entrypoint sh sb-fetcher -c 'command -v ffmpeg'` exits 1.
- `docker run -d --name sb-proxy-check sb-proxy && sleep 2 && docker inspect -f '{{.State.Running}}' sb-proxy-check` prints `true` (smokescreen exits at start when `acl.yaml` fails to load); then `docker rm -f sb-proxy-check`.
- Whether the proxy refuses private addresses is L2-06's gate, not this ticket.
