# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183
#
# UNO server image. Build from the repository root with code/ as the context:
#   docker build -f code/docker/Dockerfile -t uno-game code
# or use compose.yaml in this folder.

# Client stage: builds the React client (DES-003, Building). Packages are
# installed from the lock file before the sources are copied, so they stay
# cached between code changes.
FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS client
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/index.html web/tsconfig.json web/vite.config.ts ./
COPY web/public ./public
COPY web/src ./src
RUN npm run build

# Go stage. CGO is off, so the binary is static and the final
# image needs no C library (pgx is pure Go).
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src

# Download modules first so they are cached between code changes.
# go.sum does not exist until the first dependency is added.
COPY go.mod go.sum* ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY web/*.go ./web/
COPY --from=client /src/web/dist ./web/dist
ENV CGO_ENABLED=0
# The client tag embeds web/dist in the binary (ADR-003).
RUN go build -tags client -trimpath -ldflags="-s -w" -o /out/uno-server ./cmd/server

# Run stage: no shell, no package manager, runs as a non-root user.
# DES-001 and ADR-003: the finished container needs neither Go nor Node.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/uno-server /usr/local/bin/uno-server
ENV PORT=8080 \
    GIN_MODE=release
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/uno-server"]
