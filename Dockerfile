# Multi-stage build for smaller image size

# Stage 1: Build
FROM golang:1.21 AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
  -o server cmd/server/main.go

# Stage 2: Runtime
FROM alpine:3.18

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/server .
COPY .env.example .env
COPY migrations ./migrations

EXPOSE 8080

CMD ["./server"]
