# Stage 1: Build
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy dependency files first for better caching
COPY go.mod go.sum ./
RUN go mod download
RUN go mod verify

# Copy source code
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
COPY pkg ./pkg

# Build all binaries for the target platform
ARG TARGETOS
ARG TARGETARCH
ENV CGO_ENABLED=0
ENV GOOS=$TARGETOS
ENV GOARCH=$TARGETARCH
RUN go build -ldflags="-w -s" -o bin/api ./cmd/api
RUN go build -ldflags="-w -s" -o bin/migrate ./cmd/migrate
RUN go build -ldflags="-w -s" -o bin/seed ./cmd/seed

# Stage 2: Runtime
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata curl

# Copy binaries
COPY --from=builder /app/bin/api /usr/local/bin/api
COPY --from=builder /app/bin/migrate /usr/local/bin/migrate
COPY --from=builder /app/bin/seed /usr/local/bin/seed

# Copy migrations (if you have them in a migrations folder)
COPY migrations ./migrations

# Fixed uid: the owner of the mounted logs folder on the host must match it
RUN addgroup -g 1000 app && adduser -D -H -u 1000 -G app app \
  && mkdir logs && chown app:app logs
USER app

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:${SERVER_PORT:-8080}/health || exit 1

# Default entrypoint
ENTRYPOINT ["api"]