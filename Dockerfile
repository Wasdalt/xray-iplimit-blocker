# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy source code
COPY . .

# Download dependencies and build
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o iplimit-blocker .

# Runtime stage
FROM alpine:latest

RUN apk add --no-cache iptables conntrack-tools

WORKDIR /app
COPY --from=builder /app/iplimit-blocker /app/

# Default config location
ENV IPLIMIT_LOG_FILE="/var/log/3xipl.log"
ENV IPLIMIT_STORAGE_DIR="/app/data"

ENTRYPOINT ["/app/iplimit-blocker"]
