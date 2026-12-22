# -------------------------------
# Stage 1: Build Go binary
# -------------------------------
FROM golang:1.26.2 AS builder
WORKDIR /src/backend

COPY web/backend/go.mod web/backend/go.sum ./
RUN go mod download

COPY web/backend/ .
# version info (GET /api/version), passed by docker/build_image.sh
ARG VERSION=dev
ARG COMMIT=dev
ARG BUILD_TIME=dev
RUN go build -ldflags "-X backend/version.Version=${VERSION} -X backend/version.Commit=${COMMIT} -X backend/version.BuildTime=${BUILD_TIME}" -o /out/artemis .

# -------------------------------
# Stage 2: Build the frontend
# -------------------------------
FROM node:22 AS frontendbuilder
WORKDIR /src/frontend

# pnpm comes from corepack, at the version (and checksum) pinned by
# packageManager in package.json
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable pnpm

# dependencies first, exactly as locked, so a source-only change reuses this layer
COPY web/frontend/package.json web/frontend/pnpm-lock.yaml web/frontend/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY web/frontend/ .
RUN pnpm build

# -------------------------------
# Stage 3: Build the final image
# -------------------------------
FROM debian:bookworm-slim
WORKDIR /artemis

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /out/artemis ./artemis
COPY --from=frontendbuilder /src/frontend/dist ./frontend
