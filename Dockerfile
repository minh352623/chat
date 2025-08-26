# --- Stage 1: Build ---
FROM golang:1.23.10-alpine AS build

# Set Go proxy to avoid rate limits or blocks
RUN go env -w GOPROXY=https://goproxy.io,direct

# Install necessary packages
RUN apk add --no-cache git curl make gcc musl-dev

# Set working directory
WORKDIR /build

# Copy Go module files and download dependencies
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build the binary (optional: adjust output path)
RUN go build -o /app/server ./cmd/server/main.go

# --- Stage 2: Final Image ---
FROM alpine:3.20

# Install CA certificates (important for HTTPS requests)
RUN apk add --no-cache ca-certificates

# Copy built binary from build stage
COPY --from=build /app/server /usr/local/bin/server

# Copy config files into the image
COPY config /config

# Expose port
EXPOSE 9098

# Command to run
CMD ["server"]