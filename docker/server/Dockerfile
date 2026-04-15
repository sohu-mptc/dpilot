# Dockerfile for DPilot Server (Go Backend)

# Build stage
FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /build

# Allow overriding Go module proxy and checksum DB at build time.
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}
ARG GOSUMDB=sum.golang.org
ENV GOSUMDB=${GOSUMDB}

# Use Alpine mirror in China
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# Install git and ca-certificates
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod and sum files
COPY server/go.mod server/go.sum ./

# Pre-download modules so dependency issues surface before the build step.
RUN go mod download

# Copy source code
COPY server/ .

# Build the application. Use vendor mode only when the directory is present.
RUN if [ -d vendor ]; then \
      export GOFLAGS=-mod=vendor; \
    fi && \
    CGO_ENABLED=0 GOOS=linux go build ${GOFLAGS} -ldflags="-s -w" -o bin/dpilot ./cmd/dpilot/dpilot.go

# Final stage
FROM alpine:latest

# Set working directory
WORKDIR /app

# Use Alpine mirror in China
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# Install ca-certificates and tzdata
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /build/bin/dpilot /app/dpilot

# Copy configuration files
COPY server/conf /app/conf

# Create log directory
RUN mkdir -p /app/log

# Expose port
EXPOSE 10030

# Run the application
CMD ["/app/dpilot"]
