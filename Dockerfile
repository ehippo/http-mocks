# ---- Build stage ----
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy dependency files and download
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build a fully static binary without CGO
# modernc.org/sqlite is pure Go, so CGO is not needed.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /httpmock ./cmd/server

# ---- Runtime stage ----
# 'static' is the smallest distroless image, containing only basics like CA certs
FROM gcr.io/distroless/static-debian12

# Use non-root user (provided by distroless)
USER nonroot:nonroot

# Copy the binary from builder
COPY --from=builder /httpmock /httpmock

# Mock server port
EXPOSE 8080

ENTRYPOINT ["/httpmock"]
