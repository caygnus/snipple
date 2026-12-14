FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETARCH
# Head of stripe/smokescreen master on 2026-12-14.
ARG SMOKESCREEN_COMMIT=dfc1430b2d14ecbe2624d1805314ec34deaa320f
RUN git clone https://github.com/stripe/smokescreen /src \
 && cd /src && git checkout "$SMOKESCREEN_COMMIT" \
 && GOARCH=$TARGETARCH CGO_ENABLED=0 go build -trimpath -o /smokescreen .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
LABEL org.opencontainers.image.source="https://github.com/omkar273/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
COPY --from=build /smokescreen /smokescreen
COPY acl.yaml config.yaml /etc/smokescreen/
EXPOSE 4750
ENTRYPOINT ["/smokescreen", "--listen-ip=0.0.0.0", "--listen-port=4750", "--config-file=/etc/smokescreen/config.yaml", "--egress-acl-file=/etc/smokescreen/acl.yaml", \
  "--deny-range=0.0.0.0/8", \
  "--deny-range=10.0.0.0/8", \
  "--deny-range=100.64.0.0/10", \
  "--deny-range=127.0.0.0/8", \
  "--deny-range=169.254.0.0/16", \
  "--deny-range=172.16.0.0/12", \
  "--deny-range=192.0.0.0/24", \
  "--deny-range=192.168.0.0/16", \
  "--deny-range=198.18.0.0/15", \
  "--deny-range=224.0.0.0/4", \
  "--deny-range=240.0.0.0/4", \
  "--deny-range=::/128", \
  "--deny-range=::1/128", \
  "--deny-range=::ffff:0:0/96", \
  "--deny-range=64:ff9b::/96", \
  "--deny-range=fc00::/7", \
  "--deny-range=fe80::/10", \
  "--deny-range=ff00::/8"]
