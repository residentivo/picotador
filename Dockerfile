# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o picotador cmd/picotador/main.go

# Runtime stage
FROM alpine:3.20

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    yt-dlp \
    ffmpeg \
    python3 \
    py3-pip \
    postgresql-client

# Install youtube-upload
RUN pip3 install --break-system-packages youtube-upload

# Create non-root user
RUN addgroup -g 1000 -S picotador && \
    adduser -u 1000 -S picotador -G picotador

# Create directories
RUN mkdir -p /app/configs /app/downloads /app/shorts /app/logs && \
    chown -R picotador:picotador /app

# Copy binary from builder
COPY --from=builder /app/picotador .

# Copy config example
COPY configs/config.yaml.example /app/configs/config.yaml.example

# Switch to non-root user
USER picotador

# Expose control port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run
ENTRYPOINT ["./picotador", "configs/config.yaml"]