# Multi-stage build: compile Go app in builder, then copy to minimal image
FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first for dependency caching
COPY go.mod go.sum ./
RUN go mod tidy

# Copy the entire project
COPY . .

# Build main.go (usually in cmd/)
RUN go build -o app ./cmd

# Final lightweight image
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/assets ./assets
COPY --from=builder /app/app .

# Expose Gin app port
EXPOSE 4000

# Run the binary
CMD ["./app"]