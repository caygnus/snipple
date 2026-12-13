FROM golang:1.27 AS build
ARG SMOKESCREEN_COMMIT=dfc1430b2d14ecbe2624d1805314ec34deaa320f
RUN git clone https://github.com/stripe/smokescreen /src \
 && cd /src && git checkout "$SMOKESCREEN_COMMIT" \
 && CGO_ENABLED=0 go build -trimpath -o /smokescreen .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
LABEL org.opencontainers.image.source="https://github.com/omkar273/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
COPY --from=build /smokescreen /smokescreen
ENTRYPOINT ["/smokescreen", "--listen-ip", "0.0.0.0", "--listen-port", "4750"]
