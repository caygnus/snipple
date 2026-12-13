FROM golang:1.27 AS build
WORKDIR /src
COPY server/go.mod server/go.sum server/
RUN cd server && go mod download
COPY server server
RUN cd server && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /snipple ./cmd/snipple
RUN mkdir -p /out/media/tmp && chown -R 65532:65532 /out/media

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.source="https://github.com/omkar273/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
COPY --from=build /snipple /snipple
COPY --from=build --chown=65532:65532 /out/media /media
ENTRYPOINT ["/snipple"]
