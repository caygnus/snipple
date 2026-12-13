FROM snipple-server AS server

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e AS base
RUN useradd --uid 65532 --no-create-home --shell /usr/sbin/nologin snipple \
 && mkdir -p /media && chown 65532:65532 /media
COPY --from=server /snipple /snipple
USER 65532:65532
ENTRYPOINT ["/snipple"]
CMD ["fetcher"]

FROM base AS ssrf-gate

FROM base AS final
LABEL org.opencontainers.image.source="https://github.com/omkar273/snipple" org.opencontainers.image.licenses="AGPL-3.0-only"
