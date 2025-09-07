# ---------- Base versions ----------
ARG GO_VERSION=1.23
ARG NODE_VERSION=20.12.2

# ---------- Frontend Builder ----------
FROM node:${NODE_VERSION}-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# ---------- Go Builder (CGO enabled for sqlite3) ----------
FROM golang:${GO_VERSION}-bookworm AS go-builder
ENV CGO_ENABLED=1
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    ca-certificates \
    pkg-config \
    libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src

# Only copy go mod/sum first to leverage build cache
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download && go mod verify

# Copy backend source
COPY backend/ ./backend/

# Build backend binary with static-ish linking (CGO uses libc)
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags "-s -w" -o /out/clankertrap ./backend/cmd/clankertrap

## ---------- Runtime (Debian slim, non-root) ----------
FROM debian:bookworm-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libsqlite3-0 \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
RUN useradd --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin appuser && \
    mkdir -p /app/frontend/dist /app/data && chown -R appuser:appuser /app
COPY --from=go-builder /out/clankertrap /app/clankertrap
COPY --from=frontend-builder /app/frontend/dist /app/frontend/dist
ENV ADDR=:8080 \
    DB_PATH=/app/data/app.db \
    LOG_LEVEL=info \
    MAX_FILE_MB=10 \
    MAX_DIM_PX=8000
EXPOSE 8080
USER appuser:appuser
ENTRYPOINT ["/app/clankertrap"]
CMD []


