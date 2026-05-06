# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/cli ./cmd/cli

# Final stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache ca-certificates sqlite-libs

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server .
COPY --from=builder /app/cli .

# Copy entrypoint script
COPY entrypoint.sh .

# Create data directory
RUN mkdir -p /app/data

# Set executable
RUN chmod +x entrypoint.sh

# Expose port
EXPOSE 8080

# Volume for data
VOLUME ["/app/data"]

ENTRYPOINT ["./entrypoint.sh"]