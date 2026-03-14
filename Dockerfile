# ZendGo WhatsApp Gateway - Dockerfile
# Multi-stage build for optimized production image

# ============================================
# Stage 1: Build
# ============================================
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git gcc musl-dev

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -X 'main.version=1.0.0'" \
    -o zendgo \
    main.go

# ============================================
# Stage 2: Production
# ============================================
FROM alpine:3.19 AS production

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user for security
RUN addgroup -g 1000 zendgo && \
    adduser -D -u 1000 -G zendgo zendgo

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/zendgo /app/zendgo

# Copy templates
COPY --from=builder /build/templates /app/templates

# Create necessary directories
RUN mkdir -p /app/backups /app/logs /tmp/zendgo_sessions && \
    chown -R zendgo:zendgo /app

# Switch to non-root user
USER zendgo

# Expose ports
EXPOSE 3000 9090

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:3000/health || exit 1

# Set environment variables
ENV ENVIRONMENT=production \
    GIN_MODE=release \
    LOG_FORMAT=json \
    LOG_LEVEL=info \
    ENABLE_METRICS=true \
    SESSION_DIR=/tmp/zendgo_sessions \
    BACKUP_DIR=/app/backups

# Run the application
CMD ["./zendgo"]

# ============================================
# Stage 3: Development
# ============================================
FROM golang:1.25-alpine AS development

# Install development dependencies
RUN apk add --no-cache git gcc musl-dev curl

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Expose ports
EXPOSE 3000 9090

# Set environment variables
ENV ENVIRONMENT=development \
    GIN_MODE=debug \
    LOG_FORMAT=console \
    LOG_LEVEL=debug

# Run with hot reload (if air is installed) or go run
CMD ["go", "run", "."]
