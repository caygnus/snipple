FROM oven/bun:1.4.2 AS web
WORKDIR /src
COPY package.json bun.lock bunfig.toml ./
COPY apps/web/package.json apps/web/
COPY apps/android/package.json apps/android/
COPY packages packages
COPY server/package.json server/
RUN bun install --frozen-lockfile
COPY apps/web apps/web
RUN bun run --cwd apps/web build

FROM golang:1.27 AS build
WORKDIR /src
COPY server/go.mod server/go.sum server/
RUN cd server && go mod download
COPY server server
COPY --from=web /src/apps/web/build/ server/internal/webui/dist/
RUN cd server && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /snipple ./cmd/snipple
RUN mkdir -p /out/media/tmp && chown -R 65532:65532 /out/media

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.source="https://github.com/caygnus/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
COPY --from=build /snipple /snipple
COPY --from=build --chown=65532:65532 /out/media /media
ENTRYPOINT ["/snipple"]
