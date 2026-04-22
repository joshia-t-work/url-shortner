# Step 1: Use the official Go image to build the binary
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy the go.mod and go.sum files first (optimizes caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the API and the Worker binaries
# GOOS=linux tells it to build for Linux
# GOARCH=amd64 tells it to build for standard 64-bit CPUs
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api-bin main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o worker-bin worker/main.go

# Step 2: Use a tiny image to run the app
FROM alpine:latest
WORKDIR /root/

# Copy the binaries from the builder
COPY --from=builder --chmod=0755 /app/api-bin .
COPY --from=builder --chmod=0755 /app/worker-bin .

# Expose the API port
EXPOSE 8080

# Default command (will be overridden by docker-compose for the worker)
CMD ["./api-bin"]