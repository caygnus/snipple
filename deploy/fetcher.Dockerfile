FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETARCH
WORKDIR /src
COPY server/go.mod server/go.sum server/
RUN cd server && go mod download
COPY server server
RUN cd server && GOARCH=$TARGETARCH CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /snipple ./cmd/snipple

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e AS tools
ARG TARGETARCH
# Pinned on 2026-12-14. Bump a version and both its checksums together.
# yt-dlp 2026.12.12, onedir build (starts without unpacking to /tmp).
ARG YTDLP_VERSION=2026.12.12
ARG YTDLP_SHA256_AMD64=37490532c844b62736f0625b355ef7af7f9006ffc7a7fcb51a4a0edd07294367
ARG YTDLP_SHA256_ARM64=e8d0d7891d24b558aa8d99bcd159b0bc9673c07c85c3fb3ba492df8ebae08d16
# ffmpeg n9.1 (GPL, static) from the BtbN autobuild of 2026-12-13.
ARG FFMPEG_TAG=autobuild-2026-12-13-12-49
ARG FFMPEG_NAME=ffmpeg-n9.1-34-g0cad0744d7
ARG FFMPEG_SHA256_AMD64=85fe1aff1d298766e24235d5d1a921a2d304801c5892570e7f49efc0434a7a17
ARG FFMPEG_SHA256_ARM64=fd1ca9daff58f444a628d9066a780af014e33111fcb55d048c9f467a0f82e519
# deno 2.9.9
ARG DENO_VERSION=2.9.9
ARG DENO_SHA256_AMD64=96d071a7efe3104f3aab665ea4cfd7be8268a9b0e1ecdb4648b0108da91dd909
ARG DENO_SHA256_ARM64=038787cef2029b4c8260abfea17bbfd7b7af2d62e023d4d629d0006848c36df1
RUN apt-get update \
 && apt-get install -y --no-install-recommends curl ca-certificates xz-utils unzip \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /dl
RUN set -eux; \
    case "$TARGETARCH" in \
      amd64) ytdlp=yt-dlp_linux; ytdlp_sha=$YTDLP_SHA256_AMD64; ffmpeg=linux64; ffmpeg_sha=$FFMPEG_SHA256_AMD64; deno=x86_64; deno_sha=$DENO_SHA256_AMD64 ;; \
      arm64) ytdlp=yt-dlp_linux_aarch64; ytdlp_sha=$YTDLP_SHA256_ARM64; ffmpeg=linuxarm64; ffmpeg_sha=$FFMPEG_SHA256_ARM64; deno=aarch64; deno_sha=$DENO_SHA256_ARM64 ;; \
      *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    curl -fsSLo ytdlp.zip "https://github.com/yt-dlp/yt-dlp/releases/download/$YTDLP_VERSION/$ytdlp.zip"; \
    curl -fsSLo ffmpeg.tar.xz "https://github.com/BtbN/FFmpeg-Builds/releases/download/$FFMPEG_TAG/$FFMPEG_NAME-$ffmpeg-gpl-9.1.tar.xz"; \
    curl -fsSLo deno.zip "https://github.com/denoland/deno/releases/download/v$DENO_VERSION/deno-$deno-unknown-linux-gnu.zip"; \
    printf '%s  ytdlp.zip\n%s  ffmpeg.tar.xz\n%s  deno.zip\n' "$ytdlp_sha" "$ffmpeg_sha" "$deno_sha" | sha256sum -c -; \
    mkdir -p /out/yt-dlp /out/ffmpeg/bin /out/bin; \
    unzip -q ytdlp.zip -d /out/yt-dlp; \
    mv "/out/yt-dlp/$ytdlp" /out/yt-dlp/yt-dlp; \
    tar -xJf ffmpeg.tar.xz --strip-components=2 -C /out/ffmpeg/bin "$FFMPEG_NAME-$ffmpeg-gpl-9.1/bin/ffmpeg" "$FFMPEG_NAME-$ffmpeg-gpl-9.1/bin/ffprobe"; \
    unzip -q deno.zip -d /out/bin; \
    chmod 0755 /out/yt-dlp/yt-dlp /out/ffmpeg/bin/* /out/bin/deno

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e AS runtime
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupadd --gid 65532 snipple \
 && useradd --uid 65532 --gid 65532 --no-create-home --shell /usr/sbin/nologin snipple \
 && mkdir -p /media && chown 65532:65532 /media
COPY --from=tools /out/yt-dlp /opt/yt-dlp
COPY --from=tools /out/ffmpeg /opt/ffmpeg
COPY --from=tools /out/bin/deno /usr/local/bin/deno
RUN ln -s /opt/yt-dlp/yt-dlp /usr/local/bin/yt-dlp
COPY --from=build /snipple /snipple
ENV HOME=/tmp XDG_CACHE_HOME=/tmp/cache DENO_DIR=/tmp/deno PATH=/usr/local/bin:/usr/bin:/bin
USER 65532:65532
ENTRYPOINT ["/snipple"]
CMD ["fetcher"]

FROM build AS ssrf-build
RUN cd server \
 && CGO_ENABLED=0 go test -c -tags ssrfgate -o /ssrf.test ./internal/service/fetcher/ssrfgate \
 && CGO_ENABLED=0 go build -o /ssrfhost ./internal/service/fetcher/ssrfgate/ssrfhost

FROM runtime AS ssrf-gate
USER root
RUN mkdir /hits && chown 65532:65532 /hits
USER 65532:65532
COPY --from=ssrf-build /ssrf.test /ssrfhost /
ENTRYPOINT ["/ssrf.test", "-test.v", "-test.count=1"]

FROM runtime AS final
LABEL org.opencontainers.image.source="https://github.com/omkar273/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
