# Static Go binaries on distroless :nonroot (the Warden image pattern): no
# shell, no package manager, no root. Both images are pinned by digest;
# Dependabot (monthly) moves them. distroless/static ships CA certificates,
# for an HTTPS EMBED_URL.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/knowledge-service ./cmd/knowledge-service && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/knowledge ./cmd/knowledge && \
    mkdir -p /out/data /out/docs

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab

COPY --from=builder /out/knowledge-service /usr/local/bin/knowledge-service
COPY --from=builder /out/knowledge /usr/local/bin/knowledge
# Owned by nonroot, so a fresh named volume mounted here is writable.
COPY --from=builder --chown=65532:65532 /out/data /data
COPY --from=builder --chown=65532:65532 /out/docs /docs

VOLUME ["/data", "/docs"]

ENV DB_PATH=/data/knowledge.db

EXPOSE 3737

USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/knowledge-service"]
