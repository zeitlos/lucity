FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

WORKDIR /workspace
ENV GOWORK=off

COPY pkg/go.mod pkg/go.sum pkg/
COPY charts/go.mod charts/
COPY services/conductor/go.mod services/conductor/go.sum services/conductor/
RUN --mount=type=cache,target=/go/pkg/mod \
    cd services/conductor && go mod download

COPY pkg/ pkg/
COPY charts/ charts/
COPY services/conductor/ services/conductor/
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd services/conductor && \
    GOOS=$TARGETOS GOARCH=$TARGETARCH CGO_ENABLED=0 go build -ldflags="-s -w -X main.Version=${VERSION}" -o /app ./cmd/conductor/...

RUN --mount=type=cache,target=/go/pkg/mod \
    set -eux; \
    cd services/conductor; \
    go mod download github.com/railwayapp/railpack; \
    miseVersion="$(cat "$(go list -m -f '{{.Dir}}' github.com/railwayapp/railpack)/core/mise/version.txt")"; \
    case "${TARGETARCH}" in \
      amd64) miseArch=linux-x64 ;; \
      arm64) miseArch=linux-arm64 ;; \
      *) echo "unsupported arch ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    mkdir -p /railpack/mise; \
    wget -qO /tmp/mise.tar.gz "https://github.com/jdx/mise/releases/download/v${miseVersion}/mise-v${miseVersion}-${miseArch}.tar.gz"; \
    tar -xzf /tmp/mise.tar.gz -C /tmp; \
    cp "$(find /tmp -type f -name mise -perm -u+x | head -n1)" "/railpack/mise/mise-${miseVersion}"; \
    chmod 0755 "/railpack/mise/mise-${miseVersion}"

FROM debian:bookworm-slim@sha256:8fc23199a66929a35c183c2592c022cd5a99f07fd512fc0e1b9cee4b7329fe2c

RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends ca-certificates git curl xz-utils; \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder --chown=65534:65534 /railpack /tmp/railpack
COPY --from=builder /app /app

ENTRYPOINT ["/app"]
