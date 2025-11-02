# Step 1 — Build stage
FROM golang:1.22 AS builder

# Set working directory inside container
WORKDIR /app

# Copy go.mod and go.sum first (for caching)
COPY go.mod ./
RUN go mod download

# Copy all source files
COPY . .

# Build the Go binary
RUN go build -o server .

# Step 2 — Run stage (use smaller base image)
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server .

# Expose port 8080 (your HTTP port)
EXPOSE 8080

# Run binary
CMD ["./server"]
