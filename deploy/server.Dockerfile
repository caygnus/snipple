FROM golang:1.27 AS build
WORKDIR /src
COPY server/go.mod server/go.sum server/
RUN cd server && go mod download
COPY server server
RUN mkdir -p /out/bin && cd server && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/bin/ ./cmd/snipple ./cmd/migrate
RUN mkdir -p /out/media/tmp && chown -R 65532:65532 /out/media

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
LABEL org.opencontainers.image.source="https://github.com/omkar273/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
COPY --from=build /out/bin/ /
COPY --from=build --chown=65532:65532 /out/media /media
ENTRYPOINT ["/snipple"]
