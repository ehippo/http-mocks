# ---- Build stage ----
FROM golang:1.22-alpine AS builder

# CGO is required for sqlite3
RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /httpmock ./cmd/server

# ---- Runtime stage ----
FROM alpine:3.19

RUN apk add --no-cache ca-certificates sqlite

# Create data directory (will be a PersistentVolume mount in k8s)
RUN mkdir -p /data

COPY --from=builder /httpmock /usr/local/bin/httpmock

# Management API
EXPOSE 8081
# Mock server
EXPOSE 8080

ENTRYPOINT ["httpmock"]
