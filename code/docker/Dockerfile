# syntax=docker/dockerfile:1
#
# UNO server image. Build from the repository root with code/ as the context:
#   docker build -f code/docker/Dockerfile -t uno-game code
# or use compose.yaml in this folder.

# Build stage: Go only. CGO is off, so the binary is static and the final
# image needs no C library (pgx is pure Go).
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download modules first so they are cached between code changes.
# go.sum does not exist until the first dependency is added.
COPY go.mod go.sum* ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/uno-server ./cmd/server

# Run stage: no shell, no package manager, runs as a non-root user.
# DES-001 and ADR-003: the finished container needs neither Go nor Node.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/uno-server /usr/local/bin/uno-server
ENV PORT=8080 \
    GIN_MODE=release
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/uno-server"]
