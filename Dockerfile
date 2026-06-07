# Stage 1: Build the Go application
FROM golang:1.25-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum, then download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire application source
COPY . .

# Build the API binary
RUN go build -ldflags="-w -s" -o myapp ./cmd/api

# Stage 2: Create a minimal runtime container
FROM alpine:latest

# Set working directory
WORKDIR /app

# Install necessary dependencies (e.g., certificates)
RUN apk --no-cache add ca-certificates

# Copy built binaries
COPY --from=builder /app/myapp .
COPY --from=builder /app/.env .env

# Expose port
EXPOSE 8080

# Command to run the api server
CMD ["./myapp"]