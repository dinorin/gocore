# Stage 1: Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Fetch dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build with optimizations
# -ldflags="-s -w" removes debug info and symbols for smaller size
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o api cmd/api/main.go

# Stage 2: Final lightweight image
FROM alpine:latest

# Security: Add a non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy binary and config
COPY --from=builder /app/api .
COPY --from=builder /app/.env.example ./.env

USER appuser

EXPOSE 8080

CMD ["./api"]
